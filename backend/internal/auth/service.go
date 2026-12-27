package auth

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/rbac"
	"tgtg-sales/internal/settings"
	"tgtg-sales/internal/user"
)

// Lỗi nghiệp vụ của module auth (thông báo hiển thị cho người dùng).
var (
	ErrInvalidCredentials = apperr.Unauthorized("INVALID_CREDENTIALS", "Tên đăng nhập hoặc mật khẩu không đúng")
	ErrSessionInvalid     = apperr.Unauthorized("SESSION_INVALID", "Bạn chưa đăng nhập hoặc phiên đăng nhập đã hết hạn")
	ErrSessionIdle        = apperr.Unauthorized("SESSION_IDLE_TIMEOUT", "Phiên đăng nhập đã hết hạn do lâu không thao tác. Vui lòng đăng nhập lại")
	ErrAccountPending     = apperr.Forbidden("ACCOUNT_PENDING", "Tài khoản đang chờ quản trị viên duyệt")
	ErrAccountDisabled    = apperr.Forbidden("ACCOUNT_DISABLED", "Tài khoản đã bị khoá hoặc ngừng sử dụng. Vui lòng liên hệ quản trị viên")
	ErrMustChangePassword = apperr.Forbidden("PASSWORD_CHANGE_REQUIRED", "Bạn cần đổi mật khẩu trước khi tiếp tục")
	ErrUsernameTaken      = apperr.Conflict("USERNAME_TAKEN", "Tên đăng nhập đã được sử dụng")
)

func errAccountLocked(remaining time.Duration) *apperr.Error {
	mins := int(math.Ceil(remaining.Minutes()))
	return apperr.Locked("ACCOUNT_LOCKED",
		fmt.Sprintf("Tài khoản tạm khoá do nhập sai mật khẩu nhiều lần. Thử lại sau %d phút", mins))
}

// Policy: các thông số bảo mật, đọc từ system_settings.
type Policy struct {
	PasswordMinLength int
	MaxFailedLogins   int
	LockoutDuration   time.Duration
	IdleTimeout       time.Duration
	SessionMaxAge     time.Duration
}

// Principal = người dùng đã xác thực của request hiện tại, kèm quyền cuối (tính lại mỗi request
// nên admin đổi quyền là có hiệu lực ngay, không cần đăng nhập lại).
type Principal struct {
	User        user.User
	SessionID   int64
	Permissions rbac.Set
}

// ClientInfo: thông tin máy gọi, để ghi lịch sử / nhật ký.
type ClientInfo struct {
	IP        string
	UserAgent string
}

type Service struct {
	db        *gorm.DB
	settings  *settings.Service
	repo      Repository
	now       func() time.Time
	dummyHash string
}

func NewService(gdb *gorm.DB, st *settings.Service) (*Service, error) {
	// Băm sẵn 1 mật khẩu giả: khi tên đăng nhập không tồn tại vẫn chạy argon2 1 lần,
	// để thời gian phản hồi giống hệt trường hợp sai mật khẩu (kẻ gian không đoán được tên nào có thật).
	dummy, err := HashPassword("dummy-password-for-timing-1")
	if err != nil {
		return nil, err
	}
	return &Service{db: gdb, settings: st, now: time.Now, dummyHash: dummy}, nil
}

// SetClock thay đồng hồ (chỉ dùng trong test để giả lập thời gian trôi).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) Policy(ctx context.Context) Policy {
	st := s.settings
	return Policy{
		PasswordMinLength: st.Int(ctx, settings.KeyPasswordMinLength, 8),
		MaxFailedLogins:   st.Int(ctx, settings.KeyMaxFailedLogins, 10),
		LockoutDuration:   time.Duration(st.Int(ctx, settings.KeyLockoutMinutes, 15)) * time.Minute,
		IdleTimeout:       time.Duration(st.Int(ctx, settings.KeySessionIdleMinutes, 0)) * time.Minute, // 0 = tắt
		SessionMaxAge:     time.Duration(st.Int(ctx, settings.KeySessionMaxHours, 720)) * time.Hour,
	}
}

// ---------------------------------------------------------------- Đăng nhập

type LoginInput struct {
	Username string
	Password string
	Client   ClientInfo
}

type LoginResult struct {
	Token       string // token gốc: chỉ gửi vào cookie, không lưu ở đâu khác
	ExpiresAt   time.Time
	User        user.User
	Permissions rbac.Set
}

func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	username := strings.TrimSpace(in.Username)
	f := apperr.Fields{}
	f.Check(username == "", "username", "Vui lòng nhập tên đăng nhập")
	f.Check(in.Password == "", "password", "Vui lòng nhập mật khẩu")
	if err := f.Err(); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(username) > 50 || len(in.Password) > 4*maxPasswordLength {
		return nil, ErrInvalidCredentials
	}

	pol := s.Policy(ctx)
	now := s.now()

	u, err := s.repo.FindUserByUsername(ctx, s.db, username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_, _ = VerifyPassword(in.Password, s.dummyHash)
		s.recordAttempt(ctx, nil, username, FailUnknownUser, in.Client)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if u.LockedUntil != nil && u.LockedUntil.After(now) {
		s.recordAttempt(ctx, &u.ID, username, FailLocked, in.Client)
		return nil, errAccountLocked(u.LockedUntil.Sub(now))
	}

	ok, err := VerifyPassword(in.Password, u.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("mật khẩu băm của user %d hỏng: %w", u.ID, err)
	}
	if !ok {
		return nil, s.onWrongPassword(ctx, u, pol, in.Client)
	}

	// Chỉ báo trạng thái tài khoản SAU khi mật khẩu đúng (tránh lộ thông tin cho người không có mật khẩu).
	switch u.Status {
	case user.StatusActive:
	case user.StatusPending:
		s.recordAttempt(ctx, &u.ID, username, FailPending, in.Client)
		return nil, ErrAccountPending
	default:
		s.recordAttempt(ctx, &u.ID, username, FailDisabled, in.Client)
		return nil, ErrAccountDisabled
	}

	token, hash, err := NewSessionToken()
	if err != nil {
		return nil, err
	}
	sess := Session{
		UserID:     u.ID,
		TokenHash:  hash,
		IPAddress:  strPtr(in.Client.IP),
		UserAgent:  strPtr(audit.Truncate(in.Client.UserAgent, 500)),
		LastSeenAt: now,
		ExpiresAt:  now.Add(pol.SessionMaxAge),
	}
	err = db.WithTx(ctx, s.db, u.ID, func(tx *gorm.DB) error {
		if err := s.repo.CreateSession(tx, &sess); err != nil {
			return err
		}
		if err := s.repo.UpdateUser(tx, u.ID, map[string]any{
			"last_login_at": now, "failed_login_count": 0, "locked_until": nil,
		}); err != nil {
			return err
		}
		if err := s.repo.AddLoginAttempt(tx, s.attempt(&u.ID, username, "", in.Client)); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			UserID: u.ID, Username: u.Username, Action: audit.ActionLogin,
			EntityType: "users", EntityID: u.ID, Description: "Đăng nhập hệ thống",
			IP: in.Client.IP, UserAgent: in.Client.UserAgent,
		})
	})
	if err != nil {
		return nil, err
	}
	u.LastLoginAt = &now
	perms, err := rbac.Effective(ctx, s.db, u.ID)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: sess.ExpiresAt, User: *u, Permissions: perms}, nil
}

// onWrongPassword tăng số lần sai, khoá tạm khi vượt ngưỡng (trừ admin gốc - quy tắc 2).
func (s *Service) onWrongPassword(ctx context.Context, u *user.User, pol Policy, c ClientInfo) error {
	var lockedUntil *time.Time
	err := db.WithTx(ctx, s.db, 0, func(tx *gorm.DB) error {
		n, err := s.repo.IncrementFailedLogin(tx, u.ID)
		if err != nil {
			return err
		}
		if !u.IsSystem && pol.MaxFailedLogins > 0 && n >= pol.MaxFailedLogins {
			t := s.now().Add(pol.LockoutDuration)
			lockedUntil = &t
			if err := s.repo.UpdateUser(tx, u.ID, map[string]any{"locked_until": t, "failed_login_count": 0}); err != nil {
				return err
			}
		}
		return s.repo.AddLoginAttempt(tx, s.attempt(&u.ID, u.Username, FailWrongPassword, c))
	})
	if err != nil {
		return err
	}
	if lockedUntil != nil {
		return errAccountLocked(pol.LockoutDuration)
	}
	return ErrInvalidCredentials
}

// recordAttempt ghi lịch sử đăng nhập thất bại. Lỗi ghi log không được làm hỏng phản hồi.
func (s *Service) recordAttempt(ctx context.Context, userID *int64, username, reason string, c ClientInfo) {
	_ = db.WithTx(ctx, s.db, 0, func(tx *gorm.DB) error {
		return s.repo.AddLoginAttempt(tx, s.attempt(userID, username, reason, c))
	})
}

func (s *Service) attempt(userID *int64, username, reason string, c ClientInfo) *LoginAttempt {
	return &LoginAttempt{
		UserID:            userID,
		UsernameAttempted: audit.Truncate(username, 50),
		Success:           reason == "",
		FailureReason:     strPtr(reason),
		IPAddress:         strPtr(c.IP),
		UserAgent:         strPtr(audit.Truncate(c.UserAgent, 500)),
	}
}

// ---------------------------------------------------------------- Phiên đăng nhập

// Authenticate kiểm tra token trong cookie, trả về người dùng đang đăng nhập.
func (s *Service) Authenticate(ctx context.Context, token string) (*Principal, error) {
	if token == "" {
		return nil, ErrSessionInvalid
	}
	now := s.now()
	sess, err := s.repo.FindActiveSession(ctx, s.db, HashToken(token), now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSessionInvalid
	}
	if err != nil {
		return nil, err
	}
	pol := s.Policy(ctx)
	if pol.IdleTimeout > 0 && now.Sub(sess.LastSeenAt) > pol.IdleTimeout {
		_ = db.WithTx(ctx, s.db, sess.UserID, func(tx *gorm.DB) error {
			return s.repo.RevokeSession(tx, sess.ID, now)
		})
		return nil, ErrSessionIdle
	}
	u, err := s.repo.FindUserByID(ctx, s.db, sess.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSessionInvalid
	}
	if err != nil {
		return nil, err
	}
	if u.Status != user.StatusActive {
		return nil, ErrAccountDisabled
	}
	// Cập nhật "lần hoạt động cuối" tối đa 1 lần/phút để đỡ ghi DB ở mỗi request.
	if now.Sub(sess.LastSeenAt) > time.Minute {
		_ = s.repo.TouchSession(ctx, s.db, sess.ID, now)
	}
	perms, err := rbac.Effective(ctx, s.db, u.ID)
	if err != nil {
		return nil, err
	}
	return &Principal{User: *u, SessionID: sess.ID, Permissions: perms}, nil
}

func (s *Service) Logout(ctx context.Context, p *Principal, c ClientInfo) error {
	return db.WithTx(ctx, s.db, p.User.ID, func(tx *gorm.DB) error {
		if err := s.repo.RevokeSession(tx, p.SessionID, s.now()); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			UserID: p.User.ID, Username: p.User.Username, Action: audit.ActionLogout,
			EntityType: "users", EntityID: p.User.ID, Description: "Đăng xuất",
			IP: c.IP, UserAgent: c.UserAgent,
		})
	})
}

// ---------------------------------------------------------------- Đăng ký

type RegisterInput struct {
	Username string
	Password string
	FullName string
	Rank     string
	Position string
	Phone    string
}

// Register tạo tài khoản trạng thái PENDING, chờ admin duyệt mới đăng nhập được.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*user.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.FullName = strings.Join(strings.Fields(in.FullName), " ")
	in.Rank, in.Position, in.Phone = strings.TrimSpace(in.Rank), strings.TrimSpace(in.Position), strings.TrimSpace(in.Phone)

	pol := s.Policy(ctx)
	f := apperr.Fields{}
	if msg := ValidateUsername(in.Username); msg != "" {
		f["username"] = msg
	}
	if msg := ValidatePassword(in.Password, in.Username, pol.PasswordMinLength); msg != "" {
		f["password"] = msg
	}
	CheckProfile(f, in.FullName, in.Rank, in.Position, in.Phone)
	if err := f.Err(); err != nil {
		return nil, err
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	now := s.now()
	u := user.User{
		Username:          in.Username,
		PasswordHash:      hash,
		FullName:          in.FullName,
		Rank:              strPtr(in.Rank),
		Position:          strPtr(in.Position),
		Phone:             strPtr(in.Phone),
		Status:            user.StatusPending,
		PasswordChangedAt: &now,
	}
	err = db.WithTx(ctx, s.db, 0, func(tx *gorm.DB) error { return s.repo.CreateUser(tx, &u) })
	if isUniqueViolation(err) {
		return nil, ErrUsernameTaken
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ---------------------------------------------------------------- Quên mật khẩu

// RequestPasswordReset ghi yêu cầu đặt lại mật khẩu để admin xử lý (offline, không gửi email).
// Luôn trả về thành công dù tên đăng nhập có tồn tại hay không (không lộ danh sách tài khoản).
func (s *Service) RequestPasswordReset(ctx context.Context, username, note string) error {
	username = strings.TrimSpace(username)
	note = strings.TrimSpace(note)
	f := apperr.Fields{}
	f.Check(username == "", "username", "Vui lòng nhập tên đăng nhập")
	f.Check(utf8.RuneCountInString(note) > 255, "note", "Ghi chú tối đa 255 ký tự")
	if err := f.Err(); err != nil {
		return err
	}
	u, err := s.repo.FindUserByUsername(ctx, s.db, username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	pending, err := s.repo.HasPendingReset(ctx, s.db, u.ID)
	if err != nil || pending {
		return err
	}
	err = db.WithTx(ctx, s.db, 0, func(tx *gorm.DB) error {
		return s.repo.CreateResetRequest(tx, &ResetRequest{UserID: u.ID, RequestNote: strPtr(note), Status: ResetPending})
	})
	if isUniqueViolation(err) { // 2 request cùng lúc: đã có yêu cầu đang chờ
		return nil
	}
	return err
}

// ---------------------------------------------------------------- Đổi mật khẩu

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
	Client          ClientInfo
}

// ChangePassword đổi mật khẩu, tắt cờ bắt buộc đổi, đăng xuất mọi phiên khác của người dùng.
func (s *Service) ChangePassword(ctx context.Context, p *Principal, in ChangePasswordInput) error {
	pol := s.Policy(ctx)
	f := apperr.Fields{}
	f.Check(in.CurrentPassword == "", "current_password", "Vui lòng nhập mật khẩu hiện tại")
	if msg := ValidatePassword(in.NewPassword, p.User.Username, pol.PasswordMinLength); msg != "" {
		f["new_password"] = msg
	}
	f.Check(in.NewPassword != "" && in.NewPassword == in.CurrentPassword, "new_password", "Mật khẩu mới phải khác mật khẩu hiện tại")
	if err := f.Err(); err != nil {
		return err
	}
	ok, err := VerifyPassword(in.CurrentPassword, p.User.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Validation(map[string]string{"current_password": "Mật khẩu hiện tại không đúng"})
	}
	hash, err := HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	now := s.now()
	return db.WithTx(ctx, s.db, p.User.ID, func(tx *gorm.DB) error {
		if err := s.repo.UpdateUser(tx, p.User.ID, map[string]any{
			"password_hash": hash, "password_changed_at": now, "must_change_password": false,
		}); err != nil {
			return err
		}
		if err := s.repo.RevokeOtherSessions(tx, p.User.ID, p.SessionID, now); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			UserID: p.User.ID, Username: p.User.Username, Action: audit.ActionChangePassword,
			EntityType: "users", EntityID: p.User.ID, Description: "Đổi mật khẩu",
			IP: in.Client.IP, UserAgent: in.Client.UserAgent,
		})
	})
}

// ---------------------------------------------------------------- tiện ích

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// CheckProfile kiểm tra họ tên, cấp bậc, chức vụ, SĐT (dùng chung cho đăng ký và màn hình quản lý người dùng).
// Các chuỗi phải được TrimSpace trước khi gọi.
func CheckProfile(f apperr.Fields, fullName, rank, position, phone string) {
	f.Check(fullName == "", "full_name", "Vui lòng nhập họ tên")
	f.Check(utf8.RuneCountInString(fullName) > 150, "full_name", "Họ tên tối đa 150 ký tự")
	f.Check(utf8.RuneCountInString(rank) > 50, "rank", "Cấp bậc tối đa 50 ký tự")
	f.Check(utf8.RuneCountInString(position) > 100, "position", "Chức vụ tối đa 100 ký tự")
	f.Check(phone != "" && !isPhone(phone), "phone", "Số điện thoại không hợp lệ")
}

// IsPhone: số điện thoại hợp lệ (9-15 chữ số, cho phép dấu cách . - +).
func IsPhone(s string) bool { return isPhone(s) }

// IsUniqueViolation: lỗi trùng khoá duy nhất của PostgreSQL (mã 23505).
func IsUniqueViolation(err error) bool { return isUniqueViolation(err) }

func isPhone(s string) bool {
	digits := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == ' ' || r == '.' || r == '-' || r == '+':
		default:
			return false
		}
	}
	return digits >= 9 && digits <= 15 && len(s) <= 20
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

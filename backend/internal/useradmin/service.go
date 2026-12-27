package useradmin

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/catalog"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
	"tgtg-sales/internal/role"
	"tgtg-sales/internal/user"
)

var (
	ErrNotFound      = apperr.NotFound("USER_NOT_FOUND", "Không tìm thấy người dùng")
	ErrSystemUser    = apperr.Forbidden("SYSTEM_USER_PROTECTED", "Không được thao tác trên tài khoản quản trị gốc")
	ErrSelf          = apperr.Forbidden("SELF_ACTION_FORBIDDEN", "Bạn không thể thực hiện thao tác này trên chính tài khoản của mình")
	ErrMorePowerful  = apperr.Forbidden("TARGET_MORE_PRIVILEGED", "Người dùng này có quyền mà bạn không có, bạn không thể quản lý tài khoản này")
	ErrEscalation    = apperr.Forbidden("PERMISSION_ESCALATION", "Bạn không thể cấp hoặc thu hồi quyền mà chính bạn không có")
	ErrNotPending    = apperr.Conflict("USER_NOT_PENDING", "Tài khoản không ở trạng thái chờ duyệt")
	ErrResetNotFound = apperr.NotFound("RESET_NOT_FOUND", "Không tìm thấy yêu cầu đang chờ xử lý")
)

// op: loại thao tác, quyết định mức kiểm tra trên tài khoản đích.
type op int

const (
	opView      op = iota // xem
	opProfile             // sửa họ tên, cấp bậc... (được tự sửa chính mình)
	opSensitive           // khoá, xoá, đặt lại mật khẩu, đổi vai trò / quyền (không được tự làm với mình)
)

type Service struct {
	db   *gorm.DB
	repo Repository
	auth auth.Repository
	now  func() time.Time
}

func NewService(gdb *gorm.DB) *Service { return &Service{db: gdb, now: time.Now} }

// ---------------------------------------------------------------- Đọc

type ListInput struct {
	Query  string
	Status string
	Page   httpx.Page
}

func (s *Service) List(ctx context.Context, in ListInput) (*httpx.Paged[Item], error) {
	in.Query = strings.TrimSpace(in.Query)
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	if in.Status != "" && !slices.Contains([]string{user.StatusPending, user.StatusActive, user.StatusLocked, user.StatusDisabled}, in.Status) {
		return nil, apperr.Validation(map[string]string{"status": "Trạng thái không hợp lệ"})
	}
	if utf8.RuneCountInString(in.Query) > 100 {
		in.Query = string([]rune(in.Query)[:100])
	}
	items, total, err := s.repo.List(ctx, s.db, listFilter{Query: in.Query, Status: in.Status}, in.Page.Size, in.Page.Offset())
	if err != nil {
		return nil, err
	}
	return &httpx.Paged[Item]{Items: items, Total: total, Page: in.Page.Page, PageSize: in.Page.Size}, nil
}

func (s *Service) Get(ctx context.Context, id int64) (*Detail, error) {
	u, err := s.find(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	d := Detail{Item: toItem(u), ApprovedAt: u.ApprovedAt, PasswordChangedAt: u.PasswordChangedAt}
	items := []Item{d.Item}
	if err := s.repo.attachRoles(ctx, s.db, items); err != nil {
		return nil, err
	}
	d.Item = items[0]
	if d.Overrides, err = s.repo.Overrides(s.db.WithContext(ctx), id); err != nil {
		return nil, err
	}
	if d.RolePermissions, err = s.repo.RolePermissionCodes(ctx, s.db, id); err != nil {
		return nil, err
	}
	perms, err := rbac.Effective(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	d.Permissions = perms.List()
	if d.PendingReset, err = s.repo.HasPendingReset(ctx, s.db, id); err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Service) LoginHistory(ctx context.Context, id int64, p httpx.Page) (*httpx.Paged[LoginRow], error) {
	if _, err := s.find(ctx, s.db, id); err != nil {
		return nil, err
	}
	rows, total, err := s.repo.LoginHistory(ctx, s.db, id, p.Size, p.Offset())
	if err != nil {
		return nil, err
	}
	return &httpx.Paged[LoginRow]{Items: rows, Total: total, Page: p.Page, PageSize: p.Size}, nil
}

func (s *Service) PendingCounts(ctx context.Context) (PendingCounts, error) {
	return s.repo.PendingCounts(ctx, s.db)
}

func (s *Service) Resets(ctx context.Context, status string, p httpx.Page) (*httpx.Paged[ResetRow], error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != "" && !slices.Contains([]string{auth.ResetPending, auth.ResetDone, auth.ResetRejected}, status) {
		return nil, apperr.Validation(map[string]string{"status": "Trạng thái không hợp lệ"})
	}
	rows, total, err := s.repo.Resets(ctx, s.db, status, p.Size, p.Offset())
	if err != nil {
		return nil, err
	}
	return &httpx.Paged[ResetRow]{Items: rows, Total: total, Page: p.Page, PageSize: p.Size}, nil
}

// ---------------------------------------------------------------- Tạo, sửa hồ sơ

type ProfileInput struct {
	FullName   string `json:"full_name"`
	Rank       string `json:"rank"`
	Position   string `json:"position"`
	Phone      string `json:"phone"`
	LocationID *int64 `json:"location_id"` // đơn vị công tác (mặc định khi lập phiếu)
}

func (s *Service) checkProfile(ctx context.Context, in *ProfileInput) (apperr.Fields, error) {
	in.FullName = strings.Join(strings.Fields(in.FullName), " ")
	in.Rank, in.Position, in.Phone = strings.TrimSpace(in.Rank), strings.TrimSpace(in.Position), strings.TrimSpace(in.Phone)
	f := apperr.Fields{}
	auth.CheckProfile(f, in.FullName, in.Rank, in.Position, in.Phone)
	if in.LocationID != nil {
		ok, err := catalog.LocationExists(ctx, s.db, *in.LocationID)
		if err != nil {
			return nil, err
		}
		f.Check(!ok, "location_id", "Đơn vị không tồn tại")
	}
	return f, nil
}

type CreateInput struct {
	Username string  `json:"username"`
	RoleIDs  []int64 `json:"role_ids"`
	ProfileInput
}

// Created: kết quả tạo tài khoản / đặt lại mật khẩu, kèm mật khẩu tạm (chỉ hiện 1 lần cho admin).
type Created struct {
	User         *Detail `json:"user"`
	TempPassword string  `json:"temp_password"`
}

// Create: admin tạo tài khoản đã kích hoạt, mật khẩu tạm, bắt đổi mật khẩu ở lần đăng nhập đầu.
func (s *Service) Create(ctx context.Context, actor *auth.Principal, in CreateInput, c auth.ClientInfo) (*Created, error) {
	in.Username = strings.TrimSpace(in.Username)
	f, err := s.checkProfile(ctx, &in.ProfileInput)
	if err != nil {
		return nil, err
	}
	if msg := auth.ValidateUsername(in.Username); msg != "" {
		f["username"] = msg
	}
	roleIDs, err := s.checkRoles(ctx, actor, in.RoleIDs, nil, f)
	if err != nil {
		return nil, err
	}
	f.Check(len(roleIDs) == 0, "role_ids", "Chọn ít nhất 1 vai trò cho tài khoản")
	if err := f.Err(); err != nil {
		return nil, err
	}
	temp, hash, err := newTempPassword(in.Username)
	if err != nil {
		return nil, err
	}
	now := s.now()
	u := user.User{
		Username: in.Username, PasswordHash: hash, FullName: in.FullName,
		Rank: strPtr(in.Rank), Position: strPtr(in.Position), Phone: strPtr(in.Phone), LocationID: in.LocationID,
		Status: user.StatusActive, MustChangePassword: true, PasswordChangedAt: &now,
		ApprovedBy: &actor.User.ID, ApprovedAt: &now, CreatedBy: &actor.User.ID,
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		return s.repo.SyncRoles(tx, u.ID, roleIDs, actor.User.ID)
	})
	if auth.IsUniqueViolation(err) {
		return nil, auth.ErrUsernameTaken
	}
	if err != nil {
		return nil, err
	}
	d, err := s.Get(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return &Created{User: d, TempPassword: temp}, nil
}

func (s *Service) UpdateProfile(ctx context.Context, actor *auth.Principal, id int64, in ProfileInput) (*Detail, error) {
	f, err := s.checkProfile(ctx, &in)
	if err != nil {
		return nil, err
	}
	if err := f.Err(); err != nil {
		return nil, err
	}
	if _, err := s.target(ctx, actor, id, opProfile); err != nil {
		return nil, err
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return s.updateUser(tx, id, map[string]any{
			"full_name": in.FullName, "rank": strPtr(in.Rank), "position": strPtr(in.Position), "phone": strPtr(in.Phone),
			"location_id": in.LocationID,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// ---------------------------------------------------------------- Vai trò, quyền riêng

func (s *Service) SetRoles(ctx context.Context, actor *auth.Principal, id int64, roleIDs []int64) (*Detail, error) {
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return nil, err
	}
	if u.Status == user.StatusPending {
		return nil, apperr.Conflict("USER_PENDING", "Tài khoản đang chờ duyệt: hãy duyệt và chọn vai trò khi duyệt")
	}
	cur, err := s.repo.ActiveRoleIDs(s.db.WithContext(ctx), id)
	if err != nil {
		return nil, err
	}
	f := apperr.Fields{}
	want, err := s.checkRoles(ctx, actor, roleIDs, cur, f)
	if err != nil {
		return nil, err
	}
	if err := f.Err(); err != nil {
		return nil, err
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return s.repo.SyncRoles(tx, id, want, actor.User.ID)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

type OverrideInput struct {
	PermissionID int64  `json:"permission_id"`
	Effect       string `json:"effect"` // ALLOW | DENY
	Reason       string `json:"reason"`
}

func (s *Service) SetOverrides(ctx context.Context, actor *auth.Principal, id int64, in []OverrideInput) (*Detail, error) {
	if _, err := s.target(ctx, actor, id, opSensitive); err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	for i := range in {
		in[i].Effect = strings.ToUpper(strings.TrimSpace(in[i].Effect))
		in[i].Reason = strings.TrimSpace(in[i].Reason)
		if in[i].Effect != "ALLOW" && in[i].Effect != "DENY" {
			return nil, apperr.Validation(map[string]string{"overrides": "Kiểu ngoại lệ phải là ALLOW hoặc DENY"})
		}
		if utf8.RuneCountInString(in[i].Reason) > 255 {
			return nil, apperr.Validation(map[string]string{"overrides": "Lý do tối đa 255 ký tự"})
		}
		if seen[in[i].PermissionID] {
			return nil, apperr.Validation(map[string]string{"overrides": "Mỗi quyền chỉ được đặt 1 ngoại lệ"})
		}
		seen[in[i].PermissionID] = true
	}
	cur, err := s.repo.Overrides(s.db.WithContext(ctx), id)
	if err != nil {
		return nil, err
	}
	// Chống leo thang: mọi quyền có ngoại lệ bị thêm / đổi / bỏ đều phải là quyền người sửa đang có.
	var changed []int64
	for _, o := range in {
		idx := slices.IndexFunc(cur, func(c Override) bool { return c.PermissionID == o.PermissionID })
		if idx < 0 || cur[idx].Effect != o.Effect {
			changed = append(changed, o.PermissionID)
		}
	}
	for _, c := range cur {
		if !seen[c.PermissionID] {
			changed = append(changed, c.PermissionID)
		}
	}
	codes, err := role.PermissionCodes(s.db.WithContext(ctx), changed)
	if err != nil {
		return nil, err
	}
	if !actor.Permissions.HasAll(codes) {
		return nil, ErrEscalation
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return s.repo.SyncOverrides(tx, id, in, actor.User.ID)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// ---------------------------------------------------------------- Duyệt đăng ký

func (s *Service) Approve(ctx context.Context, actor *auth.Principal, id int64, roleIDs []int64, c auth.ClientInfo) (*Detail, error) {
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return nil, err
	}
	if u.Status != user.StatusPending {
		return nil, ErrNotPending
	}
	f := apperr.Fields{}
	want, err := s.checkRoles(ctx, actor, roleIDs, nil, f)
	if err != nil {
		return nil, err
	}
	f.Check(len(want) == 0, "role_ids", "Chọn ít nhất 1 vai trò cho tài khoản")
	if err := f.Err(); err != nil {
		return nil, err
	}
	now := s.now()
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		res := tx.Model(&user.User{}).Where("id = ? AND status = 'PENDING' AND NOT is_deleted", id).
			Updates(map[string]any{"status": user.StatusActive, "approved_by": actor.User.ID, "approved_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 { // người khác vừa duyệt / từ chối
			return ErrNotPending
		}
		if err := s.repo.SyncRoles(tx, id, want, actor.User.ID); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionApproveUser, u, "Duyệt đăng ký tài khoản "+u.Username)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Reject từ chối đăng ký: ngừng tài khoản + xoá mềm (tên đăng nhập được giải phóng để đăng ký lại).
func (s *Service) Reject(ctx context.Context, actor *auth.Principal, id int64, reason string, c auth.ClientInfo) error {
	reason, err := checkReason(reason)
	if err != nil {
		return err
	}
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return err
	}
	if u.Status != user.StatusPending {
		return ErrNotPending
	}
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := s.updateUser(tx, id, map[string]any{"status": user.StatusDisabled}); err != nil {
			return err
		}
		if err := db.SoftDelete(tx, &user.User{}, id, actor.User.ID, reason); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionRejectUser, u, "Từ chối đăng ký "+u.Username+": "+reason)
	})
}

// ---------------------------------------------------------------- Khoá, mở khoá, xoá

func (s *Service) Lock(ctx context.Context, actor *auth.Principal, id int64, reason string, c auth.ClientInfo) (*Detail, error) {
	reason, err := checkReason(reason)
	if err != nil {
		return nil, err
	}
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return nil, err
	}
	if u.Status != user.StatusActive {
		return nil, apperr.Conflict("USER_NOT_ACTIVE", "Chỉ khoá được tài khoản đang hoạt động")
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := s.updateUser(tx, id, map[string]any{"status": user.StatusLocked}); err != nil {
			return err
		}
		// Khoá xong thì đăng xuất người đó khỏi mọi máy ngay.
		if err := s.auth.RevokeAllSessions(tx, id, s.now()); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionLockUser, u, "Khoá tài khoản "+u.Username+": "+reason)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Unlock mở khoá: tài khoản bị admin khoá (LOCKED) hoặc bị khoá tạm do nhập sai mật khẩu nhiều lần.
func (s *Service) Unlock(ctx context.Context, actor *auth.Principal, id int64, c auth.ClientInfo) (*Detail, error) {
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return nil, err
	}
	tempLocked := u.LockedUntil != nil && u.LockedUntil.After(s.now())
	if u.Status != user.StatusLocked && !tempLocked {
		return nil, apperr.Conflict("USER_NOT_LOCKED", "Tài khoản không bị khoá")
	}
	fields := map[string]any{"locked_until": nil, "failed_login_count": 0}
	if u.Status == user.StatusLocked {
		fields["status"] = user.StatusActive
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := s.updateUser(tx, id, fields); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionUnlockUser, u, "Mở khoá tài khoản "+u.Username)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Delete xoá mềm tài khoản (vào thùng rác, khôi phục được). Lịch sử lập phiếu vẫn giữ nguyên.
func (s *Service) Delete(ctx context.Context, actor *auth.Principal, id int64, reason string, c auth.ClientInfo) error {
	reason, err := checkReason(reason)
	if err != nil {
		return err
	}
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return err
	}
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := db.SoftDelete(tx, &user.User{}, id, actor.User.ID, reason); err != nil {
			return err
		}
		if err := s.auth.RevokeAllSessions(tx, id, s.now()); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionDeleteUser, u, "Xoá tài khoản "+u.Username+": "+reason)
	})
}

// ---------------------------------------------------------------- Đặt lại mật khẩu

// ResetPassword cấp mật khẩu tạm mới, bắt đổi ở lần đăng nhập sau, đăng xuất mọi phiên,
// đóng các yêu cầu "quên mật khẩu" đang chờ của người đó.
func (s *Service) ResetPassword(ctx context.Context, actor *auth.Principal, id int64, c auth.ClientInfo) (*Created, error) {
	u, err := s.target(ctx, actor, id, opSensitive)
	if err != nil {
		return nil, err
	}
	if u.Status == user.StatusPending {
		return nil, apperr.Conflict("USER_PENDING", "Tài khoản đang chờ duyệt, chưa thể đặt lại mật khẩu")
	}
	temp, hash, err := newTempPassword(u.Username)
	if err != nil {
		return nil, err
	}
	now := s.now()
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := s.updateUser(tx, id, map[string]any{
			"password_hash": hash, "must_change_password": true, "password_changed_at": now,
			"failed_login_count": 0, "locked_until": nil,
		}); err != nil {
			return err
		}
		if err := s.auth.RevokeAllSessions(tx, id, now); err != nil {
			return err
		}
		if err := s.repo.CloseResets(tx, id, auth.ResetDone, actor.User.ID, "Đã cấp mật khẩu tạm"); err != nil {
			return err
		}
		return s.log(tx, actor, c, audit.ActionResetPassword, u, "Đặt lại mật khẩu cho "+u.Username)
	})
	if err != nil {
		return nil, err
	}
	d, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Created{User: d, TempPassword: temp}, nil
}

// RejectReset từ chối 1 yêu cầu quên mật khẩu (ví dụ không xác minh được người yêu cầu).
func (s *Service) RejectReset(ctx context.Context, actor *auth.Principal, resetID int64, reason string) error {
	reason, err := checkReason(reason)
	if err != nil {
		return err
	}
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		res := tx.Exec(`UPDATE password_reset_requests SET status = 'REJECTED', handled_by = ?, handled_at = now(), handle_note = ?
			WHERE id = ? AND status = 'PENDING'`, actor.User.ID, reason, resetID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrResetNotFound
		}
		return nil
	})
}

// ---------------------------------------------------------------- Chốt chặn

// target nạp tài khoản đích và kiểm tra người thao tác có được làm việc này không.
//   - Admin gốc: chỉ chính họ được sửa hồ sơ của mình; mọi thao tác khác bị chặn.
//   - Thao tác nhạy cảm (khoá, xoá, đặt lại mật khẩu, đổi vai trò/quyền) không được tự làm với chính mình.
//   - Không quản lý được người có quyền mà mình không có (chống cán bộ cấp dưới khoá quản trị viên).
func (s *Service) target(ctx context.Context, actor *auth.Principal, id int64, o op) (*user.User, error) {
	u, err := s.find(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	self := u.ID == actor.User.ID
	if o == opView || (o == opProfile && self) {
		return u, nil
	}
	if u.IsSystem {
		return nil, ErrSystemUser
	}
	if self {
		return nil, ErrSelf
	}
	perms, err := rbac.Effective(ctx, s.db, u.ID)
	if err != nil {
		return nil, err
	}
	if !actor.Permissions.HasAll(perms.List()) {
		return nil, ErrMorePowerful
	}
	return u, nil
}

// checkRoles kiểm tra danh sách vai trò muốn gán: tồn tại, đang dùng, và người thao tác không leo thang quyền
// (quyền của vai trò được thêm hoặc bỏ phải nằm trong quyền của người thao tác).
func (s *Service) checkRoles(ctx context.Context, actor *auth.Principal, ids, cur []int64, f apperr.Fields) ([]int64, error) {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	valid, err := s.repo.ValidRoleIDs(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}
	if len(valid) != len(ids) {
		f["role_ids"] = "Có vai trò không tồn tại hoặc đã ngừng sử dụng"
		return ids, nil
	}
	var changed []int64
	for _, id := range ids {
		if !slices.Contains(cur, id) {
			changed = append(changed, id)
		}
	}
	for _, id := range cur {
		if !slices.Contains(ids, id) {
			changed = append(changed, id)
		}
	}
	codes, err := rbac.PermissionCodesOfRoles(ctx, s.db, changed)
	if err != nil {
		return nil, err
	}
	if !actor.Permissions.HasAll(codes) {
		return nil, ErrEscalation
	}
	return ids, nil
}

func (s *Service) find(ctx context.Context, gdb *gorm.DB, id int64) (*user.User, error) {
	var u user.User
	err := gdb.WithContext(ctx).Scopes(db.NotDeleted).Where("id = ?", id).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Service) updateUser(tx *gorm.DB, id int64, fields map[string]any) error {
	return tx.Model(&user.User{}).Where("id = ? AND NOT is_deleted", id).Updates(fields).Error
}

func (s *Service) log(tx *gorm.DB, actor *auth.Principal, c auth.ClientInfo, action string, target *user.User, desc string) error {
	return audit.Log(tx, audit.Entry{
		UserID: actor.User.ID, Username: actor.User.Username, Action: action,
		EntityType: "users", EntityID: target.ID, Description: desc, IP: c.IP, UserAgent: c.UserAgent,
	})
}

func checkReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	f := apperr.Fields{}
	f.Check(reason == "", "reason", "Vui lòng nhập lý do")
	f.Check(utf8.RuneCountInString(reason) > 255, "reason", "Lý do tối đa 255 ký tự")
	return reason, f.Err()
}

// newTempPassword sinh mật khẩu tạm (không chứa tên đăng nhập) và bản băm của nó.
func newTempPassword(username string) (plain, hash string, err error) {
	for range 10 {
		plain, err = auth.GenerateTempPassword()
		if err != nil {
			return "", "", err
		}
		if auth.ValidatePassword(plain, username, 8) == "" {
			hash, err = auth.HashPassword(plain)
			return plain, hash, err
		}
	}
	return "", "", fmt.Errorf("không sinh được mật khẩu tạm hợp lệ")
}

func toItem(u *user.User) Item {
	return Item{
		ID: u.ID, Username: u.Username, FullName: u.FullName, Rank: u.Rank, Position: u.Position, Phone: u.Phone,
		LocationID: u.LocationID,
		Status:     u.Status, IsSystem: u.IsSystem, MustChangePassword: u.MustChangePassword,
		LockedUntil: u.LockedUntil, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
	}
}

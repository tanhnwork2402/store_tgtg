package auth

import (
	"context"
	"time"

	"gorm.io/gorm"

	"tgtg-sales/internal/db"
	"tgtg-sales/internal/user"
)

// Repository gom mọi truy vấn DB của module auth (service không viết SQL trực tiếp).
// Mỗi hàm nhận *gorm.DB làm tham số: truyền s.db khi đọc, truyền tx khi chạy trong transaction.
type Repository struct{}

func (Repository) FindUserByUsername(ctx context.Context, gdb *gorm.DB, username string) (*user.User, error) {
	var u user.User
	err := gdb.WithContext(ctx).Scopes(db.NotDeleted).
		Where("lower(username) = lower(?)", username).Take(&u).Error
	return &u, err
}

func (Repository) FindUserByID(ctx context.Context, gdb *gorm.DB, id int64) (*user.User, error) {
	var u user.User
	err := gdb.WithContext(ctx).Scopes(db.NotDeleted).Where("id = ?", id).Take(&u).Error
	return &u, err
}

func (Repository) CreateUser(tx *gorm.DB, u *user.User) error {
	return tx.Create(u).Error
}

// IncrementFailedLogin tăng số lần sai lên 1 (tính ngay trong DB để không bị sai khi 2 request cùng lúc)
// và trả về giá trị mới.
func (Repository) IncrementFailedLogin(tx *gorm.DB, userID int64) (int, error) {
	var n int
	err := tx.Raw(`UPDATE users SET failed_login_count = failed_login_count + 1
		WHERE id = ? RETURNING failed_login_count`, userID).Scan(&n).Error
	return n, err
}

func (Repository) UpdateUser(tx *gorm.DB, userID int64, fields map[string]any) error {
	return tx.Model(&user.User{}).Where("id = ?", userID).Updates(fields).Error
}

func (Repository) CreateSession(tx *gorm.DB, s *Session) error {
	return tx.Create(s).Error
}

// FindActiveSession tìm phiên chưa thu hồi, chưa hết hạn tuyệt đối theo hash token.
func (Repository) FindActiveSession(ctx context.Context, gdb *gorm.DB, tokenHash string, now time.Time) (*Session, error) {
	var s Session
	err := gdb.WithContext(ctx).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, now).
		Take(&s).Error
	return &s, err
}

func (Repository) TouchSession(ctx context.Context, gdb *gorm.DB, id int64, now time.Time) error {
	return gdb.WithContext(ctx).Model(&Session{}).Where("id = ?", id).
		UpdateColumn("last_seen_at", now).Error
}

func (Repository) RevokeSession(tx *gorm.DB, id int64, now time.Time) error {
	return tx.Model(&Session{}).Where("id = ? AND revoked_at IS NULL", id).
		UpdateColumn("revoked_at", now).Error
}

// RevokeOtherSessions thu hồi mọi phiên khác của người dùng (sau khi đổi mật khẩu).
func (Repository) RevokeOtherSessions(tx *gorm.DB, userID, keepSessionID int64, now time.Time) error {
	return tx.Model(&Session{}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepSessionID).
		UpdateColumn("revoked_at", now).Error
}

// RevokeAllSessions đăng xuất người dùng khỏi mọi máy (khi bị khoá, xoá, đặt lại mật khẩu).
func (Repository) RevokeAllSessions(tx *gorm.DB, userID int64, now time.Time) error {
	return tx.Model(&Session{}).Where("user_id = ? AND revoked_at IS NULL", userID).
		UpdateColumn("revoked_at", now).Error
}

func (Repository) AddLoginAttempt(tx *gorm.DB, a *LoginAttempt) error {
	return tx.Create(a).Error
}

func (Repository) HasPendingReset(ctx context.Context, gdb *gorm.DB, userID int64) (bool, error) {
	var n int64
	err := gdb.WithContext(ctx).Model(&ResetRequest{}).
		Where("user_id = ? AND status = ?", userID, ResetPending).Count(&n).Error
	return n > 0, err
}

func (Repository) CreateResetRequest(tx *gorm.DB, r *ResetRequest) error {
	return tx.Create(r).Error
}

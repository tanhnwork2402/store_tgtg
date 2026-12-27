// Package useradmin: màn hình quản lý người dùng (duyệt đăng ký, tạo, sửa, khoá, đặt lại mật khẩu,
// gán vai trò, quyền riêng). Tách khỏi package user (chỉ chứa model) để không bị vòng import với auth.
package useradmin

import "time"

// RoleRef: vai trò gắn trên 1 người dùng.
type RoleRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Item: 1 dòng trong danh sách người dùng.
type Item struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	FullName           string     `json:"full_name"`
	Rank               *string    `json:"rank"`
	Position           *string    `json:"position"`
	Phone              *string    `json:"phone"`
	LocationID         *int64     `json:"location_id"`
	Status             string     `json:"status"`
	IsSystem           bool       `json:"is_system"`
	MustChangePassword bool       `json:"must_change_password"`
	LockedUntil        *time.Time `json:"locked_until"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	CreatedAt          time.Time  `json:"created_at"`
	Roles              []RoleRef  `json:"roles" gorm:"-"`
}

// Override: ngoại lệ quyền riêng của 1 người (ALLOW = cho thêm, DENY = cấm dù vai trò có).
type Override struct {
	PermissionID int64   `json:"permission_id"`
	Code         string  `json:"code"`
	Effect       string  `json:"effect"`
	Reason       *string `json:"reason"`
}

// Detail: chi tiết 1 người dùng cho màn hình sửa.
type Detail struct {
	Item
	ApprovedAt        *time.Time `json:"approved_at"`
	PasswordChangedAt *time.Time `json:"password_changed_at"`
	Overrides         []Override `json:"overrides"`
	RolePermissions   []string   `json:"role_permissions"` // quyền có được từ vai trò (chưa tính ngoại lệ)
	Permissions       []string   `json:"permissions"`      // quyền cuối
	PendingReset      bool       `json:"pending_reset"`
}

// LoginRow: 1 dòng lịch sử đăng nhập.
type LoginRow struct {
	ID            int64     `json:"id"`
	Success       bool      `json:"success"`
	FailureReason *string   `json:"failure_reason"`
	IPAddress     *string   `json:"ip_address"`
	UserAgent     *string   `json:"user_agent"`
	CreatedAt     time.Time `json:"created_at"`
}

// ResetRow: 1 yêu cầu đặt lại mật khẩu (người dùng bấm "Quên mật khẩu").
type ResetRow struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	Username      string     `json:"username"`
	FullName      string     `json:"full_name"`
	UserStatus    string     `json:"user_status"`
	RequestNote   *string    `json:"request_note"`
	Status        string     `json:"status"`
	HandledByName *string    `json:"handled_by_name"`
	HandledAt     *time.Time `json:"handled_at"`
	HandleNote    *string    `json:"handle_note"`
	CreatedAt     time.Time  `json:"created_at"`
}

type PendingCounts struct {
	PendingUsers  int64 `json:"pending_users"`
	PendingResets int64 `json:"pending_resets"`
}

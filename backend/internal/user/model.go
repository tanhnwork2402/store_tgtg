// Package user: người dùng hệ thống.
package user

import "time"

// Trạng thái tài khoản (khớp enum user_status trong DB).
const (
	StatusPending  = "PENDING"
	StatusActive   = "ACTIVE"
	StatusLocked   = "LOCKED"
	StatusDisabled = "DISABLED"
)

// User ánh xạ bảng users. Schema do migration SQL quản lý, struct này KHÔNG dùng để AutoMigrate.
//
// Con trỏ (*int64, *time.Time, *string) dùng cho cột cho phép NULL: nil <=> NULL.
// Tag `gorm:"<-:create"` = chỉ ghi khi tạo mới.
type User struct {
	ID                 int64      `gorm:"primaryKey" json:"id"`
	Username           string     `json:"username"`
	PasswordHash       string     `json:"-"` // json:"-" => không bao giờ trả ra API
	FullName           string     `json:"full_name"`
	Rank               *string    `json:"rank"`
	Position           *string    `json:"position"`
	Phone              *string    `json:"phone"`
	LocationID         *int64     `json:"location_id"`
	Status             string     `json:"status"`
	IsSystem           bool       `gorm:"<-:create" json:"is_system"`
	MustChangePassword bool       `json:"must_change_password"`
	FailedLoginCount   int16      `json:"-"`
	LockedUntil        *time.Time `json:"locked_until"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	PasswordChangedAt  *time.Time `json:"password_changed_at"`
	ApprovedBy         *int64     `json:"approved_by"`
	ApprovedAt         *time.Time `json:"approved_at"`
	CreatedAt          time.Time  `gorm:"<-:create" json:"created_at"`
	CreatedBy          *int64     `gorm:"<-:create" json:"created_by"`
	UpdatedAt          time.Time  `json:"updated_at"`
	UpdatedBy          *int64     `json:"updated_by"`
	IsDeleted          bool       `json:"is_deleted"`
	DeletedAt          *time.Time `json:"deleted_at"`
	DeletedBy          *int64     `json:"deleted_by"`
	DeleteReason       *string    `json:"delete_reason"`
}

func (User) TableName() string { return "users" }

// Profile là thông tin người dùng trả ra API (không có mật khẩu băm, số lần sai...).
type Profile struct {
	ID                 int64   `json:"id"`
	Username           string  `json:"username"`
	FullName           string  `json:"full_name"`
	Rank               *string `json:"rank"`
	Position           *string `json:"position"`
	Phone              *string `json:"phone"`
	LocationID         *int64  `json:"location_id"`
	Status             string  `json:"status"`
	IsSystem           bool    `json:"is_system"`
	MustChangePassword bool    `json:"must_change_password"`
}

func (u User) Profile() Profile {
	return Profile{
		ID: u.ID, Username: u.Username, FullName: u.FullName,
		Rank: u.Rank, Position: u.Position, Phone: u.Phone, LocationID: u.LocationID,
		Status: u.Status, IsSystem: u.IsSystem, MustChangePassword: u.MustChangePassword,
	}
}

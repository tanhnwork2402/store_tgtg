// Package role: quản lý vai trò và quyền của vai trò (màn hình "Vai trò & quyền").
package role

import "time"

type Role struct {
	ID           int64      `gorm:"primaryKey" json:"id"`
	Code         string     `gorm:"<-:create" json:"code"`
	Name         string     `json:"name"`
	Description  *string    `json:"description"`
	IsSystem     bool       `gorm:"<-:create" json:"is_system"`
	IsActive     bool       `json:"is_active"`
	CreatedAt    time.Time  `gorm:"<-:create" json:"created_at"`
	CreatedBy    *int64     `gorm:"<-:create" json:"-"`
	UpdatedAt    time.Time  `json:"updated_at"`
	UpdatedBy    *int64     `json:"-"`
	IsDeleted    bool       `json:"-"`
	DeletedAt    *time.Time `json:"-"`
	DeletedBy    *int64     `json:"-"`
	DeleteReason *string    `json:"-"`
}

func (Role) TableName() string { return "roles" }

// Permission: quyền do lập trình viên định nghĩa (seed bằng migration), giao diện chỉ gán.
type Permission struct {
	ID          int64   `gorm:"primaryKey" json:"id"`
	Code        string  `json:"code"`
	Module      string  `json:"module"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	SortOrder   int     `json:"sort_order"`
	IsActive    bool    `json:"-"`
}

func (Permission) TableName() string { return "permissions" }

// Summary: 1 dòng trong danh sách vai trò.
type Summary struct {
	Role
	UserCount       int `json:"user_count"`
	PermissionCount int `json:"permission_count"`
}

// Detail: vai trò kèm danh sách quyền đang có.
type Detail struct {
	Role
	PermissionIDs []int64 `json:"permission_ids"`
}

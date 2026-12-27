// Package rbac: mã quyền và cách tính quyền cuối của người dùng (QUY TẮC 7).
//
// Kiểm tra quyền LUÔN theo mã quyền (rbac.UserManage...), KHÔNG kiểm tra theo tên vai trò.
// Quyền cuối = quyền của các vai trò đang hoạt động + ALLOW - DENY (user_permission_overrides).
package rbac

import (
	"context"
	"slices"

	"gorm.io/gorm"
)

// Mã quyền (khớp bảng permissions, seed trong migration 00005).
const (
	OrderView          = "order.view"
	OrderCreate        = "order.create"
	OrderUpdate        = "order.update"
	OrderCancel        = "order.cancel"
	ProductManage      = "product.manage"
	ProductPriceUpdate = "product.price_update"
	SupplierManage     = "supplier.manage"
	ReportView         = "report.view"
	ReportExport       = "report.export"
	LocationManage     = "location.manage"
	RelationshipManage = "relationship.manage"
	UserManage         = "user.manage"
	RoleManage         = "role.manage"
	AuditView          = "audit.view"
)

// Set: tập mã quyền của 1 người. map[string]struct{} là cách viết "tập hợp" quen thuộc trong Go.
type Set map[string]struct{}

func NewSet(codes ...string) Set {
	s := make(Set, len(codes))
	for _, c := range codes {
		s[c] = struct{}{}
	}
	return s
}

func (s Set) Has(code string) bool {
	_, ok := s[code]
	return ok
}

// HasAll: có đủ tất cả quyền trong codes (dùng chống "leo thang quyền": không cấp cho người khác quyền mình không có).
func (s Set) HasAll(codes []string) bool {
	for _, c := range codes {
		if !s.Has(c) {
			return false
		}
	}
	return true
}

// Missing trả về các quyền trong codes mà s không có.
func (s Set) Missing(codes []string) []string {
	var out []string
	for _, c := range codes {
		if !s.Has(c) {
			out = append(out, c)
		}
	}
	return out
}

// List trả về danh sách mã quyền đã sắp xếp (để trả ra API).
func (s Set) List() []string {
	out := make([]string, 0, len(s))
	for c := range s {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

// effectiveSQL: quyền cuối của 1 người dùng. Vai trò bị ẩn / xoá thì không còn tác dụng.
const effectiveSQL = `
SELECT p.code FROM permissions p
WHERE p.is_active
  AND (
        EXISTS (SELECT 1 FROM user_roles ur
                JOIN roles r ON r.id = ur.role_id AND r.is_active AND NOT r.is_deleted
                JOIN role_permissions rp ON rp.role_id = r.id AND rp.permission_id = p.id AND rp.is_active
                WHERE ur.user_id = @uid AND ur.is_active)
     OR EXISTS (SELECT 1 FROM user_permission_overrides o
                WHERE o.user_id = @uid AND o.permission_id = p.id AND o.is_active AND o.effect = 'ALLOW')
      )
  AND NOT EXISTS (SELECT 1 FROM user_permission_overrides o
                  WHERE o.user_id = @uid AND o.permission_id = p.id AND o.is_active AND o.effect = 'DENY')`

// Effective tính quyền cuối của userID (1 truy vấn).
func Effective(ctx context.Context, gdb *gorm.DB, userID int64) (Set, error) {
	var codes []string
	err := gdb.WithContext(ctx).Raw(effectiveSQL, map[string]any{"uid": userID}).Scan(&codes).Error
	if err != nil {
		return nil, err
	}
	return NewSet(codes...), nil
}

// PermissionCodesOfRoles: các mã quyền mà những vai trò này đang có (để kiểm tra trước khi gán vai trò).
func PermissionCodesOfRoles(ctx context.Context, gdb *gorm.DB, roleIDs []int64) ([]string, error) {
	var codes []string
	if len(roleIDs) == 0 {
		return codes, nil
	}
	err := gdb.WithContext(ctx).Raw(`SELECT DISTINCT p.code FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id AND p.is_active
		WHERE rp.is_active AND rp.role_id IN ?`, roleIDs).Scan(&codes).Error
	return codes, err
}

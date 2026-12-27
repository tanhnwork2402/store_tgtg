package useradmin

import (
	"context"
	"slices"
	"strings"

	"gorm.io/gorm"

	"tgtg-sales/internal/db"
	"tgtg-sales/internal/user"
)

// Repository: truy vấn DB của module (service không viết SQL trực tiếp).
type Repository struct{}

type listFilter struct {
	Query  string
	Status string
}

// base: truy vấn danh sách người dùng chưa xoá theo bộ lọc. Tìm theo tên không dấu ("tran van" ra "Trần Văn").
func (Repository) base(ctx context.Context, gdb *gorm.DB, f listFilter) *gorm.DB {
	q := gdb.WithContext(ctx).Model(&user.User{}).Scopes(db.NotDeleted)
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Query != "" {
		like := "%" + escapeLike(strings.ToLower(f.Query)) + "%"
		q = q.Where(`(immutable_unaccent(lower(full_name)) LIKE immutable_unaccent(?)
			OR lower(username) LIKE ? OR coalesce(phone, '') LIKE ?)`, like, like, like)
	}
	return q
}

func (r Repository) List(ctx context.Context, gdb *gorm.DB, f listFilter, limit, offset int) ([]Item, int64, error) {
	var total int64
	if err := r.base(ctx, gdb, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := []Item{}
	err := r.base(ctx, gdb, f).Order("is_system DESC, id DESC").Limit(limit).Offset(offset).Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, r.attachRoles(ctx, gdb, items)
}

// attachRoles nạp vai trò cho nhiều người dùng bằng 1 truy vấn (tránh N+1).
func (Repository) attachRoles(ctx context.Context, gdb *gorm.DB, items []Item) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
		items[i].Roles = []RoleRef{}
	}
	var rows []struct {
		UserID int64
		RoleRef
	}
	err := gdb.WithContext(ctx).Raw(`SELECT ur.user_id, r.id, r.code, r.name FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id AND NOT r.is_deleted
		WHERE ur.is_active AND ur.user_id IN ? ORDER BY r.is_system DESC, r.id`, ids).Scan(&rows).Error
	if err != nil {
		return err
	}
	for _, row := range rows {
		i := slices.Index(ids, row.UserID)
		items[i].Roles = append(items[i].Roles, row.RoleRef)
	}
	return nil
}

func (Repository) ActiveRoleIDs(gdb *gorm.DB, userID int64) ([]int64, error) {
	ids := []int64{}
	err := gdb.Table("user_roles").Where("user_id = ? AND is_active", userID).Order("role_id").Pluck("role_id", &ids).Error
	return ids, err
}

// ValidRoleIDs: trong ids, những vai trò còn dùng được (chưa xoá, đang bật).
func (Repository) ValidRoleIDs(ctx context.Context, gdb *gorm.DB, ids []int64) ([]int64, error) {
	out := []int64{}
	if len(ids) == 0 {
		return out, nil
	}
	err := gdb.WithContext(ctx).Table("roles").Where("id IN ? AND is_active AND NOT is_deleted", ids).Pluck("id", &out).Error
	return out, err
}

// SyncRoles đưa vai trò của người dùng về đúng danh sách want (thu hồi = is_active false, không xoá dòng).
func (r Repository) SyncRoles(tx *gorm.DB, userID int64, want []int64, actorID int64) error {
	cur, err := r.ActiveRoleIDs(tx, userID)
	if err != nil {
		return err
	}
	for _, rid := range want {
		if slices.Contains(cur, rid) {
			continue
		}
		if err := tx.Exec(`INSERT INTO user_roles (user_id, role_id, assigned_by) VALUES (?, ?, ?)
			ON CONFLICT (user_id, role_id) DO UPDATE SET is_active = true, assigned_at = now(),
			assigned_by = EXCLUDED.assigned_by, revoked_at = NULL, revoked_by = NULL`, userID, rid, actorID).Error; err != nil {
			return err
		}
	}
	var remove []int64
	for _, rid := range cur {
		if !slices.Contains(want, rid) {
			remove = append(remove, rid)
		}
	}
	if len(remove) == 0 {
		return nil
	}
	return tx.Exec(`UPDATE user_roles SET is_active = false, revoked_at = now(), revoked_by = ?
		WHERE user_id = ? AND role_id IN ? AND is_active`, actorID, userID, remove).Error
}

func (Repository) Overrides(gdb *gorm.DB, userID int64) ([]Override, error) {
	out := []Override{}
	err := gdb.Raw(`SELECT o.permission_id, p.code, o.effect, o.reason FROM user_permission_overrides o
		JOIN permissions p ON p.id = o.permission_id
		WHERE o.user_id = ? AND o.is_active ORDER BY p.sort_order, p.id`, userID).Scan(&out).Error
	return out, err
}

// SyncOverrides đưa ngoại lệ quyền về đúng danh sách want.
func (r Repository) SyncOverrides(tx *gorm.DB, userID int64, want []OverrideInput, actorID int64) error {
	cur, err := r.Overrides(tx, userID)
	if err != nil {
		return err
	}
	for _, o := range want {
		idx := slices.IndexFunc(cur, func(c Override) bool { return c.PermissionID == o.PermissionID })
		if idx >= 0 && cur[idx].Effect == o.Effect && ptrEq(cur[idx].Reason, strPtr(o.Reason)) {
			continue
		}
		if err := tx.Exec(`INSERT INTO user_permission_overrides (user_id, permission_id, effect, reason, created_by)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (user_id, permission_id) DO UPDATE SET effect = EXCLUDED.effect, reason = EXCLUDED.reason,
			is_active = true, created_at = now(), created_by = EXCLUDED.created_by, revoked_at = NULL, revoked_by = NULL`,
			userID, o.PermissionID, o.Effect, strPtr(o.Reason), actorID).Error; err != nil {
			return err
		}
	}
	var remove []int64
	for _, c := range cur {
		if !slices.ContainsFunc(want, func(o OverrideInput) bool { return o.PermissionID == c.PermissionID }) {
			remove = append(remove, c.PermissionID)
		}
	}
	if len(remove) == 0 {
		return nil
	}
	return tx.Exec(`UPDATE user_permission_overrides SET is_active = false, revoked_at = now(), revoked_by = ?
		WHERE user_id = ? AND permission_id IN ? AND is_active`, actorID, userID, remove).Error
}

// RolePermissionCodes: quyền người dùng có được từ các vai trò đang gán (chưa tính ngoại lệ).
func (Repository) RolePermissionCodes(ctx context.Context, gdb *gorm.DB, userID int64) ([]string, error) {
	codes := []string{}
	err := gdb.WithContext(ctx).Raw(`SELECT p.code FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id AND r.is_active AND NOT r.is_deleted
		JOIN role_permissions rp ON rp.role_id = r.id AND rp.is_active
		JOIN permissions p ON p.id = rp.permission_id AND p.is_active
		WHERE ur.user_id = ? AND ur.is_active
		GROUP BY p.code, p.sort_order ORDER BY p.sort_order`, userID).Scan(&codes).Error
	return codes, err
}

func (Repository) HasPendingReset(ctx context.Context, gdb *gorm.DB, userID int64) (bool, error) {
	var n int64
	err := gdb.WithContext(ctx).Table("password_reset_requests").Where("user_id = ? AND status = 'PENDING'", userID).Count(&n).Error
	return n > 0, err
}

// CloseResets đóng mọi yêu cầu đặt lại mật khẩu đang chờ của người dùng.
func (Repository) CloseResets(tx *gorm.DB, userID int64, status string, actorID int64, note string) error {
	return tx.Exec(`UPDATE password_reset_requests SET status = ?, handled_by = ?, handled_at = now(), handle_note = ?
		WHERE user_id = ? AND status = 'PENDING'`, status, actorID, strPtr(note), userID).Error
}

func (Repository) LoginHistory(ctx context.Context, gdb *gorm.DB, userID int64, limit, offset int) ([]LoginRow, int64, error) {
	q := func() *gorm.DB { return gdb.WithContext(ctx).Table("login_history").Where("user_id = ?", userID) }
	var total int64
	if err := q().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []LoginRow{}
	err := q().Select("id, success, failure_reason, host(ip_address) AS ip_address, user_agent, created_at").
		Order("id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

func (Repository) Resets(ctx context.Context, gdb *gorm.DB, status string, limit, offset int) ([]ResetRow, int64, error) {
	q := func() *gorm.DB {
		q := gdb.WithContext(ctx).Table("password_reset_requests pr").
			Joins("JOIN users u ON u.id = pr.user_id AND NOT u.is_deleted").
			Joins("LEFT JOIN users h ON h.id = pr.handled_by")
		if status != "" {
			q = q.Where("pr.status = ?", status)
		}
		return q
	}
	var total int64
	if err := q().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ResetRow{}
	err := q().Select(`pr.id, pr.user_id, u.username, u.full_name, u.status AS user_status, pr.request_note,
		pr.status, h.full_name AS handled_by_name, pr.handled_at, pr.handle_note, pr.created_at`).
		Order("pr.id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

func (Repository) PendingCounts(ctx context.Context, gdb *gorm.DB) (PendingCounts, error) {
	var c PendingCounts
	err := gdb.WithContext(ctx).Raw(`SELECT
		(SELECT count(*) FROM users WHERE status = 'PENDING' AND NOT is_deleted) AS pending_users,
		(SELECT count(*) FROM password_reset_requests pr JOIN users u ON u.id = pr.user_id AND NOT u.is_deleted
		  WHERE pr.status = 'PENDING') AS pending_resets`).Scan(&c).Error
	return c, err
}

// escapeLike vô hiệu hoá ký tự đặc biệt của LIKE (% _ \) trong từ khoá người dùng gõ.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

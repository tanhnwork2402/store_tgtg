package role

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var (
	ErrNotFound      = apperr.NotFound("ROLE_NOT_FOUND", "Không tìm thấy vai trò")
	ErrCodeTaken     = apperr.Conflict("ROLE_CODE_TAKEN", "Mã vai trò đã tồn tại (kể cả vai trò đã xoá)")
	codePattern      = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,49}$`)
	errEscalateRoles = "Bạn không thể cấp hoặc thu hồi quyền mà chính bạn không có"
)

type Service struct{ db *gorm.DB }

func NewService(gdb *gorm.DB) *Service { return &Service{db: gdb} }

// Permissions: mọi quyền đang dùng, theo thứ tự hiển thị.
func (s *Service) Permissions(ctx context.Context) ([]Permission, error) {
	var out []Permission
	err := s.db.WithContext(ctx).Where("is_active").Order("sort_order, id").Find(&out).Error
	return out, err
}

func (s *Service) List(ctx context.Context) ([]Summary, error) {
	var out []Summary
	err := s.db.WithContext(ctx).Raw(`
		SELECT r.*,
		  (SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id AND NOT u.is_deleted
		    WHERE ur.role_id = r.id AND ur.is_active) AS user_count,
		  (SELECT count(*) FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id AND p.is_active
		    WHERE rp.role_id = r.id AND rp.is_active) AS permission_count
		FROM roles r WHERE NOT r.is_deleted
		ORDER BY r.is_system DESC, r.id`).Scan(&out).Error
	return out, err
}

func (s *Service) Get(ctx context.Context, id int64) (*Detail, error) {
	var r Role
	err := s.db.WithContext(ctx).Scopes(db.NotDeleted).Where("id = ?", id).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	ids, err := activePermissionIDs(s.db.WithContext(ctx), id)
	if err != nil {
		return nil, err
	}
	return &Detail{Role: r, PermissionIDs: ids}, nil
}

type Input struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	IsActive      *bool   `json:"is_active"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (in *Input) normalize() {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.Join(strings.Fields(in.Name), " ")
	in.Description = strings.TrimSpace(in.Description)
	slices.Sort(in.PermissionIDs)
	in.PermissionIDs = slices.Compact(in.PermissionIDs)
}

func (in Input) validate(create bool) apperr.Fields {
	f := apperr.Fields{}
	if create {
		f.Check(!codePattern.MatchString(in.Code), "code", "Mã vai trò gồm 2-50 ký tự: chữ IN HOA không dấu, số, gạch dưới; bắt đầu bằng chữ")
	}
	f.Check(in.Name == "", "name", "Vui lòng nhập tên vai trò")
	f.Check(utf8.RuneCountInString(in.Name) > 100, "name", "Tên vai trò tối đa 100 ký tự")
	return f
}

func (s *Service) Create(ctx context.Context, actor *auth.Principal, in Input) (*Detail, error) {
	in.normalize()
	if err := in.validate(true).Err(); err != nil {
		return nil, err
	}
	codes, err := s.permissionCodes(ctx, in.PermissionIDs)
	if err != nil {
		return nil, err
	}
	if !actor.Permissions.HasAll(codes) {
		return nil, apperr.Forbidden("PERMISSION_ESCALATION", errEscalateRoles)
	}
	r := Role{Code: in.Code, Name: in.Name, Description: strPtr(in.Description), IsActive: true, CreatedBy: &actor.User.ID}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
		return syncPermissions(tx, r.ID, in.PermissionIDs, actor.User.ID)
	})
	if isUnique(err) {
		return nil, ErrCodeTaken
	}
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, r.ID)
}

func (s *Service) Update(ctx context.Context, actor *auth.Principal, id int64, in Input) (*Detail, error) {
	in.normalize()
	if err := in.validate(false).Err(); err != nil {
		return nil, err
	}
	cur, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	// Chống leo thang quyền: mọi quyền được thêm hoặc bỏ đều phải là quyền người sửa đang có.
	changed := symmetricDiff(cur.PermissionIDs, in.PermissionIDs)
	codes, err := s.permissionCodes(ctx, changed)
	if err != nil {
		return nil, err
	}
	if !actor.Permissions.HasAll(codes) {
		return nil, apperr.Forbidden("PERMISSION_ESCALATION", errEscalateRoles)
	}
	fields := map[string]any{"name": in.Name, "description": strPtr(in.Description)}
	if in.IsActive != nil {
		fields["is_active"] = *in.IsActive
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := tx.Model(&Role{}).Where("id = ?", id).Updates(fields).Error; err != nil {
			return err
		}
		return syncPermissions(tx, id, in.PermissionIDs, actor.User.ID)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Delete xoá mềm vai trò. Vai trò mặc định bị trigger chặn; vai trò đang gán cho người dùng phải gỡ trước.
func (s *Service) Delete(ctx context.Context, actor *auth.Principal, id int64, reason string) error {
	reason = strings.TrimSpace(reason)
	f := apperr.Fields{}
	f.Check(reason == "", "reason", "Vui lòng nhập lý do xoá")
	f.Check(utf8.RuneCountInString(reason) > 255, "reason", "Lý do tối đa 255 ký tự")
	if err := f.Err(); err != nil {
		return err
	}
	cur, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if cur.IsSystem {
		return apperr.Conflict("PROTECTED_RECORD", "Không được xoá vai trò mặc định")
	}
	var n int64
	if err := s.db.WithContext(ctx).Table("user_roles ur").Joins("JOIN users u ON u.id = ur.user_id AND NOT u.is_deleted").
		Where("ur.role_id = ? AND ur.is_active", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("ROLE_IN_USE", "Vai trò đang được gán cho người dùng, hãy gỡ vai trò khỏi họ trước khi xoá")
	}
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return db.SoftDelete(tx, &Role{}, id, actor.User.ID, reason)
	})
}

// permissionCodes đổi danh sách id quyền thành mã quyền; id không tồn tại => lỗi.
func (s *Service) permissionCodes(ctx context.Context, ids []int64) ([]string, error) {
	return PermissionCodes(s.db.WithContext(ctx), ids)
}

// PermissionCodes (dùng chung với module quản lý người dùng).
func PermissionCodes(gdb *gorm.DB, ids []int64) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var codes []string
	if err := gdb.Model(&Permission{}).Where("id IN ? AND is_active", ids).Pluck("code", &codes).Error; err != nil {
		return nil, err
	}
	if len(codes) != len(ids) {
		return nil, apperr.Validation(map[string]string{"permission_ids": "Có quyền không hợp lệ hoặc đã ngừng sử dụng"})
	}
	return codes, nil
}

func activePermissionIDs(gdb *gorm.DB, roleID int64) ([]int64, error) {
	ids := []int64{}
	err := gdb.Table("role_permissions").Where("role_id = ? AND is_active", roleID).
		Order("permission_id").Pluck("permission_id", &ids).Error
	return ids, err
}

// syncPermissions đưa quyền của vai trò về đúng danh sách want: thêm mới / bật lại / thu hồi (không xoá dòng).
func syncPermissions(tx *gorm.DB, roleID int64, want []int64, actorID int64) error {
	cur, err := activePermissionIDs(tx, roleID)
	if err != nil {
		return err
	}
	for _, pid := range want {
		if slices.Contains(cur, pid) {
			continue
		}
		if err := tx.Exec(`INSERT INTO role_permissions (role_id, permission_id, granted_by) VALUES (?, ?, ?)
			ON CONFLICT (role_id, permission_id) DO UPDATE SET is_active = true, granted_at = now(),
			granted_by = EXCLUDED.granted_by, revoked_at = NULL, revoked_by = NULL`, roleID, pid, actorID).Error; err != nil {
			return err
		}
	}
	var remove []int64
	for _, pid := range cur {
		if !slices.Contains(want, pid) {
			remove = append(remove, pid)
		}
	}
	if len(remove) == 0 {
		return nil
	}
	return tx.Exec(`UPDATE role_permissions SET is_active = false, revoked_at = now(), revoked_by = ?
		WHERE role_id = ? AND permission_id IN ? AND is_active`, actorID, roleID, remove).Error
}

// symmetricDiff: phần tử có ở a hoặc b nhưng không ở cả hai (= quyền bị thêm hoặc bỏ).
func symmetricDiff(a, b []int64) []int64 {
	var out []int64
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			out = append(out, x)
		}
	}
	return out
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

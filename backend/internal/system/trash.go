package system

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

// trashKind: 1 loại bản ghi có xoá mềm, hiện trong thùng rác.
// Thêm bảng xoá mềm mới => thêm 1 phần tử vào trashKinds (và nhãn ở frontend).
type trashKind struct {
	Key   string // = tên bảng, cũng là entity_type trong audit_logs
	Label string
	Perm  string // quyền cần có để xem / khôi phục loại này
	// nameSQL / codeSQL: biểu thức lấy tên, mã để hiển thị (bí danh bảng là t).
	nameSQL, codeSQL string
	// parents: khoá ngoại tới bảng xoá mềm khác. Bản ghi cha còn trong thùng rác => phải khôi phục cha trước.
	parents []parentRef
	// check: kiểm tra riêng (ví dụ chống leo thang quyền). nil = không có.
	check func(ctx context.Context, s *Service, actor *auth.Principal, id int64) error
}

type parentRef struct {
	column, table, label string
}

var trashKinds = []trashKind{
	{Key: "products", Label: "Hàng hoá", Perm: rbac.ProductManage, nameSQL: "t.name", codeSQL: "t.code",
		parents: []parentRef{
			{"category_id", "product_categories", "loại hàng"},
			{"unit_id", "units", "quy cách đơn vị"},
			{"default_supplier_id", "suppliers", "nhà cung cấp mặc định"},
		},
		check: checkProductLeaf},
	{Key: "product_categories", Label: "Loại hàng", Perm: rbac.ProductManage, nameSQL: "t.name", codeSQL: "t.code",
		parents: []parentRef{{"parent_id", "product_categories", "nhóm cha"}},
		check:   checkCategoryParentEmpty},
	{Key: "units", Label: "Quy cách đơn vị", Perm: rbac.ProductManage, nameSQL: "t.display_name", codeSQL: "NULL"},
	{Key: "suppliers", Label: "Nhà cung cấp", Perm: rbac.SupplierManage, nameSQL: "t.name", codeSQL: "t.code"},
	{Key: "locations", Label: "Chi nhánh / trung tâm", Perm: rbac.LocationManage, nameSQL: "t.name", codeSQL: "t.code",
		parents: []parentRef{{"parent_id", "locations", "đơn vị cấp trên"}}},
	{Key: "relationship_types", Label: "Quan hệ với người TGTG", Perm: rbac.RelationshipManage, nameSQL: "t.name", codeSQL: "NULL"},
	{Key: "users", Label: "Người dùng", Perm: rbac.UserManage, nameSQL: "t.full_name", codeSQL: "t.username",
		parents: []parentRef{{"location_id", "locations", "đơn vị"}},
		check:   checkUserPower},
	{Key: "roles", Label: "Vai trò", Perm: rbac.RoleManage, nameSQL: "t.name", codeSQL: "t.code",
		check: checkRolePower},
}

func findKind(key string) *trashKind {
	for i := range trashKinds {
		if trashKinds[i].Key == key {
			return &trashKinds[i]
		}
	}
	return nil
}

// TrashKinds: các loại người dùng được xem (theo quyền), để frontend làm thẻ lọc.
type TrashKindInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// TrashItem: 1 bản ghi trong thùng rác.
type TrashItem struct {
	Kind          string    `json:"kind"`
	KindLabel     string    `json:"kind_label"`
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Code          *string   `json:"code"`
	DeletedAt     time.Time `json:"deleted_at"`
	DeletedBy     *int64    `json:"deleted_by"`
	DeletedByName *string   `json:"deleted_by_name"`
	DeleteReason  *string   `json:"delete_reason"`
}

type TrashFilter struct {
	Kind  string
	Query string
	Page  httpx.Page
}

func allowedKinds(actor *auth.Principal) []trashKind {
	var out []trashKind
	for _, k := range trashKinds {
		if actor.Permissions.Has(k.Perm) {
			out = append(out, k)
		}
	}
	return out
}

// trashUnion: UNION ALL bản ghi đã xoá của các loại được phép; tên bảng / biểu thức là hằng trong code (không lấy từ người dùng).
func trashUnion(kinds []trashKind) string {
	parts := make([]string, 0, len(kinds))
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf(`SELECT '%s'::text AS kind, t.id, (%s)::text AS name, (%s)::text AS code,
			t.deleted_at, t.deleted_by, t.delete_reason::text AS delete_reason FROM %s t WHERE t.is_deleted`,
			k.Key, k.nameSQL, k.codeSQL, k.Key))
	}
	return strings.Join(parts, "\nUNION ALL\n")
}

// TrashSummary: số bản ghi trong thùng rác theo từng loại người dùng được xem.
func (s *Service) TrashSummary(ctx context.Context, actor *auth.Principal) ([]TrashKindInfo, error) {
	kinds := allowedKinds(actor)
	out := make([]TrashKindInfo, 0, len(kinds))
	if len(kinds) == 0 {
		return out, nil
	}
	var rows []struct {
		Kind string
		N    int64
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT kind, count(*) AS n FROM (` + trashUnion(kinds) + `) x GROUP BY kind`).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, k := range kinds {
		info := TrashKindInfo{Key: k.Key, Label: k.Label}
		for _, r := range rows {
			if r.Kind == k.Key {
				info.Count = r.N
			}
		}
		out = append(out, info)
	}
	return out, nil
}

// Trash: danh sách bản ghi đã xoá, mới xoá trước.
func (s *Service) Trash(ctx context.Context, actor *auth.Principal, f TrashFilter) (*httpx.Paged[TrashItem], error) {
	kinds := allowedKinds(actor)
	if f.Kind != "" {
		kinds = slices.DeleteFunc(kinds, func(k trashKind) bool { return k.Key != f.Kind })
	}
	res := &httpx.Paged[TrashItem]{Items: []TrashItem{}, Page: f.Page.Page, PageSize: f.Page.Size}
	if len(kinds) == 0 {
		return res, nil
	}
	q := s.db.WithContext(ctx).Table("(" + trashUnion(kinds) + ") x").Joins("LEFT JOIN users du ON du.id = x.deleted_by")
	if t := strings.TrimSpace(f.Query); t != "" {
		q = q.Where(`immutable_unaccent(lower(x.name || ' ' || COALESCE(x.code, '') || ' ' || COALESCE(x.delete_reason, '')))
			LIKE immutable_unaccent(lower(?))`, "%"+escapeLike(t)+"%")
	}
	if err := q.Session(&gorm.Session{}).Count(&res.Total).Error; err != nil {
		return nil, err
	}
	err := q.Select("x.*, du.full_name AS deleted_by_name").Order("x.deleted_at DESC NULLS LAST, x.kind, x.id DESC").
		Offset(f.Page.Offset()).Limit(f.Page.Size).Scan(&res.Items).Error
	for i := range res.Items {
		if k := findKind(res.Items[i].Kind); k != nil {
			res.Items[i].KindLabel = k.Label
		}
	}
	return res, err
}

var (
	ErrTrashKind     = apperr.BadRequest("TRASH_KIND_INVALID", "Loại dữ liệu không hợp lệ")
	ErrTrashNotFound = apperr.NotFound("TRASH_NOT_FOUND", "Không tìm thấy bản ghi trong thùng rác (có thể đã được khôi phục)")
)

// Restore khôi phục 1 bản ghi từ thùng rác. Bản ghi trở lại đúng trạng thái trước khi xoá
// (trạng thái hiện/ẩn, tài khoản bị khoá... giữ nguyên).
func (s *Service) Restore(ctx context.Context, actor *auth.Principal, kindKey string, id int64, c auth.ClientInfo) error {
	k := findKind(kindKey)
	if k == nil {
		return ErrTrashKind
	}
	if !actor.Permissions.Has(k.Perm) {
		return apperr.Forbidden("FORBIDDEN", "Bạn không có quyền khôi phục "+strings.ToLower(k.Label))
	}
	g := s.db.WithContext(ctx)
	var rec struct {
		Name string
		Code *string
	}
	r := g.Raw(fmt.Sprintf(`SELECT (%s)::text AS name, (%s)::text AS code FROM %s t WHERE t.id = ? AND t.is_deleted`,
		k.nameSQL, k.codeSQL, k.Key), id).Scan(&rec)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return ErrTrashNotFound
	}
	for _, p := range k.parents {
		var deleted bool
		err := g.Raw(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s t JOIN %s p ON p.id = t.%s WHERE t.id = ? AND p.is_deleted)`,
			k.Key, p.table, p.column), id).Scan(&deleted).Error
		if err != nil {
			return err
		}
		if deleted {
			return apperr.Conflict("PARENT_DELETED", fmt.Sprintf("%s của bản ghi này cũng đang trong thùng rác, hãy khôi phục %s trước",
				capitalize(p.label), p.label))
		}
	}
	if k.check != nil {
		if err := k.check(ctx, s, actor, id); err != nil {
			return err
		}
	}
	label := rec.Name
	if rec.Code != nil && *rec.Code != "" {
		label = *rec.Code + " - " + rec.Name
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if err := db.RestoreTable(tx, k.Key, id); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			UserID: actor.User.ID, Username: actor.User.Username, Action: audit.ActionRestore,
			EntityType: k.Key, EntityID: id, Description: "Khôi phục " + strings.ToLower(k.Label) + " " + label,
			IP: c.IP, UserAgent: c.UserAgent,
		})
	})
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrTrashNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "23505": // unique_violation
		return apperr.Conflict("RESTORE_DUPLICATE",
			"Đã có "+strings.ToLower(k.Label)+" khác đang dùng cùng mã / tên với bản ghi này. Hãy đổi mã / tên của bản ghi kia rồi khôi phục lại")
	}
	return err
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

// ---------------------------------------------------------------- kiểm tra riêng từng loại

// Hàng hoá chỉ gắn vào loại lá: loại hàng của nó đã có nhóm con (thêm sau khi xoá) => không khôi phục được.
func checkProductLeaf(ctx context.Context, s *Service, _ *auth.Principal, id int64) error {
	var n int64
	err := s.db.WithContext(ctx).Raw(`SELECT count(*) FROM product_categories c JOIN products p ON p.category_id = c.parent_id
		WHERE p.id = ? AND NOT c.is_deleted`, id).Scan(&n).Error
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("CATEGORY_NOT_LEAF", "Loại hàng của mặt hàng này nay đã có nhóm con (hàng chỉ gắn vào loại không có nhóm con). Hãy xoá hoặc chuyển các nhóm con đi rồi khôi phục lại")
	}
	return nil
}

// Loại hàng con: nhóm cha đã có mặt hàng (thêm sau khi xoá) => không thể thêm lại nhóm con.
func checkCategoryParentEmpty(ctx context.Context, s *Service, _ *auth.Principal, id int64) error {
	var n int64
	err := s.db.WithContext(ctx).Raw(`SELECT count(*) FROM product_categories c JOIN products p ON p.category_id = c.parent_id
		WHERE c.id = ? AND NOT p.is_deleted`, id).Scan(&n).Error
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("PARENT_HAS_PRODUCTS", fmt.Sprintf("Nhóm cha đang có %d mặt hàng nên không thêm lại nhóm con được", n))
	}
	return nil
}

// Chống leo thang quyền: chỉ khôi phục tài khoản có quyền nằm trong quyền của mình (giống quy tắc quản lý người dùng).
func checkUserPower(ctx context.Context, s *Service, actor *auth.Principal, id int64) error {
	if id == actor.User.ID {
		return apperr.Forbidden("SELF_ACTION_FORBIDDEN", "Bạn không thể thực hiện thao tác này trên chính tài khoản của mình")
	}
	perms, err := rbac.Effective(ctx, s.db, id)
	if err != nil {
		return err
	}
	if !actor.Permissions.HasAll(perms.List()) {
		return apperr.Forbidden("TARGET_MORE_PRIVILEGED", "Tài khoản này có quyền mà bạn không có, bạn không khôi phục được")
	}
	return nil
}

// Vai trò có quyền mình không có => không được khôi phục (tránh tự cấp thêm quyền qua vai trò cũ).
func checkRolePower(ctx context.Context, s *Service, actor *auth.Principal, id int64) error {
	codes, err := rbac.PermissionCodesOfRoles(ctx, s.db, []int64{id})
	if err != nil {
		return err
	}
	if !actor.Permissions.HasAll(codes) {
		return apperr.Forbidden("ROLE_MORE_POWERFUL", "Vai trò này có quyền mà bạn không có, bạn không khôi phục được")
	}
	return nil
}

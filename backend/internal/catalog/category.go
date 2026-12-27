package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var ErrCategoryNotFound = notFound("CATEGORY_NOT_FOUND", "loại hàng")

var categoryRes = resource{
	model: &Category{}, label: "loại hàng", notFound: ErrCategoryNotFound,
	canDelete: func(ctx context.Context, gdb *gorm.DB, id int64) error {
		var code string
		if err := gdb.Table("product_categories").Where("id = ?", id).Pluck("code", &code).Error; err != nil {
			return err
		}
		if slices.Contains(SystemCategoryCodes, code) {
			return apperr.Conflict("PROTECTED_RECORD", "Không được xoá nhóm hàng mặc định")
		}
		if err := inUse(gdb, "CATEGORY_HAS_CHILDREN", "Loại hàng còn %d nhóm con, hãy xoá các nhóm con trước",
			"product_categories", "parent_id = ?", id); err != nil {
			return err
		}
		return inUse(gdb, "CATEGORY_IN_USE", "Còn %d mặt hàng thuộc loại này, hãy chuyển chúng sang loại khác trước",
			"products", "category_id = ?", id)
	},
}

// Categories trả về cây loại hàng (dạng danh sách phẳng, đã sắp theo thứ tự hiển thị), kèm cờ is_leaf / is_system.
func (s *Service) Categories(ctx context.Context, activeOnly bool) ([]Category, error) {
	out := []Category{}
	q := s.db.WithContext(ctx).Table("product_categories").Where("NOT product_categories.is_deleted").
		Select(`product_categories.*, (SELECT count(*) FROM products p WHERE p.category_id = product_categories.id AND NOT p.is_deleted) AS product_count`)
	if err := activeFilter(q, "product_categories", activeOnly).Order("sort_order, id").Find(&out).Error; err != nil {
		return nil, err
	}
	hasChild := map[int64]bool{}
	for _, c := range out {
		if c.ParentID != nil {
			hasChild[*c.ParentID] = true
		}
	}
	for i := range out {
		out[i].IsLeaf = !hasChild[out[i].ID]
		out[i].IsSystem = slices.Contains(SystemCategoryCodes, out[i].Code)
	}
	return out, nil
}

type CategoryInput struct {
	ParentID  *int64 `json:"parent_id"`
	Name      string `json:"name"`
	OrderType string `json:"order_type"` // chỉ dùng cho nhóm gốc; nhóm con lấy theo nhóm cha
	SortOrder int    `json:"sort_order"`
}

func (s *Service) checkCategory(ctx context.Context, id int64, in *CategoryInput) error {
	in.Name = clean(in.Name)
	f := apperr.Fields{}
	checkLen(f, "name", in.Name, "Tên loại hàng", 100, true)
	f.Check(in.SortOrder < 0 || in.SortOrder > 100000, "sort_order", "Thứ tự không hợp lệ")
	if in.ParentID == nil {
		f.Check(in.OrderType != OrderGeneral && in.OrderType != OrderCookedFood, "order_type", "Chọn loại phiếu của nhóm hàng")
		return f.Err()
	}
	if err := s.checkParent(ctx, "product_categories", id, *in.ParentID, f, "parent_id", "Nhóm cha"); err != nil {
		return err
	}
	if _, bad := f["parent_id"]; bad {
		return f.Err()
	}
	// Nhóm con kế thừa loại phiếu của nhóm cha.
	if err := s.db.WithContext(ctx).Table("product_categories").Where("id = ?", *in.ParentID).
		Pluck("order_type", &in.OrderType).Error; err != nil {
		return err
	}
	// Hàng hoá chỉ gắn vào nhóm lá: nhóm đang có hàng thì không thêm nhóm con được.
	n, err := countWhere(s.db.WithContext(ctx), "products", "category_id = ?", *in.ParentID)
	if err != nil {
		return err
	}
	f.Check(n > 0, "parent_id", fmt.Sprintf("Nhóm cha đang có %d mặt hàng nên không thêm nhóm con được", n))
	return f.Err()
}

func (s *Service) CreateCategory(ctx context.Context, actor *auth.Principal, in CategoryInput) (*Category, error) {
	if err := s.checkCategory(ctx, 0, &in); err != nil {
		return nil, err
	}
	code, err := s.uniqueCategoryCode(ctx, in.Name)
	if err != nil {
		return nil, err
	}
	v := Category{ParentID: in.ParentID, Code: code, Name: in.Name, OrderType: in.OrderType, SortOrder: in.SortOrder,
		Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
	return &v, db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&v).Error })
}

func (s *Service) UpdateCategory(ctx context.Context, actor *auth.Principal, id int64, in CategoryInput) (*Category, error) {
	var cur Category
	err := s.db.WithContext(ctx).Scopes(db.NotDeleted).Take(&cur, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	if in.ParentID == nil {
		if cur.ParentID == nil {
			in.OrderType = cur.OrderType // nhóm gốc: không đổi loại phiếu khi đã tạo (thống kê sẽ sai)
		}
	}
	if err := s.checkCategory(ctx, id, &in); err != nil {
		return nil, err
	}
	if in.OrderType != cur.OrderType {
		return nil, apperr.Validation(map[string]string{"parent_id": "Không được chuyển sang nhóm thuộc loại phiếu khác"})
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return tx.Model(&Category{}).Where("id = ?", id).Updates(map[string]any{
			"parent_id": in.ParentID, "name": in.Name, "sort_order": in.SortOrder,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	var v Category
	return &v, s.db.WithContext(ctx).Take(&v, id).Error
}

// uniqueCategoryCode sinh mã từ tên: "Đồ dùng cá nhân" => "DO_DUNG_CA_NHAN" (thêm _2, _3... nếu trùng).
func (s *Service) uniqueCategoryCode(ctx context.Context, name string) (string, error) {
	base := slugCode(name, 25)
	if base == "" {
		base = "NHOM"
	}
	for i := 1; i < 1000; i++ {
		code := base
		if i > 1 {
			code = fmt.Sprintf("%s_%d", base, i)
		}
		var n int64
		if err := s.db.WithContext(ctx).Table("product_categories").Where("code = ?", code).Count(&n).Error; err != nil {
			return "", err
		}
		if n == 0 {
			return code, nil
		}
	}
	return "", errors.New("không sinh được mã loại hàng")
}

// slugCode: bỏ dấu, viết hoa, nối bằng gạch dưới, tối đa max ký tự.
func slugCode(s string, max int) string {
	s = strings.NewReplacer("đ", "d", "Đ", "D").Replace(s)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	s, _, _ = transform.String(t, s)
	var b strings.Builder
	sep := false
	for _, r := range strings.ToUpper(s) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if sep && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
			sep = false
		} else {
			sep = true
		}
	}
	out := b.String()
	if len(out) > max {
		out = strings.TrimRight(out[:max], "_")
	}
	return out
}

// IsLeafCategory: loại hàng còn dùng được và không có nhóm con (chỉ nhóm lá mới gắn hàng hoá).
func (s *Service) leafCategory(ctx context.Context, id int64) (bool, error) {
	ok, err := exists(s.db.WithContext(ctx), "product_categories", id, true)
	if err != nil || !ok {
		return false, err
	}
	n, err := countWhere(s.db.WithContext(ctx), "product_categories", "parent_id = ?", id)
	return n == 0, err
}

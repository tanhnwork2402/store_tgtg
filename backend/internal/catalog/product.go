package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

const maxPrice = 1_000_000_000 // 1 tỷ đồng / đơn vị nhỏ: chặn nhập nhầm thừa số 0

var (
	ErrProductNotFound = notFound("PRODUCT_NOT_FOUND", "hàng hoá")
	errProductCode     = apperr.Conflict("PRODUCT_CODE_TAKEN", "Mã hàng đã tồn tại (kể cả hàng đã xoá)")
	productCodePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,30}$`)
)

// Hàng hoá xoá mềm luôn được: phiếu cũ đã lưu bản chụp tên, giá nên không bị ảnh hưởng.
var productRes = resource{model: &Product{}, label: "hàng hoá", notFound: ErrProductNotFound}

const productSelect = `p.*, c.name AS category_name, c.order_type, u.display_name AS unit_name,
	u.small_unit, u.large_unit, u.conversion_rate, s.name AS supplier_name`

func (s *Service) productQuery(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Table("products p").
		Joins("JOIN product_categories c ON c.id = p.category_id").
		Joins("JOIN units u ON u.id = p.unit_id").
		Joins("LEFT JOIN suppliers s ON s.id = p.default_supplier_id").
		Where("NOT p.is_deleted")
}

type ProductFilter struct {
	Query      string
	CategoryID int64 // lọc cả các nhóm con
	OrderType  string
	Active     string // "1" = đang bán, "0" = đã ẩn, "" = tất cả
	Page       httpx.Page
}

// nameInitialsSQL: chữ cái đầu mỗi từ của tên (bỏ dấu, chữ thường), số giữ nguyên:
// "Nước rửa chén" => "nrc", "Mì Hảo hảo (Thùng 30)" => "mhht30".
const nameInitialsSQL = `regexp_replace(regexp_replace(immutable_unaccent(lower(p.name)), '[^a-z0-9]+', ' ', 'g'),
	'([a-z])[a-z0-9]*|([0-9]+)|\s+', '\1\2', 'g')`

// isInitials: chuỗi gõ liền (chữ, số), từ 2 ký tự => có thể là chữ cái đầu.
func isInitials(s string) bool {
	if len([]rune(s)) < 2 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 && unicode.IsLetter(r)) {
			return false
		}
	}
	return true
}

// Products: danh sách hàng hoá có tìm kiếm không dấu theo tên hoặc mã.
func (s *Service) Products(ctx context.Context, f ProductFilter) (*httpx.Paged[ProductItem], error) {
	q := s.productQuery(ctx)
	var rank *clause.OrderBy
	if term := strings.TrimSpace(f.Query); term != "" {
		low := strings.ToLower(term)
		like := "%" + escapeLike(low) + "%"
		prefix := escapeLike(low) + "%"
		// Gõ chữ cái đầu mỗi từ: "nrc" / "NRC" => "Nước rửa chén" (chỉ khi gõ liền, không dấu cách).
		if isInitials(low) {
			q = q.Where("(immutable_unaccent(lower(p.name)) LIKE immutable_unaccent(?) OR lower(p.code) LIKE ? OR "+nameInitialsSQL+" LIKE immutable_unaccent(?))",
				like, like, like)
		} else {
			q = q.Where("(immutable_unaccent(lower(p.name)) LIKE immutable_unaccent(?) OR lower(p.code) LIKE ?)", like, like)
		}
		// Khớp đầu tên / đầu chuỗi chữ cái đầu / đúng mã => xếp trước.
		rank = &clause.OrderBy{Expression: clause.Expr{
			SQL: "CASE WHEN lower(p.code) = ? OR immutable_unaccent(lower(p.name)) LIKE immutable_unaccent(?) OR " +
				nameInitialsSQL + " LIKE immutable_unaccent(?) THEN 0 ELSE 1 END",
			Vars: []any{low, prefix, prefix}, WithoutParentheses: true,
		}}
	}
	if f.CategoryID > 0 {
		q = q.Where(`p.category_id IN (WITH RECURSIVE t AS (SELECT id FROM product_categories WHERE id = ?
			UNION ALL SELECT c2.id FROM product_categories c2 JOIN t ON c2.parent_id = t.id) SELECT id FROM t)`, f.CategoryID)
	}
	if f.OrderType != "" {
		q = q.Where("c.order_type = ?", f.OrderType)
	}
	switch f.Active {
	case "1", "true":
		q = q.Where("p.is_active")
	case "0", "false":
		q = q.Where("NOT p.is_active")
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	items := []ProductItem{}
	if rank != nil {
		q = q.Order(*rank)
	}
	err := q.Select(productSelect).Order("p.sort_order, p.name, p.id").Limit(f.Page.Size).Offset(f.Page.Offset()).Scan(&items).Error
	return &httpx.Paged[ProductItem]{Items: items, Total: total, Page: f.Page.Page, PageSize: f.Page.Size}, err
}

func (s *Service) Product(ctx context.Context, id int64) (*ProductItem, error) {
	var v ProductItem
	r := s.productQuery(ctx).Where("p.id = ?", id).Select(productSelect).Scan(&v)
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected == 0 {
		return nil, ErrProductNotFound
	}
	return &v, nil
}

type ProductInput struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	CategoryID        int64  `json:"category_id"`
	UnitID            int64  `json:"unit_id"`
	UnitPrice         int64  `json:"unit_price"` // chỉ dùng khi tạo mới; đổi giá dùng API riêng
	DefaultSupplierID *int64 `json:"default_supplier_id"`
	Description       string `json:"description"`
	SortOrder         int    `json:"sort_order"`
}

func (s *Service) checkProduct(ctx context.Context, in *ProductInput, create bool) error {
	in.Code, in.Name, in.Description = strings.TrimSpace(in.Code), clean(in.Name), strings.TrimSpace(in.Description)
	f := apperr.Fields{}
	f.Check(in.Code != "" && !productCodePattern.MatchString(in.Code), "code",
		"Mã hàng tối đa 30 ký tự: chữ không dấu, số, dấu chấm, gạch ngang, gạch dưới")
	checkLen(f, "name", in.Name, "Tên hàng", 200, true)
	checkLen(f, "description", in.Description, "Mô tả", 1000, false)
	checkSortOrder(f, in.SortOrder)
	if create {
		f.Check(in.UnitPrice < 0 || in.UnitPrice > maxPrice, "unit_price", "Giá bán không hợp lệ")
	}
	gdb := s.db.WithContext(ctx)
	if leaf, err := s.leafCategory(ctx, in.CategoryID); err != nil {
		return err
	} else if !leaf {
		f["category_id"] = "Chọn loại hàng chi tiết nhất (nhóm không có nhóm con, đang sử dụng)"
	}
	if ok, err := exists(gdb, "units", in.UnitID, true); err != nil {
		return err
	} else if !ok {
		f["unit_id"] = "Chọn quy cách đơn vị"
	}
	if in.DefaultSupplierID != nil {
		if ok, err := exists(gdb, "suppliers", *in.DefaultSupplierID, false); err != nil {
			return err
		} else if !ok {
			f["default_supplier_id"] = "Nơi mua không tồn tại"
		}
	}
	return f.Err()
}

// CreateProduct: tạo hàng hoá; mã bỏ trống thì tự sinh SP00001. Đặt giá ban đầu > 0 cần thêm quyền đổi giá.
func (s *Service) CreateProduct(ctx context.Context, actor *auth.Principal, in ProductInput) (*ProductItem, error) {
	if err := s.checkProduct(ctx, &in, true); err != nil {
		return nil, err
	}
	if in.UnitPrice > 0 && !actor.Permissions.Has(rbac.ProductPriceUpdate) {
		return nil, apperr.Forbidden("PERMISSION_DENIED", "Bạn không có quyền đặt giá bán. Hãy để giá 0 và nhờ người có quyền đổi giá")
	}
	var id int64
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		if in.Code == "" {
			var n int64
			if err := tx.Raw(`SELECT nextval('product_code_seq')`).Scan(&n).Error; err != nil {
				return err
			}
			in.Code = fmt.Sprintf("SP%05d", n)
		}
		p := Product{Code: in.Code, Name: in.Name, CategoryID: in.CategoryID, UnitID: in.UnitID, UnitPrice: in.UnitPrice,
			DefaultSupplierID: in.DefaultSupplierID, Description: strPtr(in.Description), SortOrder: in.SortOrder,
			Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		id = p.ID
		return addPriceHistory(tx, p.ID, nil, in.UnitPrice, "Giá ban đầu", actor.User.ID)
	})
	if isUnique(err) {
		return nil, errProductCode
	}
	if err != nil {
		return nil, err
	}
	return s.Product(ctx, id)
}

// UpdateProduct sửa thông tin hàng (không gồm giá). Phiếu đã lập không đổi vì lưu bản chụp.
func (s *Service) UpdateProduct(ctx context.Context, actor *auth.Principal, id int64, in ProductInput) (*ProductItem, error) {
	if err := s.checkProduct(ctx, &in, false); err != nil {
		return nil, err
	}
	f := apperr.Fields{}
	f.Check(in.Code == "", "code", "Vui lòng nhập mã hàng")
	if err := f.Err(); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		r := tx.Model(&Product{}).Where("id = ? AND NOT is_deleted", id).Updates(map[string]any{
			"code": in.Code, "name": in.Name, "category_id": in.CategoryID, "unit_id": in.UnitID,
			"default_supplier_id": in.DefaultSupplierID, "description": strPtr(in.Description),
			"sort_order": in.SortOrder,
		})
		if r.Error == nil && r.RowsAffected == 0 {
			return ErrProductNotFound
		}
		return r.Error
	})
	if isUnique(err) {
		return nil, errProductCode
	}
	if err != nil {
		return nil, err
	}
	return s.Product(ctx, id)
}

type PriceInput struct {
	UnitPrice int64  `json:"unit_price"`
	Reason    string `json:"reason"`
}

// ChangePrice đổi giá bán (theo đơn vị nhỏ) và ghi lịch sử giá trong cùng transaction.
// Khoá dòng (FOR UPDATE) để 2 người đổi giá cùng lúc không ghi sai giá cũ.
func (s *Service) ChangePrice(ctx context.Context, actor *auth.Principal, id int64, in PriceInput) (*ProductItem, error) {
	in.Reason = clean(in.Reason)
	f := apperr.Fields{}
	f.Check(in.UnitPrice < 0 || in.UnitPrice > maxPrice, "unit_price", "Giá bán không hợp lệ")
	checkLen(f, "reason", in.Reason, "Lý do", 255, false)
	if err := f.Err(); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		var old int64
		r := tx.Raw(`SELECT unit_price FROM products WHERE id = ? AND NOT is_deleted FOR UPDATE`, id).Scan(&old)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected == 0 {
			return ErrProductNotFound
		}
		if old == in.UnitPrice {
			return apperr.Validation(map[string]string{"unit_price": "Giá mới trùng giá hiện tại"})
		}
		if err := tx.Model(&Product{}).Where("id = ?", id).Update("unit_price", in.UnitPrice).Error; err != nil {
			return err
		}
		return addPriceHistory(tx, id, &old, in.UnitPrice, in.Reason, actor.User.ID)
	})
	if err != nil {
		return nil, err
	}
	return s.Product(ctx, id)
}

func addPriceHistory(tx *gorm.DB, productID int64, old *int64, price int64, reason string, actorID int64) error {
	return tx.Exec(`INSERT INTO product_price_history (product_id, old_price, new_price, reason, changed_by)
		VALUES (?, ?, ?, ?, ?)`, productID, old, price, strPtr(reason), actorID).Error
}

func (s *Service) PriceHistory(ctx context.Context, id int64) ([]PriceChange, error) {
	if _, err := s.Product(ctx, id); err != nil {
		return nil, err
	}
	out := []PriceChange{}
	err := s.db.WithContext(ctx).Raw(`SELECT h.id, h.old_price, h.new_price, h.reason, h.changed_at, u.full_name AS changed_by_name
		FROM product_price_history h LEFT JOIN users u ON u.id = h.changed_by
		WHERE h.product_id = ? ORDER BY h.id DESC`, id).Scan(&out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return out, nil
	}
	return out, err
}

// escapeLike vô hiệu hoá ký tự đặc biệt của LIKE (% _ \) trong từ khoá.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

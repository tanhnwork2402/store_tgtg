package report

import (
	"context"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
)

// Filter: bộ lọc chung của báo cáo theo phiếu. Ngày tính theo order_date (ngày mua), chỉ lấy phiếu COMPLETED.
type Filter struct {
	From, To   time.Time
	LocationID int64  // 0 = tất cả đơn vị
	OrderType  string // GENERAL | COOKED_FOOD
}

type supplierRow struct {
	ID        int64
	Name      string
	Phone     *string
	SortOrder int
}

// Label: "Tạp hoá Diễm 0949.564.649".
func (s supplierRow) Label() string {
	if s.Phone != nil && strings.TrimSpace(*s.Phone) != "" {
		return s.Name + " " + strings.TrimSpace(*s.Phone)
	}
	return s.Name
}

type productRow struct {
	ID                int64
	Name              string
	SortOrder         int
	CategoryID        int64
	OrderType         string
	DefaultSupplierID *int64
	SmallUnit         string
	LargeUnit         *string
	ConversionRate    int
	UnitPrice         int64
	IsActive          bool
	CreatedAt         time.Time
}

// saleRow: tổng bán theo (mặt hàng, nơi mua trên phiếu, đơn giá trên phiếu).
type saleRow struct {
	ProductID      int64
	SupplierID     *int64
	SupplierName   *string
	UnitPrice      int64
	Qty            int64
	Amount         int64
	ProductName    string
	SmallUnit      string
	LargeUnit      *string
	ConversionRate int
}

type categoryRow struct {
	ID        int64
	ParentID  *int64
	Code      string
	Name      string
	OrderType string
	SortOrder int
}

type locationRow struct {
	ID   int64
	Code string
	Name string
	Type string // CENTER | BRANCH
}

var errLocationNotFound = apperr.NotFound("LOCATION_NOT_FOUND", "Không tìm thấy chi nhánh / trung tâm")

type store struct{ db *gorm.DB }

func (s store) suppliers(ctx context.Context) (map[int64]supplierRow, error) {
	var rows []supplierRow
	err := s.db.WithContext(ctx).Raw(`SELECT id, name, phone, sort_order FROM suppliers WHERE NOT is_deleted`).Scan(&rows).Error
	out := make(map[int64]supplierRow, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}

// products: mọi hàng chưa xoá (cả hàng đã ẩn, để hàng đã bán vẫn có tên/quy cách hiện hành). orderType "" = mọi loại.
func (s store) products(ctx context.Context, orderType string) (map[int64]productRow, error) {
	var rows []productRow
	q := `SELECT p.id, p.name, p.sort_order, p.category_id, c.order_type, p.default_supplier_id,
			u.small_unit, u.large_unit, u.conversion_rate, p.unit_price, p.is_active, p.created_at
		FROM products p JOIN product_categories c ON c.id = p.category_id JOIN units u ON u.id = p.unit_id
		WHERE NOT p.is_deleted`
	args := []any{}
	if orderType != "" {
		q += ` AND c.order_type = ?`
		args = append(args, orderType)
	}
	err := s.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error
	out := make(map[int64]productRow, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}

func (s store) orderWhere(f Filter) (string, []any) {
	w := `o.status = 'COMPLETED' AND o.order_type = ? AND o.order_date BETWEEN ? AND ?`
	args := []any{f.OrderType, f.From.Format(time.DateOnly), f.To.Format(time.DateOnly)}
	if f.LocationID > 0 {
		w += ` AND o.location_id = ?`
		args = append(args, f.LocationID)
	}
	return w, args
}

func (s store) sales(ctx context.Context, f Filter) ([]saleRow, error) {
	w, args := s.orderWhere(f)
	var rows []saleRow
	err := s.db.WithContext(ctx).Raw(`SELECT i.product_id, i.supplier_id, max(i.supplier_name) AS supplier_name, i.unit_price,
			sum(i.quantity)::bigint AS qty, sum(i.line_amount)::bigint AS amount,
			max(i.product_name) AS product_name, max(i.small_unit_name) AS small_unit,
			max(i.large_unit_name) AS large_unit, max(i.conversion_rate) AS conversion_rate
		FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE NOT i.is_deleted AND `+w+`
		GROUP BY i.product_id, i.supplier_id, i.unit_price`, args...).Scan(&rows).Error
	return rows, err
}

func (s store) countOrders(ctx context.Context, f Filter) (int64, error) {
	w, args := s.orderWhere(f)
	var n int64
	err := s.db.WithContext(ctx).Raw(`SELECT count(*) FROM orders o WHERE `+w, args...).Scan(&n).Error
	return n, err
}

func (s store) location(ctx context.Context, id int64) (*locationRow, error) {
	var rows []locationRow
	if err := s.db.WithContext(ctx).Raw(`SELECT id, code, name, type FROM locations WHERE id = ? AND NOT is_deleted`, id).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errLocationNotFound
	}
	return &rows[0], nil
}

func (s store) categories(ctx context.Context) (map[int64]categoryRow, error) {
	var rows []categoryRow
	err := s.db.WithContext(ctx).Raw(`SELECT id, parent_id, code, name, order_type, sort_order FROM product_categories
		WHERE NOT is_deleted`).Scan(&rows).Error
	out := make(map[int64]categoryRow, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}

// pricesAt: giá của mọi mặt hàng tại thời điểm `at` (lần đổi giá cuối trước `at`; chưa từng đổi thì giá hiện hành).
func (s store) pricesAt(ctx context.Context, at time.Time) (map[int64]int64, error) {
	var rows []struct {
		ProductID int64
		Price     int64
	}
	err := s.db.WithContext(ctx).Raw(`SELECT p.id AS product_id,
			COALESCE((SELECT h.new_price FROM product_price_history h
				WHERE h.product_id = p.id AND h.changed_at < ? ORDER BY h.changed_at DESC, h.id DESC LIMIT 1), p.unit_price) AS price
		FROM products p WHERE NOT p.is_deleted`, at).Scan(&rows).Error
	out := make(map[int64]int64, len(rows))
	for _, r := range rows {
		out[r.ProductID] = r.Price
	}
	return out, err
}

// deliveryRow: 1 phiếu trên bảng kê giao hàng phiếu.
type deliveryRow struct {
	OrderNo      string
	OrderDate    time.Time
	TotalAmount  int64
	DetaineeName string
	BirthYear    *int
	BirthDate    *time.Time
	Zone         string
}

func (s store) deliveries(ctx context.Context, f Filter) ([]deliveryRow, error) {
	w, args := s.orderWhere(f)
	var rows []deliveryRow
	err := s.db.WithContext(ctx).Raw(`SELECT o.order_no, o.order_date, o.total_amount, d.full_name AS detainee_name,
			d.birth_year, d.birth_date, COALESCE(d.zone, '') AS zone
		FROM orders o JOIN order_detainees d ON d.order_id = o.id
		WHERE `+w+` ORDER BY o.order_date, o.order_no`, args...).Scan(&rows).Error
	return rows, err
}

// --- sắp xếp ---

// supplierOrder: thứ tự nhà cung cấp (thứ tự in, rồi tên); id 0 = "chưa rõ nơi mua" luôn cuối.
func supplierLess(sup map[int64]supplierRow, a, b int64) bool {
	if a == 0 || b == 0 {
		return b == 0 && a != 0
	}
	sa, sb := sup[a], sup[b]
	if sa.SortOrder != sb.SortOrder {
		return sa.SortOrder < sb.SortOrder
	}
	if sa.Name != sb.Name {
		return strings.ToLower(sa.Name) < strings.ToLower(sb.Name)
	}
	return a < b
}

func productLess(a, b productRow) bool {
	if a.SortOrder != b.SortOrder {
		return a.SortOrder < b.SortOrder
	}
	if !strings.EqualFold(a.Name, b.Name) {
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	}
	return a.ID < b.ID
}

func sortedSupplierIDs(sup map[int64]supplierRow, ids map[int64]bool) []int64 {
	out := make([]int64, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return supplierLess(sup, out[i], out[j]) })
	return out
}

func idOf(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

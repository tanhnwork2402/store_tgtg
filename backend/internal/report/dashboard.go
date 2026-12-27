package report

import (
	"context"
	"sort"
	"time"

	"tgtg-sales/internal/order"
)

// Số liệu bảng điều khiển (JSON cho biểu đồ). Cùng nguồn với báo cáo: phiếu COMPLETED, lọc theo ngày mua.

type DashTotals struct {
	Revenue        int64 `json:"revenue"`
	Orders         int64 `json:"orders"`
	GeneralRevenue int64 `json:"general_revenue"`
	GeneralOrders  int64 `json:"general_orders"`
	CookedRevenue  int64 `json:"cooked_revenue"`
	CookedOrders   int64 `json:"cooked_orders"`
	AvgOrder       int64 `json:"avg_order"`
	Cancelled      int64 `json:"cancelled"`
	Detainees      int64 `json:"detainees"` // số người TGTG (họ tên + năm sinh) được mua hàng
	ProductsSold   int64 `json:"products_sold"`
}

type DashPoint struct {
	Key            string `json:"key"`   // 2026-12-01 hoặc 2026-12
	Label          string `json:"label"` // 01/12 hoặc T12/2026
	GeneralRevenue int64  `json:"general_revenue"`
	CookedRevenue  int64  `json:"cooked_revenue"`
	Orders         int64  `json:"orders"`
}

type DashCategory struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	GroupID int64  `json:"group_id"`
	Group   string `json:"group"`
	Revenue int64  `json:"revenue"`
	Qty     int64  `json:"qty"`
}

type DashProduct struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Unit     string  `json:"unit"`
	Qty      int64   `json:"qty"`
	QtyText  string  `json:"qty_text"` // "7 thùng 20 gói"
	Revenue  int64   `json:"revenue"`
	Orders   int64   `json:"orders"`
	Large    *string `json:"-"`
	Rate     int     `json:"-"`
}

type DashNamed struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Orders  int64  `json:"orders"`
	Revenue int64  `json:"revenue"`
}

type DashUnsold struct {
	Count int64    `json:"count"`
	Names []string `json:"names"` // tối đa 12 tên
}

type Dashboard struct {
	From        string         `json:"from"`
	To          string         `json:"to"`
	PrevFrom    string         `json:"prev_from"`
	PrevTo      string         `json:"prev_to"`
	Granularity string         `json:"granularity"` // day | month
	Totals      DashTotals     `json:"totals"`
	Previous    DashTotals     `json:"previous"`
	Trend       []DashPoint    `json:"trend"`
	Categories  []DashCategory `json:"categories"`
	TopByQty    []DashProduct  `json:"top_by_qty"`
	TopByRev    []DashProduct  `json:"top_by_revenue"`
	Locations   []DashNamed    `json:"locations"`
	Suppliers   []DashNamed    `json:"suppliers"`
	Weekdays    []DashNamed    `json:"weekdays"` // Thứ 2 .. Chủ nhật
	Unsold      DashUnsold     `json:"unsold"`
}

const dashTop = 10

func (s *Service) Dashboard(ctx context.Context, req Request) (*Dashboard, error) {
	gdb := s.db.WithContext(ctx)
	ot := ""
	if req.Type == "TH" || req.Type == "TPC" {
		ot = orderTypeOf(req.Type)
	}
	from, to := req.From, req.To
	days := int(to.Sub(from).Hours()/24) + 1
	prevTo := from.AddDate(0, 0, -1)
	prevFrom := prevTo.AddDate(0, 0, -(days - 1))
	out := &Dashboard{From: from.Format(time.DateOnly), To: to.Format(time.DateOnly),
		PrevFrom: prevFrom.Format(time.DateOnly), PrevTo: prevTo.Format(time.DateOnly), Granularity: "day"}
	if days > 62 {
		out.Granularity = "month"
	}
	w, args := revenueWhere(from, to, req.LocationID, ot)

	totals := func(w string, args []any) (DashTotals, error) {
		var t DashTotals
		err := gdb.Raw(`SELECT
				count(*) FILTER (WHERE o.status = 'COMPLETED') AS orders,
				COALESCE(sum(o.total_amount) FILTER (WHERE o.status = 'COMPLETED'), 0)::bigint AS revenue,
				count(*) FILTER (WHERE o.status = 'COMPLETED' AND o.order_type = 'GENERAL') AS general_orders,
				COALESCE(sum(o.total_amount) FILTER (WHERE o.status = 'COMPLETED' AND o.order_type = 'GENERAL'), 0)::bigint AS general_revenue,
				count(*) FILTER (WHERE o.status = 'COMPLETED' AND o.order_type = 'COOKED_FOOD') AS cooked_orders,
				COALESCE(sum(o.total_amount) FILTER (WHERE o.status = 'COMPLETED' AND o.order_type = 'COOKED_FOOD'), 0)::bigint AS cooked_revenue,
				count(*) FILTER (WHERE o.status = 'CANCELLED') AS cancelled,
				count(DISTINCT lower(d.full_name) || '|' || COALESCE(d.birth_year::text, to_char(d.birth_date, 'YYYY'), ''))
					FILTER (WHERE o.status = 'COMPLETED') AS detainees
			FROM orders o JOIN order_detainees d ON d.order_id = o.id WHERE `+w, args...).Scan(&t).Error
		if t.Orders > 0 {
			t.AvgOrder = t.Revenue / t.Orders
		}
		return t, err
	}
	var err error
	if out.Totals, err = totals(w, args); err != nil {
		return nil, err
	}
	pw, pargs := revenueWhere(prevFrom, prevTo, req.LocationID, ot)
	if out.Previous, err = totals(pw, pargs); err != nil {
		return nil, err
	}

	// ---- xu hướng
	var byDate []revByDate
	if err := gdb.Raw(`SELECT o.order_date, o.order_type, count(*) AS count, sum(o.total_amount)::bigint AS amount
		FROM orders o WHERE o.status = 'COMPLETED' AND `+w+` GROUP BY 1, 2`, args...).Scan(&byDate).Error; err != nil {
		return nil, err
	}
	out.Trend = dashTrend(from, to, out.Granularity, byDate)
	weekdays := make([]DashNamed, 7)
	for i := range weekdays {
		weekdays[i] = DashNamed{ID: int64(i + 1), Name: weekdays7[i]}
	}
	for _, r := range byDate {
		i := (int(r.OrderDate.Weekday()) + 6) % 7 // Thứ 2 = 0
		weekdays[i].Orders += r.Count
		weekdays[i].Revenue += r.Amount
	}
	out.Weekdays = weekdays

	// ---- loại hàng
	cats, err := s.store().categories(ctx)
	if err != nil {
		return nil, err
	}
	var byCat []struct {
		CategoryID int64
		Qty        int64
		Amount     int64
	}
	if err := gdb.Raw(`SELECT i.category_id, sum(i.quantity)::bigint AS qty, sum(i.line_amount)::bigint AS amount
		FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE NOT i.is_deleted AND o.status = 'COMPLETED' AND `+w+` GROUP BY 1`, args...).Scan(&byCat).Error; err != nil {
		return nil, err
	}
	out.Categories = []DashCategory{}
	for _, r := range byCat {
		g := priceGroup(cats, r.CategoryID)
		out.Categories = append(out.Categories, DashCategory{ID: r.CategoryID, Name: catName(cats, r.CategoryID), GroupID: g,
			Group: catName(cats, g), Revenue: r.Amount, Qty: r.Qty})
	}
	sort.Slice(out.Categories, func(i, j int) bool { return out.Categories[i].Revenue > out.Categories[j].Revenue })

	// ---- mặt hàng
	var prods []DashProduct
	if err := gdb.Raw(`SELECT i.product_id AS id, COALESCE(max(p.name), max(i.product_name)) AS name, max(c.name) AS category,
			COALESCE(max(u.small_unit), max(i.small_unit_name)) AS unit, max(u.large_unit) AS large, COALESCE(max(u.conversion_rate), 1) AS rate,
			sum(i.quantity)::bigint AS qty, sum(i.line_amount)::bigint AS revenue, count(DISTINCT i.order_id) AS orders
		FROM order_items i JOIN orders o ON o.id = i.order_id
		LEFT JOIN products p ON p.id = i.product_id
		LEFT JOIN units u ON u.id = p.unit_id
		LEFT JOIN product_categories c ON c.id = COALESCE(p.category_id, i.category_id)
		WHERE NOT i.is_deleted AND o.status = 'COMPLETED' AND `+w+` GROUP BY i.product_id`, args...).Scan(&prods).Error; err != nil {
		return nil, err
	}
	for i := range prods {
		prods[i].QtyText = Quantity(prods[i].Qty, prods[i].Unit, prods[i].Large, prods[i].Rate)
	}
	out.Totals.ProductsSold = int64(len(prods))
	out.TopByQty = topProducts(prods, func(a, b DashProduct) bool { return a.Qty > b.Qty })
	out.TopByRev = topProducts(prods, func(a, b DashProduct) bool { return a.Revenue > b.Revenue })

	// ---- đơn vị, nơi mua
	out.Locations = []DashNamed{}
	if err := gdb.Raw(`SELECT l.id, l.name, l.type, count(*) AS orders, sum(o.total_amount)::bigint AS revenue
		FROM orders o JOIN locations l ON l.id = o.location_id
		WHERE o.status = 'COMPLETED' AND `+w+` GROUP BY l.id, l.name, l.type ORDER BY revenue DESC`, args...).Scan(&out.Locations).Error; err != nil {
		return nil, err
	}
	out.Suppliers = []DashNamed{}
	if err := gdb.Raw(`SELECT COALESCE(i.supplier_id, 0) AS id, COALESCE(max(s.name), max(i.supplier_name), 'Chưa rõ nơi mua') AS name,
			count(DISTINCT i.order_id) AS orders, sum(i.line_amount)::bigint AS revenue
		FROM order_items i JOIN orders o ON o.id = i.order_id LEFT JOIN suppliers s ON s.id = i.supplier_id
		WHERE NOT i.is_deleted AND o.status = 'COMPLETED' AND `+w+` GROUP BY 1 ORDER BY revenue DESC LIMIT ?`,
		append(args, dashTop)...).Scan(&out.Suppliers).Error; err != nil {
		return nil, err
	}

	// ---- hàng đang bán mà không bán được trong kỳ (gợi ý rà soát danh mục)
	uw := `p.is_active AND NOT p.is_deleted AND p.created_at < ?`
	uargs := []any{to.AddDate(0, 0, 1)}
	if ot != "" {
		uw += ` AND c.order_type = ?`
		uargs = append(uargs, ot)
	}
	unsoldQ := `FROM products p JOIN product_categories c ON c.id = p.category_id WHERE ` + uw + `
		AND NOT EXISTS (SELECT 1 FROM order_items i JOIN orders o ON o.id = i.order_id
			WHERE i.product_id = p.id AND NOT i.is_deleted AND o.status = 'COMPLETED' AND ` + w + `)`
	allArgs := append(append([]any{}, uargs...), args...)
	if err := gdb.Raw(`SELECT count(*) `+unsoldQ, allArgs...).Scan(&out.Unsold.Count).Error; err != nil {
		return nil, err
	}
	out.Unsold.Names = []string{}
	if err := gdb.Raw(`SELECT p.name `+unsoldQ+` ORDER BY p.sort_order, p.name LIMIT 12`, allArgs...).Scan(&out.Unsold.Names).Error; err != nil {
		return nil, err
	}
	return out, nil
}

var weekdays7 = []string{"Thứ 2", "Thứ 3", "Thứ 4", "Thứ 5", "Thứ 6", "Thứ 7", "Chủ nhật"}

func topProducts(list []DashProduct, less func(a, b DashProduct) bool) []DashProduct {
	cp := append([]DashProduct{}, list...)
	sort.SliceStable(cp, func(i, j int) bool {
		if less(cp[i], cp[j]) != less(cp[j], cp[i]) {
			return less(cp[i], cp[j])
		}
		return cp[i].Name < cp[j].Name
	})
	if len(cp) > dashTop {
		cp = cp[:dashTop]
	}
	return cp
}

// dashTrend: đủ mọi ngày / tháng trong khoảng (kể cả không bán) để biểu đồ liền mạch.
func dashTrend(from, to time.Time, gran string, rows []revByDate) []DashPoint {
	var pts []DashPoint
	idx := map[string]int{}
	key := func(d time.Time) string {
		if gran == "month" {
			return d.Format("2006-01")
		}
		return d.Format(time.DateOnly)
	}
	if gran == "month" {
		for m := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(to); m = m.AddDate(0, 1, 0) {
			idx[key(m)] = len(pts)
			pts = append(pts, DashPoint{Key: key(m), Label: m.Format("01/2006")})
		}
	} else {
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			idx[key(d)] = len(pts)
			pts = append(pts, DashPoint{Key: key(d), Label: d.Format("02/01")})
		}
	}
	for _, r := range rows {
		i, ok := idx[key(r.OrderDate)]
		if !ok {
			continue
		}
		pts[i].Orders += r.Count
		if r.OrderType == order.TypeCookedFood {
			pts[i].CookedRevenue += r.Amount
		} else {
			pts[i].GeneralRevenue += r.Amount
		}
	}
	return pts
}

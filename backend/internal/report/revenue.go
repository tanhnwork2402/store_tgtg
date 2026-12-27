package report

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/order"
)

// KeyRevenue: báo cáo doanh thu theo tháng / quý / năm.
const KeyRevenue = "revenue"

// Kỳ báo cáo doanh thu.
const (
	PeriodMonth   = "month"
	PeriodQuarter = "quarter"
	PeriodYear    = "year"
)

// periodRange: khoảng ngày của kỳ (đầu kỳ, cuối kỳ) và tên kỳ in trên tiêu đề.
func periodRange(period string, year, month, quarter int) (time.Time, time.Time, string) {
	switch period {
	case PeriodYear:
		from := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
		return from, from.AddDate(1, 0, -1), fmt.Sprintf("NĂM %d", year)
	case PeriodQuarter:
		from := time.Date(year, time.Month((quarter-1)*3+1), 1, 0, 0, 0, 0, time.UTC)
		return from, from.AddDate(0, 3, -1), fmt.Sprintf("QUÝ %s NĂM %d", Roman(quarter), year)
	}
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, 1, -1), fmt.Sprintf("THÁNG %02d NĂM %d", month, year)
}

// parsePeriod đọc ?period=&year=&month=&quarter= (bỏ trống = kỳ hiện tại).
func parsePeriod(get func(string) string, today time.Time, req *Request, f apperr.Fields) {
	req.Period = strings.ToLower(strings.TrimSpace(get("period")))
	if req.Period == "" {
		req.Period = PeriodMonth
	}
	f.Check(req.Period != PeriodMonth && req.Period != PeriodQuarter && req.Period != PeriodYear, "period", "Kỳ báo cáo không hợp lệ")
	intOr := func(field string, def, lo, hi int, msg string) int {
		v := strings.TrimSpace(get(field))
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < lo || n > hi {
			f[field] = msg
			return def
		}
		return n
	}
	req.Year = intOr("year", today.Year(), 2000, 2100, "Năm không hợp lệ")
	req.Month = intOr("month", int(today.Month()), 1, 12, "Tháng không hợp lệ")
	req.Quarter = intOr("quarter", (int(today.Month())-1)/3+1, 1, 4, "Quý không hợp lệ")
}

// --- số liệu ---

type typeTotal struct {
	Count  int64
	Amount int64
}

// revTotals: số phiếu / doanh thu theo loại phiếu (GENERAL, COOKED_FOOD).
type revTotals map[string]typeTotal

func (t revTotals) add(typ string, count, amount int64) {
	v := t[typ]
	v.Count += count
	v.Amount += amount
	t[typ] = v
}

func (t revTotals) sum() typeTotal {
	var s typeTotal
	for _, v := range t {
		s.Count += v.Count
		s.Amount += v.Amount
	}
	return s
}

// revenueWhere: phiếu đã lập trong khoảng ngày; loại phiếu "" = cả 2 loại.
func revenueWhere(from, to time.Time, locationID int64, orderType string) (string, []any) {
	w := `o.order_date BETWEEN ? AND ?`
	args := []any{from.Format(time.DateOnly), to.Format(time.DateOnly)}
	if orderType != "" {
		w += ` AND o.order_type = ?`
		args = append(args, orderType)
	}
	if locationID > 0 {
		w += ` AND o.location_id = ?`
		args = append(args, locationID)
	}
	return w, args
}

type revByDate struct {
	OrderDate time.Time
	OrderType string
	Count     int64
	Amount    int64
}

type revByLocation struct {
	LocationID int64
	OrderType  string
	Count      int64
	Amount     int64
}

type revByCategory struct {
	CategoryID int64
	Products   int64
	Amount     int64
}

type revByProduct struct {
	ProductID      int64
	CategoryID     int64
	ProductName    string
	SmallUnit      string
	LargeUnit      *string
	ConversionRate int
	Qty            int64
	Amount         int64
}

type locationFull struct {
	ID       int64
	Code     string
	Name     string
	Type     string
	IsActive bool
}

// --- dựng báo cáo ---

func (s *Service) revenue(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	st := s.store()
	gdb := s.db.WithContext(ctx)
	loc, err := s.locationTitle(ctx, req.LocationID)
	if err != nil {
		return nil, err
	}
	typ := req.Type
	if typ == "" {
		typ = "ALL"
	}
	ot := ""
	if typ != "ALL" {
		ot = orderTypeOf(typ)
	}
	from, to, periodName := periodRange(req.Period, req.Year, req.Month, req.Quarter)
	today := s.today()
	until := to // kỳ chưa hết: chỉ tính tới hôm nay
	if until.After(today) {
		until = today
	}
	w, args := revenueWhere(from, to, req.LocationID, ot)

	var byDate []revByDate
	if err := gdb.Raw(`SELECT o.order_date, o.order_type, count(*) AS count, COALESCE(sum(o.total_amount), 0)::bigint AS amount
		FROM orders o WHERE o.status = 'COMPLETED' AND `+w+` GROUP BY 1, 2`, args...).Scan(&byDate).Error; err != nil {
		return nil, err
	}
	var cancelled int64
	if err := gdb.Raw(`SELECT count(*) FROM orders o WHERE o.status = 'CANCELLED' AND `+w, args...).Scan(&cancelled).Error; err != nil {
		return nil, err
	}
	var byCat []revByCategory
	if err := gdb.Raw(`SELECT i.category_id, count(DISTINCT i.product_id) AS products, sum(i.line_amount)::bigint AS amount
		FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE NOT i.is_deleted AND o.status = 'COMPLETED' AND `+w+` GROUP BY 1`, args...).Scan(&byCat).Error; err != nil {
		return nil, err
	}
	cats, err := st.categories(ctx)
	if err != nil {
		return nil, err
	}

	total := revTotals{}
	for _, r := range byDate {
		total.add(r.OrderType, r.Count, r.Amount)
	}
	sum := total.sum()
	showTypes := typ == "ALL"

	// ---- tiêu đề + tóm tắt
	unit := "Toàn đơn vị"
	if loc != nil {
		unit = loc.Name
	}
	kind := map[string]string{"ALL": "Hàng tổng hợp và thực phẩm nấu chín", "TH": "Hàng tổng hợp", "TPC": "Thực phẩm nấu chín"}[typ]
	period := "Từ ngày " + DMY(from) + " đến ngày " + DMY(to)
	if until.Before(to) {
		period += " (số liệu đến hết ngày " + DMY(until) + ")"
	}
	summary := []Line{
		{Text: "Tổng doanh thu: " + Money(sum.Amount) + " đồng", Bold: true},
		{Text: "Bằng chữ: " + MoneyToWords(sum.Amount), Italic: true},
		{Text: fmt.Sprintf("Tổng số phiếu: %s phiếu", Money(sum.Count)) + typeBreakdown(total, showTypes)},
	}
	if sum.Count > 0 {
		summary = append(summary, Line{Text: "Bình quân 1 phiếu: " + Money(sum.Amount/sum.Count) + " đồng"})
	}
	summary = append(summary, Line{Text: fmt.Sprintf("Phiếu đã huỷ trong kỳ: %d phiếu (không tính vào doanh thu)", cancelled), Italic: true})

	blocks := []Block{
		adminHeader(cfg),
		placeDateLine(cfg, today),
		spacer(3),
		textBlock(center("BÁO CÁO DOANH THU BÁN HÀNG CĂN TIN", true, 14), center(periodName, true, 13),
			center(unit+" - "+kind, false, 0), Line{Text: period, Italic: true, Align: "center"}),
		spacer(2),
		textBlock(summary...),
		spacer(2),
	}

	// ---- I. theo thời gian
	section := 0
	heading := func(text string) Block {
		section++
		return textBlock(Line{Text: Roman(section) + ". " + text, Bold: true})
	}
	blocks = append(blocks, heading(map[string]string{PeriodMonth: "DOANH THU THEO NGÀY", PeriodQuarter: "DOANH THU THEO THÁNG",
		PeriodYear: "DOANH THU THEO THÁNG, QUÝ"}[req.Period]),
		revenueTimeTable(req.Period, from, until, byDate, showTypes, sum.Amount))

	// ---- II. theo đơn vị (khi xem toàn đơn vị)
	if req.LocationID == 0 {
		var byLoc []revByLocation
		if err := gdb.Raw(`SELECT o.location_id, o.order_type, count(*) AS count, sum(o.total_amount)::bigint AS amount
			FROM orders o WHERE o.status = 'COMPLETED' AND `+w+` GROUP BY 1, 2`, args...).Scan(&byLoc).Error; err != nil {
			return nil, err
		}
		var locs []locationFull
		if err := gdb.Raw(`SELECT id, code, name, type, is_active FROM locations WHERE NOT is_deleted`).Scan(&locs).Error; err != nil {
			return nil, err
		}
		blocks = append(blocks, spacer(2), heading("DOANH THU THEO CHI NHÁNH / TRUNG TÂM"),
			revenueLocationTable(locs, byLoc, showTypes, sum.Amount))
	}

	// ---- III. theo loại hàng
	blocks = append(blocks, spacer(2), heading("DOANH THU THEO LOẠI HÀNG"), revenueCategoryTable(cats, byCat))

	// ---- IV. chi tiết mặt hàng (tuỳ chọn)
	if req.Detail {
		var byProd []revByProduct
		if err := gdb.Raw(`SELECT i.product_id, max(i.category_id) AS category_id, max(i.product_name) AS product_name,
				max(i.small_unit_name) AS small_unit, max(i.large_unit_name) AS large_unit, max(i.conversion_rate) AS conversion_rate,
				sum(i.quantity)::bigint AS qty, sum(i.line_amount)::bigint AS amount
			FROM order_items i JOIN orders o ON o.id = i.order_id
			WHERE NOT i.is_deleted AND o.status = 'COMPLETED' AND `+w+` GROUP BY 1`, args...).Scan(&byProd).Error; err != nil {
			return nil, err
		}
		products, err := st.products(ctx, "")
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, spacer(2), heading("CHI TIẾT THEO MẶT HÀNG (xếp theo doanh thu giảm dần)"),
			revenueProductTable(cats, products, byProd))
	}

	blocks = append(blocks, spacer(4), signatures(signCols(cfg.Signers[SignRevenue], req.UserName), 22))
	title := "Báo cáo doanh thu " + strings.ToLower(periodName) + " " + unit
	return &Doc{Key: KeyRevenue, Title: title, Page: Page{Size: "A4"}, Blocks: blocks, PageNumbers: true}, nil
}

func typeBreakdown(t revTotals, show bool) string {
	if !show {
		return ""
	}
	g, c := t[order.TypeGeneral], t[order.TypeCookedFood]
	return fmt.Sprintf(" (hàng tổng hợp %s phiếu - %s đồng; thực phẩm nấu chín %s phiếu - %s đồng)",
		Money(g.Count), Money(g.Amount), Money(c.Count), Money(c.Amount))
}

// percent: "12,5%" (tỷ lệ trên tổng).
func percent(part, total int64) string {
	if total <= 0 || part <= 0 {
		return "-"
	}
	p := float64(part) * 100 / float64(total)
	return strings.Replace(strconv.FormatFloat(p, 'f', 1, 64), ".", ",", 1) + "%"
}

// countCell / amountCell: 0 in "-" cho dễ nhìn (Excel vẫn là số 0).
func countCell(v int64) Cell {
	if v == 0 {
		return Cell{Text: "-", Num: num(0), Align: "right"}
	}
	return Cell{Text: Money(v), Num: num(v), Align: "right"}
}

func amountCell(v int64, bold bool) Cell {
	c := countCell(v)
	c.Bold = bold
	return c
}

// revenueCols: cột số liệu (sau cột tên) tuỳ có tách loại phiếu hay không.
func revenueCols(showTypes bool) ([]Col, []string) {
	if showTypes {
		return []Col{{Width: 9, Align: "right"}, {Width: 15, Align: "right"}, {Width: 9, Align: "right"}, {Width: 15, Align: "right"},
				{Width: 9, Align: "right"}, {Width: 16, Align: "right"}, {Width: 9, Align: "right"}},
			[]string{"Phiếu TH", "Doanh thu TH", "Phiếu TPC", "Doanh thu TPC", "Tổng phiếu", "Tổng doanh thu", "Tỷ lệ"}
	}
	return []Col{{Width: 12, Align: "right"}, {Width: 22, Align: "right"}, {Width: 10, Align: "right"}},
		[]string{"Số phiếu", "Doanh thu (đồng)", "Tỷ lệ"}
}

func revenueCells(t revTotals, showTypes bool, grand int64, bold bool) []Cell {
	s := t.sum()
	if showTypes {
		g, c := t[order.TypeGeneral], t[order.TypeCookedFood]
		return []Cell{countCell(g.Count), amountCell(g.Amount, false), countCell(c.Count), amountCell(c.Amount, false),
			countCell(s.Count), amountCell(s.Amount, bold), {Text: percent(s.Amount, grand), Align: "right"}}
	}
	return []Cell{countCell(s.Count), amountCell(s.Amount, bold), {Text: percent(s.Amount, grand), Align: "right"}}
}

func withBold(cells []Cell) []Cell {
	for i := range cells {
		cells[i].Bold = true
	}
	return cells
}

// revenueTimeTable: tháng => từng ngày; quý => từng tháng; năm => từng tháng + cộng quý.
func revenueTimeTable(period string, from, until time.Time, rows []revByDate, showTypes bool, grand int64) Block {
	type bucket struct {
		label string
		start time.Time
		end   time.Time
	}
	var buckets []bucket
	if period == PeriodMonth {
		for d := from; !d.After(until); d = d.AddDate(0, 0, 1) {
			buckets = append(buckets, bucket{Weekday(d) + ", " + d.Format("02/01"), d, d})
		}
	} else {
		for m := from; !m.After(until); m = m.AddDate(0, 1, 0) {
			buckets = append(buckets, bucket{fmt.Sprintf("Tháng %02d/%d", int(m.Month()), m.Year()), m, m.AddDate(0, 1, -1)})
		}
	}
	values := make([]revTotals, len(buckets))
	for i := range values {
		values[i] = revTotals{}
	}
	all := revTotals{}
	for _, r := range rows {
		d := time.Date(r.OrderDate.Year(), r.OrderDate.Month(), r.OrderDate.Day(), 0, 0, 0, 0, time.UTC)
		for i, b := range buckets {
			if !d.Before(b.start) && !d.After(b.end) {
				values[i].add(r.OrderType, r.Count, r.Amount)
				break
			}
		}
		all.add(r.OrderType, r.Count, r.Amount)
	}
	cols, heads := revenueCols(showTypes)
	cols = append([]Col{{Width: 22}}, cols...)
	label := map[string]string{PeriodMonth: "Ngày"}[period]
	if label == "" {
		label = "Tháng"
	}
	var out []Row
	quarter := revTotals{}
	for i, b := range buckets {
		out = append(out, Row{Cells: append([]Cell{{Text: b.label}}, revenueCells(values[i], showTypes, grand, false)...)})
		if period == PeriodYear {
			for k, v := range values[i] {
				quarter.add(k, v.Count, v.Amount)
			}
			m := int(b.start.Month())
			if m%3 == 0 || i == len(buckets)-1 {
				q := (m-1)/3 + 1
				cells := revenueCells(quarter, showTypes, grand, true)
				out = append(out, Row{Kind: RowTotal, Cells: append([]Cell{{Text: "Cộng quý " + Roman(q), Bold: true, Italic: true}}, withBold(cells)...)})
				quarter = revTotals{}
			}
		}
	}
	out = append(out, Row{Kind: RowTotal, Cells: append([]Cell{{Text: "Tổng cộng", Bold: true, Align: "center"}},
		withBold(revenueCells(all, showTypes, grand, true))...)})
	fs := 11.0
	if showTypes {
		fs = 10
	}
	return Block{Type: BlockTable, Table: &Table{Cols: cols, Head: [][]Cell{headCells(append([]string{label}, heads...)...)}, Rows: out, FontSize: fs}}
}

func revenueLocationTable(locs []locationFull, rows []revByLocation, showTypes bool, grand int64) Block {
	values := map[int64]revTotals{}
	for _, r := range rows {
		if values[r.LocationID] == nil {
			values[r.LocationID] = revTotals{}
		}
		values[r.LocationID].add(r.OrderType, r.Count, r.Amount)
	}
	// đơn vị đang dùng, hoặc đã ẩn nhưng có số liệu trong kỳ; Trung tâm trước, rồi theo mã
	var list []locationFull
	for _, l := range locs {
		if l.IsActive || values[l.ID] != nil {
			list = append(list, l)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Type != list[j].Type {
			return list[i].Type == "CENTER"
		}
		return list[i].Code < list[j].Code
	})
	cols, heads := revenueCols(showTypes)
	cols = append([]Col{{Width: 6, Align: "center"}, {Width: 26}}, cols...)
	var out []Row
	all := revTotals{}
	for i, l := range list {
		v := values[l.ID]
		if v == nil {
			v = revTotals{}
		}
		for k, x := range v {
			all.add(k, x.Count, x.Amount)
		}
		out = append(out, Row{Cells: append([]Cell{{Text: strconv.Itoa(i + 1)}, {Text: l.Name}}, revenueCells(v, showTypes, grand, false)...)})
	}
	out = append(out, Row{Kind: RowTotal, Cells: append([]Cell{{Text: "Tổng cộng", Span: 2, Bold: true, Align: "center"}},
		withBold(revenueCells(all, showTypes, grand, true))...)})
	fs := 11.0
	if showTypes {
		fs = 10
	}
	return Block{Type: BlockTable, Table: &Table{Cols: cols, Head: [][]Cell{headCells(append([]string{"Stt", "Đơn vị"}, heads...)...)},
		Rows: out, FontSize: fs}}
}

// catGroupOrder: thứ tự nhóm loại hàng (như bảng giá).
func catGroupOrder(cats map[int64]categoryRow, ids []int64) {
	sort.Slice(ids, func(i, j int) bool {
		a, b := cats[ids[i]], cats[ids[j]]
		if a.SortOrder != b.SortOrder {
			return a.SortOrder < b.SortOrder
		}
		return a.Name < b.Name
	})
}

func catName(cats map[int64]categoryRow, id int64) string {
	if c, ok := cats[id]; ok {
		return c.Name
	}
	return "Khác"
}

func revenueCategoryTable(cats map[int64]categoryRow, rows []revByCategory) Block {
	var grand int64
	groups := map[int64][]revByCategory{}
	for _, r := range rows {
		g := priceGroup(cats, r.CategoryID)
		groups[g] = append(groups[g], r)
		grand += r.Amount
	}
	gids := make([]int64, 0, len(groups))
	for g := range groups {
		gids = append(gids, g)
	}
	catGroupOrder(cats, gids)
	var out []Row
	for i, g := range gids {
		list := groups[g]
		ids := make([]int64, len(list))
		byID := map[int64]revByCategory{}
		var sub, prods int64
		for k, r := range list {
			ids[k] = r.CategoryID
			byID[r.CategoryID] = r
			sub += r.Amount
			prods += r.Products
		}
		catGroupOrder(cats, ids)
		out = append(out, Row{Kind: RowGroup, Cells: []Cell{{Text: Roman(i+1) + ". " + catName(cats, g), Span: 2, Bold: true},
			{Text: Money(prods), Num: num(prods), Align: "right", Bold: true}, amountCell(sub, true),
			{Text: percent(sub, grand), Align: "right", Bold: true}}})
		if len(ids) == 1 && ids[0] == g {
			continue // nhóm không có loại con: dòng nhóm là đủ
		}
		for k, id := range ids {
			r := byID[id]
			out = append(out, Row{Cells: []Cell{{Text: strconv.Itoa(k + 1), Align: "center"}, {Text: catName(cats, id)},
				{Text: Money(r.Products), Num: num(r.Products), Align: "right"}, amountCell(r.Amount, false),
				{Text: percent(r.Amount, grand), Align: "right"}}})
		}
	}
	out = append(out, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 3, Bold: true, Align: "center"},
		amountCell(grand, true), {Text: percent(grand, grand), Align: "right", Bold: true}}})
	return Block{Type: BlockTable, Table: &Table{
		Cols: []Col{{Width: 7, Align: "center"}, {Width: 45}, {Width: 14, Align: "right"}, {Width: 20, Align: "right"}, {Width: 10, Align: "right"}},
		Head: [][]Cell{headCells("Stt", "Loại hàng", "Số mặt hàng đã bán", "Doanh thu (đồng)", "Tỷ lệ")},
		Rows: out, FontSize: 11,
	}}
}

func revenueProductTable(cats map[int64]categoryRow, products map[int64]productRow, rows []revByProduct) Block {
	groups := map[int64][]revByProduct{}
	var grand int64
	for _, r := range rows {
		if p, ok := products[r.ProductID]; ok { // tên / quy cách hiện hành, loại hàng hiện hành
			r.ProductName, r.SmallUnit, r.LargeUnit, r.ConversionRate, r.CategoryID = p.Name, p.SmallUnit, p.LargeUnit, p.ConversionRate, p.CategoryID
		}
		g := priceGroup(cats, r.CategoryID)
		groups[g] = append(groups[g], r)
		grand += r.Amount
	}
	gids := make([]int64, 0, len(groups))
	for g := range groups {
		gids = append(gids, g)
	}
	catGroupOrder(cats, gids)
	var out []Row
	for i, g := range gids {
		list := groups[g]
		sort.Slice(list, func(a, b int) bool {
			if list[a].Amount != list[b].Amount {
				return list[a].Amount > list[b].Amount
			}
			return list[a].ProductName < list[b].ProductName
		})
		var sub int64
		for _, r := range list {
			sub += r.Amount
		}
		out = append(out, Row{Kind: RowGroup, Cells: []Cell{{Text: Roman(i+1) + ". " + catName(cats, g), Span: 5, Bold: true},
			amountCell(sub, true), {Text: percent(sub, grand), Align: "right", Bold: true}}})
		for k, r := range list {
			out = append(out, Row{Cells: []Cell{{Text: strconv.Itoa(k + 1), Align: "center"}, {Text: r.ProductName},
				{Text: Capitalize(r.SmallUnit), Align: "center"}, qtyCell(r.Qty),
				{Text: Quantity(r.Qty, r.SmallUnit, r.LargeUnit, r.ConversionRate), Align: "center"},
				amountCell(r.Amount, false), {Text: percent(r.Amount, grand), Align: "right"}}})
		}
	}
	out = append(out, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 5, Bold: true, Align: "center"},
		amountCell(grand, true), {Text: percent(grand, grand), Align: "right", Bold: true}}})
	return Block{Type: BlockTable, Table: &Table{
		Cols: []Col{{Width: 7, Align: "center"}, {Width: 38}, {Width: 10, Align: "center"}, {Width: 11, Align: "right"},
			{Width: 18, Align: "center"}, {Width: 17, Align: "right"}, {Width: 9, Align: "right"}},
		Head: [][]Cell{headCells("Stt", "Tên hàng", "ĐVT", "Số lượng", "Quy đổi", "Doanh thu", "Tỷ lệ")},
		Rows: out, FontSize: 10,
	}}
}

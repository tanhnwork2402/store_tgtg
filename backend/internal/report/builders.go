package report

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/order"
)

// Mã báo cáo (đường dẫn /api/reports/{key}).
const (
	KeyGoodsSummary     = "goods-summary"     // mẫu 1, 2
	KeyPriceList        = "price-list"        // mẫu 3
	KeyPurchaseProposal = "purchase-proposal" // mẫu 4
	KeyDeliveryList     = "delivery-list"     // mẫu 6, 7, 9, 10
	KeyCookedStats      = "cooked-stats"      // mẫu 11
)

// Request: tham số 1 lần xuất báo cáo (đọc từ query string).
type Request struct {
	From, To   time.Time // ngày mua (giờ VN), From <= To
	LocationID int64     // 0 = tất cả đơn vị
	Type       string    // TH | TPC | ALL (tuỳ báo cáo)
	Date       time.Time // ngày lập (bảng giá)
	HideZero   bool      // ẩn hàng không bán (mẫu 1, 2 và 11)
	UserName   string    // người đang xuất (tự điền chỗ ký "Người lập")

	// Báo cáo doanh thu
	Period               string // month | quarter | year
	Year, Month, Quarter int
	Detail               bool // kèm chi tiết theo mặt hàng
}

const maxRangeDays = 366

// Service dựng Doc cho từng báo cáo / phiếu.
type Service struct {
	db     *gorm.DB
	orders *order.Service
	now    func() time.Time
}

func NewService(gdb *gorm.DB) *Service {
	return &Service{db: gdb, orders: order.NewService(gdb), now: time.Now}
}

func (s *Service) store() store { return store{db: s.db} }

// Build dựng báo cáo theo mã.
func (s *Service) Build(ctx context.Context, key string, req Request) (*Doc, error) {
	cfg, err := LoadConfig(ctx, s.db)
	if err != nil {
		return nil, err
	}
	switch key {
	case KeyGoodsSummary:
		return s.goodsSummary(ctx, cfg, req)
	case KeyPriceList:
		return s.priceList(ctx, cfg, req)
	case KeyPurchaseProposal:
		return s.purchaseProposal(ctx, cfg, req)
	case KeyDeliveryList:
		return s.deliveryList(ctx, cfg, req)
	case KeyCookedStats:
		return s.cookedStats(ctx, cfg, req)
	case KeyRevenue:
		return s.revenue(ctx, cfg, req)
	}
	return nil, apperr.NotFound("REPORT_NOT_FOUND", "Không có báo cáo này")
}

// ParseRequest đọc và kiểm tra tham số chung. Ngày bỏ trống = hôm nay (giờ VN).
func ParseRequest(get func(string) string, now time.Time) (Request, error) {
	f := apperr.Fields{}
	today := order.Today(now).Time
	day := func(field string) time.Time {
		v := strings.TrimSpace(get(field))
		if v == "" {
			return today
		}
		d, err := order.ParseDate(v)
		if err != nil {
			f[field] = "Ngày không hợp lệ"
			return today
		}
		return d.Time
	}
	req := Request{From: day("from"), To: day("to"), Date: day("date")}
	f.Check(req.From.After(req.To), "to", "Đến ngày phải sau hoặc bằng từ ngày")
	f.Check(req.To.Sub(req.From) > maxRangeDays*24*time.Hour, "to", "Khoảng ngày tối đa 1 năm")
	if v := strings.TrimSpace(get("location_id")); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		f.Check(err != nil || id < 0, "location_id", "Đơn vị không hợp lệ")
		req.LocationID = id
	}
	req.Type = strings.ToUpper(strings.TrimSpace(get("type")))
	f.Check(req.Type != "" && req.Type != "TH" && req.Type != "TPC" && req.Type != "ALL", "type", "Loại phiếu không hợp lệ")
	req.HideZero = get("hide_zero") == "1" || get("hide_zero") == "true"
	req.Detail = get("detail") == "1" || get("detail") == "true"
	parsePeriod(get, today, &req, f)
	return req, f.Err()
}

func orderTypeOf(t string) string {
	if t == "TPC" {
		return order.TypeCookedFood
	}
	return order.TypeGeneral
}

// --- phần đầu dùng chung ---

// adminHeader: văn bản hành chính (mẫu 3, 4, 11): cơ quan bên trái, quốc hiệu bên phải.
func adminHeader(cfg Config) Block {
	return Block{Type: BlockHeader, Header: &Header{
		Left:      nonEmpty(Line{Text: cfg.Agency, Align: "center"}, Line{Text: cfg.Unit, Bold: true, Align: "center"}),
		Right:     nationalMotto(),
		RuleLeft:  true,
		RuleRight: true,
	}}
}

// teamHeader: bảng kê giao hàng phiếu (mẫu 6, 7, 9, 10): đơn vị + đội bên trái.
func teamHeader(cfg Config) Block {
	return Block{Type: BlockHeader, Header: &Header{
		Left:      nonEmpty(Line{Text: cfg.Unit, Align: "center"}, Line{Text: cfg.Team, Bold: true, Align: "center"}),
		Right:     nationalMotto(),
		RuleLeft:  true,
		RuleRight: true,
	}}
}

func nationalMotto() []Line {
	return []Line{
		{Text: "CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM", Bold: true, Align: "center"},
		{Text: "Độc lập - Tự do - Hạnh phúc", Bold: true, Align: "center"},
	}
}

func nonEmpty(lines ...Line) []Line {
	out := []Line{}
	for _, l := range lines {
		if strings.TrimSpace(l.Text) != "" {
			out = append(out, l)
		}
	}
	return out
}

func placeDateLine(cfg Config, d time.Time) Block {
	return textBlock(Line{Text: PlaceDate(cfg.Place, d), Italic: true, Align: "right"})
}

func words(amount int64) Block {
	return textBlock(Line{Text: "Bằng chữ: " + MoneyToWords(amount), Italic: true})
}

func signatures(cols []SignCol, gap float64) Block {
	return Block{Type: BlockSignatures, Signatures: &Signatures{Cols: cols, Gap: gap}}
}

func headCells(texts ...string) []Cell {
	out := make([]Cell, len(texts))
	for i, t := range texts {
		out[i] = Cell{Text: t, Align: "center", Bold: true}
	}
	return out
}

func moneyCell(v int64) Cell { return Cell{Text: Money(v), Num: num(v), Align: "right"} }

func qtyCell(v int64) Cell { return Cell{Text: Money(v), Num: num(v), Align: "right"} }

func (s *Service) locationTitle(ctx context.Context, id int64) (*locationRow, error) {
	if id == 0 {
		return nil, nil
	}
	return s.store().location(ctx, id)
}

// --- gom số liệu bán theo nhà cung cấp (mẫu 1, 2, 4, 11) ---

// saleLine: 1 dòng (nơi mua, mặt hàng, đơn giá) đã gom.
type saleLine struct {
	SupplierID int64
	Product    productRow
	UnitPrice  int64
	Qty        int64
	Amount     int64
}

// groupedSales: dòng bán gom theo nơi mua trên phiếu; byPrice=false thì cộng mọi mức giá vào 1 dòng.
// withZero: thêm hàng đang dùng mà không bán (xếp vào nơi mua mặc định, giá hiện hành).
func groupedSales(sales []saleRow, products map[int64]productRow, byPrice, withZero bool) map[int64][]saleLine {
	type key struct {
		sup, prod, price int64
	}
	acc := map[key]*saleLine{}
	sold := map[int64]bool{}
	for _, r := range sales {
		p, ok := products[r.ProductID]
		if !ok { // hàng đã xoá: dựng lại từ bản chụp trên phiếu
			p = productRow{ID: r.ProductID, Name: r.ProductName, SmallUnit: r.SmallUnit, LargeUnit: r.LargeUnit,
				ConversionRate: r.ConversionRate, SortOrder: 1 << 30}
		}
		k := key{idOf(r.SupplierID), r.ProductID, 0}
		if byPrice {
			k.price = r.UnitPrice
		}
		l := acc[k]
		if l == nil {
			l = &saleLine{SupplierID: k.sup, Product: p, UnitPrice: r.UnitPrice}
			acc[k] = l
		}
		l.Qty += r.Qty
		l.Amount += r.Amount
		sold[r.ProductID] = true
	}
	out := map[int64][]saleLine{}
	for _, l := range acc {
		out[l.SupplierID] = append(out[l.SupplierID], *l)
	}
	if withZero {
		for _, p := range products {
			if p.IsActive && !sold[p.ID] {
				sup := idOf(p.DefaultSupplierID)
				out[sup] = append(out[sup], saleLine{SupplierID: sup, Product: p, UnitPrice: p.UnitPrice})
			}
		}
	}
	for sup := range out {
		lines := out[sup]
		sort.Slice(lines, func(i, j int) bool {
			if lines[i].Product.ID != lines[j].Product.ID {
				return productLess(lines[i].Product, lines[j].Product)
			}
			return lines[i].UnitPrice < lines[j].UnitPrice
		})
	}
	return out
}

func supplierLabel(sup map[int64]supplierRow, id int64, fallback string) string {
	if id == 0 {
		return "Chưa rõ nơi mua"
	}
	if s, ok := sup[id]; ok {
		return s.Label()
	}
	if fallback != "" {
		return fallback
	}
	return "Nhà cung cấp #" + strconv.FormatInt(id, 10)
}

func groupIDs(sup map[int64]supplierRow, groups map[int64][]saleLine) []int64 {
	ids := map[int64]bool{}
	for id := range groups {
		ids[id] = true
	}
	return sortedSupplierIDs(sup, ids)
}

// --- Mẫu 1, 2: bảng kê hàng hoá căn tin (chia 2 cột kiểu báo) ---

func (s *Service) goodsSummary(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	st := s.store()
	loc, err := s.locationTitle(ctx, req.LocationID)
	if err != nil {
		return nil, err
	}
	f := Filter{From: req.From, To: req.To, LocationID: req.LocationID, OrderType: order.TypeGeneral}
	sales, err := st.sales(ctx, f)
	if err != nil {
		return nil, err
	}
	products, err := st.products(ctx, order.TypeGeneral)
	if err != nil {
		return nil, err
	}
	sup, err := st.suppliers(ctx)
	if err != nil {
		return nil, err
	}
	groups := groupedSales(sales, products, false, !req.HideZero)

	// danh sách phẳng: dòng tiêu đề NCC + dòng hàng, rồi chia đôi
	var entries [][]Cell
	for _, id := range groupIDs(sup, groups) {
		entries = append(entries, []Cell{{Text: supplierLabel(sup, id, ""), Span: 3, Bold: true}})
		for _, l := range groups[id] {
			small := Cell{Text: "-", Align: "center"}
			if l.Qty > 0 {
				small = Cell{Text: Money(l.Qty), Num: num(l.Qty), Align: "center"}
			}
			p := l.Product
			entries = append(entries, []Cell{{Text: p.Name}, small,
				{Text: Quantity(l.Qty, p.SmallUnit, p.LargeUnit, p.ConversionRate), Align: "center"}})
		}
	}
	rows := pairColumns(splitColumns(entries))

	title := "PHIẾU TỔNG HỢP HÀNG HÓA CĂN TIN"
	if loc != nil {
		title = "BẢNG KÊ HÀNG HÓA CĂN TIN (" + loc.Name + ")"
	}
	return &Doc{
		Key:   KeyGoodsSummary,
		Title: fileTitle(title, req),
		Page:  Page{Size: "A4"},
		Blocks: []Block{
			textBlock(center(title, true, 14), Line{Text: "(" + PeriodText(req.From, req.To) + ")", Italic: true, Align: "center"}),
			spacer(2),
			{Type: BlockTable, Table: &Table{
				Cols: []Col{{Width: 30}, {Width: 10, Align: "center"}, {Width: 18, Align: "center"},
					{Width: 30}, {Width: 10, Align: "center"}, {Width: 18, Align: "center"}},
				Head:     [][]Cell{headCells("LOẠI HÀNG", "SỐ LƯỢNG", "QUY ĐỔI", "LOẠI HÀNG", "SỐ LƯỢNG", "QUY ĐỔI")},
				Rows:     rows,
				FontSize: 10,
			}},
		},
		PageNumbers: true,
	}, nil
}

// pairColumns ghép 2 cột (mỗi ô gồm 3 cột con) thành các dòng bảng. Chạy tới hết cột DÀI HƠN
// (cột phải có thể dài hơn khi dòng tiêu đề NCC bị đẩy sang phải), cột ngắn hơn để trống.
func pairColumns(left, right [][]Cell) []Row {
	n := max(len(left), len(right))
	rows := make([]Row, 0, n)
	side := func(col [][]Cell, i int) []Cell {
		if i < len(col) {
			return col[i]
		}
		return []Cell{{}, {}, {}}
	}
	for i := 0; i < n; i++ {
		cells := append(append([]Cell{}, side(left, i)...), side(right, i)...)
		rows = append(rows, Row{Cells: cells})
	}
	return rows
}

// splitColumns chia danh sách thành 2 nửa (thường trái nhiều hơn hoặc bằng phải);
// không để dòng tiêu đề NCC nằm cuối cột trái (tách khỏi hàng của nó).
func splitColumns(entries [][]Cell) (left, right [][]Cell) {
	n := (len(entries) + 1) / 2
	for n > 0 && n < len(entries) && len(entries[n-1]) == 1 {
		n--
	}
	return entries[:n], entries[n:]
}

// --- Mẫu 3: bảng niêm yết giá ---

func (s *Service) priceList(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	st := s.store()
	typ := req.Type
	if typ == "" {
		typ = "TH"
	}
	ot := ""
	if typ != "ALL" {
		ot = orderTypeOf(typ)
	}
	products, err := st.products(ctx, ot)
	if err != nil {
		return nil, err
	}
	cats, err := st.categories(ctx)
	if err != nil {
		return nil, err
	}
	// giá tại cuối ngày lập (giờ VN)
	at := time.Date(req.Date.Year(), req.Date.Month(), req.Date.Day(), 0, 0, 0, 0, order.VietnamZone).AddDate(0, 0, 1)
	prices, err := st.pricesAt(ctx, at)
	if err != nil {
		return nil, err
	}
	groups := map[int64][]productRow{}
	for _, p := range products {
		if !p.IsActive || !p.CreatedAt.Before(at) {
			continue
		}
		if v, ok := prices[p.ID]; ok {
			p.UnitPrice = v
		}
		g := priceGroup(cats, p.CategoryID)
		groups[g] = append(groups[g], p)
	}
	gids := make([]int64, 0, len(groups))
	for id := range groups {
		gids = append(gids, id)
	}
	sort.Slice(gids, func(i, j int) bool {
		a, b := cats[gids[i]], cats[gids[j]]
		if a.SortOrder != b.SortOrder {
			return a.SortOrder < b.SortOrder
		}
		return a.Name < b.Name
	})
	var rows []Row
	for i, g := range gids {
		name := cats[g].Name
		if name == "" {
			name = "Khác"
		}
		rows = append(rows, Row{Kind: RowGroup, Cells: []Cell{{Text: Roman(i+1) + ". " + name, Span: 4, Bold: true}}})
		list := groups[g]
		sort.Slice(list, func(a, b int) bool { return productLess(list[a], list[b]) })
		for n, p := range list {
			rows = append(rows, Row{Cells: []Cell{{Text: strconv.Itoa(n + 1), Align: "center"}, {Text: p.Name},
				{Text: Capitalize(p.SmallUnit), Align: "center"}, moneyCell(p.UnitPrice)}})
		}
	}
	what := "HÀNG HÓA CĂN TIN"
	if typ == "TPC" {
		what = "THỰC PHẨM NẤU CHÍN"
	}
	title := fmt.Sprintf("BẢNG NIÊM YẾT GIÁ BÁN %s THÁNG %02d.%d", what, int(req.Date.Month()), req.Date.Year())
	return &Doc{
		Key:   KeyPriceList,
		Title: title,
		Page:  Page{Size: "A4"},
		Blocks: []Block{
			adminHeader(cfg),
			placeDateLine(cfg, req.Date),
			spacer(3),
			textBlock(center(title, true, 14)),
			spacer(3),
			{Type: BlockTable, Table: &Table{
				Cols: []Col{{Width: 10, Align: "center"}, {Width: 55}, {Width: 18, Align: "center"}, {Width: 20, Align: "right"}},
				Head: [][]Cell{headCells("Stt", "Tên hàng", "Đơn vị tính", "Giá bán (đồng)")},
				Rows: rows,
			}},
			spacer(4),
			signatures(signCols(cfg.Signers[SignPriceList], req.UserName), 22),
		},
		PageNumbers: true,
	}, nil
}

// priceGroup: nhóm in trên bảng giá. Hàng tổng hợp nhóm theo loại cấp 2 (Sinh hoạt / Thực phẩm);
// thực phẩm chín và loại gốc không có con nhóm theo loại gốc.
func priceGroup(cats map[int64]categoryRow, id int64) int64 {
	path := []int64{}
	for cur, guard := id, 0; guard < 20; guard++ {
		c, ok := cats[cur]
		if !ok {
			break
		}
		path = append(path, cur)
		if c.ParentID == nil {
			break
		}
		cur = *c.ParentID
	}
	if len(path) == 0 {
		return id
	}
	root := path[len(path)-1]
	if cats[root].OrderType == order.TypeCookedFood || len(path) == 1 {
		return root
	}
	return path[len(path)-2]
}

// --- Mẫu 4: báo cáo đề xuất mua hàng hộ ---

func (s *Service) purchaseProposal(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	st := s.store()
	loc, err := s.locationTitle(ctx, req.LocationID)
	if err != nil {
		return nil, err
	}
	sales, err := st.sales(ctx, Filter{From: req.From, To: req.To, LocationID: req.LocationID, OrderType: order.TypeGeneral})
	if err != nil {
		return nil, err
	}
	products, err := st.products(ctx, order.TypeGeneral)
	if err != nil {
		return nil, err
	}
	sup, err := st.suppliers(ctx)
	if err != nil {
		return nil, err
	}
	groups := groupedSales(sales, products, true, true)
	var rows []Row
	var total int64
	n := 0
	for _, id := range groupIDs(sup, groups) {
		for _, l := range groups[id] {
			n++
			p := l.Product
			conv := ""
			if l.Qty > 0 {
				conv = Quantity(l.Qty, p.SmallUnit, p.LargeUnit, p.ConversionRate)
			}
			rows = append(rows, Row{Cells: []Cell{{Text: strconv.Itoa(n), Align: "center"}, {Text: p.Name},
				{Text: Capitalize(p.SmallUnit), Align: "center"}, qtyCell(l.Qty), {Text: conv, Align: "center"},
				moneyCell(l.UnitPrice), moneyCell(l.Amount)}})
			total += l.Amount
		}
	}
	rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 6, Bold: true, Align: "center"},
		{Text: Money(total), Num: num(total), Align: "right", Bold: true}}})
	unit := "Toàn đơn vị"
	if loc != nil {
		unit = loc.Name
	}
	sign := signCols(cfg.Signers[SignPurchase], req.UserName)
	blocks := []Block{
		adminHeader(cfg),
		placeDateLine(cfg, s.today()),
		spacer(3),
		textBlock(center("BÁO CÁO ĐỀ XUẤT MUA HÀNG HỘ", true, 14), center(unit, true, 13),
			Line{Text: "(Tổng hợp theo số lượng bán hàng phiếu tại căn tin)", Italic: true, Align: "center"},
			center(PeriodText(req.From, req.To), false, 0)),
		spacer(2),
		{Type: BlockTable, Table: &Table{
			Cols: []Col{{Width: 8, Align: "center"}, {Width: 40}, {Width: 11, Align: "center"}, {Width: 10, Align: "right"},
				{Width: 20, Align: "center"}, {Width: 14, Align: "right"}, {Width: 17, Align: "right"}},
			Head:     [][]Cell{headCells("Stt", "Tên hàng", "ĐVT", "Số", "Quy đổi", "Giá mua", "Thành tiền")},
			Rows:     rows,
			FontSize: 11,
		}},
		words(total),
		spacer(3),
	}
	if len(sign) >= 3 {
		blocks = append(blocks, signatures(sign[:2], 20), signatures(sign[2:], 20))
	} else {
		blocks = append(blocks, signatures(sign, 20))
	}
	return &Doc{Key: KeyPurchaseProposal, Title: fileTitle("Báo cáo đề xuất mua hàng hộ "+unit, req),
		Page: Page{Size: "A4"}, Blocks: blocks, PageNumbers: true}, nil
}

// --- Mẫu 6, 7, 9, 10: bảng kê giao hàng phiếu ---

func (s *Service) deliveryList(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	f := apperr.Fields{}
	f.Check(req.LocationID == 0, "location_id", "Chọn chi nhánh / trung tâm")
	f.Check(req.Type != "TH" && req.Type != "TPC", "type", "Chọn loại phiếu")
	if err := f.Err(); err != nil {
		return nil, err
	}
	st := s.store()
	loc, err := st.location(ctx, req.LocationID)
	if err != nil {
		return nil, err
	}
	list, err := st.deliveries(ctx, Filter{From: req.From, To: req.To, LocationID: req.LocationID, OrderType: orderTypeOf(req.Type)})
	if err != nil {
		return nil, err
	}
	isCenter := loc.Type == "CENTER"
	multiDay := !req.From.Equal(req.To)

	cols := []Col{{Width: 8, Align: "center"}, {Width: 44}, {Width: 14, Align: "center"}}
	head := []string{"Stt", "Họ tên người nhận quà", "Năm sinh"}
	if isCenter {
		cols = append(cols, Col{Width: 10, Align: "center"})
		head = append(head, "Khu")
	}
	if multiDay {
		cols = append(cols, Col{Width: 14, Align: "center"})
		head = append(head, "Ngày mua")
	}
	cols = append(cols, Col{Width: 30, Align: "center"}, Col{Width: 16, Align: "right"})
	head = append(head, "Số phiếu", "Số tiền")

	var rows []Row
	var total int64
	for i, d := range list {
		birth := ""
		if d.BirthYear != nil {
			birth = strconv.Itoa(*d.BirthYear)
		} else if d.BirthDate != nil {
			birth = strconv.Itoa(d.BirthDate.Year())
		}
		cells := []Cell{{Text: strconv.Itoa(i + 1)}, {Text: d.DetaineeName}, {Text: birth}}
		if isCenter {
			cells = append(cells, Cell{Text: d.Zone}) // phiếu TH không có khu: để trống, cán bộ điền tay
		}
		if multiDay {
			cells = append(cells, Cell{Text: DMY(d.OrderDate)})
		}
		cells = append(cells, Cell{Text: d.OrderNo}, moneyCell(d.TotalAmount))
		rows = append(rows, Row{Cells: cells})
		total += d.TotalAmount
	}
	rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: len(cols) - 1, Bold: true, Align: "center"},
		{Text: Money(total), Num: num(total), Align: "right", Bold: true}}})

	kind := "hàng hóa tổng hợp"
	if req.Type == "TPC" {
		kind = "thực phẩm nấu chín"
	}
	title := "BẢNG KÊ GIAO HÀNG PHIẾU (" + kind + "), " + loc.Name
	dateText := "Ngày mua hàng: " + Weekday(req.From) + ", " + LongDate(req.From)
	if multiDay {
		dateText = "Ngày mua hàng: từ ngày " + DMY(req.From) + " đến ngày " + DMY(req.To)
	}
	blocks := []Block{
		teamHeader(cfg),
		spacer(4),
		textBlock(center(title, true, 13), Line{Text: dateText, Italic: true, Align: "center"}),
		spacer(2),
		{Type: BlockTable, Table: &Table{Cols: cols, Head: [][]Cell{headCells(head...)}, Rows: rows, FontSize: 11}},
		spacer(3),
	}
	count := strconv.Itoa(len(list))
	if isCenter {
		signers := signCols(cfg.Signers[SignDeliveryCenter], req.UserName)
		zoneRows := make([]Row, 0, len(cfg.Zones))
		for _, z := range cfg.Zones {
			zoneRows = append(zoneRows, Row{Cells: []Cell{{Text: z, Align: "center"}, {Text: "........ phiếu", Align: "center"}, {}}})
		}
		left := []Block{}
		if len(zoneRows) > 0 {
			left = append(left, Block{Type: BlockTable, Table: &Table{
				Cols: []Col{{Width: 10, Align: "center"}, {Width: 18, Align: "center"}, {Width: 14}},
				Head: [][]Cell{headCells("Khu", "Số lượng", "")}, Rows: zoneRows, FontSize: 10,
			}})
		}
		left = append(left, textBlock(Line{Text: "Tổng cộng: ........ phiếu", Bold: true}))
		right := []Block{
			textBlock(Line{Text: "Căn tin giao " + count + " Phiếu cho người phục vụ giam, giữ, bao gồm: Phiếu + Quà."},
				Line{Text: "Ngày nhận ......./......./" + strconv.Itoa(req.To.Year()), Align: "center"}),
		}
		if len(signers) > 0 {
			right = append(right, signatures(signers[:1], 22))
		}
		blocks = append(blocks, Block{Type: BlockSplit, Split: []SplitPart{{Width: 0.45, Blocks: left}, {Width: 0.55, Blocks: right}}})
		if len(signers) > 1 {
			blocks = append(blocks, spacer(3), signatures(append([]SignCol{{}}, signers[1:]...), 22))
		}
	} else {
		signers := signCols(cfg.Signers[SignDeliveryBranch], req.UserName)
		blocks = append(blocks, textBlock(Line{Text: "Căn tin đã giao tổng cộng: " + count + " Phiếu (gồm phiếu + quà)"}))
		if len(signers) > 0 {
			blocks = append(blocks, spacer(2), signatures(append([]SignCol{{}}, signers...), 22))
		}
	}
	return &Doc{Key: KeyDeliveryList, Title: fileTitle("Bảng kê giao hàng phiếu "+req.Type+" "+loc.Name, req),
		Page: Page{Size: "A4"}, Blocks: blocks, PageNumbers: true}, nil
}

// --- Mẫu 11: thống kê thực phẩm nấu chín đã bán ---

func (s *Service) cookedStats(ctx context.Context, cfg Config, req Request) (*Doc, error) {
	st := s.store()
	loc, err := s.locationTitle(ctx, req.LocationID)
	if err != nil {
		return nil, err
	}
	f := Filter{From: req.From, To: req.To, LocationID: req.LocationID, OrderType: order.TypeCookedFood}
	sales, err := st.sales(ctx, f)
	if err != nil {
		return nil, err
	}
	count, err := st.countOrders(ctx, f)
	if err != nil {
		return nil, err
	}
	products, err := st.products(ctx, order.TypeCookedFood)
	if err != nil {
		return nil, err
	}
	sup, err := st.suppliers(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{} // tên quán trên phiếu (khi quán đã bị xoá khỏi danh mục)
	for _, r := range sales {
		if r.SupplierName != nil {
			names[idOf(r.SupplierID)] = *r.SupplierName
		}
	}
	groups := groupedSales(sales, products, true, !req.HideZero)
	var rows []Row
	var total int64
	n := 0
	for _, id := range groupIDs(sup, groups) {
		rows = append(rows, Row{Kind: RowGroup, Cells: []Cell{{Text: supplierLabel(sup, id, names[id]), Span: 7, Bold: true}}})
		var sub int64
		for _, l := range groups[id] {
			n++
			p := l.Product
			conv := ""
			if l.Qty > 0 {
				conv = Quantity(l.Qty, p.SmallUnit, p.LargeUnit, p.ConversionRate)
			}
			rows = append(rows, Row{Cells: []Cell{{Text: strconv.Itoa(n), Align: "center"}, {Text: p.Name},
				{Text: Capitalize(p.SmallUnit), Align: "center"}, qtyCell(l.Qty), {Text: conv, Align: "center"},
				moneyCell(l.UnitPrice), moneyCell(l.Amount)}})
			sub += l.Amount
		}
		rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Cộng", Span: 6, Italic: true, Align: "right"},
			{Text: Money(sub), Num: num(sub), Align: "right", Italic: true}}})
		total += sub
	}
	rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 6, Bold: true, Align: "center"},
		{Text: Money(total), Num: num(total), Align: "right", Bold: true}}})
	unit := "Toàn đơn vị"
	if loc != nil {
		unit = loc.Name
	}
	return &Doc{
		Key:   KeyCookedStats,
		Title: fileTitle("Thống kê thực phẩm nấu chín "+unit, req),
		Page:  Page{Size: "A4"},
		Blocks: []Block{
			adminHeader(cfg),
			placeDateLine(cfg, s.today()),
			spacer(3),
			textBlock(center("BẢNG THỐNG KÊ HÀNG THỰC PHẨM NẤU CHÍN ĐÃ BÁN", true, 14), center(unit, true, 13),
				Line{Text: PeriodText(req.From, req.To), Italic: true, Align: "center"}),
			spacer(2),
			{Type: BlockTable, Table: &Table{
				Cols: []Col{{Width: 8, Align: "center"}, {Width: 40}, {Width: 11, Align: "center"}, {Width: 11, Align: "right"},
					{Width: 18, Align: "center"}, {Width: 14, Align: "right"}, {Width: 17, Align: "right"}},
				Head:     [][]Cell{headCells("Stt", "Tên món", "ĐVT", "Số lượng", "Quy đổi", "Đơn giá", "Thành tiền")},
				Rows:     rows,
				FontSize: 11,
			}},
			words(total),
			textBlock(Line{Text: "Tổng số phiếu: " + strconv.FormatInt(count, 10) + " phiếu"}),
			spacer(3),
			signatures(signCols(cfg.Signers[SignCookedStats], req.UserName), 22),
		},
		PageNumbers: true,
	}, nil
}

func (s *Service) today() time.Time { return order.Today(s.now()).Time }

// fileTitle: tên file tải về, kèm khoảng ngày.
func fileTitle(name string, req Request) string {
	if req.From.Equal(req.To) {
		return name + " " + req.From.Format("02-01-2006")
	}
	return name + " " + req.From.Format("02-01-2006") + " đến " + req.To.Format("02-01-2006")
}

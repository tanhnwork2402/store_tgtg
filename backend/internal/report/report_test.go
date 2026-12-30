package report

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tgtg-sales/internal/order"
)

func d(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func TestMoneyToWords(t *testing.T) {
	cases := map[int64]string{
		0:          "Không đồng",
		1800000:    "Một triệu tám trăm nghìn đồng",
		14462000:   "Mười bốn triệu bốn trăm sáu mươi hai nghìn đồng",
		105000:     "Một trăm lẻ năm nghìn đồng",
		21000:      "Hai mươi mốt nghìn đồng",
		1000000000: "Một tỷ đồng",
	}
	for in, want := range cases {
		if got := MoneyToWords(in); got != want {
			t.Errorf("MoneyToWords(%d) = %q, muốn %q", in, got, want)
		}
	}
	if Money(1800000) != "1.800.000" || Money(0) != "0" || Money(999) != "999" {
		t.Fatal("Money định dạng sai")
	}
}

func TestQuantity(t *testing.T) {
	thung := "Thùng"
	cases := []struct {
		qty  int64
		big  *string
		rate int
		want string
	}{
		{230, &thung, 30, "7 thùng 20 gói"},
		{30, &thung, 30, "1 thùng"},
		{17, &thung, 30, "17 gói"},
		{5, nil, 1, "5 gói"},
		{0, &thung, 30, "-"},
	}
	for _, c := range cases {
		if got := Quantity(c.qty, "Gói", c.big, c.rate); got != c.want {
			t.Errorf("Quantity(%d) = %q, muốn %q", c.qty, got, c.want)
		}
	}
}

func TestPeriodText(t *testing.T) {
	if got := PeriodText(d("2026-12-01"), d("2026-12-01")); got != "Thứ 3, ngày 01/12/2026" {
		t.Fatalf("1 ngày: %q", got)
	}
	if got := PeriodText(d("2026-12-01"), d("2026-12-08")); got != "Từ ngày 01/12/2026 đến ngày 08/12/2026" {
		t.Fatalf("khoảng ngày: %q", got)
	}
	if got := PlaceDate("Đồng Tháp", d("2026-05-26")); got != "Đồng Tháp, ngày 26 tháng 05 năm 2026" {
		t.Fatalf("địa danh ngày: %q", got)
	}
	if Roman(4) != "IV" || Roman(9) != "IX" || Roman(12) != "XII" {
		t.Fatal("Roman sai")
	}
}

func TestParseRequest(t *testing.T) {
	now := time.Date(2026, 12, 27, 20, 0, 0, 0, time.UTC) // 28/12 giờ VN
	q := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	r, err := ParseRequest(q(nil), now)
	if err != nil || r.From.Format(time.DateOnly) != "2026-12-28" || !r.From.Equal(r.To) {
		t.Fatalf("mặc định phải là hôm nay giờ VN: %v %v", r, err)
	}
	if _, err := ParseRequest(q(map[string]string{"from": "2026-12-10", "to": "2026-12-01"}), now); err == nil {
		t.Fatal("từ ngày sau đến ngày phải lỗi")
	}
	if _, err := ParseRequest(q(map[string]string{"from": "2025-01-01", "to": "2026-12-01"}), now); err == nil {
		t.Fatal("quá 1 năm phải lỗi")
	}
	if _, err := ParseRequest(q(map[string]string{"type": "XYZ"}), now); err == nil {
		t.Fatal("loại lạ phải lỗi")
	}
}

func TestSplitColumns(t *testing.T) {
	h := []Cell{{Text: "NCC"}}
	it := []Cell{{}, {}, {}}
	// 5 dòng: chia 3/2, nhưng dòng 3 là tiêu đề NCC => lùi về 2/3 để tiêu đề đi cùng hàng của nó
	l, r := splitColumns([][]Cell{h, it, h, it, it})
	if len(l) != 2 || len(r) != 3 {
		t.Fatalf("chia cột sai: %d/%d", len(l), len(r))
	}
	l, r = splitColumns([][]Cell{h, it, it, it})
	if len(l) != 2 || len(r) != 2 {
		t.Fatalf("chia cột sai: %d/%d", len(l), len(r))
	}
	if l, r = splitColumns(nil); len(l) != 0 || len(r) != 0 {
		t.Fatal("danh sách rỗng")
	}
}

// Lỗi cũ: cột phải dài hơn cột trái thì mất các dòng cuối của cột phải (mất NCC + hàng).
func TestPairColumns_KeepsAllRows(t *testing.T) {
	hdr := func(s string) []Cell { return []Cell{{Text: s, Span: 3}} }
	item := func(s string) []Cell { return []Cell{{Text: s}, {}, {}} }
	// Diễm, Đường cát | Hảo, Quạt nhựa, Vũ Minh, Yến nha đam (đúng như phiếu người dùng báo)
	entries := [][]Cell{hdr("Diễm"), item("Đường cát"), hdr("Hảo"), item("Quạt nhựa"), hdr("Vũ Minh"), item("Yến nha đam")}
	rows := pairColumns(splitColumns(entries))
	var all []string
	for _, r := range rows {
		for _, c := range r.Cells {
			if c.Text != "" {
				all = append(all, c.Text)
			}
		}
	}
	if len(all) != len(entries) {
		t.Fatalf("mất dòng khi chia 2 cột: %v", all)
	}
	for _, r := range rows {
		if w := cellWidth(r.Cells); w != 6 {
			t.Fatalf("mỗi dòng phải đủ 6 cột, có %d: %+v", w, r.Cells)
		}
	}
}

func cellWidth(cells []Cell) int {
	n := 0
	for _, c := range cells {
		n += max(c.Span, 1)
	}
	return n
}

func TestPriceGroup(t *testing.T) {
	p := func(v int64) *int64 { return &v }
	cats := map[int64]categoryRow{
		1: {ID: 1, Code: "TONG_HOP", OrderType: order.TypeGeneral},
		2: {ID: 2, ParentID: p(1), Code: "SINH_HOAT", OrderType: order.TypeGeneral},
		3: {ID: 3, ParentID: p(1), Code: "THUC_PHAM", OrderType: order.TypeGeneral},
		4: {ID: 4, ParentID: p(3), Code: "SUA", OrderType: order.TypeGeneral},
		5: {ID: 5, Code: "THUC_PHAM_CHIN", OrderType: order.TypeCookedFood},
		6: {ID: 6, ParentID: p(5), Code: "MON_KHO", OrderType: order.TypeCookedFood},
	}
	for cat, want := range map[int64]int64{2: 2, 4: 3, 3: 3, 6: 5, 5: 5, 1: 1} {
		if got := priceGroup(cats, cat); got != want {
			t.Errorf("priceGroup(%d) = %d, muốn %d", cat, got, want)
		}
	}
}

func TestGroupedSales(t *testing.T) {
	sup := int64(7)
	products := map[int64]productRow{
		1: {ID: 1, Name: "Mì", SortOrder: 2, IsActive: true, DefaultSupplierID: &sup, UnitPrice: 5000},
		2: {ID: 2, Name: "Bánh", SortOrder: 1, IsActive: true, DefaultSupplierID: &sup, UnitPrice: 3000},
		3: {ID: 3, Name: "Ẩn", IsActive: false},
	}
	sales := []saleRow{
		{ProductID: 1, SupplierID: &sup, UnitPrice: 4500, Qty: 10, Amount: 45000},
		{ProductID: 1, SupplierID: &sup, UnitPrice: 5000, Qty: 2, Amount: 10000},
		{ProductID: 9, ProductName: "Đã xoá", UnitPrice: 1000, Qty: 1, Amount: 1000},
	}
	g := groupedSales(sales, products, false, true)
	if len(g[7]) != 2 || g[7][0].Product.ID != 2 || g[7][0].Qty != 0 || g[7][1].Qty != 12 || g[7][1].Amount != 55000 {
		t.Fatalf("gộp theo hàng sai: %+v", g[7])
	}
	if len(g[0]) != 1 || g[0][0].Product.Name != "Đã xoá" {
		t.Fatalf("hàng không rõ nơi mua / đã xoá: %+v", g[0])
	}
	g = groupedSales(sales, products, true, false)
	if len(g[7]) != 2 || g[7][0].UnitPrice != 4500 || g[7][1].UnitPrice != 5000 {
		t.Fatalf("tách theo giá sai: %+v", g[7])
	}
}

func TestSignCols(t *testing.T) {
	cols := signCols([]Signer{{Title: "KT. GIÁM THỊ\nPHÓ GIÁM THỊ"}, {Title: "NGƯỜI LẬP", Auto: true}, {Title: "X", Name: "Cố định", Auto: true}}, "Nguyễn Văn A")
	if len(cols[0].Title) != 2 || cols[0].Name != "" || cols[1].Name != "Nguyễn Văn A" || cols[2].Name != "Cố định" {
		t.Fatalf("chỗ ký sai: %+v", cols)
	}
}

func TestAsciiName(t *testing.T) {
	if got := asciiName(`Bảng kê "Đồng Tháp"/1.pdf`); got != "Bang ke _Dong Thap__1.pdf" {
		t.Fatalf("asciiName: %q", got)
	}
}

// --- xuất file ---

func sampleDetail(cooked bool) *order.Detail {
	str := func(s string) *string { return &s }
	year, gender := 1990, "MALE"
	thung := "Thùng"
	det := &order.Detail{
		Order: order.Order{ID: 1, OrderNo: "TH-PC11A-2026-000123", OrderType: order.TypeGeneral, OrderDate: order.Date{Time: d("2026-12-03")},
			Status: order.StatusCompleted, TotalAmount: 322500},
		LocationName: "Trung tâm", CreatedByName: "Lê Thị Bán",
		Sender: &order.Sender{FullName: "Nguyễn Thị Hoa", RelationshipText: "Mẹ", PermanentAddress: str("Phường 1, TP Cao Lãnh, Đồng Tháp"),
			Gender: str("FEMALE"), IDNumber: str("087190001234"), IDIssuePlace: str("Cục CS-QLHC")},
		Detainee: &order.Detainee{FullName: "Trần Văn Bình", BirthYear: &year, Gender: &gender, Offense: str("Trộm cắp tài sản")},
		Items: []order.Item{
			{ProductName: "Mì Hảo hảo (Thùng 30)", SmallUnitName: "Gói", LargeUnitName: &thung, ConversionRate: 30, Quantity: 65, UnitPrice: 4500, LineAmount: 292500},
			{ProductName: "Xà phòng Lifebuoy", SmallUnitName: "Cục", ConversionRate: 1, Quantity: 2, UnitPrice: 15000, LineAmount: 30000},
		},
	}
	if cooked {
		det.OrderType, det.OrderNo = order.TypeCookedFood, "TPC-PC11A-2026-000045"
		det.Items = []order.Item{
			{ProductName: "Gà luộc sả (nửa con)", SmallUnitName: "Phần", ConversionRate: 1, Quantity: 2, UnitPrice: 75000, LineAmount: 150000},
			{ProductName: "Canh chua cá lóc", SmallUnitName: "Phần", ConversionRate: 1, Quantity: 1, UnitPrice: 50000, LineAmount: 50000},
		}
		det.TotalAmount = 200000
	}
	return det
}

// sampleTable: bảng dài để thử ngắt trang + lặp tiêu đề cột.
func sampleReport() *Doc {
	cfg := DefaultConfig()
	var rows []Row
	for i := 1; i <= 120; i++ {
		rows = append(rows, Row{Cells: []Cell{{Text: Money(int64(i))}, {Text: "Sữa tươi Vinamilk có đường (Lốc 4 hộp) số " + Money(int64(i))},
			{Text: "Hộp"}, moneyCell(int64(i * 1000))}})
	}
	return &Doc{Key: "sample", Title: "Bảng thử", Page: Page{Size: "A4"}, PageNumbers: true, Blocks: []Block{
		adminHeader(cfg), placeDateLine(cfg, d("2026-12-03")), textBlock(center("BẢNG NIÊM YẾT GIÁ BÁN HÀNG HÓA CĂN TIN THÁNG 12.2026", true, 14)),
		{Type: BlockTable, Table: &Table{Cols: []Col{{Width: 10, Align: "center"}, {Width: 55}, {Width: 18, Align: "center"}, {Width: 20, Align: "right"}},
			Head: [][]Cell{headCells("Stt", "Tên hàng", "Đơn vị tính", "Giá bán (đồng)")}, Rows: rows}},
		{Type: BlockSplit, Split: []SplitPart{{Width: 0.45, Blocks: []Block{{Type: BlockTable, Table: &Table{
			Cols: []Col{{Width: 1}, {Width: 2}, {Width: 1}}, Head: [][]Cell{headCells("Khu", "Số lượng", "")},
			Rows: []Row{{Cells: []Cell{{Text: "A"}, {Text: "...... phiếu"}, {}}}}}}}},
			{Width: 0.55, Blocks: []Block{textBlock(Line{Text: "Căn tin giao 12 Phiếu cho người phục vụ giam, giữ, bao gồm: Phiếu + Quà."})}}}},
		signatures(signCols(cfg.Signers[SignPriceList], "Thiếu tá Nguyễn Văn A"), 22),
	}}
}

func TestRenderPDF(t *testing.T) {
	cfg := DefaultConfig()
	docs := map[string]*Doc{
		"ticket-general": ticketGeneral(cfg, sampleDetail(false)),
		"ticket-cooked":  ticketCooked(cfg, sampleDetail(true)),
		"report":         sampleReport(),
	}
	dir := os.Getenv("REPORT_SAMPLE_DIR") // đặt biến này để xem file mẫu
	for name, doc := range docs {
		pdf, err := RenderPDF(doc)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 5000 {
			t.Fatalf("%s: PDF không hợp lệ (%d byte)", name, len(pdf))
		}
		xl, err := RenderXLSX(doc)
		if err != nil {
			t.Fatalf("%s xlsx: %v", name, err)
		}
		zr, err := zip.NewReader(bytes.NewReader(xl), int64(len(xl)))
		if err != nil {
			t.Fatalf("%s: xlsx không phải zip: %v", name, err)
		}
		found := false
		for _, f := range zr.File {
			if f.Name == "xl/sharedStrings.xml" {
				rc, _ := f.Open()
				var b bytes.Buffer
				_, _ = b.ReadFrom(rc)
				rc.Close()
				found = strings.Contains(b.String(), "Tổng cộng") || strings.Contains(b.String(), "Giá bán")
			}
		}
		if !found {
			t.Fatalf("%s: xlsx thiếu nội dung tiếng Việt", name)
		}
		if dir != "" {
			_ = os.WriteFile(filepath.Join(dir, name+".pdf"), pdf, 0o644)
			_ = os.WriteFile(filepath.Join(dir, name+".xlsx"), xl, 0o644)
		}
	}
}

func TestPeriodRange(t *testing.T) {
	cases := []struct {
		period         string
		y, m, q        int
		from, to, name string
	}{
		{PeriodMonth, 2028, 2, 1, "2028-02-01", "2028-02-29", "THÁNG 02 NĂM 2028"},
		{PeriodQuarter, 2026, 1, 4, "2026-10-01", "2026-12-31", "QUÝ IV NĂM 2026"},
		{PeriodYear, 2026, 1, 1, "2026-01-01", "2026-12-31", "NĂM 2026"},
	}
	for _, c := range cases {
		f, to, name := periodRange(c.period, c.y, c.m, c.q)
		if f.Format(time.DateOnly) != c.from || to.Format(time.DateOnly) != c.to || name != c.name {
			t.Errorf("%s: %v %v %q", c.period, f, to, name)
		}
	}
	now := time.Date(2026, 12, 27, 3, 0, 0, 0, time.UTC)
	r, err := ParseRequest(func(string) string { return "" }, now)
	if err != nil || r.Period != PeriodMonth || r.Year != 2026 || r.Month != 12 || r.Quarter != 4 {
		t.Fatalf("kỳ mặc định sai: %+v %v", r, err)
	}
	if _, err := ParseRequest(func(k string) string { return map[string]string{"period": "week", "month": "13"}[k] }, now); err == nil {
		t.Fatal("kỳ / tháng lạ phải lỗi")
	}
}

func TestPercent(t *testing.T) {
	if percent(1, 8) != "12,5%" || percent(0, 10) != "-" || percent(5, 0) != "-" || percent(10, 10) != "100,0%" {
		t.Fatal("percent sai")
	}
}

func TestRevenueTimeTable(t *testing.T) {
	rows := []revByDate{
		{OrderDate: d("2026-02-10"), OrderType: order.TypeGeneral, Count: 2, Amount: 100000},
		{OrderDate: d("2026-02-11"), OrderType: order.TypeCookedFood, Count: 1, Amount: 50000},
		{OrderDate: d("2026-05-01"), OrderType: order.TypeGeneral, Count: 1, Amount: 30000},
	}
	// năm, đang ở tháng 5: tháng 1..5, cộng quý I, cộng quý II (dở dang), tổng
	b := revenueTimeTable(PeriodYear, d("2026-01-01"), d("2026-05-20"), rows, true, 180000)
	tb := b.Table
	if len(tb.Rows) != 5+2+1 || len(tb.Cols) != 8 {
		t.Fatalf("số dòng/cột sai: %d %d", len(tb.Rows), len(tb.Cols))
	}
	q1 := tb.Rows[3]
	if q1.Cells[0].Text != "Cộng quý I" || *q1.Cells[6].Num != 150000 || *q1.Cells[1].Num != 2 || *q1.Cells[3].Num != 1 {
		t.Fatalf("cộng quý I sai: %+v", q1.Cells)
	}
	last := tb.Rows[len(tb.Rows)-1]
	if *last.Cells[6].Num != 180000 || last.Cells[7].Text != "100,0%" {
		t.Fatalf("tổng sai: %+v", last.Cells)
	}
	// tháng: từng ngày tới ngày cắt
	b = revenueTimeTable(PeriodMonth, d("2026-02-01"), d("2026-02-11"), rows, false, 150000)
	if len(b.Table.Rows) != 12 || b.Table.Rows[9].Cells[0].Text != "Thứ 3, 10/02" || *b.Table.Rows[9].Cells[2].Num != 100000 {
		t.Fatalf("theo ngày sai: %+v", b.Table.Rows[9])
	}
}

func TestDashTrend(t *testing.T) {
	rows := []revByDate{
		{OrderDate: d("2026-12-02"), OrderType: order.TypeGeneral, Count: 2, Amount: 100},
		{OrderDate: d("2026-12-02"), OrderType: order.TypeCookedFood, Count: 1, Amount: 50},
	}
	pts := dashTrend(d("2026-12-01"), d("2026-12-03"), "day", rows)
	if len(pts) != 3 || pts[1].Label != "02/12" || pts[1].GeneralRevenue != 100 || pts[1].CookedRevenue != 50 || pts[1].Orders != 3 {
		t.Fatalf("theo ngày sai: %+v", pts)
	}
	pts = dashTrend(d("2026-10-15"), d("2026-12-03"), "month", rows)
	if len(pts) != 3 || pts[2].Key != "2026-12" || pts[2].Orders != 3 {
		t.Fatalf("theo tháng sai: %+v", pts)
	}
	top := topProducts([]DashProduct{{Name: "B", Qty: 5}, {Name: "A", Qty: 5}, {Name: "C", Qty: 9}}, func(a, b DashProduct) bool { return a.Qty > b.Qty })
	if top[0].Name != "C" || top[1].Name != "A" {
		t.Fatalf("top sai: %+v", top)
	}
}

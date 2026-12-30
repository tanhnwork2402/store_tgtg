package report

import (
	"context"
	"strconv"
	"strings"

	"tgtg-sales/internal/order"
)

// BuildOrder dựng bản in của 1 phiếu: hàng tổng hợp = mẫu 5 (A5, 2 liên trên 1 tờ A4 ngang);
// thực phẩm chín = mẫu TG9 (A4 dọc).
func (s *Service) BuildOrder(ctx context.Context, id int64) (*Doc, error) {
	d, err := s.orders.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	cfg, err := LoadConfig(ctx, s.db)
	if err != nil {
		return nil, err
	}
	if d.OrderType == order.TypeCookedFood {
		return ticketCooked(cfg, d), nil
	}
	return ticketGeneral(cfg, d), nil
}

const ticketMinRows = 15 // mẫu giấy kẻ sẵn 15 dòng

func str(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func birthText(year *int, date *order.Date) string {
	if date != nil {
		return DMY(date.Time)
	}
	if year != nil {
		return strconv.Itoa(*year)
	}
	return ""
}

func genderText(g *string) string {
	switch str(g) {
	case "MALE":
		return "Nam"
	case "FEMALE":
		return "Nữ"
	case "OTHER":
		return "Khác"
	}
	return ""
}

func cancelledLine(d *order.Detail) []Block {
	if d.Status != order.StatusCancelled {
		return nil
	}
	return []Block{textBlock(Line{Text: "PHIẾU ĐÃ HUỶ - " + str(d.CancelReason), Bold: true, Align: "center"})}
}

func itemQty(it order.Item) string {
	return Quantity(int64(it.Quantity), it.SmallUnitName, it.LargeUnitName, it.ConversionRate)
}

// Mẫu 5: PHIẾU BÁN HÀNG (hàng tổng hợp).
func ticketGeneral(cfg Config, d *order.Detail) *Doc {
	snd, det := d.Sender, d.Detainee
	rows := make([]Row, 0, ticketMinRows+1)
	for i, it := range d.Items {
		rows = append(rows, Row{Cells: []Cell{{Text: strconv.Itoa(i + 1)}, {Text: it.ProductName},
			{Text: itemQty(it)}, moneyCell(it.LineAmount)}})
	}
	for len(rows) < ticketMinRows {
		rows = append(rows, Row{Cells: []Cell{{Text: ""}, {}, {}, {}}})
	}
	rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 3, Bold: true, Align: "center"},
		{Text: Money(d.TotalAmount), Num: num(d.TotalAmount), Bold: true, Align: "right"}}})
	blocks := []Block{
		{Type: BlockHeader, Header: &Header{
			Center: []Line{{Text: "PHIẾU BÁN HÀNG", Bold: true, Align: "center", Size: 14}},
			Right:  []Line{{Text: "Số: " + d.OrderNo, Align: "right", Size: 9}},
		}},
	}
	blocks = append(blocks, cancelledLine(d)...)
	blocks = append(blocks,
		spacer(2),
		Block{Type: BlockFields, Fields: [][]Field{
			{{Label: "Người gửi", Value: snd.FullName, Width: 0.46}, {Label: "quan hệ", Value: snd.RelationshipText, Width: 0.26},
				{Label: "Ngày", Value: DMY(d.OrderDate.Time), Width: 0.28}},
			{{Label: "Người nhận", Value: det.FullName, Width: 0.62}, {Label: "năm sinh", Value: birthText(det.BirthYear, det.BirthDate), Width: 0.38}},
			{{Label: "Địa chỉ", Value: str(snd.PermanentAddress), Width: 1}},
		}},
		spacer(1),
		Block{Type: BlockTable, Table: &Table{
			Cols:       []Col{{Width: 9, Align: "center"}, {Width: 52}, {Width: 26, Align: "center"}, {Width: 22, Align: "right"}},
			Head:       [][]Cell{headCells("STT", "Tên mặt hàng", "Số lượng", "Thành Tiền")},
			Rows:       rows,
			FontSize:   10,
			HeadItalic: true,
		}},
		words(d.TotalAmount),
		spacer(1),
		signatures(signCols(cfg.Signers[SignTicketGeneral], d.CreatedByName), 16),
	)
	return &Doc{
		Key:    "ticket-general",
		Title:  "Phiếu " + d.OrderNo,
		Page:   Page{Size: "A5", TwoUp: true, Landscape: true, CopyLabels: []string{"Liên 1: Lưu", "Liên 2: Giao người mua"}},
		Blocks: blocks,
	}
}

// Mẫu 8: PHIẾU GỬI QUÀ, mẫu TG9 (thực phẩm nấu chín).
// Bỏ "Tên gọi khác" và bảng "Số tiền gửi lưu ký" (bị gạch trên mẫu giấy: căn tin không dùng).
func ticketCooked(cfg Config, d *order.Detail) *Doc {
	snd, det := d.Sender, d.Detainee
	var formCode []Line
	for _, l := range strings.Split(cfg.FormCode, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			formCode = append(formCode, Line{Text: l, Align: "center", Size: 9, Bold: len(formCode) == 0})
		}
	}
	rows := make([]Row, 0, len(d.Items)+1)
	for i, it := range d.Items {
		rows = append(rows, Row{Cells: []Cell{{Text: strconv.Itoa(i + 1)}, {Text: it.ProductName}, {Text: itemQty(it)},
			moneyCell(it.UnitPrice), moneyCell(it.LineAmount), {Text: "Mua ở căng tin"}}})
	}
	rows = append(rows, Row{Kind: RowTotal, Cells: []Cell{{Text: "Tổng cộng", Span: 4, Bold: true, Align: "center"},
		{Text: Money(d.TotalAmount), Num: num(d.TotalAmount), Bold: true, Align: "right"}, {}}})
	numbers := make([]Cell, 6)
	for i := range numbers {
		numbers[i] = Cell{Text: strconv.Itoa(i + 1), Align: "center", Italic: true}
	}
	idLabel := "Số CCCD/CC/Hộ chiếu"
	sign := signCols(cfg.Signers[SignTicketCooked], d.CreatedByName)
	blocks := []Block{
		{Type: BlockHeader, Header: &Header{
			Left:   nonEmpty(Line{Text: cfg.Agency, Align: "center", Size: 11}, Line{Text: cfg.Unit, Bold: true, Underline: true, Align: "center", Size: 11}),
			Center: []Line{{Text: "PHIẾU GỬI QUÀ", Bold: true, Align: "center", Size: 14}, {Text: "Số phiếu: " + d.OrderNo, Align: "center", Size: 11}},
			Right:  formCode,
		}},
	}
	blocks = append(blocks, cancelledLine(d)...)
	blocks = append(blocks,
		spacer(3),
		Block{Type: BlockFields, Fields: [][]Field{
			{{Label: "Họ và tên người gửi", Value: snd.FullName, Width: 0.52}, {Label: "Ngày sinh", Value: birthText(snd.BirthYear, snd.BirthDate), Width: 0.26},
				{Label: "Giới tính", Value: genderText(snd.Gender), Width: 0.22}},
			{{Label: idLabel, Value: str(snd.IDNumber), Width: 0.42}, {Label: "Ngày cấp", Value: birthText(snd.IDIssueYear, snd.IDIssueDate), Width: 0.24},
				{Label: "Nơi cấp", Value: str(snd.IDIssuePlace), Width: 0.34}},
			{{Label: "Nơi thường trú", Value: str(snd.PermanentAddress), Width: 1}},
			{{Label: "Quan hệ với người bị TG/TG được nhận quà", Value: snd.RelationshipText, Width: 1}},
			{{Label: "Họ và tên người nhận", Value: det.FullName, Width: 0.52}, {Label: "Ngày sinh", Value: birthText(det.BirthYear, det.BirthDate), Width: 0.26},
				{Label: "Giới tính", Value: genderText(det.Gender), Width: 0.22}},
			{{Label: "Nơi thường trú", Value: str(det.PermanentAddress), Width: 1}},
			{{Label: "Hành vi phạm tội", Value: str(det.Offense), Width: 1}},
			{{Label: "Số giam", Value: str(det.DetentionNo), Width: 0.34}, {Label: "Buồng giam", Value: str(det.CellNo), Width: 0.33},
				{Label: "Khu giam", Value: str(det.Zone), Width: 0.33}},
		}},
		spacer(2),
		Block{Type: BlockTable, Table: &Table{
			Cols: []Col{{Width: 7, Align: "center"}, {Width: 42}, {Width: 22, Align: "center"}, {Width: 16, Align: "right"},
				{Width: 18, Align: "right"}, {Width: 28, Align: "center"}},
			Head: [][]Cell{headCells("TT", "TÊN QUÀ", "SỐ LƯỢNG/ TRỌNG LƯỢNG", "ĐƠN GIÁ", "THÀNH TIỀN",
				"MUA Ở CĂNG TIN HOẶC GIA ĐÌNH MANG ĐẾN GỬI"), numbers},
			Rows:     rows,
			FontSize: 10,
		}},
		spacer(2),
		placeDateLine(cfg, d.OrderDate.Time),
		spacer(1),
	)
	if len(sign) > 3 {
		blocks = append(blocks, signatures(sign[:3], 20), spacer(2), signatures(sign[3:], 20))
	} else {
		blocks = append(blocks, signatures(sign, 20))
	}
	blocks = append(blocks, spacer(3), textBlock(
		Line{Text: "Lưu: Hồ sơ người bị TG/TG.", Italic: true, Size: 9},
		Line{Text: "(1) Tên cơ quan cấp trên trực tiếp; (2) Tên cơ quan ban hành văn bản; (3) Người bị tạm giữ/người bị tạm giam; " +
			"(4) Chức danh của người có thẩm quyền.", Italic: true, Size: 8},
	))
	return &Doc{Key: "ticket-cooked", Title: "Phiếu " + d.OrderNo, Page: Page{Size: "A4"}, Blocks: blocks}
}

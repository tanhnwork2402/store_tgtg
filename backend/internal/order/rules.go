package order

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"tgtg-sales/internal/apperr"
)

// VietnamZone: giờ Việt Nam (UTC+7, không có giờ mùa hè). Dùng múi giờ cố định thay vì
// time.LoadLocation("Asia/Ho_Chi_Minh") vì máy Windows có thể không có dữ liệu múi giờ.
var VietnamZone = time.FixedZone("ICT", 7*3600)

// Prefix: tiền tố số phiếu theo loại phiếu.
func Prefix(orderType string) string {
	if orderType == TypeCookedFood {
		return "TPC"
	}
	return "TH"
}

// FormatOrderNo: TH-CN01-2026-000123. Số thứ tự 6 chữ số, quá 999999 vẫn in đủ.
func FormatOrderNo(orderType, locationCode string, year, n int) string {
	return fmt.Sprintf("%s-%s-%d-%06d", Prefix(orderType), locationCode, year, n)
}

// EditableUntil: hạn sửa phiếu = 0 giờ ngày hôm sau ngày lập (giờ Việt Nam).
func EditableUntil(createdAt time.Time) time.Time {
	t := createdAt.In(VietnamZone)
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, VietnamZone)
}

// Today: ngày hôm nay theo giờ Việt Nam.
func Today(now time.Time) Date {
	t := now.In(VietnamZone)
	return Date{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

// ---------------------------------------------------------------- Dữ liệu vào

type Input struct {
	OrderType  string `json:"order_type"`  // chỉ dùng khi tạo
	LocationID int64  `json:"location_id"` // chỉ dùng khi tạo
	OrderDate  string `json:"order_date"`
	Note       string `json:"note"`
	Version    int    `json:"version"` // khi sửa: version đang xem (khoá lạc quan)
	Reason     string `json:"reason"`  // khi sửa: lý do (tuỳ chọn)

	Sender   SenderInput   `json:"sender"`
	Detainee DetaineeInput `json:"detainee"`
	Items    []ItemInput   `json:"items"`
}

type SenderInput struct {
	FullName           string `json:"full_name"`
	BirthDate          string `json:"birth_date"`
	BirthYear          *int   `json:"birth_year"`
	Gender             string `json:"gender"`
	IDDocType          string `json:"id_doc_type"`
	IDNumber           string `json:"id_number"`
	IDIssueDate        string `json:"id_issue_date"`
	IDIssueYear        *int   `json:"id_issue_year"` // chỉ biết năm cấp
	IDIssuePlace       string `json:"id_issue_place"`
	PermanentAddress   string `json:"permanent_address"`
	RelationshipTypeID *int64 `json:"relationship_type_id"`
}

type DetaineeInput struct {
	FullName         string `json:"full_name"`
	Alias            string `json:"alias"`
	BirthDate        string `json:"birth_date"`
	BirthYear        *int   `json:"birth_year"`
	Gender           string `json:"gender"`
	PermanentAddress string `json:"permanent_address"`
	Offense          string `json:"offense"`
	DetentionNo      string `json:"detention_no"`
	CellNo           string `json:"cell_no"`
	Zone             string `json:"zone"`
}

type ItemInput struct {
	ID         *int64 `json:"id"` // dòng đã có (khi sửa phiếu) => giữ đơn giá đã chụp
	ProductID  int64  `json:"product_id"`
	Quantity   int    `json:"quantity"` // theo đơn vị nhỏ
	SupplierID *int64 `json:"supplier_id"`
}

const (
	MaxItems    = 200
	MaxQuantity = 1_000_000
)

// checked: dữ liệu đã chuẩn hoá sau khi kiểm tra (ngày đã parse).
type checked struct {
	orderDate                Date
	senderBirth, senderIssue *Date
	senderBirthYear          *int
	senderIssueYear          *int
	detaineeBirth            *Date
	detaineeBirthYear        *int
}

// Validate kiểm tra dữ liệu phiếu không cần DB. Trường bắt buộc khác nhau theo loại phiếu
// (docs/database.dbml: order_senders, order_detainees). Khoá lỗi dạng "sender.full_name",
// "items.0.quantity" khớp tên trường của form ở frontend.
func Validate(orderType string, in *Input, today Date) (checked, apperr.Fields) {
	f := apperr.Fields{}
	var c checked
	tpc := orderType == TypeCookedFood

	in.Note = strings.TrimSpace(in.Note)
	in.Reason = strings.TrimSpace(in.Reason)
	maxLen(f, "note", in.Note, 1000)
	maxLen(f, "reason", in.Reason, 255)
	if d, ok := date(f, "order_date", in.OrderDate, true, "ngày mua"); ok {
		switch {
		case d.After(today.Time):
			f["order_date"] = "Ngày mua không được sau hôm nay"
		case d.Year() < 2000:
			f["order_date"] = "Ngày mua không hợp lệ"
		}
		c.orderDate = d
	}

	// Người gửi
	s := &in.Sender
	s.FullName, s.PermanentAddress, s.IDIssuePlace = clean(s.FullName), clean(s.PermanentAddress), clean(s.IDIssuePlace)
	s.IDNumber = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s.IDNumber), " ", ""))
	text(f, "sender.full_name", s.FullName, 150, true, "họ tên người gửi")
	text(f, "sender.permanent_address", s.PermanentAddress, 255, true, "địa chỉ người gửi")
	f.Check(s.RelationshipTypeID == nil || *s.RelationshipTypeID <= 0, "sender.relationship_type_id", "Chọn quan hệ với người nhận")
	// Ngày sinh người gửi: TPC bắt buộc (ngày đầy đủ hoặc chỉ năm), TH tuỳ chọn.
	c.senderBirth, c.senderBirthYear = dateOrYear(f, "sender.birth_date", "ngày sinh", s.BirthDate, s.BirthYear, tpc, today)
	if tpc || s.Gender != "" {
		f.Check(!validGender(s.Gender), "sender.gender", "Chọn giới tính")
	}
	if tpc {
		if s.IDDocType == "" {
			s.IDDocType = "CCCD"
		}
		f.Check(!validDocType(s.IDDocType), "sender.id_doc_type", "Loại giấy tờ không hợp lệ")
		text(f, "sender.id_number", s.IDNumber, 20, true, "số giấy tờ")
		if s.IDNumber != "" && s.IDDocType != "PASSPORT" && s.IDDocType != "OTHER" && !isDigits(s.IDNumber) {
			f["sender.id_number"] = "Số CCCD/CMND chỉ gồm chữ số"
		}
		c.senderIssue, c.senderIssueYear = dateOrYear(f, "sender.id_issue_date", "ngày cấp", s.IDIssueDate, s.IDIssueYear, true, today)
		text(f, "sender.id_issue_place", s.IDIssuePlace, 150, true, "nơi cấp")
	} else {
		// Phiếu TH không dùng giấy tờ: bỏ qua dữ liệu thừa.
		s.IDDocType, s.IDNumber, s.IDIssueDate, s.IDIssuePlace, s.IDIssueYear = "", "", "", "", nil
	}

	// Người nhận (người TGTG)
	d := &in.Detainee
	d.FullName, d.Alias, d.PermanentAddress = clean(d.FullName), clean(d.Alias), clean(d.PermanentAddress)
	d.Offense, d.DetentionNo, d.CellNo, d.Zone = clean(d.Offense), clean(d.DetentionNo), clean(d.CellNo), clean(d.Zone)
	text(f, "detainee.full_name", d.FullName, 150, true, "họ tên người nhận")
	c.detaineeBirth, c.detaineeBirthYear = dateOrYear(f, "detainee.birth_date", "ngày sinh", d.BirthDate, d.BirthYear, true, today)
	text(f, "detainee.alias", d.Alias, 150, false, "")
	text(f, "detainee.permanent_address", d.PermanentAddress, 255, tpc, "nơi thường trú của người nhận")
	text(f, "detainee.offense", d.Offense, 255, false, "")
	text(f, "detainee.detention_no", d.DetentionNo, 30, false, "")
	text(f, "detainee.cell_no", d.CellNo, 30, false, "")
	text(f, "detainee.zone", d.Zone, 50, false, "")
	if tpc || d.Gender != "" {
		f.Check(!validGender(d.Gender), "detainee.gender", "Chọn giới tính")
	}

	// Dòng hàng
	switch {
	case len(in.Items) == 0:
		f["items"] = "Phiếu phải có ít nhất 1 mặt hàng"
	case len(in.Items) > MaxItems:
		f["items"] = fmt.Sprintf("Phiếu tối đa %d dòng hàng", MaxItems)
	}
	for i, it := range in.Items {
		k := fmt.Sprintf("items.%d.", i)
		f.Check(it.ProductID <= 0 && it.ID == nil, k+"product_id", "Chọn mặt hàng")
		f.Check(it.Quantity <= 0, k+"quantity", "Số lượng phải lớn hơn 0")
		f.Check(it.Quantity > MaxQuantity, k+"quantity", "Số lượng quá lớn")
	}
	return c, f
}

// dateOrYear: ngày đầy đủ (dateStr "YYYY-MM-DD") HOẶC chỉ năm (year) - dùng cho ngày sinh, ngày cấp giấy tờ.
// Có ngày thì năm lấy theo ngày. Lỗi ghi vào khoá field (ví dụ "sender.birth_date"); label là tên hiển thị ("ngày sinh").
func dateOrYear(f apperr.Fields, field, label, dateStr string, year *int, required bool, today Date) (*Date, *int) {
	if strings.TrimSpace(dateStr) != "" {
		d, ok := date(f, field, dateStr, false, "")
		if !ok {
			return nil, nil
		}
		if d.After(today.Time) || d.Year() < 1900 {
			f[field] = capitalize(label) + " không hợp lệ"
			return nil, nil
		}
		y := d.Year()
		return &d, &y
	}
	if year == nil || *year == 0 {
		if required {
			f[field] = "Vui lòng nhập " + label + " (ngày/tháng/năm hoặc chỉ năm)"
		}
		return nil, nil
	}
	if *year < 1900 || *year > today.Year() {
		f[field] = "Năm không hợp lệ"
		return nil, nil
	}
	return nil, year
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

func date(f apperr.Fields, field, s string, required bool, label string) (Date, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		if required {
			f[field] = "Vui lòng nhập " + label
		}
		return Date{}, false
	}
	d, err := ParseDate(s)
	if err != nil {
		f[field] = "Ngày không hợp lệ"
		return Date{}, false
	}
	return d, true
}

func text(f apperr.Fields, field, v string, max int, required bool, label string) {
	if required && v == "" {
		f[field] = "Vui lòng nhập " + label
		return
	}
	maxLen(f, field, v, max)
}

func maxLen(f apperr.Fields, field, v string, max int) {
	if utf8.RuneCountInString(v) > max {
		f[field] = fmt.Sprintf("Tối đa %d ký tự", max)
	}
}

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func validGender(g string) bool { return g == "MALE" || g == "FEMALE" || g == "OTHER" }

func validDocType(t string) bool {
	return t == "CCCD" || t == "CMND" || t == "PASSPORT" || t == "OTHER"
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

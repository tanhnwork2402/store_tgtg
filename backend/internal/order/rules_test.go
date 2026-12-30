package order

import (
	"testing"
	"time"
)

func TestFormatOrderNo(t *testing.T) {
	cases := []struct {
		typ, code string
		year, n   int
		want      string
	}{
		{TypeGeneral, "CN01", 2026, 123, "TH-CN01-2026-000123"},
		{TypeCookedFood, "CN01", 2026, 45, "TPC-CN01-2026-000045"},
		{TypeGeneral, "PC11A-CN", 2027, 1, "TH-PC11A-CN-2027-000001"},
		{TypeGeneral, "TT", 2026, 1234567, "TH-TT-2026-1234567"},
	}
	for _, c := range cases {
		if got := FormatOrderNo(c.typ, c.code, c.year, c.n); got != c.want {
			t.Errorf("FormatOrderNo(%s,%s,%d,%d) = %s, muốn %s", c.typ, c.code, c.year, c.n, got, c.want)
		}
	}
}

func TestEditableUntil(t *testing.T) {
	// 16:59 UTC = 23:59 giờ VN ngày 10/12 => hạn 0h ngày 11/12 giờ VN (= 17:00 UTC ngày 10/12).
	got := EditableUntil(time.Date(2026, 12, 10, 16, 59, 0, 0, time.UTC))
	want := time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("hạn sửa = %v, muốn %v", got, want)
	}
	// 17:30 UTC ngày 10/12 = 00:30 giờ VN ngày 11/12 => hạn 0h ngày 12/12 giờ VN.
	got = EditableUntil(time.Date(2026, 12, 10, 17, 30, 0, 0, time.UTC))
	want = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("hạn sửa = %v, muốn %v", got, want)
	}
	if d := Today(time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)); d.String() != "2027-01-01" {
		t.Fatalf("Today theo giờ VN = %s, muốn 2027-01-01", d)
	}
}

func generalInput() Input {
	rel := int64(1)
	y := 1990
	return Input{
		OrderDate: "2026-12-10",
		Sender:    SenderInput{FullName: "  Nguyễn  Văn A ", PermanentAddress: "Cao Lãnh", RelationshipTypeID: &rel},
		Detainee:  DetaineeInput{FullName: "Trần Văn B", BirthYear: &y},
		Items:     []ItemInput{{ProductID: 1, Quantity: 3}},
	}
}

func TestValidate_General(t *testing.T) {
	today, _ := ParseDate("2026-12-10")
	in := generalInput()
	c, f := Validate(TypeGeneral, &in, today)
	if len(f) != 0 {
		t.Fatalf("phiếu TH hợp lệ bị báo lỗi: %v", f)
	}
	if in.Sender.FullName != "Nguyễn Văn A" {
		t.Errorf("chưa chuẩn hoá khoảng trắng: %q", in.Sender.FullName)
	}
	if c.detaineeBirthYear == nil || *c.detaineeBirthYear != 1990 || c.orderDate.String() != "2026-12-10" {
		t.Errorf("dữ liệu đã kiểm tra sai: %+v", c)
	}

	// Thiếu dữ liệu bắt buộc + ngày mua ở tương lai + số lượng 0.
	bad := Input{OrderDate: "2026-12-11", Items: []ItemInput{{ProductID: 1, Quantity: 0}}}
	_, f = Validate(TypeGeneral, &bad, today)
	for _, k := range []string{"order_date", "sender.full_name", "sender.permanent_address", "sender.relationship_type_id",
		"detainee.full_name", "detainee.birth_date", "items.0.quantity"} {
		if f[k] == "" {
			t.Errorf("thiếu lỗi %s: %v", k, f)
		}
	}
	if f["sender.id_number"] != "" || f["detainee.detention_no"] != "" {
		t.Errorf("phiếu TH không bắt buộc giấy tờ / số giam: %v", f)
	}
	noItems := generalInput()
	noItems.Items = nil
	if _, f = Validate(TypeGeneral, &noItems, today); f["items"] == "" {
		t.Error("phiếu không có hàng phải báo lỗi")
	}
}

func TestValidate_CookedFood(t *testing.T) {
	today, _ := ParseDate("2026-12-10")
	in := generalInput() // chỉ có thông tin tối thiểu của phiếu TH
	_, f := Validate(TypeCookedFood, &in, today)
	for _, k := range []string{"sender.birth_date", "sender.gender", "sender.id_number", "sender.id_issue_date",
		"sender.id_issue_place", "detainee.permanent_address", "detainee.gender"} {
		if f[k] == "" {
			t.Errorf("phiếu TPC thiếu lỗi %s: %v", k, f)
		}
	}
	if f["detainee.detention_no"] != "" {
		t.Errorf("số giam là tuỳ chọn, không được báo lỗi: %v", f)
	}
	if f["detainee.birth_date"] != "" {
		t.Errorf("người nhận TPC chỉ cần năm sinh là đủ: %v", f)
	}

	in.Sender.BirthDate, in.Sender.Gender = "1970-05-01", "FEMALE"
	in.Sender.IDNumber, in.Sender.IDIssueDate, in.Sender.IDIssuePlace = "0870 7000 1234", "2021-01-01", "Cục CS QLHC về TTXH"
	in.Detainee.PermanentAddress, in.Detainee.DetentionNo, in.Detainee.Gender = "Sa Đéc", "G-123", "MALE"
	_, f = Validate(TypeCookedFood, &in, today)
	if len(f) != 0 {
		t.Fatalf("phiếu TPC hợp lệ bị báo lỗi: %v", f)
	}
	if in.Sender.IDNumber != "087070001234" || in.Sender.IDDocType != "CCCD" {
		t.Errorf("chưa chuẩn hoá số giấy tờ: %q %q", in.Sender.IDNumber, in.Sender.IDDocType)
	}

	// Người gửi chỉ biết năm sinh / năm cấp giấy tờ vẫn hợp lệ
	y1970, y2021 := 1970, 2021
	in.Sender.BirthDate, in.Sender.BirthYear = "", &y1970
	in.Sender.IDIssueDate, in.Sender.IDIssueYear = "", &y2021
	c, f := Validate(TypeCookedFood, &in, today)
	if len(f) != 0 || c.senderBirthYear == nil || *c.senderBirthYear != 1970 ||
		c.senderIssue != nil || c.senderIssueYear == nil || *c.senderIssueYear != 2021 {
		t.Fatalf("chỉ nhập năm sinh / năm cấp phải hợp lệ: %v %+v", f, c)
	}
	y2027 := 2027
	in.Sender.IDIssueYear = &y2027
	if _, f = Validate(TypeCookedFood, &in, today); f["sender.id_issue_date"] == "" {
		t.Error("năm cấp ở tương lai phải báo lỗi")
	}
	in.Sender.IDIssueYear, in.Sender.IDIssueDate = nil, "2026-12-11"
	if _, f = Validate(TypeCookedFood, &in, today); f["sender.id_issue_date"] == "" {
		t.Error("ngày cấp sau hôm nay phải báo lỗi")
	}
	in.Sender.IDIssueDate = "2021-01-01"
	if c, _ = Validate(TypeCookedFood, &in, today); c.senderIssueYear == nil || *c.senderIssueYear != 2021 {
		t.Errorf("có ngày cấp thì năm cấp lấy theo ngày cấp: %+v", c)
	}

	in.Sender.IDNumber = "AB123"
	if _, f = Validate(TypeCookedFood, &in, today); f["sender.id_number"] == "" {
		t.Error("số CCCD có chữ phải báo lỗi")
	}
	in.Sender.IDDocType = "PASSPORT"
	if _, f = Validate(TypeCookedFood, &in, today); f["sender.id_number"] != "" {
		t.Errorf("hộ chiếu được có chữ: %v", f)
	}
}

func TestValidate_Birth(t *testing.T) {
	today, _ := ParseDate("2026-12-10")
	in := generalInput()
	in.Detainee.BirthDate = "1985-02-03"
	c, f := Validate(TypeGeneral, &in, today)
	if len(f) != 0 || c.detaineeBirthYear == nil || *c.detaineeBirthYear != 1985 {
		t.Fatalf("có ngày sinh thì năm sinh lấy theo ngày sinh: %v %+v", f, c)
	}
	y := 2030
	in = generalInput()
	in.Detainee.BirthYear = &y
	if _, f = Validate(TypeGeneral, &in, today); f["detainee.birth_date"] == "" {
		t.Error("năm sinh ở tương lai phải báo lỗi")
	}
}

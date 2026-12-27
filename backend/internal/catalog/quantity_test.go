package catalog

import "testing"

func TestUnitDisplayName(t *testing.T) {
	thung := "Thùng"
	if got := UnitDisplayName("Gói", &thung, 20); got != "Thùng 20 gói" {
		t.Errorf("got %q", got)
	}
	if got := UnitDisplayName("Suất", nil, 1); got != "Suất" {
		t.Errorf("got %q", got)
	}
}

func TestFormatQuantity(t *testing.T) {
	thung := "Thùng"
	cases := []struct {
		qty  int
		want string
	}{
		{45, "2 thùng 5 gói"},
		{40, "2 thùng"},
		{7, "7 gói"},
		{0, "0 gói"},
		{20, "1 thùng"},
	}
	for _, c := range cases {
		if got := FormatQuantity(c.qty, "Gói", &thung, 20); got != c.want {
			t.Errorf("FormatQuantity(%d) = %q, muốn %q", c.qty, got, c.want)
		}
	}
	if got := FormatQuantity(45, "Suất", nil, 1); got != "45 suất" {
		t.Errorf("không có đơn vị lớn: %q", got)
	}
}

func TestSlugCode(t *testing.T) {
	cases := map[string]string{
		"Đồ dùng cá nhân":   "DO_DUNG_CA_NHAN",
		"  Bánh  kẹo / sữa": "BANH_KEO_SUA",
		"!!!":               "",
	}
	for in, want := range cases {
		if got := slugCode(in, 25); got != want {
			t.Errorf("slugCode(%q) = %q, muốn %q", in, got, want)
		}
	}
	if got := slugCode("Một tên loại hàng rất là dài dòng", 10); got != "MOT_TEN_LO" {
		t.Errorf("cắt độ dài: %q", got)
	}
}

func TestIsInitials(t *testing.T) {
	for s, want := range map[string]bool{"nrc": true, "hh30": true, "n": false, "nuoc rua": false, "nước": true, "a-b": false} {
		if isInitials(s) != want {
			t.Errorf("isInitials(%q) = %v", s, !want)
		}
	}
}

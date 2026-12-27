package catalog

import (
	"fmt"
	"strings"
)

// UnitDisplayName: tên hiển thị của quy cách. "Thùng" + 20 + "Gói" => "Thùng 20 gói"; không có đơn vị lớn => "Gói".
func UnitDisplayName(small string, large *string, rate int) string {
	if large == nil || *large == "" {
		return small
	}
	return fmt.Sprintf("%s %d %s", *large, rate, strings.ToLower(small))
}

// FormatQuantity hiển thị số lượng (lưu theo đơn vị nhỏ) dạng đơn vị lớn + phần dư:
// 45 gói, tỷ lệ 20 => "2 thùng 5 gói"; 40 => "2 thùng"; 7 => "7 gói".
func FormatQuantity(qty int, small string, large *string, rate int) string {
	small = strings.ToLower(small)
	if large == nil || *large == "" || rate <= 1 || qty < rate {
		return fmt.Sprintf("%d %s", qty, small)
	}
	big, rest := qty/rate, qty%rate
	s := fmt.Sprintf("%d %s", big, strings.ToLower(*large))
	if rest > 0 {
		s += fmt.Sprintf(" %d %s", rest, small)
	}
	return s
}

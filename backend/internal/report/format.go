package report

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var digits = []string{"không", "một", "hai", "ba", "bốn", "năm", "sáu", "bảy", "tám", "chín"}

// readGroup đọc 1 nhóm 3 chữ số. full = đọc đủ "không trăm" (nhóm không đứng đầu).
func readGroup(n int64, full bool) string {
	h, t, u := n/100, (n%100)/10, n%10
	var parts []string
	if h > 0 || full {
		parts = append(parts, digits[h]+" trăm")
	}
	switch {
	case t == 0:
		if u > 0 && (h > 0 || full) {
			parts = append(parts, "lẻ")
		}
	case t == 1:
		parts = append(parts, "mười")
	default:
		parts = append(parts, digits[t]+" mươi")
	}
	if u > 0 {
		switch {
		case u == 1 && t >= 2:
			parts = append(parts, "mốt")
		case u == 5 && t >= 1:
			parts = append(parts, "lăm")
		default:
			parts = append(parts, digits[u])
		}
	}
	return strings.Join(parts, " ")
}

// MoneyToWords: 322500 => "Ba trăm hai mươi hai nghìn năm trăm đồng" (giống moneyToWords ở frontend).
func MoneyToWords(amount int64) string {
	if amount < 0 {
		amount = -amount
	}
	if amount == 0 {
		return "Không đồng"
	}
	var groups []int64
	for n := amount; n > 0; n /= 1000 {
		groups = append(groups, n%1000)
	}
	units := []string{"", " nghìn", " triệu"}
	var words []string
	for i := len(groups) - 1; i >= 0; i-- {
		g := groups[i]
		if g == 0 {
			// nhóm tỷ vẫn phải đọc khi số rất lớn (1.000.000.000.000 = "một nghìn tỷ")
			if i%3 == 0 && i > 0 && len(words) > 0 {
				words = append(words, "tỷ")
			}
			continue
		}
		unit := units[i%3]
		if i > 0 && i%3 == 0 {
			unit = " tỷ"
		}
		words = append(words, readGroup(g, i < len(groups)-1)+unit)
	}
	s := strings.Join(strings.Fields(strings.Join(words, " ")), " ") + " đồng"
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// Money: 1800000 => "1.800.000" (kiểu Việt Nam).
func Money(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

var weekdays = []string{"Chủ nhật", "Thứ 2", "Thứ 3", "Thứ 4", "Thứ 5", "Thứ 6", "Thứ 7"}

// Weekday: "Thứ 3".
func Weekday(d time.Time) string { return weekdays[d.Weekday()] }

// DMY: "03/12/2026".
func DMY(d time.Time) string { return d.Format("02/01/2006") }

// LongDate: "ngày 03 tháng 12 năm 2026".
func LongDate(d time.Time) string {
	return fmt.Sprintf("ngày %02d tháng %02d năm %d", d.Day(), int(d.Month()), d.Year())
}

// PlaceDate: "Đồng Tháp, ngày 03 tháng 12 năm 2026".
func PlaceDate(place string, d time.Time) string {
	if place == "" {
		return strings.ToUpper(LongDate(d)[:1]) + LongDate(d)[1:]
	}
	return place + ", " + LongDate(d)
}

// PeriodText: 1 ngày => "Thứ 3, ngày 03/12/2026"; nhiều ngày => "Từ ngày 01/12/2026 đến ngày 08/12/2026".
func PeriodText(from, to time.Time) string {
	if from.Equal(to) {
		return Weekday(from) + ", ngày " + DMY(from)
	}
	return "Từ ngày " + DMY(from) + " đến ngày " + DMY(to)
}

// Capitalize: "gói" => "Gói" (đơn vị tính trên bảng giá).
func Capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// Roman: số La Mã cho nhóm (I, II, III...).
func Roman(n int) string {
	vals := []int{10, 9, 5, 4, 1}
	syms := []string{"X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

// Quantity: 230 gói, thùng 30 => "7 thùng 20 gói"; 0 => "-".
func Quantity(qty int64, small string, large *string, rate int) string {
	if qty == 0 {
		return "-"
	}
	small = strings.ToLower(small)
	if large == nil || *large == "" || rate <= 1 || qty < int64(rate) {
		return fmt.Sprintf("%d %s", qty, small)
	}
	big, rest := qty/int64(rate), qty%int64(rate)
	s := fmt.Sprintf("%d %s", big, strings.ToLower(*large))
	if rest > 0 {
		s += fmt.Sprintf(" %d %s", rest, small)
	}
	return s
}

// PersonName: "Thiếu tá Nguyễn Văn A" (có cấp bậc thì ghép vào trước).
func PersonName(rank *string, name string) string {
	if rank != nil && strings.TrimSpace(*rank) != "" {
		return strings.TrimSpace(*rank) + " " + name
	}
	return name
}

package auth

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxPasswordLength = 128

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,50}$`)

// ValidateUsername: 3-50 ký tự, chỉ chữ không dấu, số, dấu chấm, gạch dưới, gạch ngang.
func ValidateUsername(username string) string {
	if !usernamePattern.MatchString(username) {
		return "Tên đăng nhập gồm 3-50 ký tự: chữ không dấu, số, dấu chấm, gạch dưới hoặc gạch ngang"
	}
	return ""
}

// ValidatePassword kiểm tra chính sách mật khẩu. Trả về "" nếu hợp lệ, ngược lại là thông báo lỗi.
//   - Tối thiểu minLen ký tự (cấu hình password_min_length), tối đa 128.
//   - Có ít nhất 1 chữ cái và 1 chữ số.
//   - Không chứa tên đăng nhập.
func ValidatePassword(password, username string, minLen int) string {
	n := utf8.RuneCountInString(password)
	if n < minLen {
		return fmt.Sprintf("Mật khẩu phải có ít nhất %d ký tự", minLen)
	}
	if n > maxPasswordLength {
		return fmt.Sprintf("Mật khẩu tối đa %d ký tự", maxPasswordLength)
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "Mật khẩu phải có cả chữ cái và chữ số"
	}
	if username != "" && strings.Contains(strings.ToLower(password), strings.ToLower(username)) {
		return "Mật khẩu không được chứa tên đăng nhập"
	}
	return ""
}

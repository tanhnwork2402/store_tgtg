package auth

import (
	"crypto/rand"
	"math/big"
	"unicode"
)

// Bỏ các ký tự dễ nhầm khi đọc cho người khác chép: 0/O, 1/l/I.
const tempAlphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"

// GenerateTempPassword sinh mật khẩu tạm 10 ký tự (có cả chữ và số) để admin đọc cho người dùng.
// Người dùng bị bắt đổi mật khẩu ở lần đăng nhập sau.
func GenerateTempPassword() (string, error) {
	for {
		b := make([]rune, 10)
		for i := range b {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(tempAlphabet))))
			if err != nil {
				return "", err
			}
			b[i] = rune(tempAlphabet[n.Int64()])
		}
		var letter, digit bool
		for _, r := range b {
			letter = letter || unicode.IsLetter(r)
			digit = digit || unicode.IsDigit(r)
		}
		if letter && digit {
			return string(b), nil
		}
	}
}

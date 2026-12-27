package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// NewSessionToken sinh token phiên ngẫu nhiên 256 bit.
// Trả về: token gửi cho trình duyệt (trong cookie) và hash SHA-256 để lưu DB.
// DB chỉ giữ hash => lộ CSDL cũng không dùng được token để đăng nhập.
func NewSessionToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token), nil
}

// HashToken: token đã đủ ngẫu nhiên (256 bit) nên SHA-256 là đủ, không cần argon2 như mật khẩu.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

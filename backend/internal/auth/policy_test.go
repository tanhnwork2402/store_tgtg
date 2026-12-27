package auth

import (
	"strings"
	"testing"
	"time"
)

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		pw, username string
		wantErr      string // "" = hợp lệ
	}{
		{"abc12345", "user01", ""},
		{"Mật1khẩu", "user01", ""}, // chữ có dấu vẫn tính là chữ cái
		{"abc1234", "user01", "ít nhất 8"},
		{"abcdefgh", "user01", "chữ cái và chữ số"},
		{"12345678", "user01", "chữ cái và chữ số"},
		{"xxUSER01yy9", "user01", "không được chứa tên đăng nhập"},
		{strings.Repeat("a1", 65), "u", "tối đa 128"},
	}
	for _, c := range cases {
		got := ValidatePassword(c.pw, c.username, 8)
		if (c.wantErr == "") != (got == "") || (c.wantErr != "" && !strings.Contains(got, c.wantErr)) {
			t.Errorf("ValidatePassword(%q) = %q, muốn chứa %q", c.pw, got, c.wantErr)
		}
	}
}

func TestValidateUsername(t *testing.T) {
	for _, ok := range []string{"admin", "chien_si.01", "can-bo"} {
		if msg := ValidateUsername(ok); msg != "" {
			t.Errorf("%q phải hợp lệ: %s", ok, msg)
		}
	}
	for _, bad := range []string{"ab", "có dấu", "a b c", "user@x", strings.Repeat("a", 51)} {
		if ValidateUsername(bad) == "" {
			t.Errorf("%q phải bị từ chối", bad)
		}
	}
}

func TestSessionToken(t *testing.T) {
	tok, hash, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) < 40 || len(hash) != 64 || HashToken(tok) != hash || strings.Contains(hash, tok) {
		t.Fatalf("token/hash sai: %q %q", tok, hash)
	}
	tok2, _, _ := NewSessionToken()
	if tok == tok2 {
		t.Fatal("2 token phải khác nhau")
	}
}

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := NewRateLimiter(3, time.Minute)
	l.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if !l.Allow("ip1") {
			t.Fatalf("lần %d phải được phép", i+1)
		}
	}
	if l.Allow("ip1") {
		t.Fatal("lần 4 phải bị chặn")
	}
	if !l.Allow("ip2") {
		t.Fatal("khoá khác không bị ảnh hưởng")
	}
	now = now.Add(61 * time.Second)
	if !l.Allow("ip1") {
		t.Fatal("hết cửa sổ thời gian phải được phép lại")
	}
}

func TestIsPhone(t *testing.T) {
	for _, ok := range []string{"0912345678", "+84 912 345 678", "091.234.5678"} {
		if !isPhone(ok) {
			t.Errorf("%q phải hợp lệ", ok)
		}
	}
	for _, bad := range []string{"123", "09123abc78", "0912345678901234567"} {
		if isPhone(bad) {
			t.Errorf("%q phải bị từ chối", bad)
		}
	}
}

func TestGenerateTempPassword(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		p, err := GenerateTempPassword()
		if err != nil {
			t.Fatal(err)
		}
		if len(p) != 10 || ValidatePassword(p, "", 8) != "" || strings.ContainsAny(p, "0O1lI") {
			t.Fatalf("mật khẩu tạm không hợp lệ: %q", p)
		}
		if seen[p] {
			t.Fatal("trùng mật khẩu tạm")
		}
		seen[p] = true
	}
}

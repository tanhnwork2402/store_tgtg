package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h, err := HashPassword("Admin@123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Errorf("định dạng băm sai: %s", h)
	}
	if strings.Contains(h, "Admin@123") {
		t.Fatal("chuỗi băm chứa mật khẩu gốc")
	}
	ok, err := VerifyPassword("Admin@123", h)
	if err != nil || !ok {
		t.Fatalf("mật khẩu đúng phải khớp: ok=%v err=%v", ok, err)
	}
	ok, _ = VerifyPassword("admin@123", h)
	if ok {
		t.Fatal("mật khẩu sai (khác hoa thường) không được khớp")
	}
}

func TestHash_RandomSalt(t *testing.T) {
	a, _ := HashPassword("same")
	b, _ := HashPassword("same")
	if a == b {
		t.Fatal("2 lần băm cùng mật khẩu phải ra chuỗi khác nhau (salt ngẫu nhiên)")
	}
}

func TestVerify_InvalidHash(t *testing.T) {
	for _, bad := range []string{"", "plain", "$bcrypt$x$y$z$w", "$argon2id$v=19$m=1,t=1,p=1$!!$!!", "$argon2id$v=18$m=1,t=1,p=1$YQ$YQ"} {
		if _, err := VerifyPassword("x", bad); err == nil {
			t.Errorf("chuỗi %q phải báo lỗi định dạng", bad)
		}
	}
}

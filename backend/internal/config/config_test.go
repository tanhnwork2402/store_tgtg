package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const validJSON = `{
  "database": {"name": "mydb", "owner_user": "admin", "owner_password": "Admin@123", "app_password": "x"},
  "bootstrap": {"admin_password": "Admin@123"}
}`

func TestLoadFile_KeepsDefaultsForMissingFields(t *testing.T) {
	cfg, err := LoadFile(writeFile(t, validJSON))
	if err != nil {
		t.Fatalf("không mong đợi lỗi: %v", err)
	}
	if cfg.Database.Name != "mydb" {
		t.Errorf("Name = %q, muốn mydb", cfg.Database.Name)
	}
	if cfg.Database.Port != 5432 || cfg.Server.Port != 8080 || cfg.Database.AppUser != "tgtg_app" {
		t.Errorf("giá trị mặc định bị mất: %+v", cfg)
	}
	if cfg.Bootstrap.AdminUsername != "admin" {
		t.Errorf("AdminUsername = %q", cfg.Bootstrap.AdminUsername)
	}
}

func TestApplyEnv_Overrides(t *testing.T) {
	cfg := Default()
	env := map[string]string{"TGTG_DB_HOST": "db.local", "TGTG_DB_PORT": "6543", "TGTG_DB_APP_PASSWORD": "secret"}
	err := applyEnv(&cfg, func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.Host != "db.local" || cfg.Database.Port != 6543 || cfg.Database.AppPassword != "secret" {
		t.Errorf("ghi đè sai: %+v", cfg.Database)
	}
}

func TestApplyEnv_BadNumber(t *testing.T) {
	cfg := Default()
	err := applyEnv(&cfg, func(k string) (string, bool) {
		if k == "TGTG_DB_PORT" {
			return "abc", true
		}
		return "", false
	})
	if err == nil {
		t.Fatal("phải báo lỗi khi cổng không phải số")
	}
}

func TestValidate_ReportsAllMissing(t *testing.T) {
	err := Default().Validate()
	if err == nil {
		t.Fatal("cấu hình mặc định thiếu mật khẩu, phải lỗi")
	}
	for _, want := range []string{"owner_password", "app_password", "admin_password"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("thông báo lỗi thiếu %q: %v", want, err)
		}
	}
}

func TestValidate_AppUserMustDifferFromOwner(t *testing.T) {
	cfg, _ := LoadFile(writeFile(t, validJSON))
	cfg.Database.AppUser = "admin"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "app_user phải khác") {
		t.Fatalf("muốn lỗi app_user trùng owner, nhận %v", err)
	}
}

func TestLoadFile_BadJSON(t *testing.T) {
	if _, err := LoadFile(writeFile(t, "{oops")); err == nil {
		t.Fatal("phải báo lỗi JSON sai")
	}
}

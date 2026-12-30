// Package config đọc cấu hình ứng dụng từ file JSON, cho phép ghi đè bằng biến môi trường.
//
// Thứ tự tìm file cấu hình:
//  1. Biến môi trường TGTG_CONFIG (đường dẫn đầy đủ)
//  2. config.json ở thư mục hiện tại
//  3. config.json cạnh file .exe
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Server    ServerConfig    `json:"server"`
	Database  DatabaseConfig  `json:"database"`
	Bootstrap BootstrapConfig `json:"bootstrap"`
}

type ServerConfig struct {
	Host string `json:"host"` // 127.0.0.1 = chỉ máy này truy cập được
	Port int    `json:"port"`
	// SecureCookie: bật cờ Secure cho cookie đăng nhập. Chỉ bật khi chạy HTTPS (mặc định HTTP nội bộ => false).
	SecureCookie bool `json:"secure_cookie"`
}

// DatabaseConfig dùng 2 tài khoản Postgres:
//   - Owner: tài khoản quản trị (chủ CSDL) - chỉ dùng lúc khởi động để chạy migration,
//     tạo user ứng dụng và cấp quyền.
//   - App: tài khoản ứng dụng dùng khi chạy - KHÔNG có quyền DELETE/TRUNCATE.
type DatabaseConfig struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Name          string `json:"name"`
	SSLMode       string `json:"sslmode"`
	OwnerUser     string `json:"owner_user"`
	OwnerPassword string `json:"owner_password"`
	AppUser       string `json:"app_user"`
	AppPassword   string `json:"app_password"`
}

// BootstrapConfig: thông tin tài khoản admin gốc, CHỈ dùng khi CSDL chưa có admin gốc.
// Sau khi đã tạo, sửa file này không làm đổi mật khẩu admin.
type BootstrapConfig struct {
	AdminUsername string `json:"admin_username"`
	AdminPassword string `json:"admin_password"`
	AdminFullName string `json:"admin_full_name"`
}

// Default trả về cấu hình mặc định (mật khẩu để trống, bắt buộc khai báo).
func Default() Config {
	return Config{
		Server: ServerConfig{Host: "127.0.0.1", Port: 8080},
		Database: DatabaseConfig{
			Host:    "localhost",
			Port:    5432,
			Name:    "tgtg_sales",
			SSLMode: "disable",
			AppUser: "tgtg_app",
		},
		Bootstrap: BootstrapConfig{
			AdminUsername: "admin",
			AdminFullName: "Quản trị hệ thống",
		},
	}
}

// Load tìm file cấu hình, đọc, áp biến môi trường rồi kiểm tra hợp lệ.
// Trả về thêm đường dẫn file đã dùng để in ra log.
func Load() (Config, string, error) {
	path, err := findConfigFile()
	if err != nil {
		return Config{}, "", err
	}
	cfg, err := LoadFile(path)
	return cfg, path, err
}

// LoadFile đọc cấu hình từ một file cụ thể.
func LoadFile(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("không đọc được file cấu hình %s: %w", path, err)
	}
	// Notepad trên Windows có thể lưu kèm BOM (3 byte EF BB BF ở đầu file) => bỏ đi, nếu không JSON báo lỗi.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	// Unmarshal đè lên giá trị mặc định: trường nào không có trong file thì giữ mặc định.
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("file cấu hình %s sai định dạng JSON: %w", path, err)
	}
	if err := applyEnv(&cfg, os.LookupEnv); err != nil {
		return cfg, err
	}
	return cfg, cfg.Validate()
}

func findConfigFile() (string, error) {
	if p, ok := os.LookupEnv("TGTG_CONFIG"); ok && p != "" {
		return p, nil
	}
	candidates := []string{"config.json"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "config.json"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("không tìm thấy config.json (đã tìm: %s). Hãy sao chép config.example.json thành config.json và điền thông tin kết nối",
		strings.Join(candidates, ", "))
}

// applyEnv ghi đè cấu hình bằng biến môi trường TGTG_*.
// lookup được truyền vào (thay vì gọi thẳng os.LookupEnv) để test dễ dàng.
func applyEnv(cfg *Config, lookup func(string) (string, bool)) error {
	str := map[string]*string{
		"TGTG_SERVER_HOST":       &cfg.Server.Host,
		"TGTG_DB_HOST":           &cfg.Database.Host,
		"TGTG_DB_NAME":           &cfg.Database.Name,
		"TGTG_DB_SSLMODE":        &cfg.Database.SSLMode,
		"TGTG_DB_OWNER_USER":     &cfg.Database.OwnerUser,
		"TGTG_DB_OWNER_PASSWORD": &cfg.Database.OwnerPassword,
		"TGTG_DB_APP_USER":       &cfg.Database.AppUser,
		"TGTG_DB_APP_PASSWORD":   &cfg.Database.AppPassword,
	}
	for key, ptr := range str {
		if v, ok := lookup(key); ok {
			*ptr = v
		}
	}
	ints := map[string]*int{
		"TGTG_SERVER_PORT": &cfg.Server.Port,
		"TGTG_DB_PORT":     &cfg.Database.Port,
	}
	for key, ptr := range ints {
		if v, ok := lookup(key); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("biến môi trường %s phải là số, nhận được %q", key, v)
			}
			*ptr = n
		}
	}
	return nil
}

// Validate kiểm tra các trường bắt buộc. Gom tất cả lỗi để người dùng sửa 1 lần.
func (c Config) Validate() error {
	var errs []error
	req := func(val, name string) {
		if strings.TrimSpace(val) == "" {
			errs = append(errs, fmt.Errorf("thiếu %s", name))
		}
	}
	req(c.Database.Host, "database.host")
	req(c.Database.Name, "database.name")
	req(c.Database.OwnerUser, "database.owner_user")
	req(c.Database.OwnerPassword, "database.owner_password")
	req(c.Database.AppUser, "database.app_user")
	req(c.Database.AppPassword, "database.app_password")
	req(c.Bootstrap.AdminUsername, "bootstrap.admin_username")
	req(c.Bootstrap.AdminPassword, "bootstrap.admin_password")

	if c.Database.AppUser != "" && c.Database.AppUser == c.Database.OwnerUser {
		errs = append(errs, errors.New("database.app_user phải khác database.owner_user (user ứng dụng không được có quyền DELETE)"))
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		errs = append(errs, fmt.Errorf("server.port không hợp lệ: %d", c.Server.Port))
	}
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		errs = append(errs, fmt.Errorf("database.port không hợp lệ: %d", c.Database.Port))
	}
	if len(errs) > 0 {
		return fmt.Errorf("cấu hình không hợp lệ: %w", errors.Join(errs...))
	}
	return nil
}

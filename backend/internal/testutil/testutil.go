// Package testutil: hỗ trợ test tích hợp chạy trên PostgreSQL thật.
//
// Mỗi gói test dùng 1 CSDL riêng (tạo lại mỗi lần chạy) và 1 user ứng dụng riêng,
// nên các gói chạy song song không đụng nhau và không đụng CSDL thật.
// Bỏ qua nếu chưa đặt TGTG_TEST_DB_OWNER_PASSWORD.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"

	"gorm.io/gorm"

	"tgtg-sales/internal/bootstrap"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/db"
)

// AdminPassword: mật khẩu admin gốc trong CSDL test.
const AdminPassword = "Admin@123"

type Env struct {
	Config config.Config
	DB     *gorm.DB // kết nối bằng user ứng dụng (giống khi chạy thật)
	Owner  *sql.DB  // kết nối owner: dùng để chuẩn bị dữ liệu test (ví dụ duyệt tài khoản)
}

// Setup tạo lại CSDL dbName và chạy toàn bộ bootstrap.
// Trả về skip != "" nếu không có cấu hình DB test (khi đó env = nil).
func Setup(dbName string) (env *Env, skip string, err error) {
	pw := os.Getenv("TGTG_TEST_DB_OWNER_PASSWORD")
	if pw == "" {
		return nil, "chưa đặt TGTG_TEST_DB_OWNER_PASSWORD - bỏ qua test tích hợp", nil
	}
	cfg := config.Default()
	cfg.Database.Host = envOr("TGTG_TEST_DB_HOST", "localhost")
	cfg.Database.Port, _ = strconv.Atoi(envOr("TGTG_TEST_DB_PORT", "5432"))
	cfg.Database.OwnerUser = envOr("TGTG_TEST_DB_OWNER_USER", "admin")
	cfg.Database.OwnerPassword = pw
	cfg.Database.AppUser = "app_" + dbName
	cfg.Database.AppPassword = "AppTest@123"
	cfg.Bootstrap.AdminPassword = AdminPassword

	if err := recreate(cfg.Database, dbName); err != nil {
		return nil, "", fmt.Errorf("tạo CSDL test %s: %w", dbName, err)
	}
	cfg.Database.Name = dbName

	ctx := context.Background()
	gdb, err := bootstrap.Run(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		return nil, "", err
	}
	owner, _, err := db.OpenOwner(ctx, cfg.Database)
	if err != nil {
		return nil, "", err
	}
	return &Env{Config: cfg, DB: gdb, Owner: owner}, "", nil
}

func (e *Env) Close() {
	if s, err := e.DB.DB(); err == nil {
		s.Close()
	}
	e.Owner.Close()
}

// recreate xoá và tạo lại CSDL test (CHỈ CSDL test, tên luôn bắt đầu bằng tgtg_test).
func recreate(c config.DatabaseConfig, dbName string) error {
	if len(dbName) < 9 || dbName[:9] != "tgtg_test" {
		return fmt.Errorf("tên CSDL test phải bắt đầu bằng tgtg_test, nhận %q", dbName)
	}
	c.Name = "postgres"
	conn, _, err := db.OpenOwner(context.Background(), c)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.Exec(`DROP DATABASE IF EXISTS ` + dbName + ` WITH (FORCE)`); err != nil {
		return err
	}
	_, err = conn.Exec(`CREATE DATABASE ` + dbName)
	return err
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

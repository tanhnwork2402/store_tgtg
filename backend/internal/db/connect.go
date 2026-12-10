// Package db quản lý kết nối PostgreSQL, migration, user ứng dụng và các tiện ích GORM dùng chung.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // đăng ký driver "pgx" cho database/sql (dấu _ = chỉ cần chạy init của gói)
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"tgtg-sales/internal/config"
)

// DSN tạo chuỗi kết nối dạng key=value. Giá trị được đặt trong dấu nháy đơn và escape
// nên mật khẩu chứa ký tự đặc biệt (@, ', \, khoảng trắng) vẫn đúng.
// Không dùng dạng URL postgres://user:pass@host vì ký tự @ trong mật khẩu sẽ làm hỏng URL.
func DSN(c config.DatabaseConfig, user, password string) string {
	q := func(s string) string {
		s = strings.ReplaceAll(s, `\`, `\\`)
		s = strings.ReplaceAll(s, `'`, `\'`)
		return "'" + s + "'"
	}
	return strings.Join([]string{
		"host=" + q(c.Host),
		"port=" + strconv.Itoa(c.Port),
		"dbname=" + q(c.Name),
		"user=" + q(user),
		"password=" + q(password),
		"sslmode=" + q(c.SSLMode),
		"application_name='tgtg-sales'",
		"connect_timeout=5",
	}, " ")
}

// OpenOwner mở kết nối database/sql bằng tài khoản chủ CSDL (dùng cho migration, cấp quyền).
func OpenOwner(ctx context.Context, c config.DatabaseConfig) (*sql.DB, error) {
	sqlDB, err := sql.Open("pgx", DSN(c, c.OwnerUser, c.OwnerPassword))
	if err != nil {
		return nil, err
	}
	if err := ping(ctx, sqlDB); err != nil {
		sqlDB.Close()
		return nil, FriendlyError(err, c, c.OwnerUser)
	}
	return sqlDB, nil
}

// OpenApp mở *gorm.DB bằng user ứng dụng (không có quyền DELETE) và gắn callback chặn Delete().
func OpenApp(ctx context.Context, c config.DatabaseConfig) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.Open(DSN(c, c.AppUser, c.AppPassword)), &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "[gorm] ", log.LstdFlags), logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true, // KHÔNG in giá trị tham số (tránh lộ mật khẩu băm, CCCD...)
		}),
		NowFunc: func() time.Time { return time.Now() },
	})
	if err != nil {
		return nil, FriendlyError(err, c, c.AppUser)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	if err := ping(ctx, sqlDB); err != nil {
		sqlDB.Close()
		return nil, FriendlyError(err, c, c.AppUser)
	}
	if err := RegisterCallbacks(gdb); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return gdb, nil
}

func ping(ctx context.Context, sqlDB *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return sqlDB.PingContext(ctx)
}

// FriendlyError đổi lỗi kết nối kỹ thuật thành thông báo tiếng Việt dễ hiểu (vẫn giữ lỗi gốc để tra cứu).
func FriendlyError(err error, c config.DatabaseConfig, user string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "28P01", "28000":
			return fmt.Errorf("sai tên đăng nhập hoặc mật khẩu PostgreSQL cho user %q: %w", user, err)
		case "3D000":
			return fmt.Errorf("CSDL %q chưa tồn tại trên máy chủ PostgreSQL. Hãy tạo CSDL trước: %w", c.Name, err)
		}
	}
	msg := err.Error()
	if strings.Contains(msg, "connection refused") || strings.Contains(msg, "timeout") || strings.Contains(msg, "no such host") {
		return fmt.Errorf("không kết nối được PostgreSQL tại %s:%d. Kiểm tra dịch vụ PostgreSQL đã chạy và cấu hình host/port: %w",
			c.Host, c.Port, err)
	}
	return fmt.Errorf("lỗi kết nối PostgreSQL: %w", err)
}

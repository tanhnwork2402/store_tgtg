// Package bootstrap: các bước chạy lúc khởi động để CSDL sẵn sàng.
//
//  1. Kết nối bằng tài khoản owner (kiểm tra kết nối)
//  2. Tạo/cập nhật user ứng dụng (không có quyền DELETE)
//  3. Chạy migration (tạo bảng)
//  4. Cấp quyền cho user ứng dụng
//  5. Mở kết nối GORM bằng user ứng dụng
//  6. Tạo tài khoản admin gốc nếu chưa có
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/user"
)

// Run thực hiện toàn bộ các bước khởi động và trả về *gorm.DB (user ứng dụng) để server dùng.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger) (*gorm.DB, error) {
	dc := cfg.Database
	log.Info("kết nối PostgreSQL", "host", dc.Host, "port", dc.Port, "db", dc.Name, "user", dc.OwnerUser)
	owner, err := db.OpenOwner(ctx, dc)
	if err != nil {
		return nil, err
	}
	// Kết nối owner chỉ dùng lúc khởi động, xong thì đóng (defer chạy khi hàm Run kết thúc).
	defer owner.Close()

	if err := db.EnsureAppRole(ctx, owner, dc); err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, owner, log); err != nil {
		return nil, err
	}
	if err := db.GrantAppPrivileges(ctx, owner, dc); err != nil {
		return nil, err
	}
	log.Info("đã cấp quyền cho user ứng dụng (không có DELETE)", "user", dc.AppUser)

	gdb, err := db.OpenApp(ctx, dc)
	if err != nil {
		return nil, err
	}
	created, err := EnsureSystemAdmin(ctx, gdb, cfg.Bootstrap)
	if err != nil {
		if sqlDB, e := gdb.DB(); e == nil {
			sqlDB.Close()
		}
		return nil, err
	}
	if created {
		log.Warn("đã tạo tài khoản admin gốc - hãy đăng nhập và đổi mật khẩu ngay", "username", cfg.Bootstrap.AdminUsername)
	}
	return gdb, nil
}

// EnsureSystemAdmin tạo tài khoản admin gốc (is_system = true) nếu CSDL chưa có.
// Đã có rồi thì không làm gì - đổi mật khẩu trong config.json KHÔNG ghi đè mật khẩu admin.
// Trả về true nếu vừa tạo mới.
func EnsureSystemAdmin(ctx context.Context, gdb *gorm.DB, bc config.BootstrapConfig) (bool, error) {
	var count int64
	if err := gdb.WithContext(ctx).Model(&user.User{}).Where("is_system").Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}

	hash, err := auth.HashPassword(bc.AdminPassword)
	if err != nil {
		return false, err
	}
	now := time.Now()
	admin := user.User{
		Username:           strings.TrimSpace(bc.AdminUsername),
		PasswordHash:       hash,
		FullName:           bc.AdminFullName,
		Status:             user.StatusActive,
		IsSystem:           true,
		MustChangePassword: true, // bắt buộc đổi mật khẩu ở lần đăng nhập đầu
		PasswordChangedAt:  &now,
	}
	var rows int64
	err = db.WithTx(ctx, gdb, 0, func(tx *gorm.DB) error {
		// ON CONFLICT DO NOTHING: nếu 2 tiến trình cùng khởi động, unique index chỉ cho 1 admin gốc.
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&admin)
		rows = res.RowsAffected
		return res.Error
	})
	if err != nil {
		return false, fmt.Errorf("tạo tài khoản admin gốc thất bại: %w", err)
	}
	if rows == 0 {
		return false, errors.New("không tạo được admin gốc: tên đăng nhập đã tồn tại hoặc admin gốc vừa được tạo bởi tiến trình khác")
	}
	return true, nil
}

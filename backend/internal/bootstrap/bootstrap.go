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

	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/user"
)

// Run thực hiện toàn bộ các bước khởi động và trả về *gorm.DB (user ứng dụng) để server dùng.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger) (*gorm.DB, error) {
	dc := cfg.Database
	log.Info("kết nối PostgreSQL", "host", dc.Host, "port", dc.Port, "db", dc.Name, "user", dc.OwnerUser)
	owner, dbCreated, err := db.OpenOwner(ctx, dc)
	if err != nil {
		return nil, err
	}
	if dbCreated {
		log.Info("CSDL chưa có nên đã tự tạo mới", "db", dc.Name)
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
	if err := EnsureAdminRole(ctx, gdb); err != nil {
		if sqlDB, e := gdb.DB(); e == nil {
			sqlDB.Close()
		}
		return nil, fmt.Errorf("gán vai trò quản trị: %w", err)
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

// EnsureAdminRole (chạy mỗi lần khởi động, idempotent):
//   - vai trò ADMIN có đủ MỌI quyền đang hoạt động (quyền mới thêm ở migration sau tự được cấp);
//   - admin gốc luôn có vai trò ADMIN.
//
// Đây là dữ liệu khởi tạo, không phải kiểm tra quyền, nên dùng mã vai trò 'ADMIN' không trái quy tắc 7.
func EnsureAdminRole(ctx context.Context, gdb *gorm.DB) error {
	return db.WithTx(ctx, gdb, 0, func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO role_permissions (role_id, permission_id)
			SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
			WHERE r.code = 'ADMIN' AND p.is_active
			ON CONFLICT (role_id, permission_id) DO UPDATE
			SET is_active = true, revoked_at = NULL, revoked_by = NULL
			WHERE NOT role_permissions.is_active`).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO user_roles (user_id, role_id)
			SELECT u.id, r.id FROM users u CROSS JOIN roles r
			WHERE u.is_system AND r.code = 'ADMIN'
			ON CONFLICT (user_id, role_id) DO UPDATE
			SET is_active = true, revoked_at = NULL, revoked_by = NULL
			WHERE NOT user_roles.is_active`).Error
	})
}

// ResetSystemAdmin (lệnh --reset-admin): đặt lại mật khẩu admin gốc về bootstrap.admin_password trong config.json,
// bắt đổi mật khẩu ở lần đăng nhập tới, mở khoá, đăng xuất mọi phiên cũ và ghi nhật ký.
// Dùng khi quên mật khẩu admin gốc: chỉ người mở được máy chủ và file cấu hình mới làm được.
func ResetSystemAdmin(ctx context.Context, gdb *gorm.DB, bc config.BootstrapConfig) (string, error) {
	hash, err := auth.HashPassword(bc.AdminPassword)
	if err != nil {
		return "", err
	}
	var u user.User
	err = db.WithTx(ctx, gdb, 0, func(tx *gorm.DB) error {
		if err := tx.Where("is_system").First(&u).Error; err != nil {
			return fmt.Errorf("không tìm thấy tài khoản admin gốc: %w", err)
		}
		now := time.Now()
		if err := tx.Model(&user.User{}).Where("id = ?", u.ID).Updates(map[string]any{
			"password_hash": hash, "must_change_password": true, "password_changed_at": now,
			"failed_login_count": 0, "locked_until": nil, "status": user.StatusActive,
		}).Error; err != nil {
			return err
		}
		if err := (auth.Repository{}).RevokeAllSessions(tx, u.ID, now); err != nil {
			return err
		}
		return audit.Log(tx, audit.Entry{
			Action: audit.ActionResetPassword, EntityType: "users", EntityID: u.ID,
			Description: "Đặt lại mật khẩu admin gốc " + u.Username + " bằng lệnh --reset-admin trên máy chủ",
		})
	})
	return u.Username, err
}

package bootstrap

// Test tích hợp: chạy trên PostgreSQL thật, trong CSDL riêng "tgtg_test" (tạo mới mỗi lần chạy).
// Bỏ qua nếu chưa đặt biến môi trường TGTG_TEST_DB_OWNER_PASSWORD. Ví dụ:
//
//	TGTG_TEST_DB_OWNER_USER=admin TGTG_TEST_DB_OWNER_PASSWORD='Admin@123' go test ./...

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/user"
)

const testDBName = "tgtg_test"

var (
	testCfg   config.Config
	testGDB   *gorm.DB
	testOwner *sql.DB
	skipMsg   string
)

func TestMain(m *testing.M) {
	code := func() int {
		pw := os.Getenv("TGTG_TEST_DB_OWNER_PASSWORD")
		if pw == "" {
			skipMsg = "chưa đặt TGTG_TEST_DB_OWNER_PASSWORD - bỏ qua test tích hợp"
			return m.Run()
		}
		testCfg = config.Default()
		testCfg.Database.Host = envOr("TGTG_TEST_DB_HOST", "localhost")
		testCfg.Database.Port, _ = strconv.Atoi(envOr("TGTG_TEST_DB_PORT", "5432"))
		testCfg.Database.OwnerUser = envOr("TGTG_TEST_DB_OWNER_USER", "admin")
		testCfg.Database.OwnerPassword = pw
		testCfg.Database.AppUser = "tgtg_app_test"
		testCfg.Database.AppPassword = "App'Test@123" // có dấu nháy để kiểm tra escape
		testCfg.Bootstrap.AdminPassword = "Admin@123"

		if err := recreateTestDB(); err != nil {
			panic(err)
		}
		testCfg.Database.Name = testDBName
		ctx := context.Background()
		log := slog.New(slog.NewTextHandler(io.Discard, nil))

		var err error
		// Chạy 2 lần: lần 2 phải không lỗi, không tạo trùng (idempotent).
		for i := 0; i < 2; i++ {
			if testGDB != nil {
				s, _ := testGDB.DB()
				s.Close()
			}
			if testGDB, err = Run(ctx, testCfg, log); err != nil {
				panic("bootstrap lần " + strconv.Itoa(i+1) + ": " + err.Error())
			}
		}
		if testOwner, _, err = db.OpenOwner(ctx, testCfg.Database); err != nil {
			panic(err)
		}
		defer testOwner.Close()
		return m.Run()
	}()
	os.Exit(code)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// recreateTestDB xoá CSDL test (chỉ CSDL test, không đụng CSDL thật). KHÔNG tạo lại:
// lần chạy Run đầu tiên phải tự tạo CSDL (giống máy mới cài PostgreSQL).
func recreateTestDB() error {
	c := testCfg.Database
	c.Name = "postgres"
	conn, _, err := db.OpenOwner(context.Background(), c)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(`DROP DATABASE IF EXISTS ` + testDBName + ` WITH (FORCE)`)
	return err
}

func need(t *testing.T) {
	t.Helper()
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func rootAdmin(t *testing.T) user.User {
	t.Helper()
	var u user.User
	if err := testGDB.Where("is_system").Take(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func TestBootstrap_CreatesSingleSystemAdmin(t *testing.T) {
	need(t)
	var n int64
	testGDB.Model(&user.User{}).Where("is_system").Count(&n)
	if n != 1 {
		t.Fatalf("số admin gốc = %d, muốn 1 (chạy bootstrap 2 lần không được tạo trùng)", n)
	}
	u := rootAdmin(t)
	if u.Username != "admin" || u.Status != user.StatusActive || !u.MustChangePassword {
		t.Errorf("admin gốc sai: %+v", u)
	}
	if ok, err := auth.VerifyPassword("Admin@123", u.PasswordHash); err != nil || !ok {
		t.Errorf("mật khẩu admin gốc không khớp config: ok=%v err=%v", ok, err)
	}
}

func TestMigrationVersion(t *testing.T) {
	need(t)
	s, _ := testGDB.DB()
	v, err := db.MigrationVersion(context.Background(), s)
	if err != nil || v < 2 {
		t.Fatalf("phiên bản migration = %d, err = %v", v, err)
	}
}

func TestAppUser_HasNoDeletePrivilege(t *testing.T) {
	need(t)
	err := testGDB.Exec(`DELETE FROM users WHERE id = -1`).Error
	if pgCode(err) != "42501" { // 42501 = insufficient_privilege
		t.Fatalf("user ứng dụng phải bị từ chối DELETE (42501), nhận: %v", err)
	}
	err = testGDB.Exec(`UPDATE audit_logs SET description = 'x' WHERE id = -1`).Error
	if pgCode(err) != "42501" {
		t.Fatalf("user ứng dụng không được UPDATE audit_logs, nhận: %v", err)
	}
}

func TestOwner_DeleteBlockedByTrigger(t *testing.T) {
	need(t)
	// Kể cả tài khoản quản trị DB cũng bị trigger chặn.
	_, err := testOwner.Exec(`DELETE FROM audit_logs`)
	if pgCode(err) != "23001" { // 23001 = restrict_violation (do prevent_hard_delete)
		t.Fatalf("DELETE phải bị trigger chặn, nhận: %v", err)
	}
	_, err = testOwner.Exec(`TRUNCATE audit_logs`)
	if pgCode(err) != "23001" {
		t.Fatalf("TRUNCATE phải bị trigger chặn, nhận: %v", err)
	}
}

func TestGormDelete_BlockedByCallback(t *testing.T) {
	need(t)
	err := testGDB.Delete(&user.User{}, 999999).Error
	if !errors.Is(err, db.ErrHardDelete) {
		t.Fatalf("Delete() của GORM phải bị chặn, nhận: %v", err)
	}
}

func TestSystemAdmin_CannotBeLockedOrDeleted(t *testing.T) {
	need(t)
	root := rootAdmin(t)
	ctx := context.Background()

	err := db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error {
		return tx.Model(&user.User{}).Where("id = ?", root.ID).Update("status", user.StatusLocked).Error
	})
	if pgCode(err) != "23001" {
		t.Errorf("khoá admin gốc phải bị chặn, nhận: %v", err)
	}
	err = db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error {
		return db.SoftDelete(tx, &user.User{}, root.ID, root.ID, "thử")
	})
	if pgCode(err) != "23001" {
		t.Errorf("xoá mềm admin gốc phải bị chặn, nhận: %v", err)
	}
	if rootAdmin(t).IsDeleted {
		t.Fatal("admin gốc đã bị xoá!")
	}
}

func TestSoftDelete_Restore_AndAudit(t *testing.T) {
	need(t)
	ctx := context.Background()
	root := rootAdmin(t)

	u := user.User{Username: "chiensi01", PasswordHash: "x", FullName: "Nguyễn Văn A", Status: user.StatusPending, CreatedBy: &root.ID}
	if err := db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error { return tx.Create(&u).Error }); err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 {
		t.Fatal("Create không trả về ID")
	}

	if err := db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error {
		return db.SoftDelete(tx, &user.User{}, u.ID, root.ID, "nghỉ việc")
	}); err != nil {
		t.Fatal(err)
	}

	// Scope NotDeleted phải lọc bỏ bản ghi đã xoá.
	var n int64
	testGDB.Model(&user.User{}).Scopes(db.NotDeleted).Where("id = ?", u.ID).Count(&n)
	if n != 0 {
		t.Error("NotDeleted không lọc bản ghi đã xoá mềm")
	}
	// Xoá lần 2 => báo không tìm thấy.
	err := db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error {
		return db.SoftDelete(tx, &user.User{}, u.ID, root.ID, "lần 2")
	})
	if !errors.Is(err, db.ErrNotFoundOrDeleted) {
		t.Errorf("xoá lần 2 phải trả ErrNotFoundOrDeleted, nhận: %v", err)
	}

	// Trigger tự gán updated_by từ app.user_id.
	var got user.User
	testGDB.Take(&got, u.ID)
	if !got.IsDeleted || got.DeletedBy == nil || *got.DeletedBy != root.ID || got.UpdatedBy == nil || *got.UpdatedBy != root.ID {
		t.Errorf("thông tin xoá mềm sai: deleted=%v deleted_by=%v updated_by=%v", got.IsDeleted, got.DeletedBy, got.UpdatedBy)
	}

	// audit_logs ghi đúng người, đúng cột thay đổi, không lộ mật khẩu băm.
	var log struct {
		UserID        *int64
		Username      *string
		Action        string
		ChangedFields string
		OldData       string
	}
	err = testGDB.Raw(`SELECT user_id, username, action, array_to_string(changed_fields, ',') AS changed_fields, old_data::text AS old_data
		FROM audit_logs WHERE entity_type = 'users' AND entity_id = ? ORDER BY id DESC LIMIT 1`, u.ID).Scan(&log).Error
	if err != nil {
		t.Fatal(err)
	}
	if log.UserID == nil || *log.UserID != root.ID || log.Username == nil || *log.Username != "admin" || log.Action != "UPDATE" {
		t.Errorf("audit log sai: %+v", log)
	}
	if log.ChangedFields != "delete_reason,deleted_at,deleted_by,is_deleted" {
		t.Errorf("changed_fields = %q", log.ChangedFields)
	}
	if len(log.OldData) == 0 || strings.Contains(log.OldData, "password_hash") {
		t.Errorf("old_data rỗng hoặc lộ password_hash: %s", log.OldData)
	}

	// Khôi phục từ thùng rác.
	if err := db.WithTx(ctx, testGDB, root.ID, func(tx *gorm.DB) error {
		return db.Restore(tx, &user.User{}, u.ID)
	}); err != nil {
		t.Fatal(err)
	}
	testGDB.Model(&user.User{}).Scopes(db.NotDeleted).Where("id = ?", u.ID).Count(&n)
	if n != 1 {
		t.Error("khôi phục thất bại")
	}
}

// Minh hoạ cạm bẫy của GORM: Updates(struct) bỏ qua giá trị rỗng (false), phải dùng map.
func TestGormUpdates_ZeroValueNeedsMap(t *testing.T) {
	need(t)
	ctx := context.Background()
	u := user.User{Username: "canbo01", PasswordHash: "x", FullName: "Trần Thị B", Status: user.StatusActive, MustChangePassword: true}
	if err := db.WithTx(ctx, testGDB, 0, func(tx *gorm.DB) error { return tx.Create(&u).Error }); err != nil {
		t.Fatal(err)
	}
	var got user.User

	_ = db.WithTx(ctx, testGDB, 0, func(tx *gorm.DB) error {
		return tx.Model(&user.User{ID: u.ID}).Updates(user.User{MustChangePassword: false}).Error
	})
	testGDB.Take(&got, u.ID)
	if !got.MustChangePassword {
		t.Fatal("GORM đã đổi hành vi: Updates(struct) giờ ghi cả false - xem lại quy ước")
	}

	if err := db.WithTx(ctx, testGDB, 0, func(tx *gorm.DB) error {
		return tx.Model(&user.User{ID: u.ID}).Updates(map[string]any{"must_change_password": false}).Error
	}); err != nil {
		t.Fatal(err)
	}
	testGDB.Take(&got, u.ID)
	if got.MustChangePassword {
		t.Fatal("Updates(map) phải ghi được giá trị false")
	}
}

func TestResetSystemAdmin(t *testing.T) {
	need(t)
	ctx := context.Background()
	u := rootAdmin(t)
	// giả lập: admin đã đổi sang mật khẩu khác (rồi quên), đang có 1 phiên đăng nhập
	other, _ := auth.HashPassword("MatKhauDaQuen1")
	if err := db.WithTx(ctx, testGDB, 0, func(tx *gorm.DB) error {
		if err := tx.Model(&user.User{}).Where("id = ?", u.ID).
			Updates(map[string]any{"password_hash": other, "must_change_password": false, "failed_login_count": 7}).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO user_sessions (user_id, token_hash, expires_at) VALUES (?, 'reset-test', now() + interval '1 day')`, u.ID).Error
	}); err != nil {
		t.Fatal(err)
	}

	name, err := ResetSystemAdmin(ctx, testGDB, testCfg.Bootstrap)
	if err != nil || name != u.Username {
		t.Fatalf("reset lỗi: %v (%q)", err, name)
	}
	got := rootAdmin(t)
	if ok, _ := auth.VerifyPassword(testCfg.Bootstrap.AdminPassword, got.PasswordHash); !ok {
		t.Fatal("mật khẩu chưa về bootstrap.admin_password")
	}
	if !got.MustChangePassword || got.FailedLoginCount != 0 {
		t.Fatalf("phải bắt đổi mật khẩu và xoá số lần sai: %+v", got)
	}
	var open int64
	testGDB.Table("user_sessions").Where("user_id = ? AND revoked_at IS NULL", u.ID).Count(&open)
	if open != 0 {
		t.Fatalf("còn %d phiên chưa bị đăng xuất", open)
	}
	var logs int64
	testGDB.Table("audit_logs").Where("action = 'RESET_PASSWORD' AND entity_id = ? AND description LIKE '%--reset-admin%'", u.ID).Count(&logs)
	if logs != 1 {
		t.Fatalf("muốn 1 dòng nhật ký đặt lại mật khẩu, có %d", logs)
	}
}

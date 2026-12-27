package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tgtg-sales/internal/config"
)

// EnsureAppRole tạo (hoặc cập nhật mật khẩu) user Postgres mà ứng dụng dùng khi chạy.
// Chạy bằng kết nối owner. Gọi mỗi lần khởi động: mật khẩu trong config.json luôn là nguồn sự thật.
//
// CREATE ROLE không nhận tham số $1 cho tên/mật khẩu, nên dùng format() của Postgres
// với %I (quote tên) và %L (quote chuỗi) để tránh SQL injection.
func EnsureAppRole(ctx context.Context, owner *sql.DB, c config.DatabaseConfig) error {
	var exists bool
	if err := owner.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, c.AppUser).Scan(&exists); err != nil {
		return err
	}
	tmpl := `SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', $1::text, $2::text)`
	if exists {
		tmpl = `SELECT format('ALTER ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', $1::text, $2::text)`
	}
	var stmt string
	if err := owner.QueryRowContext(ctx, tmpl, c.AppUser, c.AppPassword).Scan(&stmt); err != nil {
		return err
	}
	if _, err := owner.ExecContext(ctx, stmt); err != nil {
		// Không đưa stmt vào thông báo lỗi vì có chứa mật khẩu.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "42501" {
			return fmt.Errorf("user %q không có quyền tạo user PostgreSQL (cần SUPERUSER hoặc CREATEROLE)", c.OwnerUser)
		}
		return fmt.Errorf("không tạo/cập nhật được user ứng dụng %q: %s", c.AppUser, safePgMessage(err))
	}
	return nil
}

// GrantAppPrivileges cấp quyền cho user ứng dụng. Chạy SAU migration, mỗi lần khởi động
// (idempotent - chạy lại nhiều lần không sao), nên bảng mới thêm ở migration sau tự được cấp quyền.
//
//   - Mọi bảng: SELECT, INSERT, UPDATE. TUYỆT ĐỐI KHÔNG có DELETE, TRUNCATE (quy tắc 1).
//   - Bảng nhật ký (chỉ INSERT): thu hồi UPDATE.
//   - Bảng goose_db_version: chỉ SELECT (để màn hình kiểm tra xem phiên bản migration).
func GrantAppPrivileges(ctx context.Context, owner *sql.DB, c config.DatabaseConfig) error {
	var dbName string
	if err := owner.QueryRowContext(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
		return err
	}
	app := quoteIdent(c.AppUser)
	stmts := []string{
		"GRANT CONNECT ON DATABASE " + quoteIdent(dbName) + " TO " + app,
		"GRANT USAGE ON SCHEMA public TO " + app,
		"GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO " + app,
		"REVOKE DELETE, TRUNCATE, REFERENCES, TRIGGER ON ALL TABLES IN SCHEMA public FROM " + app,
		"GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO " + app,
		"REVOKE INSERT, UPDATE ON public.goose_db_version FROM " + app,
	}
	// Bảng chỉ được INSERT (nhật ký). Thêm tên bảng vào đây khi tạo ở giai đoạn sau.
	for _, t := range appendOnlyTables {
		stmts = append(stmts, "REVOKE UPDATE ON public."+quoteIdent(t)+" FROM "+app)
	}
	tx, err := owner.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range stmts {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("cấp quyền thất bại (%s): %w", s, err)
		}
	}
	return tx.Commit()
}

// appendOnlyTables: các bảng chỉ INSERT, không UPDATE.
var appendOnlyTables = []string{"audit_logs", "login_history", "product_price_history", "order_revisions"}

func quoteIdent(s string) string {
	return pgx.Identifier{s}.Sanitize()
}

func safePgMessage(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code + " " + pgErr.Message
	}
	return "lỗi không xác định"
}

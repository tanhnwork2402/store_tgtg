package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/pressly/goose/v3"

	"tgtg-sales/migrations"
)

// Migrate chạy mọi migration chưa áp dụng (nhúng sẵn trong binary). Chạy bằng kết nối owner.
// goose lưu các phiên bản đã chạy trong bảng goose_db_version, nên chạy lại không bị trùng.
func Migrate(ctx context.Context, owner *sql.DB, log *slog.Logger) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, owner, migrations.FS)
	if err != nil {
		return fmt.Errorf("khởi tạo migration: %w", err)
	}
	results, err := provider.Up(ctx)
	for _, r := range results {
		log.Info("đã chạy migration", "file", r.Source.Path, "thời_gian", r.Duration)
	}
	if err != nil {
		return fmt.Errorf("chạy migration thất bại: %w", err)
	}
	return nil
}

// MigrationVersion trả về số phiên bản migration mới nhất đã áp dụng (dùng cho màn hình kiểm tra).
func MigrationVersion(ctx context.Context, conn *sql.DB) (int64, error) {
	var v sql.NullInt64
	err := conn.QueryRowContext(ctx,
		`SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&v)
	return v.Int64, err
}

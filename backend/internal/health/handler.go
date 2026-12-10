// Package health: API kiểm tra tình trạng hệ thống (kết nối CSDL, phiên bản migration).
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"gorm.io/gorm"

	"tgtg-sales/internal/db"
)

type Response struct {
	Status     string       `json:"status"` // "ok" | "error"
	AppVersion string       `json:"app_version"`
	ServerTime time.Time    `json:"server_time"`
	Database   DatabaseInfo `json:"database"`
}

type DatabaseInfo struct {
	Connected        bool   `json:"connected"`
	Name             string `json:"name,omitempty"`
	User             string `json:"user,omitempty"`
	ServerVersion    string `json:"server_version,omitempty"`
	MigrationVersion int64  `json:"migration_version"`
	Error            string `json:"error,omitempty"`
}

// Handler trả về http.HandlerFunc. Dùng closure để "bơm" gdb và version vào handler.
func Handler(gdb *gorm.DB, appVersion string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := Response{Status: "ok", AppVersion: appVersion, ServerTime: time.Now()}
		resp.Database = check(r.Context(), gdb)
		code := http.StatusOK
		if !resp.Database.Connected {
			resp.Status = "error"
			code = http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(resp)
	}
}

func check(ctx context.Context, gdb *gorm.DB) DatabaseInfo {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	sqlDB, err := gdb.DB()
	if err == nil {
		err = sqlDB.PingContext(ctx)
	}
	if err != nil {
		return DatabaseInfo{Error: "Không kết nối được CSDL"}
	}
	info := DatabaseInfo{Connected: true}
	row := sqlDB.QueryRowContext(ctx, `SELECT current_database(), current_user, current_setting('server_version')`)
	if err := row.Scan(&info.Name, &info.User, &info.ServerVersion); err != nil {
		info.Error = "Không đọc được thông tin CSDL"
	}
	if v, err := db.MigrationVersion(ctx, sqlDB); err == nil {
		info.MigrationVersion = v
	}
	return info
}

// Package settings đọc cấu hình nghiệp vụ lưu trong bảng system_settings
// (chính sách mật khẩu, thời gian phiên...). Admin sửa được trên giao diện mà không cần sửa code.
package settings

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Các khoá cấu hình đang dùng (seed trong migration 00003).
const (
	KeyPasswordMinLength  = "password_min_length"
	KeyMaxFailedLogins    = "max_failed_logins"
	KeyLockoutMinutes     = "lockout_minutes"
	KeySessionIdleMinutes = "session_idle_minutes"
	KeySessionMaxHours    = "session_max_hours"
)

// Service đọc system_settings và cache trong ttl để không phải query DB ở mỗi request.
type Service struct {
	db  *gorm.DB
	ttl time.Duration

	mu       sync.Mutex // khoá để nhiều request đồng thời không đọc/ghi cache cùng lúc
	values   map[string]json.RawMessage
	loadedAt time.Time
}

// New tạo service. ttl = 0 => luôn đọc mới từ DB (dùng trong test).
func New(db *gorm.DB, ttl time.Duration) *Service {
	return &Service{db: db, ttl: ttl}
}

// Int trả về giá trị số của key; không có / sai kiểu / lỗi DB => def.
func (s *Service) Int(ctx context.Context, key string, def int) int {
	raw, ok := s.get(ctx, key)
	if !ok {
		return def
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		slog.Warn("system_settings sai kiểu số, dùng mặc định", "key", key, "mặc_định", def)
		return def
	}
	return n
}

// Invalidate xoá cache (gọi sau khi admin sửa cấu hình).
func (s *Service) Invalidate() {
	s.mu.Lock()
	s.values = nil
	s.mu.Unlock()
}

func (s *Service) get(ctx context.Context, key string) (json.RawMessage, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil || time.Since(s.loadedAt) > s.ttl {
		var rows []struct {
			Key   string
			Value json.RawMessage
		}
		if err := s.db.WithContext(ctx).Table("system_settings").Select("key, value").Scan(&rows).Error; err != nil {
			slog.Error("không đọc được system_settings", "lỗi", err)
			if s.values == nil {
				return nil, false
			}
		} else {
			s.values = make(map[string]json.RawMessage, len(rows))
			for _, r := range rows {
				s.values[r.Key] = r.Value
			}
			s.loadedAt = time.Now()
		}
	}
	v, ok := s.values[key]
	return v, ok
}

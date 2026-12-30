// Package system: các màn hình quản trị hệ thống (giai đoạn 7):
//   - cấu hình chính sách đăng nhập (system_settings),
//   - xem nhật ký hệ thống (audit_logs),
//   - thùng rác: xem và khôi phục bản ghi đã xoá mềm.
package system

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/settings"
)

// Settings: các cấu hình admin sửa được trên giao diện. Tên JSON trùng khoá trong system_settings.
type Settings struct {
	PasswordMinLength  int `json:"password_min_length"`
	MaxFailedLogins    int `json:"max_failed_logins"`
	LockoutMinutes     int `json:"lockout_minutes"`
	SessionIdleMinutes int `json:"session_idle_minutes"`
	SessionMaxHours    int `json:"session_max_hours"`
}

// settingRule: giới hạn hợp lệ + giá trị mặc định (dùng khi DB chưa có khoá) của 1 cấu hình.
type settingRule struct {
	key      string
	min, max int
	def      int
	desc     string
	get      func(*Settings) *int // trỏ tới trường tương ứng trong Settings
}

var settingRules = []settingRule{
	{settings.KeyPasswordMinLength, 6, 64, 8, "Độ dài tối thiểu của mật khẩu (ký tự)",
		func(s *Settings) *int { return &s.PasswordMinLength }},
	{settings.KeyMaxFailedLogins, 0, 100, 10, "Số lần nhập sai mật khẩu liên tiếp thì khoá tạm thời (0 = không khoá)",
		func(s *Settings) *int { return &s.MaxFailedLogins }},
	{settings.KeyLockoutMinutes, 1, 1440, 15, "Số phút khoá tài khoản sau khi nhập sai quá số lần cho phép",
		func(s *Settings) *int { return &s.LockoutMinutes }},
	{settings.KeySessionIdleMinutes, 0, 1440, 0, "Tự đăng xuất sau bao nhiêu phút không thao tác (0 = không tự đăng xuất)",
		func(s *Settings) *int { return &s.SessionIdleMinutes }},
	{settings.KeySessionMaxHours, 1, 8760, 720, "Thời gian tối đa của 1 phiên đăng nhập (giờ). 720 = 30 ngày",
		func(s *Settings) *int { return &s.SessionMaxHours }},
}

// Validate kiểm tra giới hạn từng cấu hình; lỗi trả theo tên trường để form hiện đúng ô.
func (in Settings) Validate() error {
	f := apperr.Fields{}
	for _, r := range settingRules {
		v := *r.get(&in)
		f.Check(v < r.min || v > r.max, r.key, fmt.Sprintf("Giá trị phải từ %d đến %d", r.min, r.max))
	}
	return f.Err()
}

// GetSettings đọc cấu hình hiện tại (khoá chưa có => giá trị mặc định).
func (s *Service) GetSettings(ctx context.Context) (*Settings, error) {
	var rows []struct {
		Key   string
		Value string
	}
	if err := s.db.WithContext(ctx).Table("system_settings").Select("key, value::text AS value").Scan(&rows).Error; err != nil {
		return nil, err
	}
	vals := map[string]string{}
	for _, r := range rows {
		vals[r.Key] = r.Value
	}
	out := &Settings{}
	for _, r := range settingRules {
		n := r.def
		if v, ok := vals[r.key]; ok {
			if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
				n = r.def
			}
		}
		*r.get(out) = n
	}
	return out, nil
}

// SaveSettings lưu cấu hình. Trigger audit_row_change tự ghi nhật ký giá trị cũ / mới của từng khoá.
// Sau khi lưu xoá cache của settings.Service để chính sách mới có hiệu lực ngay ở request kế tiếp.
func (s *Service) SaveSettings(ctx context.Context, actor *auth.Principal, in Settings) (*Settings, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		for _, r := range settingRules {
			// Upsert: khoá đã có thì chỉ đổi value (giữ mô tả); chưa có thì thêm kèm mô tả.
			// Trigger chỉ ghi log khi value thực sự đổi.
			if err := tx.Exec(`INSERT INTO system_settings (key, value, description) VALUES (?, to_jsonb(?::int), ?)
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value
				WHERE system_settings.value IS DISTINCT FROM EXCLUDED.value`,
				r.key, *r.get(&in), r.desc).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if s.settings != nil {
		s.settings.Invalidate()
	}
	return s.GetSettings(ctx)
}

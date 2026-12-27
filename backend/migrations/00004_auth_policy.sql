-- Chính sách xác thực đã chốt với người dùng (2026-12-10):
--   mật khẩu >= 8 ký tự; sai 10 lần khoá tạm 15 phút; KHÔNG tự đăng xuất khi không thao tác;
--   phiên đăng nhập tối đa 30 ngày; không bắt đổi mật khẩu định kỳ; không cấm dùng lại mật khẩu cũ.

-- +goose Up
UPDATE system_settings SET value = '10' WHERE key = 'max_failed_logins';
UPDATE system_settings SET value = '0',
    description = 'Tự đăng xuất sau bao nhiêu phút không thao tác (0 = không tự đăng xuất)'
    WHERE key = 'session_idle_minutes';
UPDATE system_settings SET value = '720',
    description = 'Thời gian tối đa của 1 phiên đăng nhập (giờ). 720 = 30 ngày'
    WHERE key = 'session_max_hours';

-- +goose Down
-- Cố ý để trống.

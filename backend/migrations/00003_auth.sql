-- Xác thực: phiên đăng nhập, lịch sử đăng nhập, yêu cầu đặt lại mật khẩu, cấu hình hệ thống.
-- Thiết kế: docs/database.dbml (nhóm auth + system_settings).

-- +goose Up
CREATE TYPE reset_request_status AS ENUM ('PENDING', 'DONE', 'REJECTED');

CREATE TABLE user_sessions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id),
    token_hash   varchar(64) NOT NULL UNIQUE,
    ip_address   inet,
    user_agent   varchar(500),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    revoked_at   timestamptz
);
CREATE INDEX idx_user_sessions_user ON user_sessions (user_id) WHERE revoked_at IS NULL;

CREATE TABLE login_history (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id            bigint REFERENCES users (id),
    username_attempted varchar(50) NOT NULL,
    success            boolean     NOT NULL,
    failure_reason     varchar(100),
    ip_address         inet,
    user_agent         varchar(500),
    created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_login_history_user ON login_history (user_id, created_at);
CREATE INDEX idx_login_history_time ON login_history (created_at);
COMMENT ON TABLE login_history IS 'Lịch sử đăng nhập (thành công và thất bại). Chỉ INSERT.';

CREATE TABLE password_reset_requests (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users (id),
    request_note varchar(255),
    status       reset_request_status NOT NULL DEFAULT 'PENDING',
    handled_by   bigint REFERENCES users (id),
    handled_at   timestamptz,
    handle_note  varchar(255),
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_pwd_reset_status ON password_reset_requests (status);
-- Mỗi người chỉ có tối đa 1 yêu cầu đang chờ => bấm "Quên mật khẩu" nhiều lần không sinh thêm.
CREATE UNIQUE INDEX uq_pwd_reset_pending ON password_reset_requests (user_id) WHERE status = 'PENDING';

CREATE TABLE system_settings (
    key         varchar(100) PRIMARY KEY,
    value       jsonb        NOT NULL,
    description varchar(255),
    updated_at  timestamptz  NOT NULL DEFAULT now(),
    updated_by  bigint REFERENCES users (id)
);

INSERT INTO system_settings (key, value, description) VALUES
    ('password_min_length',  '8',  'Độ dài tối thiểu của mật khẩu (ký tự)'),
    ('max_failed_logins',    '5',  'Số lần nhập sai mật khẩu liên tiếp thì khoá tạm thời'),
    ('lockout_minutes',      '15', 'Số phút khoá tài khoản sau khi nhập sai quá số lần cho phép'),
    ('session_idle_minutes', '60', 'Tự đăng xuất sau bao nhiêu phút không thao tác'),
    ('session_max_hours',    '12', 'Thời gian tối đa của 1 phiên đăng nhập (giờ)')
ON CONFLICT (key) DO NOTHING;

-- Phiên và lịch sử đăng nhập: không ghi audit_logs từng dòng (đã có login_history / sự kiện LOGIN, LOGOUT).
SELECT attach_standard_triggers('user_sessions',  p_audit => false, p_updated_at => false);
SELECT attach_standard_triggers('login_history',  p_audit => false, p_updated_at => false);
SELECT attach_standard_triggers('password_reset_requests', p_audit => true, p_updated_at => false);
SELECT attach_standard_triggers('system_settings');

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

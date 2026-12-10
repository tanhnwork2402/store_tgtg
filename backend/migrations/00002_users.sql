-- Bảng người dùng (theo docs/database.dbml).
-- Cột location_id sẽ được thêm ở giai đoạn 4 (khi có bảng locations).

-- +goose Up
CREATE TYPE user_status AS ENUM ('PENDING', 'ACTIVE', 'LOCKED', 'DISABLED');

CREATE TABLE users (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username             varchar(50)  NOT NULL,
    password_hash        varchar(255) NOT NULL,
    full_name            varchar(150) NOT NULL,
    rank                 varchar(50),
    position             varchar(100),
    phone                varchar(20),
    status               user_status  NOT NULL DEFAULT 'PENDING',
    is_system            boolean      NOT NULL DEFAULT false,
    must_change_password boolean      NOT NULL DEFAULT false,
    failed_login_count   smallint     NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
    locked_until         timestamptz,
    last_login_at        timestamptz,
    password_changed_at  timestamptz,
    approved_by          bigint REFERENCES users (id),
    approved_at          timestamptz,
    created_at           timestamptz  NOT NULL DEFAULT now(),
    created_by           bigint REFERENCES users (id),
    updated_at           timestamptz  NOT NULL DEFAULT now(),
    updated_by           bigint REFERENCES users (id),
    is_deleted           boolean      NOT NULL DEFAULT false,
    deleted_at           timestamptz,
    deleted_by           bigint REFERENCES users (id),
    delete_reason        varchar(255)
);

-- Tên đăng nhập không phân biệt hoa thường, chỉ duy nhất trong các tài khoản chưa xoá.
CREATE UNIQUE INDEX uq_users_username ON users (lower(username)) WHERE is_deleted = false;
-- Chỉ có đúng 1 tài khoản admin gốc.
CREATE UNIQUE INDEX uq_users_single_system ON users (is_system) WHERE is_system;
CREATE INDEX idx_users_status     ON users (status);
CREATE INDEX idx_users_is_deleted ON users (is_deleted);

COMMENT ON TABLE users IS 'Người dùng. Không xoá cứng để giữ lịch sử ai lập phiếu nào.';
COMMENT ON COLUMN users.is_system IS 'TRUE = admin gốc: không xoá, không khoá, không đổi vai trò.';

ALTER TABLE audit_logs ADD CONSTRAINT fk_audit_logs_user FOREIGN KEY (user_id) REFERENCES users (id);

-- QUY TẮC 2: bảo vệ tài khoản admin gốc ở tầng DB.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_system_user()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF OLD.is_system THEN
        IF NOT NEW.is_system THEN
            RAISE EXCEPTION 'Không được bỏ cờ admin gốc của tài khoản "%"', OLD.username USING ERRCODE = 'restrict_violation';
        END IF;
        IF NEW.is_deleted THEN
            RAISE EXCEPTION 'Không được xoá tài khoản admin gốc "%"', OLD.username USING ERRCODE = 'restrict_violation';
        END IF;
        IF NEW.status <> 'ACTIVE' OR NEW.locked_until IS NOT NULL THEN
            RAISE EXCEPTION 'Không được khoá / ngừng tài khoản admin gốc "%"', OLD.username USING ERRCODE = 'restrict_violation';
        END IF;
    ELSIF NEW.is_system THEN
        RAISE EXCEPTION 'Không được chuyển tài khoản "%" thành admin gốc', OLD.username USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_users_protect_system BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION protect_system_user();

SELECT attach_standard_triggers('users');

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

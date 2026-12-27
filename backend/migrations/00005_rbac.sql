-- Phân quyền RBAC: vai trò, quyền, gán quyền cho vai trò, gán vai trò cho người dùng, ngoại lệ quyền riêng.
-- Quyền cuối của 1 người = quyền theo các vai trò + ALLOW - DENY (user_permission_overrides).

-- +goose Up
CREATE TYPE permission_effect AS ENUM ('ALLOW', 'DENY');

CREATE TABLE roles (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code          varchar(50)  NOT NULL UNIQUE, -- duy nhất vĩnh viễn, kể cả vai trò đã xoá
    name          varchar(100) NOT NULL,
    description   text,
    is_system     boolean      NOT NULL DEFAULT false,
    is_active     boolean      NOT NULL DEFAULT true,
    created_at    timestamptz  NOT NULL DEFAULT now(),
    created_by    bigint REFERENCES users (id),
    updated_at    timestamptz  NOT NULL DEFAULT now(),
    updated_by    bigint REFERENCES users (id),
    is_deleted    boolean      NOT NULL DEFAULT false,
    deleted_at    timestamptz,
    deleted_by    bigint REFERENCES users (id),
    delete_reason varchar(255)
);

CREATE TABLE permissions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        varchar(100) NOT NULL UNIQUE,
    module      varchar(50)  NOT NULL,
    name        varchar(150) NOT NULL,
    description text,
    sort_order  int          NOT NULL DEFAULT 0,
    is_active   boolean      NOT NULL DEFAULT true
);

CREATE TABLE role_permissions (
    role_id       bigint      NOT NULL REFERENCES roles (id),
    permission_id bigint      NOT NULL REFERENCES permissions (id),
    granted_at    timestamptz NOT NULL DEFAULT now(),
    granted_by    bigint REFERENCES users (id),
    is_active     boolean     NOT NULL DEFAULT true,
    revoked_at    timestamptz,
    revoked_by    bigint REFERENCES users (id),
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
    user_id     bigint      NOT NULL REFERENCES users (id),
    role_id     bigint      NOT NULL REFERENCES roles (id),
    assigned_at timestamptz NOT NULL DEFAULT now(),
    assigned_by bigint REFERENCES users (id),
    is_active   boolean     NOT NULL DEFAULT true,
    revoked_at  timestamptz,
    revoked_by  bigint REFERENCES users (id),
    PRIMARY KEY (user_id, role_id)
);
CREATE INDEX idx_user_roles_role ON user_roles (role_id) WHERE is_active;

CREATE TABLE user_permission_overrides (
    user_id       bigint            NOT NULL REFERENCES users (id),
    permission_id bigint            NOT NULL REFERENCES permissions (id),
    effect        permission_effect NOT NULL,
    reason        varchar(255),
    created_at    timestamptz       NOT NULL DEFAULT now(),
    created_by    bigint REFERENCES users (id),
    is_active     boolean           NOT NULL DEFAULT true,
    revoked_at    timestamptz,
    revoked_by    bigint REFERENCES users (id),
    PRIMARY KEY (user_id, permission_id)
);

-- ---------------------------------------------------------------- Dữ liệu mặc định
INSERT INTO permissions (code, module, name, description, sort_order) VALUES
    ('order.view',           'Phiếu bán hàng', 'Xem phiếu',               'Xem, tra cứu, in lại tất cả phiếu', 10),
    ('order.create',         'Phiếu bán hàng', 'Lập phiếu',               'Lập phiếu hàng tổng hợp và phiếu thực phẩm chín', 11),
    ('order.update',         'Phiếu bán hàng', 'Sửa phiếu trong ngày',     'Sửa phiếu trong ngày lập', 12),
    ('order.cancel',         'Phiếu bán hàng', 'Huỷ phiếu',               'Huỷ phiếu kèm lý do', 13),
    ('product.manage',       'Hàng hoá',       'Quản lý hàng hoá',         'Thêm, sửa, ẩn hàng hoá, loại hàng, quy cách đơn vị', 20),
    ('product.price_update', 'Hàng hoá',       'Đổi giá bán',              'Thay đổi giá bán (có lưu lịch sử giá)', 21),
    ('supplier.manage',      'Hàng hoá',       'Quản lý nhà cung cấp',     'Thêm, sửa, ẩn nơi mua hàng', 22),
    ('report.view',          'Báo cáo',        'Xem thống kê',             'Xem doanh thu, số lượng theo kỳ, loại hàng, đơn vị', 30),
    ('report.export',        'Báo cáo',        'Xuất báo cáo',             'Xuất Excel, PDF, in báo cáo', 31),
    ('location.manage',      'Danh mục chung', 'Quản lý chi nhánh, trung tâm', NULL, 40),
    ('relationship.manage',  'Danh mục chung', 'Quản lý danh mục quan hệ', 'Danh mục quan hệ với người TGTG', 41),
    ('user.manage',          'Hệ thống',       'Quản lý người dùng',       'Duyệt đăng ký, tạo, sửa, khoá, đặt lại mật khẩu, gán vai trò', 50),
    ('role.manage',          'Hệ thống',       'Quản lý vai trò & quyền',  'Tạo, sửa vai trò và quyền của vai trò', 51),
    ('audit.view',           'Hệ thống',       'Xem nhật ký hệ thống',     NULL, 52);

INSERT INTO roles (code, name, description, is_system) VALUES
    ('ADMIN',    'Quản trị viên', 'Toàn quyền hệ thống, phân quyền cho người dùng khác', true),
    ('CAN_BO',   'Cán bộ',        'Xem thống kê, quản lý hàng hoá và giá bán; có mọi quyền của Chiến sĩ', true),
    ('CHIEN_SI', 'Chiến sĩ',      'Lập phiếu bán, xem tất cả phiếu', true);

-- ADMIN: mọi quyền (ứng dụng còn tự bổ sung mỗi lần khởi động để quyền mới thêm sau này cũng có).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.code = 'ADMIN';

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'order.view', 'order.create', 'order.update', 'order.cancel',
    'product.manage', 'product.price_update', 'supplier.manage',
    'report.view', 'report.export')
WHERE r.code = 'CAN_BO';

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN ('order.view', 'order.create', 'order.update')
WHERE r.code = 'CHIEN_SI';

-- ---------------------------------------------------------------- Bảo vệ ở tầng DB

-- Vai trò mặc định: không xoá, không ẩn, không đổi mã. Mã vai trò không đổi được (với mọi vai trò).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_roles()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.code <> OLD.code THEN
        RAISE EXCEPTION 'Không được đổi mã vai trò "%"', OLD.code USING ERRCODE = 'restrict_violation';
    END IF;
    IF NEW.is_system <> OLD.is_system THEN
        RAISE EXCEPTION 'Không được thay đổi cờ vai trò mặc định' USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.is_system AND (NEW.is_deleted OR NOT NEW.is_active) THEN
        RAISE EXCEPTION 'Không được xoá hoặc ngừng vai trò mặc định "%"', OLD.name USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_roles_protect BEFORE UPDATE ON roles FOR EACH ROW EXECUTE FUNCTION protect_roles();

-- Vai trò ADMIN luôn giữ đủ mọi quyền.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_admin_role_permissions()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NOT NEW.is_active AND EXISTS (SELECT 1 FROM roles WHERE id = NEW.role_id AND code = 'ADMIN') THEN
        RAISE EXCEPTION 'Không được thu hồi quyền của vai trò Quản trị viên' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_role_permissions_protect BEFORE INSERT OR UPDATE ON role_permissions
    FOR EACH ROW EXECUTE FUNCTION protect_admin_role_permissions();

-- QUY TẮC 2: admin gốc chỉ có vai trò ADMIN, không gỡ được, không gán thêm/ngoại lệ quyền.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_system_user_roles()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM users WHERE id = NEW.user_id AND is_system) THEN
        IF NOT EXISTS (SELECT 1 FROM roles WHERE id = NEW.role_id AND code = 'ADMIN') OR NOT NEW.is_active THEN
            RAISE EXCEPTION 'Không được thay đổi vai trò của tài khoản quản trị gốc' USING ERRCODE = 'restrict_violation';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_user_roles_protect BEFORE INSERT OR UPDATE ON user_roles
    FOR EACH ROW EXECUTE FUNCTION protect_system_user_roles();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_system_user_overrides()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM users WHERE id = NEW.user_id AND is_system) THEN
        RAISE EXCEPTION 'Không được đặt quyền riêng cho tài khoản quản trị gốc' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_user_overrides_protect BEFORE INSERT OR UPDATE ON user_permission_overrides
    FOR EACH ROW EXECUTE FUNCTION protect_system_user_overrides();

SELECT attach_standard_triggers('roles');
SELECT attach_standard_triggers('permissions', p_updated_at => false);
SELECT attach_standard_triggers('role_permissions', p_updated_at => false);
SELECT attach_standard_triggers('user_roles', p_updated_at => false);
SELECT attach_standard_triggers('user_permission_overrides', p_updated_at => false);

-- +goose Down
-- Cố ý để trống.

-- Danh mục (giai đoạn 4): địa điểm, nhà cung cấp, loại hàng, quy cách đơn vị, hàng hoá, lịch sử giá, quan hệ.
-- Thiết kế: docs/database.dbml (TableGroup catalog).

-- +goose Up
CREATE TYPE location_type AS ENUM ('CENTER', 'BRANCH');
CREATE TYPE order_type    AS ENUM ('GENERAL', 'COOKED_FOOD');

-- ---------------------------------------------------------------- Địa điểm
CREATE TABLE locations (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code          varchar(20)   NOT NULL UNIQUE CHECK (code ~ '^[A-Z0-9]{2,10}$'),
    name          varchar(150)  NOT NULL,
    type          location_type NOT NULL,
    parent_id     bigint REFERENCES locations (id) CHECK (parent_id <> id),
    address       varchar(255),
    phone         varchar(20),
    is_active     boolean       NOT NULL DEFAULT true,
    created_at    timestamptz   NOT NULL DEFAULT now(),
    created_by    bigint REFERENCES users (id),
    updated_at    timestamptz   NOT NULL DEFAULT now(),
    updated_by    bigint REFERENCES users (id),
    is_deleted    boolean       NOT NULL DEFAULT false,
    deleted_at    timestamptz,
    deleted_by    bigint REFERENCES users (id),
    delete_reason varchar(255)
);
CREATE INDEX idx_locations_parent ON locations (parent_id);
COMMENT ON COLUMN locations.code IS 'Nằm trong số phiếu (TH-CN01-2026-000123) nên không đổi được.';

-- Người dùng thuộc đơn vị nào (mặc định khi lập phiếu).
ALTER TABLE users ADD COLUMN location_id bigint REFERENCES locations (id);
CREATE INDEX idx_users_location ON users (location_id);

-- ---------------------------------------------------------------- Nhà cung cấp (nơi mua hàng)
CREATE TABLE suppliers (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code          varchar(20) UNIQUE,
    name          varchar(200) NOT NULL,
    address       varchar(255),
    phone         varchar(20),
    note          text,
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

-- ---------------------------------------------------------------- Loại hàng (cây)
CREATE TABLE product_categories (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_id     bigint REFERENCES product_categories (id) CHECK (parent_id <> id),
    code          varchar(30)  NOT NULL UNIQUE,
    name          varchar(100) NOT NULL,
    order_type    order_type   NOT NULL,
    sort_order    int          NOT NULL DEFAULT 0,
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
CREATE INDEX idx_product_categories_parent ON product_categories (parent_id);

INSERT INTO product_categories (code, name, order_type, sort_order) VALUES
    ('TONG_HOP',       'Hàng tổng hợp',      'GENERAL',     10),
    ('THUC_PHAM_CHIN', 'Thực phẩm nấu chín', 'COOKED_FOOD', 20);
INSERT INTO product_categories (parent_id, code, name, order_type, sort_order)
SELECT id, 'SINH_HOAT', 'Hàng phục vụ sinh hoạt', 'GENERAL', 11 FROM product_categories WHERE code = 'TONG_HOP';
INSERT INTO product_categories (parent_id, code, name, order_type, sort_order)
SELECT id, 'THUC_PHAM', 'Mặt hàng thực phẩm', 'GENERAL', 12 FROM product_categories WHERE code = 'TONG_HOP';

-- ---------------------------------------------------------------- Quy cách đơn vị
CREATE TABLE units (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    small_unit      varchar(30) NOT NULL,
    large_unit      varchar(30),
    conversion_rate int         NOT NULL DEFAULT 1 CHECK (conversion_rate >= 1),
    display_name    varchar(80) NOT NULL,
    is_active       boolean     NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      bigint REFERENCES users (id),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      bigint REFERENCES users (id),
    is_deleted      boolean     NOT NULL DEFAULT false,
    deleted_at      timestamptz,
    deleted_by      bigint REFERENCES users (id),
    delete_reason   varchar(255),
    CHECK ((large_unit IS NULL AND conversion_rate = 1) OR (large_unit IS NOT NULL AND conversion_rate >= 2))
);
-- Không tạo trùng quy cách (không phân biệt hoa thường).
CREATE UNIQUE INDEX uq_units_spec ON units (lower(small_unit), lower(coalesce(large_unit, '')), conversion_rate)
    WHERE is_deleted = false;

INSERT INTO units (small_unit, display_name) VALUES
    ('Cái', 'Cái'), ('Gói', 'Gói'), ('Hộp', 'Hộp'), ('Chai', 'Chai'), ('Lon', 'Lon'), ('Suất', 'Suất');

-- ---------------------------------------------------------------- Hàng hoá
CREATE SEQUENCE product_code_seq;

CREATE TABLE products (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code                varchar(30)  NOT NULL UNIQUE,
    name                varchar(200) NOT NULL,
    category_id         bigint       NOT NULL REFERENCES product_categories (id),
    unit_id             bigint       NOT NULL REFERENCES units (id),
    unit_price          bigint       NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    default_supplier_id bigint REFERENCES suppliers (id),
    description         text,
    is_active           boolean      NOT NULL DEFAULT true,
    created_at          timestamptz  NOT NULL DEFAULT now(),
    created_by          bigint REFERENCES users (id),
    updated_at          timestamptz  NOT NULL DEFAULT now(),
    updated_by          bigint REFERENCES users (id),
    is_deleted          boolean      NOT NULL DEFAULT false,
    deleted_at          timestamptz,
    deleted_by          bigint REFERENCES users (id),
    delete_reason       varchar(255)
);
CREATE INDEX idx_products_category ON products (category_id);
CREATE INDEX idx_products_unit     ON products (unit_id);
CREATE INDEX idx_products_supplier ON products (default_supplier_id);
-- Tìm không dấu, gần đúng: "mi tom" ra "Mì tôm Hảo Hảo".
CREATE INDEX idx_products_name_trgm ON products USING gin (immutable_unaccent(lower(name)) gin_trgm_ops);

CREATE TABLE product_price_history (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id bigint      NOT NULL REFERENCES products (id),
    old_price  bigint,
    new_price  bigint      NOT NULL CHECK (new_price >= 0),
    reason     varchar(255),
    changed_at timestamptz NOT NULL DEFAULT now(),
    changed_by bigint REFERENCES users (id)
);
CREATE INDEX idx_price_history_product ON product_price_history (product_id, changed_at);

-- ---------------------------------------------------------------- Quan hệ với người TGTG
CREATE TABLE relationship_types (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          varchar(50) NOT NULL,
    sort_order    int         NOT NULL DEFAULT 0,
    is_active     boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    created_by    bigint REFERENCES users (id),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    updated_by    bigint REFERENCES users (id),
    is_deleted    boolean     NOT NULL DEFAULT false,
    deleted_at    timestamptz,
    deleted_by    bigint REFERENCES users (id),
    delete_reason varchar(255)
);
CREATE UNIQUE INDEX uq_relationship_types_name ON relationship_types (lower(name)) WHERE is_deleted = false;

INSERT INTO relationship_types (name, sort_order) VALUES
    ('Bố', 10), ('Mẹ', 20), ('Vợ', 30), ('Chồng', 40), ('Con', 50), ('Anh', 60), ('Chị', 70), ('Em', 80),
    ('Ông', 90), ('Bà', 100), ('Cháu', 110), ('Bạn', 120), ('Khác', 999);

-- ---------------------------------------------------------------- Bảo vệ ở tầng DB

-- Mã địa điểm nằm trong số phiếu: không đổi được.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_location_code()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.code <> OLD.code THEN
        RAISE EXCEPTION 'Không được đổi mã địa điểm "%" (mã nằm trong số phiếu)', OLD.code USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_locations_protect BEFORE UPDATE ON locations FOR EACH ROW EXECUTE FUNCTION protect_location_code();

-- 4 nhóm hàng gốc: không xoá, không ẩn, không đổi mã / nhóm cha / loại phiếu. Mã nhóm nào cũng không đổi được.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_product_categories()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.code <> OLD.code THEN
        RAISE EXCEPTION 'Không được đổi mã nhóm hàng "%"', OLD.code USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.code IN ('TONG_HOP', 'SINH_HOAT', 'THUC_PHAM', 'THUC_PHAM_CHIN') AND (
        NEW.is_deleted OR NOT NEW.is_active
        OR NEW.parent_id IS DISTINCT FROM OLD.parent_id OR NEW.order_type <> OLD.order_type) THEN
        RAISE EXCEPTION 'Nhóm hàng mặc định "%" không được xoá, ẩn hay chuyển nhóm', OLD.name USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_product_categories_protect BEFORE UPDATE ON product_categories
    FOR EACH ROW EXECUTE FUNCTION protect_product_categories();

SELECT attach_standard_triggers('locations');
SELECT attach_standard_triggers('suppliers');
SELECT attach_standard_triggers('product_categories');
SELECT attach_standard_triggers('units');
SELECT attach_standard_triggers('products');
SELECT attach_standard_triggers('product_price_history', p_audit => false, p_updated_at => false);
SELECT attach_standard_triggers('relationship_types');

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

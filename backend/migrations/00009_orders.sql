-- Phiếu bán hàng (giai đoạn 5): phiếu hàng tổng hợp (TH) và phiếu thực phẩm nấu chín (TPC).
-- Thiết kế: docs/database.dbml (TableGroup sales).

-- +goose Up
CREATE TYPE order_status    AS ENUM ('COMPLETED', 'CANCELLED');
CREATE TYPE gender          AS ENUM ('MALE', 'FEMALE', 'OTHER');
CREATE TYPE id_doc_type     AS ENUM ('CCCD', 'CMND', 'PASSPORT', 'OTHER');
CREATE TYPE revision_action AS ENUM ('CREATE', 'UPDATE', 'CANCEL');

-- ---------------------------------------------------------------- Đầu phiếu
CREATE TABLE orders (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_no       varchar(50)  NOT NULL UNIQUE,
    order_type     order_type   NOT NULL,
    location_id    bigint       NOT NULL REFERENCES locations (id),
    order_date     date         NOT NULL,
    status         order_status NOT NULL DEFAULT 'COMPLETED',
    total_quantity integer      NOT NULL DEFAULT 0 CHECK (total_quantity >= 0),
    total_amount   bigint       NOT NULL DEFAULT 0 CHECK (total_amount >= 0),
    note           text,
    editable_until timestamptz  NOT NULL,
    version        integer      NOT NULL DEFAULT 1 CHECK (version >= 1),
    cancelled_at   timestamptz,
    cancelled_by   bigint REFERENCES users (id),
    cancel_reason  varchar(255),
    printed_count  integer      NOT NULL DEFAULT 0 CHECK (printed_count >= 0),
    created_at     timestamptz  NOT NULL DEFAULT now(),
    created_by     bigint       NOT NULL REFERENCES users (id),
    updated_at     timestamptz  NOT NULL DEFAULT now(),
    updated_by     bigint REFERENCES users (id),
    CHECK ((status = 'CANCELLED') = (cancelled_at IS NOT NULL AND cancel_reason IS NOT NULL))
);
CREATE INDEX idx_orders_date          ON orders (order_date);
CREATE INDEX idx_orders_location_date ON orders (location_id, order_date);
CREATE INDEX idx_orders_type_date     ON orders (order_type, order_date);
CREATE INDEX idx_orders_status_date   ON orders (status, order_date);
CREATE INDEX idx_orders_created_by    ON orders (created_by);
CREATE INDEX idx_orders_no_trgm       ON orders USING gin (lower(order_no) gin_trgm_ops);

-- ---------------------------------------------------------------- Người gửi (1-1)
CREATE TABLE order_senders (
    order_id             bigint PRIMARY KEY REFERENCES orders (id),
    full_name            varchar(150) NOT NULL,
    birth_date           date,
    birth_year           smallint CHECK (birth_year BETWEEN 1900 AND 2100),
    gender               gender,
    id_doc_type          id_doc_type,
    id_number            varchar(20),
    id_issue_date        date,
    id_issue_place       varchar(150),
    permanent_address    varchar(255),
    relationship_type_id bigint REFERENCES relationship_types (id),
    relationship_text    varchar(50)  NOT NULL,
    updated_at           timestamptz  NOT NULL DEFAULT now(),
    updated_by           bigint REFERENCES users (id)
);
CREATE INDEX idx_order_senders_id_number ON order_senders (id_number);
CREATE INDEX idx_order_senders_name_trgm ON order_senders USING gin (immutable_unaccent(lower(full_name)) gin_trgm_ops);

-- ---------------------------------------------------------------- Người nhận = người TGTG (1-1)
CREATE TABLE order_detainees (
    order_id          bigint PRIMARY KEY REFERENCES orders (id),
    full_name         varchar(150) NOT NULL,
    alias             varchar(150),
    birth_date        date,
    birth_year        smallint CHECK (birth_year BETWEEN 1900 AND 2100),
    gender            gender,
    permanent_address varchar(255),
    offense           varchar(255),
    detention_no      varchar(30),
    cell_no           varchar(30),
    zone              varchar(50),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    updated_by        bigint REFERENCES users (id)
);
CREATE INDEX idx_order_detainees_detention ON order_detainees (detention_no);
CREATE INDEX idx_order_detainees_name_trgm ON order_detainees USING gin (immutable_unaccent(lower(full_name)) gin_trgm_ops);

-- ---------------------------------------------------------------- Dòng hàng (bản chụp lúc bán)
CREATE TABLE order_items (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id        bigint       NOT NULL REFERENCES orders (id),
    line_no         smallint     NOT NULL CHECK (line_no >= 1),
    product_id      bigint       NOT NULL REFERENCES products (id),
    category_id     bigint       NOT NULL REFERENCES product_categories (id),
    product_name    varchar(200) NOT NULL,
    small_unit_name varchar(30)  NOT NULL,
    large_unit_name varchar(30),
    conversion_rate integer      NOT NULL DEFAULT 1 CHECK (conversion_rate >= 1),
    quantity        integer      NOT NULL CHECK (quantity > 0),
    unit_price      bigint       NOT NULL CHECK (unit_price >= 0),
    line_amount     bigint GENERATED ALWAYS AS (quantity::bigint * unit_price) STORED,
    supplier_id     bigint REFERENCES suppliers (id),
    supplier_name   varchar(200),
    created_at      timestamptz  NOT NULL DEFAULT now(),
    created_by      bigint REFERENCES users (id),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    updated_by      bigint REFERENCES users (id),
    is_deleted      boolean      NOT NULL DEFAULT false,
    deleted_at      timestamptz,
    deleted_by      bigint REFERENCES users (id)
);
CREATE UNIQUE INDEX uq_order_items_line ON order_items (order_id, line_no) WHERE NOT is_deleted;
CREATE INDEX idx_order_items_order    ON order_items (order_id);
CREATE INDEX idx_order_items_product  ON order_items (product_id);
CREATE INDEX idx_order_items_category ON order_items (category_id);

-- ---------------------------------------------------------------- Bộ đếm số phiếu
CREATE TABLE order_sequences (
    location_id bigint     NOT NULL REFERENCES locations (id),
    order_type  order_type NOT NULL,
    year        smallint   NOT NULL,
    last_number integer    NOT NULL DEFAULT 0 CHECK (last_number >= 0),
    PRIMARY KEY (location_id, order_type, year)
);

-- ---------------------------------------------------------------- Phiên bản phiếu (chỉ INSERT)
CREATE TABLE order_revisions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id    bigint          NOT NULL REFERENCES orders (id),
    revision_no integer         NOT NULL,
    action      revision_action NOT NULL,
    snapshot    jsonb           NOT NULL,
    reason      varchar(255),
    changed_at  timestamptz     NOT NULL DEFAULT now(),
    changed_by  bigint          NOT NULL REFERENCES users (id),
    UNIQUE (order_id, revision_no)
);

-- ---------------------------------------------------------------- Bảo vệ ở tầng DB (lớp thứ 2 sau backend)
-- - Số phiếu, loại phiếu, đơn vị, người lập: không đổi.
-- - Phiếu đã huỷ: không sửa, không "bỏ huỷ" (chỉ được tăng số lần in).
-- - Quá hạn sửa (editable_until): không sửa nội dung (mỗi lần sửa backend tăng version); vẫn huỷ / in được.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_orders()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.order_no <> OLD.order_no OR NEW.order_type <> OLD.order_type
       OR NEW.location_id <> OLD.location_id OR NEW.created_by <> OLD.created_by THEN
        RAISE EXCEPTION 'Không được đổi số phiếu, loại phiếu, đơn vị hoặc người lập của phiếu %', OLD.order_no
            USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.status = 'CANCELLED' AND (NEW.status <> 'CANCELLED' OR NEW.version <> OLD.version) THEN
        RAISE EXCEPTION 'Phiếu % đã huỷ, không sửa được', OLD.order_no USING ERRCODE = 'restrict_violation';
    END IF;
    IF NEW.status = OLD.status AND NEW.version <> OLD.version AND now() >= OLD.editable_until THEN
        RAISE EXCEPTION 'Phiếu % đã quá hạn sửa (chỉ sửa trong ngày lập)', OLD.order_no USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_orders_protect BEFORE UPDATE ON orders FOR EACH ROW EXECUTE FUNCTION protect_orders();

SELECT attach_standard_triggers('orders');
SELECT attach_standard_triggers('order_senders');
SELECT attach_standard_triggers('order_detainees');
SELECT attach_standard_triggers('order_items');
SELECT attach_standard_triggers('order_sequences', p_audit => false, p_updated_at => false);
SELECT attach_standard_triggers('order_revisions', p_audit => false, p_updated_at => false);

-- ---------------------------------------------------------------- Phân quyền (chốt 2026-12-10)
-- Chỉ Cán bộ (và Admin) sửa phiếu trong ngày; Chiến sĩ chỉ xem + lập phiếu. Thu hồi = is_active false, không xoá dòng.
UPDATE role_permissions rp SET is_active = false, revoked_at = now()
FROM roles r, permissions p
WHERE rp.role_id = r.id AND rp.permission_id = p.id
  AND r.code = 'CHIEN_SI' AND p.code = 'order.update' AND rp.is_active;
UPDATE roles SET description = 'Lập phiếu bán, xem tất cả phiếu (không sửa, không huỷ)' WHERE code = 'CHIEN_SI';

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

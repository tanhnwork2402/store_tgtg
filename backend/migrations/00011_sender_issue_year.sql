-- Phiếu TPC: ngày cấp giấy tờ của người gửi được nhập đầy đủ hoặc CHỈ NĂM (giống ngày sinh).
-- Thiết kế: docs/database.dbml (order_senders.id_issue_year).

-- +goose Up
ALTER TABLE order_senders ADD COLUMN id_issue_year smallint CHECK (id_issue_year BETWEEN 1900 AND 2100);

-- Phiếu cũ đã có ngày cấp đầy đủ: điền năm cấp theo ngày cấp (giống birth_year theo birth_date).
UPDATE order_senders SET id_issue_year = EXTRACT(YEAR FROM id_issue_date)::smallint
WHERE id_issue_date IS NOT NULL AND id_issue_year IS NULL;

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

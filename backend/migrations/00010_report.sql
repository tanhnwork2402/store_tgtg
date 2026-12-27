-- Giai đoạn 6 - báo cáo. Thiết kế: docs/database.dbml (suppliers, products, system_settings), docs/bao-cao.md.

-- +goose Up
-- Thứ tự in trên báo cáo: người quản lý tự sắp, nhỏ in trước, trùng thì theo tên.
ALTER TABLE suppliers ADD COLUMN sort_order int NOT NULL DEFAULT 0;
ALTER TABLE products  ADD COLUMN sort_order int NOT NULL DEFAULT 0;
CREATE INDEX idx_suppliers_sort ON suppliers (sort_order, name);
CREATE INDEX idx_products_sort  ON products (sort_order, name);

-- Cấu hình chung của báo cáo (tên cơ quan, người ký...). Giá trị mặc định nằm trong code (report.DefaultConfig),
-- dòng này chỉ giữ phần người dùng đã sửa.
INSERT INTO system_settings (key, value, description) VALUES
    ('report_config', '{}', 'Cấu hình in báo cáo: tên cơ quan, địa danh, người ký từng mẫu')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu.

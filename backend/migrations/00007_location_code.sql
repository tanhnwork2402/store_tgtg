-- Mã chi nhánh / trung tâm: nhập tự do (tối đa 20 ký tự), không trùng (không phân biệt hoa thường,
-- tính cả đơn vị đã xoá mềm), sửa được sau khi tạo. Chốt với người dùng 2026-12-10.
-- Đổi mã không ảnh hưởng phiếu cũ: số phiếu đã lập lưu nguyên chuỗi; số thứ tự đếm theo location_id.

-- +goose Up
ALTER TABLE locations DROP CONSTRAINT locations_code_check;
ALTER TABLE locations ADD CONSTRAINT locations_code_check CHECK (btrim(code) <> '' AND code = btrim(code));

ALTER TABLE locations DROP CONSTRAINT locations_code_key;
CREATE UNIQUE INDEX uq_locations_code ON locations (lower(code));

DROP TRIGGER trg_locations_protect ON locations;
DROP FUNCTION protect_location_code();

COMMENT ON COLUMN locations.code IS 'Mã đơn vị, dùng trong số phiếu. Tự do, không trùng (không phân biệt hoa thường), sửa được.';

-- +goose Down
-- Cố ý để trống: hệ thống không quay lui schema.

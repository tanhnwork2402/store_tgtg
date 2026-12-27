-- Mã đơn vị chỉ không được trùng với đơn vị CHƯA xoá: mã của đơn vị đã xoá mềm được dùng lại.
-- Khôi phục đơn vị đã xoá mà mã đã có đơn vị khác dùng => unique index báo trùng, phải đổi mã trước.
-- Chốt với người dùng 2026-12-10.

-- +goose Up
DROP INDEX uq_locations_code;
CREATE UNIQUE INDEX uq_locations_code ON locations (lower(code)) WHERE NOT is_deleted;

-- +goose Down
-- Cố ý để trống: hệ thống không quay lui schema.

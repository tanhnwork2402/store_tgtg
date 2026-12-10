// Package migrations nhúng các file SQL migration vào binary bằng //go:embed,
// nên file .exe chạy được mà không cần mang theo thư mục migrations.
//
// Quy ước: mỗi file đặt tên NNNNN_mo_ta.sql, có 2 phần -- +goose Up / -- +goose Down.
// Phần Down để trống có chủ đích: hệ thống không bao giờ DROP/xoá dữ liệu.
// Đã chạy rồi thì KHÔNG sửa file cũ, muốn thay đổi thì thêm file mới.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

# Hệ thống bán hàng cho người tạm giam, tạm giữ (TGTG)

Phần mềm lập phiếu bán hàng cho người TGTG, chạy offline trên Windows, đóng gói thành 1 file .exe.
Người dùng viết tiếng Việt: trả lời, giải thích và comment quan trọng bằng tiếng Việt. Tên biến, tên bảng, tên hàm dùng tiếng Anh.

## Tài liệu bắt buộc đọc trước khi code
- `docs/yeu-cau.md`: yêu cầu nghiệp vụ đầy đủ + các quyết định đã chốt với người dùng.
- `docs/database.dbml`: thiết kế CSDL (nguồn sự thật cho schema). Mọi thay đổi bảng phải sửa file này TRƯỚC, rồi mới viết migration.

## Công nghệ
- Backend: Go (module `tgtg-sales`), router Gin (hoặc chi), truy cập DB bằng GORM (driver `gorm.io/driver/postgres`, bên dưới là pgx) cho CRUD; truy vấn phức tạp (báo cáo, sinh số phiếu) dùng SQL thuần qua `db.Raw/Exec`. Schema do migration SQL nhúng bằng `embed` (goose) quản lý, **KHÔNG dùng `AutoMigrate`**. GORM bị chặn `Delete()` bằng callback toàn cục.
- Frontend: React + Vite + TypeScript + Tailwind CSS + shadcn/ui. Giao diện hiện đại, sạch, dễ dùng.
- CSDL: PostgreSQL cài riêng trên máy. File .exe khi khởi động phải: đọc cấu hình kết nối, kiểm tra kết nối, tự chạy migration tạo bảng và dữ liệu mẫu (vai trò, quyền, loại hàng, tài khoản admin gốc).
- Đóng gói: frontend build xong được nhúng vào binary Go bằng `//go:embed`, chạy 1 file .exe, mở trình duyệt tới localhost. Hoàn toàn offline: không CDN, không font/ảnh tải từ internet, không email/SMS.

## Cấu trúc thư mục đề xuất
```
backend/    cmd/server, internal/{auth,user,role,location,supplier,product,order,report,audit}, migrations/
frontend/   src/{pages,components,lib,hooks}
docs/       yeu-cau.md, database.dbml
```

## Quy tắc BẮT BUỘC (không được vi phạm)
1. **Không bao giờ xóa dữ liệu.** Cấm `DELETE` cứng ở mọi bảng. Dùng `is_active` (hiện/ẩn), `is_deleted` + `deleted_at/by/reason` (xóa mềm, khôi phục được), `status` (phiếu: COMPLETED/CANCELLED). Mọi truy vấn danh sách phải lọc `is_deleted = false` qua một hàm/scope dùng chung. DB có trigger chặn DELETE và user ứng dụng bị REVOKE DELETE.
2. **Tài khoản admin gốc (`users.is_system = true`) không được xóa, khóa, đổi vai trò.** Chặn cả ở backend lẫn trigger DB.
3. **Tiền là BIGINT (đồng), số lượng là INTEGER theo đơn vị nhỏ.** Không dùng float. Giá tính theo đơn vị nhỏ.
4. **Dòng hàng trên phiếu lưu snapshot** (tên, đơn vị, đơn giá, nhóm hàng, nơi mua tại thời điểm bán). Đổi giá/tên hàng không được làm thay đổi phiếu cũ.
5. **Phiếu chỉ sửa được trong ngày lập** (`editable_until`), dùng khóa lạc quan `version`. Mỗi lần tạo/sửa/hủy ghi `order_revisions`. Không có xóa phiếu, chỉ hủy kèm lý do.
6. **Mọi thao tác ghi đều ghi `audit_logs`** (ai, lúc nào, dữ liệu cũ/mới). Mỗi transaction chạy `SET LOCAL app.user_id = ...` để trigger ghi log dùng chung.
7. **Phân quyền theo RBAC**: kiểm tra quyền theo mã (`order.create`, `product.price_update`...), không kiểm tra theo tên vai trò cứng trong code. Quyền cuối = quyền theo vai trò + ALLOW - DENY (`user_permission_overrides`).
8. Mật khẩu băm argon2id hoặc bcrypt. Không log mật khẩu, token.
9. Số phiếu sinh trong cùng transaction lưu phiếu bằng `order_sequences` (INSERT ... ON CONFLICT DO UPDATE ... RETURNING), không đếm bằng MAX()+1.

## Cách làm việc
- Làm từng giai đoạn nhỏ, chạy được và kiểm thử được rồi mới sang giai đoạn sau. Người dùng đang học Go nên giải thích ngắn gọn lý do khi dùng khái niệm mới.
- Viết test cho logic quan trọng: quy đổi đơn vị, tính tiền, sinh số phiếu, phân quyền, chặn sửa quá ngày.
- Trước khi thay đổi lớn về schema hoặc cấu trúc, hỏi lại người dùng.

## Lộ trình
1. Khung dự án: Go server + kết nối Postgres + migration tự chạy + màn hình kiểm tra kết nối.
2. Xác thực: đăng nhập, đăng ký (chờ admin duyệt), quên mật khẩu (admin đặt lại), đổi mật khẩu bắt buộc, khóa sau nhiều lần sai.
3. Phân quyền RBAC + màn hình quản lý người dùng, vai trò, quyền.
4. Danh mục: địa điểm, nhà cung cấp, quy cách đơn vị, loại hàng, hàng hóa + lịch sử giá.
5. Lập phiếu hàng tổng hợp và phiếu thực phẩm chín (số phiếu tự động, sửa trong ngày, hủy, in).
6. Thống kê doanh thu/số lượng theo tháng, quý, năm, loại hàng, chi nhánh/trung tâm + xuất Excel, PDF, in.
7. Nhật ký hệ thống, thùng rác/khôi phục, sao lưu, đóng gói .exe.

## Lệnh thường dùng (cập nhật khi dự án có)
- Backend: `cd backend && go run ./cmd/server`
- Frontend: `cd frontend && npm run dev`
- Build exe: (bổ sung sau)

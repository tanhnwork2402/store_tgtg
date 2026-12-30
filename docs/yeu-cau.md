# Yêu cầu nghiệp vụ: Hệ thống bán hàng cho người TGTG

## 1. Bối cảnh
Phần mềm lập phiếu bán hàng cho người tạm giam, tạm giữ (TGTG). Triển khai offline trên **1 máy Windows duy nhất**, nơi mọi chi nhánh và trung tâm cùng nhập liệu. Backend Go + frontend React đóng gói thành 1 file .exe. PostgreSQL cài riêng; .exe kiểm tra kết nối rồi tự chạy lệnh tạo bảng.

## 2. Vai trò mặc định
| Vai trò | Quyền |
|---|---|
| Admin | Toàn quyền, phân quyền cho người dùng khác. Tài khoản admin gốc không xóa được. |
| Cán bộ | Xem thống kê, doanh thu; thêm/sửa/xóa(ẩn) hàng hóa, đổi giá; có mọi quyền của Chiến sĩ. |
| Chiến sĩ | Tạo phiếu bán, xem tất cả phiếu. |

Phân quyền tùy chỉnh chuyên nghiệp: admin tạo vai trò mới, tích chọn quyền chi tiết, cấp/tước quyền riêng cho từng người.
Xác thực: đăng nhập, đăng ký, quên mật khẩu.

## 3. Danh mục
- **Địa điểm:** chi nhánh + trung tâm (cấu trúc cây).
- **Nhà cung cấp:** tên cửa hàng, địa chỉ, số điện thoại. Chỉ gắn vào hàng hóa / nơi mua, **không quản lý nhập kho, không tồn kho**.
- **Loại hàng:** 2 loại lớn:
  - Hàng tổng hợp = Hàng phục vụ sinh hoạt + Mặt hàng thực phẩm.
  - Thực phẩm nấu chín.
- **Quy cách đơn vị:** đơn vị nhỏ, đơn vị lớn, số lượng chuyển đổi. Ví dụ đơn vị nhỏ Gói, đơn vị lớn Thùng, 20 gói = 1 thùng. Hiển thị bằng cách chia lấy phần nguyên và phần dư (45 gói = 2 thùng 5 gói).
- **Hàng hóa:** tên hàng, quy cách đơn vị, **giá tính theo đơn vị nhỏ**, loại hàng, nơi mua mặc định. Có lịch sử đổi giá.

## 4. Phiếu hàng tổng hợp
Gồm hàng sinh hoạt và hàng thực phẩm cùng một phiếu. Bắt buộc có:
- Số hóa đơn (số phiếu) tự động
- Người gửi + quan hệ với người TGTG
- Ngày mua
- Người nhận, năm sinh, địa chỉ
- Các dòng hàng: tên mặt hàng, số lượng, thành tiền; tổng tiền

## 5. Phiếu thực phẩm nấu chín (phiếu riêng)
- Số phiếu
- **Người gửi:** họ tên, ngày tháng năm sinh, giới tính, số CCCD/CC/hộ chiếu, ngày cấp, nơi cấp, nơi thường trú, quan hệ với người TGTG
- **Người nhận:** họ tên, ngày sinh, giới tính, tên gọi khác, nơi thường trú, hành vi phạm tội, số giam, buồng giam, khu giam
- Ngày sinh (người gửi, người nhận) và ngày cấp giấy tờ được nhập ngày đầy đủ (dd/mm/yyyy) hoặc chỉ năm (yyyy), có lịch để chọn (chốt 2026-12-30).
- **Dòng hàng:** tên sản phẩm, số lượng, đơn giá, thành tiền, nơi mua hàng

## 6. Thống kê và xuất file (cho cả 2 loại phiếu)
Doanh thu và số lượng theo tháng, quý, năm, loại hàng, chi nhánh và trung tâm. Khi thống kê chia 2 nhóm: **Hàng tổng hợp** và **Thực phẩm nấu chín** (hàng tổng hợp có thể xem chi tiết sinh hoạt/thực phẩm). Xuất Excel, PDF, in.

## 7. Các quyết định đã chốt với người dùng
- Không quản lý tồn kho, nhà cung cấp chỉ để gắn nơi mua.
- Triển khai 1 máy duy nhất cho mọi chi nhánh và trung tâm.
- Thông tin người gửi/người nhận hỏi tại chỗ rồi nhập vào hệ thống; **mỗi phiếu nhập mới hoàn toàn** (không có danh bạ), chỉ đổi ngày mua. Vẫn đánh index theo số CCCD, số giam, họ tên để tra cứu.
- Hàng sinh hoạt và thực phẩm chung 1 phiếu hàng tổng hợp; thực phẩm nấu chín là phiếu riêng. Thống kê chia 2 loại.
- Phiếu **sửa được trong ngày lập**, mọi thay đổi ghi log và lưu phiên bản. Muốn đổi sau ngày đó thì hủy (kèm lý do).
- **1 giá chung toàn hệ thống.** Số phiếu theo địa điểm + loại + năm, ví dụ `TH-CN01-2026-000123` (hàng tổng hợp), `TPC-CN01-2026-000045` (thực phẩm chín); đếm lại từ đầu mỗi năm.
- Quên mật khẩu: người dùng gửi yêu cầu, admin đặt lại mật khẩu tạm, người dùng buộc đổi ở lần đăng nhập sau.
- **Dữ liệu không được xóa**: dùng `is_active`, `is_deleted`, `status`; có thùng rác để khôi phục.
- **Chính sách đăng nhập (chốt 2026-12-10):** mật khẩu tối thiểu 8 ký tự, có cả chữ và số, không chứa tên đăng nhập; nhập sai 10 lần liên tiếp thì khoá tạm 15 phút rồi tự mở (admin gốc không bị khoá); **không** tự đăng xuất khi không thao tác; mỗi lần đăng nhập có hiệu lực tối đa 30 ngày; **không** bắt đổi mật khẩu định kỳ; **không** cấm dùng lại mật khẩu cũ. Các con số lưu trong `system_settings`, sửa được không cần sửa code.
- Lưu lịch sử tối đa: `created_at/by`, `updated_at/by`, nhật ký `audit_logs`, lịch sử giá, lịch sử phiên bản phiếu, lịch sử đăng nhập.

## 8. Giao diện
Đẹp, hiện đại, tiện ích: Tailwind CSS + shadcn/ui. Ưu tiên thao tác nhanh khi lập phiếu (tìm hàng không dấu, phím tắt, in phiếu ngay sau khi lưu).

## 9. Việc còn mở (cần hỏi người dùng khi tới giai đoạn liên quan)
- Trường "địa chỉ" trên phiếu hàng tổng hợp là của người gửi hay người nhận (đang hiểu là người nhận).
- Mẫu in phiếu và mẫu báo cáo: cần mẫu giấy thực tế hoặc ảnh chụp.
- Sao lưu dữ liệu Postgres định kỳ ra thư mục/ổ đĩa nào.

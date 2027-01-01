# Hệ thống bán hàng cho người tạm giam, tạm giữ (TGTG)

Phần mềm lập phiếu bán hàng cho người TGTG, chạy offline trên Windows, đóng gói thành 1 file .exe.
Người dùng viết tiếng Việt: trả lời, giải thích và comment quan trọng bằng tiếng Việt. Tên biến, tên bảng, tên hàm dùng tiếng Anh.

## Tài liệu bắt buộc đọc trước khi code
- `docs/yeu-cau.md`: yêu cầu nghiệp vụ đầy đủ + các quyết định đã chốt với người dùng.
- `docs/database.dbml`: thiết kế CSDL (nguồn sự thật cho schema). Mọi thay đổi bảng phải sửa file này TRƯỚC, rồi mới viết migration.
- `docs/huong-dan-phat-trien.md`: hướng dẫn phát triển đầy đủ (kiến trúc, CSDL, backend, frontend, triển khai offline/online) để học và tra cứu.

## Công nghệ
- Backend: Go (module `tgtg-sales`), router Gin (hoặc chi), truy cập DB bằng GORM (driver `gorm.io/driver/postgres`, bên dưới là pgx) cho CRUD; truy vấn phức tạp (báo cáo, sinh số phiếu) dùng SQL thuần qua `db.Raw/Exec`. Schema do migration SQL nhúng bằng `embed` (goose) quản lý, **KHÔNG dùng `AutoMigrate`**. GORM bị chặn `Delete()` bằng callback toàn cục.
- Frontend: React + Vite + TypeScript + Tailwind CSS + shadcn/ui. Giao diện hiện đại, sạch, dễ dùng.
- CSDL: PostgreSQL cài riêng trên máy. File .exe khi khởi động phải: đọc cấu hình kết nối, kiểm tra kết nối, tự chạy migration tạo bảng và dữ liệu mẫu (vai trò, quyền, loại hàng, tài khoản admin gốc).
- Đóng gói: frontend build xong được nhúng vào binary Go bằng `//go:embed`, chạy 1 file .exe, mở trình duyệt tới localhost. Hoàn toàn offline: không CDN, không font/ảnh tải từ internet, không email/SMS.

## Cấu trúc thư mục (chi tiết + cách thêm module: `docs/kien-truc.md`)
```
backend/   cmd/server, migrations/, internal/{config,db,bootstrap,server,apperr,httpx,settings,audit,testutil}
           internal/<module>/{model,repository,service,handler}.go  (auth, user, ... role, product, order sau này)
frontend/  src/{app,components/{ui,common,layout},features/<module>/{api,schemas,pages},lib,pages}
docs/      yeu-cau.md, database.dbml, kien-truc.md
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
6. Báo cáo theo mẫu giấy (bảng kê, bảng giá, đề xuất mua hàng hộ, giao hàng phiếu, thống kê TPC) + in phiếu theo mẫu thật, xuất Excel, PDF, in. Báo cáo doanh thu tháng / quý / năm + bảng điều khiển biểu đồ.
7. Nhật ký hệ thống, thùng rác/khôi phục, sao lưu, đóng gói .exe.

## Quyết định đã chốt (giai đoạn 1)
- Schema làm dần: chức năng nào tới đâu thì tạo bảng tới đó (mỗi giai đoạn thêm file migration mới, không sửa file đã chạy).
- 2 tài khoản Postgres: `owner_user` (chạy migration, tạo user, cấp quyền lúc khởi động) và `app_user` = `tgtg_app` (ứng dụng dùng khi chạy, chỉ SELECT/INSERT/UPDATE, không DELETE/TRUNCATE; `audit_logs` chỉ INSERT). Quyền cấp lại mỗi lần khởi động (`db.GrantAppPrivileges`); bảng chỉ-INSERT mới phải thêm vào `appendOnlyTables`.
- Admin gốc tạo lúc khởi động nếu chưa có, mật khẩu lấy từ `bootstrap.admin_password` trong config.json, `must_change_password = true`.
- Bảng mới trong migration: gọi `SELECT attach_standard_triggers('ten_bang');` (chặn DELETE/TRUNCATE, tự cập nhật updated_at/updated_by, ghi audit_logs).
- GORM: ghi qua `db.WithTx(ctx, gdb, userID, fn)`; danh sách dùng `Scopes(db.NotDeleted)`; xoá mềm `db.SoftDelete` / khôi phục `db.Restore`; cập nhật cột có thể là false/0/"" thì dùng `Updates(map[string]any{...})`.
- Node.js 24.x cho frontend.

## Quyết định đã chốt (giai đoạn 2 - xác thực)
- Phiên phía server: cookie `tgtg_session` (HttpOnly, SameSite=Strict), DB lưu SHA-256 token (`user_sessions.token_hash`). Không dùng JWT.
- Chống CSRF: request ghi bắt buộc header `X-Requested-With: XMLHttpRequest`.
- Chính sách (chốt 2026-12-10, lưu trong `system_settings`): mật khẩu ≥ 8 ký tự có chữ + số; sai 10 lần khoá tạm 15 phút rồi tự mở; KHÔNG tự đăng xuất khi không thao tác (`session_idle_minutes = 0`); phiên tối đa 30 ngày; không bắt đổi mật khẩu định kỳ, không cấm dùng lại mật khẩu cũ. Admin gốc không bị khoá.
- Lỗi API thống nhất `{"error":{code,message,fields,request_id}}` qua `apperr` + `httpx.Error`.
- Màn hình admin duyệt đăng ký / đặt lại mật khẩu: đã làm ở giai đoạn 3 (cần quyền `user.manage`).
- Frontend: react-router, TanStack Query (dữ liệu server), react-hook-form + zod (form), sonner (toast), vitest (test).

## Quyết định đã chốt (giai đoạn 3 - phân quyền)
- 14 quyền theo mã (seed migration 00005); vai trò mặc định ADMIN (mọi quyền), CAN_BO (phiếu + huỷ phiếu, hàng hoá, giá, NCC, báo cáo), CHIEN_SI (xem/lập phiếu; quyền sửa phiếu bị bỏ ở giai đoạn 5). Admin chỉnh được trong giao diện.
- Quyền tính lại mỗi request (đổi quyền có hiệu lực ngay). Chống leo thang: chỉ cấp/bỏ quyền mình đang có; không quản lý người có quyền hơn mình; không tự khoá/xoá/đổi quyền chính mình.
- Admin tạo tài khoản / đặt lại mật khẩu → hệ thống sinh mật khẩu tạm (hiện 1 lần), bắt đổi ở lần đăng nhập đầu.
- Module quản lý người dùng ở `internal/useradmin` (package `user` chỉ là model để tránh vòng import với `auth`).
- Chi tiết: `docs/kien-truc.md` mục 3b.

## Quyết định đã chốt (giai đoạn 4 - danh mục)
- Gói `internal/catalog` (mỗi thực thể 1 file), chi tiết `docs/kien-truc.md` mục 3c. API đọc danh mục mở cho mọi người đã đăng nhập; ghi theo quyền `location/supplier/product/relationship.manage`.
- Mã chi nhánh/trung tâm nhập tự do (≤ 20 ký tự), không trùng với đơn vị chưa xoá (không phân biệt hoa thường; mã của đơn vị đã xoá dùng lại được), sửa được; phiếu cũ giữ số phiếu cũ, số thứ tự đếm theo `location_id` (migration 00007, 00008). Không seed địa điểm: admin tự nhập.
- Mã hàng tự sinh `SP00001` nếu bỏ trống. Giá chỉ đổi qua API đổi giá (quyền `product.price_update`, kèm lý do, ghi `product_price_history`).
- Loại hàng dạng cây, con kế thừa loại phiếu; hàng chỉ gắn vào loại lá; 4 loại gốc bị khoá. Seed sẵn quy cách đơn (Cái, Gói, Hộp, Chai, Lon, Suất) và danh sách quan hệ.
- `users.location_id`: mỗi người dùng gắn 1 đơn vị; tạo tài khoản bắt buộc ≥ 1 vai trò.

## Quyết định đã chốt (giai đoạn 5 - phiếu)
- Gói `internal/order`, chi tiết `docs/kien-truc.md` mục 3d. Số phiếu `TH|TPC-<mã đơn vị>-<năm>-<6 số>`, năm theo `order_date`.
- Người lập chọn đơn vị của phiếu (mặc định đơn vị của mình); không đổi đơn vị sau khi lập.
- Địa chỉ trên phiếu tổng hợp là của **người gửi**. Bắt buộc: TH người gửi (họ tên, địa chỉ, quan hệ), người nhận (họ tên, ngày/năm sinh); TPC thêm ngày sinh, giới tính, giấy tờ (số, ngày cấp, nơi cấp) của người gửi và địa chỉ, giới tính người nhận (số giam tuỳ chọn); dòng TPC bắt buộc nơi mua.
- Ngày sinh (người gửi, người nhận) và ngày cấp giấy tờ: nhập ngày đầy đủ HOẶC chỉ năm, có nút lịch (`DateOrYearInput`); chỉ có năm thì lưu `birth_year` / `id_issue_year` (migration 00011), in ra năm.
- Chỉ CAN_BO/ADMIN sửa phiếu (migration 00009 bỏ `order.update` của CHIEN_SI); sửa trong ngày lập (giờ VN, UTC+7). Huỷ được bất kỳ lúc nào (quyền `order.cancel`, bắt buộc lý do). Dòng cũ giữ nguyên giá lúc lập khi sửa.
- In: phiếu TH theo mẫu "PHIẾU BÁN HÀNG" A5, 2 liên (Lưu / Giao người mua) trên A4 ngang; phiếu TPC theo mẫu TG9 A4 dọc (giai đoạn 6).

## Quyết định đã chốt (giai đoạn 6 - báo cáo)
- Gói `internal/report`, chi tiết `docs/kien-truc.md` mục 3e; mẫu giấy + phân tích ở `docs/bao-cao.md`.
- Mỗi báo cáo / phiếu dựng 1 `Doc` → JSON (frontend vẽ để xem, in), PDF (fpdf + font nhúng), Excel (excelize). Mọi mẫu có In / PDF / Excel.
- Khổ giấy: tất cả A4, trừ phiếu bán hàng tổng hợp A5 2 liên. Chức danh, họ tên người ký cấu hình được, để trống được (`system_settings.report_config`).
- Bảng kê hàng hoá: 1 tên hàng, 2 cột số lượng (đơn vị nhỏ + quy đổi "7 thùng 20 gói"); mẫu 4, 11 thêm cột "Quy đổi".
- Thứ tự in: `sort_order` của nhà cung cấp và hàng hoá (migration 00010).
- Cột Khu (bảng kê giao hàng phiếu Trung tâm) và bảng đếm phiếu theo khu **để trống cho người trong khu điền tay** (riêng phiếu TPC đã nhập "Khu giam" thì in sẵn); không thêm ô Khu vào phiếu TH.
- Bảng giá: người lập chọn TH / TPC / tất cả; nhóm La Mã theo loại hàng (SINH_HOAT, THUC_PHAM, THUC_PHAM_CHIN).
- Báo cáo doanh thu theo tháng / quý / năm (mã `revenue`) + bảng điều khiển có biểu đồ (`GET /api/dashboard`, quyền `report.view`, thư viện recharts).
- Tìm hàng khi lập phiếu: thêm tìm theo chữ cái đầu mỗi từ ("nrc" → "Nước rửa chén").

## Quyết định đã chốt (giai đoạn 7 - quản trị hệ thống)
- Gói `internal/system`, chi tiết `docs/kien-truc.md` mục 3f. Không thêm bảng / migration mới.
- Cấu hình chính sách đăng nhập: quyền `user.manage`, có hiệu lực ngay (xoá cache settings dùng chung với auth).
- Nhật ký: quyền `audit.view`, chỉ xem (không sửa/xoá), xem dữ liệu trước/sau từng thay đổi.
- Thùng rác: mỗi loại dữ liệu theo quyền quản lý của nó; chỉ khôi phục, không xoá vĩnh viễn; khôi phục ghi nhật ký `RESTORE`. Phiếu không có trong thùng rác (chỉ huỷ).
- Đóng gói: biên dịch chéo `GOOS=windows CGO_ENABLED=0`, giao diện nhúng qua `internal/webui` (`//go:embed all:dist`, script chép `frontend/dist` vào rồi dọn lại; chỉ commit `dist/README.md`). Bản build (version ≠ "dev") tự mở trình duyệt, ghi log `logs/tgtg-sales-YYYY-MM.log` cạnh exe, giữ cửa sổ khi lỗi; chạy lần 2 thì chỉ mở trình duyệt. CSDL chưa có thì tự tạo (owner cần quyền CREATEDB, mặc định `postgres`). `--reset-admin` đặt lại mật khẩu admin gốc về `bootstrap.admin_password` (ghi nhật ký). `--no-browser` để chạy cùng Windows.
- Máy đích offline: cài PostgreSQL 17 (bộ cài EDB tải sẵn, chép USB). Mặc định chỉ máy cài truy cập (`127.0.0.1`); dùng LAN thì `host: 0.0.0.0` + mở firewall.
- Còn lại của giai đoạn 7: chức năng sao lưu trong phần mềm (hiện hướng dẫn sao lưu bằng pgAdmin / pg_dump).

## Lệnh thường dùng
- Cấu hình: sao chép `backend/config.example.json` thành `backend/config.json` (file này bị .gitignore).
- Backend: `cd backend && go run ./cmd/server` → http://127.0.0.1:8080/api/health
- Test: `cd backend && TGTG_TEST_DB_OWNER_USER=admin TGTG_TEST_DB_OWNER_PASSWORD='Admin@123' go test ./...` (test tích hợp tạo lại CSDL `tgtg_test` + user `tgtg_app_test`; không đặt biến thì bỏ qua test tích hợp)
- Frontend (Node 24 qua nvm): `cd frontend && npm run dev` → http://localhost:5173 (proxy /api sang backend :8080, cần chạy backend trước; đổi địa chỉ backend bằng biến `TGTG_API_URL`)
- Thêm component shadcn: `cd frontend && npx shadcn@latest add <tên>`
- Lệnh tắt: `make help` (cần cài make; không có thì xem lệnh trong `Makefile`).
- Frontend kiểm tra: `cd frontend && npm run lint && npm run typecheck && npm test`
- CI: `.github/workflows/ci.yml` chạy gofmt, go vet, go test (kèm Postgres), oxlint, tsc, vitest, build.
- Build exe Windows: `./scripts/build-windows.sh` (hoặc `make build-windows`) → `dist/tgtg-sales-<phiên bản>-windows.zip` (exe + `config.json` mẫu + `Dat-lai-mat-khau-admin.bat` + hướng dẫn). Hướng dẫn cài cho máy Windows offline: `docs/huong-dan-cai-dat.md`.

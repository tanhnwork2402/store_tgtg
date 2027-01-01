# Kiến trúc và quy ước code

Tài liệu cho người bảo trì / phát triển tiếp. Đọc cùng `CLAUDE.md` (quy tắc bắt buộc) và `docs/database.dbml` (thiết kế CSDL).
Hướng dẫn học từ đầu đến cuối (giải thích lý do, xây lại theo giai đoạn, triển khai offline / online): `docs/huong-dan-phat-trien.md`.

## 1. Tổng quan

```
Trình duyệt ──HTTP──> Go server (1 file .exe)
                        ├─ /api/*  : REST API (JSON)
                        └─ /*      : giao diện React đã build (nhúng bằng go:embed - giai đoạn 7)
                      Go server ──> PostgreSQL (cài riêng)
```

Khi khởi động (`internal/bootstrap`): đọc config → kết nối bằng tài khoản owner → tạo/cập nhật user ứng dụng
→ chạy migration → cấp quyền (không DELETE) → mở GORM bằng user ứng dụng → tạo admin gốc nếu chưa có.

## 2. Backend (`backend/`)

```
cmd/server/          main: đọc config, bootstrap, chạy HTTP server, tắt êm khi Ctrl+C
migrations/          file SQL (goose), nhúng vào binary
internal/
  config/            đọc config.json + biến môi trường TGTG_*
  db/                kết nối, migration, cấp quyền, tiện ích GORM (WithTx, NotDeleted, SoftDelete, Restore)
  bootstrap/         trình tự khởi động
  server/            lắp ráp router: nơi DUY NHẤT nối các module với nhau
  apperr/            lỗi nghiệp vụ chuẩn (mã lỗi + thông báo tiếng Việt + lỗi theo trường)
  httpx/             trả JSON, trả lỗi chuẩn, đọc body, middleware (log, panic, CSRF, header bảo mật)
  settings/          đọc system_settings (có cache)
  audit/             ghi sự kiện nghiệp vụ vào audit_logs (LOGIN, LOGOUT, EXPORT...)
  testutil/          tạo CSDL test riêng cho test tích hợp
  rbac/              mã quyền (hằng số), tính quyền cuối của người dùng
  user/              model User (gói lá, auth dùng)
  auth/              đăng nhập, phiên, middleware RequireAuth / RequirePermission
  role/              API vai trò & quyền
  useradmin/         API quản lý người dùng (tách khỏi user để không vòng import với auth)
  catalog/           danh mục (giai đoạn 4): 1 gói, mỗi thực thể 1 file (location.go, product.go...)
  <module>/          mỗi nghiệp vụ 1 thư mục: order, report...
```

### Cấu trúc 1 module (ví dụ `internal/auth`)

| File | Vai trò | Được phép |
|---|---|---|
| `model.go` | struct ánh xạ bảng (GORM) | không logic |
| `repository.go` | mọi truy vấn DB của module | GORM / SQL, không biết HTTP |
| `service.go` | nghiệp vụ, kiểm tra dữ liệu, transaction | trả `*apperr.Error` cho lỗi người dùng |
| `handler.go` | đọc request → gọi service → trả JSON | không chứa nghiệp vụ |
| `middleware.go` | (nếu cần) | |
| `*_test.go` | test đơn vị; `*_integration_test.go` test với DB thật | |

Luồng phụ thuộc một chiều: `handler → service → repository → DB`. Module không import handler của module khác.

### Thêm 1 module mới (ví dụ `supplier`)
1. Sửa `docs/database.dbml` trước.
2. Thêm migration `migrations/0000N_suppliers.sql`, cuối file gọi `SELECT attach_standard_triggers('suppliers');`.
   Bảng chỉ-INSERT (nhật ký) thì thêm tên vào `appendOnlyTables` trong `internal/db/approle.go`.
3. Tạo `internal/supplier/{model,repository,service,handler}.go`.
4. Gắn route trong `internal/server/server.go` (trong nhóm `RequireAuth`); trong `Routes` của module bọc
   `r.Use(auth.RequirePermission(rbac.XxxManage))`. Quyền mới: thêm bằng migration (INSERT permissions) + hằng số
   trong `internal/rbac` + `PERM` ở frontend; vai trò ADMIN tự được cấp lúc khởi động.
5. Viết test: logic trong service + test tích hợp dùng `testutil.Setup("tgtg_test_supplier")`.

### Quy ước bắt buộc khi viết code ghi dữ liệu
- Mọi thao tác ghi chạy trong `db.WithTx(ctx, gdb, userID, func(tx *gorm.DB) error {...})`
  để trigger ghi `audit_logs` biết người thao tác.
- Danh sách: `.Scopes(db.NotDeleted)`. Xoá: `db.SoftDelete`. Khôi phục: `db.Restore`. `Delete()` của GORM bị chặn.
- Cập nhật cột có thể là `false / 0 / ""`: dùng `Updates(map[string]any{...})`, không dùng `Updates(struct)`.
- Không dùng `AutoMigrate`. Không sửa file migration đã chạy, luôn thêm file mới.
- Lỗi cho người dùng: `apperr.Validation(fields)`, `apperr.Conflict(...)`, ... Lỗi khác cứ `return err` → tự thành 500 và ghi log.

### Định dạng API
- Thành công: JSON đối tượng (`{"user": {...}}`). Không có dữ liệu: `204`.
- Danh sách phân trang: `?page=1&page_size=20` (tối đa 100) → `{"items": [...], "total", "page", "page_size"}`
  (`httpx.PageParams`, `httpx.Paged[T]`). Đọc `{id}` trên URL: `httpx.IDParam`.
- Thao tác không phải CRUD đơn giản dùng `POST /<tài nguyên>/{id}/<hành động>` (approve, lock, delete...).
- Lỗi: `{"error": {"code": "VALIDATION_FAILED", "message": "...", "fields": {"username": "..."}, "request_id": "..."}}`.
- Request ghi (POST/PUT/PATCH/DELETE) bắt buộc header `X-Requested-With: XMLHttpRequest` (chống CSRF).
- Handler gọn: `auth.Handle(http.StatusOK, func(r, p *auth.Principal, body *Input) (any, error) {...})` tự đọc body JSON
  (kiểu `B`; không có body thì dùng `httpx.NoBody`), lấy người dùng hiện tại, trả JSON hoặc lỗi chuẩn.
  Không cần người dùng thì dùng `httpx.Handle`.

## 3. Xác thực (giai đoạn 2)

- Đăng nhập tạo **phiên phía server**: token ngẫu nhiên 256 bit nằm trong cookie `tgtg_session`
  (HttpOnly, SameSite=Strict); DB chỉ lưu SHA-256 của token (`user_sessions.token_hash`).
- Hết hạn: sau `session_max_hours` (720 = 30 ngày). `session_idle_minutes` = 0 nghĩa là không tự đăng xuất khi
  không thao tác (đặt > 0 để bật lại).
- Sai mật khẩu `max_failed_logins` (10) lần liên tiếp → khoá tạm `lockout_minutes` (15) rồi tự mở. Admin gốc không bị khoá
  (quy tắc 2) nhưng vẫn bị giới hạn 30 lần đăng nhập / phút / IP.
- Mật khẩu: tối thiểu `password_min_length` (8), có chữ và số, không chứa tên đăng nhập; băm argon2id.
  Không bắt đổi định kỳ, không cấm dùng lại mật khẩu cũ (đã chốt với người dùng).
- Đăng ký → `PENDING`, chờ admin duyệt. Quên mật khẩu → ghi `password_reset_requests`, admin cấp mật khẩu tạm.
- `must_change_password = true` → mọi API nghiệp vụ trả `403 PASSWORD_CHANGE_REQUIRED` cho tới khi đổi mật khẩu.
- Đổi mật khẩu → đăng xuất mọi phiên khác.
- Các thông số trên nằm trong bảng `system_settings`, sửa không cần build lại.

Middleware: `RequireSession` (chỉ cần đăng nhập: /me, đổi mật khẩu, đăng xuất) và `RequireAuth`
(đăng nhập + đã đổi mật khẩu: mọi API nghiệp vụ). Lấy người dùng hiện tại: `auth.PrincipalFrom(ctx)`.

## 3b. Phân quyền RBAC (giai đoạn 3)

- Quyền cuối = quyền của các vai trò đang bật + ngoại lệ `ALLOW` − ngoại lệ `DENY` (`rbac.Effective`, 1 câu SQL).
  Tính lại ở MỖI request nên đổi quyền có hiệu lực ngay, không cần đăng nhập lại. `/me`, `/login` trả kèm `permissions`.
- Kiểm tra theo mã quyền: `auth.RequirePermission(rbac.UserManage)` (cần đủ),
  `auth.RequireAnyPermission(...)` (cần 1 trong các quyền). Không kiểm tra theo tên vai trò.
- Vai trò mặc định ADMIN / CAN_BO / CHIEN_SI (`is_system`): không xoá, không ngừng, không đổi mã (trigger DB).
  ADMIN luôn có mọi quyền. Gỡ quyền / vai trò = `is_active = false` + `revoked_at/by`, không xoá dòng.
- Chốt chặn khi quản lý người dùng (`useradmin.Service.target`):
  - Admin gốc: chỉ tự sửa hồ sơ; không ai khoá, xoá, đặt lại mật khẩu, đổi vai trò / quyền (trigger DB chặn thêm).
  - Không tự khoá / xoá / đổi vai trò, quyền / đặt lại mật khẩu của chính mình.
  - Không quản lý được người có quyền mà mình không có.
  - Chống leo thang: quyền của vai trò / ngoại lệ được thêm hoặc bỏ phải là quyền người thao tác đang có
    (`PERMISSION_ESCALATION`). Áp dụng cả khi sửa quyền của vai trò.
- Duyệt đăng ký bắt buộc chọn ≥ 1 vai trò. Từ chối = `DISABLED` + xoá mềm (tên đăng nhập dùng lại được).
- Khoá (`LOCKED`) / xoá / đặt lại mật khẩu → đăng xuất người đó khỏi mọi máy. Đặt lại mật khẩu trả mật khẩu tạm
  10 ký tự (chỉ hiện 1 lần), bật `must_change_password`, đóng các yêu cầu quên mật khẩu đang chờ.
- Sự kiện ghi `audit_logs`: APPROVE_USER, REJECT_USER, LOCK_USER, UNLOCK_USER, RESET_PASSWORD, DELETE_USER.
- Tạo tài khoản bắt buộc chọn ≥ 1 vai trò. Mỗi người dùng gắn 1 đơn vị (`users.location_id`) để lập phiếu.

## 3c. Danh mục (giai đoạn 4, gói `internal/catalog`)

| Thực thể | Bảng | Quyền ghi | Ghi chú |
|---|---|---|---|
| Chi nhánh / trung tâm | `locations` (cây) | `location.manage` | mã tự do ≤ 20 ký tự, không trùng với đơn vị chưa xoá (không phân biệt hoa thường), sửa được (phiếu cũ giữ số cũ); không xoá khi còn đơn vị con / người dùng |
| Nhà cung cấp | `suppliers` | `supplier.manage` | không xoá khi còn hàng dùng |
| Loại hàng | `product_categories` (cây) | `product.manage` | con kế thừa `order_type`; hàng chỉ gắn vào loại **lá**; 4 loại gốc (TONG_HOP, SINH_HOAT, THUC_PHAM, THUC_PHAM_CHIN) bị khoá |
| Quy cách | `units` | `product.manage` | `large_unit` NULL ⇔ `conversion_rate = 1`; đang có hàng dùng thì không đổi tỉ lệ / không xoá |
| Hàng hoá | `products` | `product.manage` | mã tự sinh `SP00001` (`product_code_seq`) nếu bỏ trống; tìm không dấu (`immutable_unaccent`) |
| Lịch sử giá | `product_price_history` | `product.price_update` | chỉ INSERT; giá chỉ đổi qua `POST /products/{id}/price` (kèm lý do), PUT hàng hoá không đổi giá |
| Quan hệ với người TGTG | `relationship_types` | `relationship.manage` | tên không trùng |

- API đọc (`GET /locations`, `/suppliers`, `/product-categories`, `/units`, `/products`, `/relationship-types`) mở cho
  mọi người đã đăng nhập (màn lập phiếu cần); `?active=1` chỉ lấy mục đang dùng.
- API ghi theo mẫu chung (`writes` trong `handler.go`): `POST /x`, `PUT /x/{id}`, `POST /x/{id}/active {is_active}`,
  `POST /x/{id}/delete {reason}` (xoá mềm).
- Số lượng & quy cách hiển thị: `catalog.UnitDisplayName` ("Thùng 20 gói"), `catalog.FormatQuantity` ("2 thùng 5 gói");
  frontend có hàm tương ứng `formatQuantity` trong `features/catalog/api.ts`.
- Ô tiền `MoneyInput` nhận gõ tắt qua `lib/money.ts` `parseMoney` (35 / 35k = 35.000, 1tr2 = 1.200.000,
  500đ = 500), hiện dòng xem trước "= 35.000 ₫" khi đang gõ. Form hàng hoá tạo nhanh quy cách bằng
  `catalog/components/QuickUnit.tsx` (trùng quy cách đã có thì chọn luôn, không tạo mới).

## 3d. Phiếu bán hàng (giai đoạn 5, gói `internal/order`)

- **Tìm hàng** (`GET /api/products?q=`): không dấu theo tên, theo mã, hoặc chữ cái đầu mỗi từ khi gõ liền
  ("nrc" → "Nước rửa chén", số giữ nguyên: "Hảo hảo 30" → "hh30"); khớp đầu tên / đầu chữ cái / đúng mã xếp trước.

Bảng (migration 00009): `orders`, `order_senders`, `order_detainees` (1-1 với phiếu), `order_items`,
`order_sequences`, `order_revisions` (chỉ INSERT).

| API | Quyền |
|---|---|
| `GET /orders?q&type&status&location_id&from&to&mine=1&page` | `order.view` |
| `GET /orders/{id}`, `GET /orders/{id}/revisions`, `POST /orders/{id}/print` | `order.view` |
| `POST /orders` | `order.create` |
| `PUT /orders/{id}` (kèm `version`, `reason` tuỳ chọn) | `order.update` |
| `POST /orders/{id}/cancel {reason, version?}` | `order.cancel` |

- **Số phiếu** `TH|TPC-<mã đơn vị>-<năm>-<6 số>`: sinh trong cùng transaction bằng `order_sequences`
  (`INSERT ... ON CONFLICT DO UPDATE ... RETURNING`), khoá `(location_id, order_type, year)`, năm theo `order_date`.
  Lỗi kiểm tra dữ liệu xảy ra trước nên không “ăn” số.
- **Giờ Việt Nam** dùng `time.FixedZone` UTC+7 (`order.VietnamZone`), không phụ thuộc tzdata của Windows.
  `editable_until` = 00:00 ngày VN kế tiếp sau lúc lập.
- **Sửa phiếu**: khoá dòng (`FOR UPDATE`), kiểm tra lần lượt: đã huỷ (409 `ORDER_CANCELLED`) → quá hạn
  (409 `ORDER_NOT_EDITABLE`) → sai `version` (409 `ORDER_VERSION_CONFLICT`) → đổi năm (lỗi trường).
  Dòng có `id` là dòng cũ: giữ nguyên snapshot giá/tên, chỉ đổi số lượng và nơi mua; dòng bị bỏ thì xoá mềm;
  dòng không `id` là dòng mới (snapshot giá hiện tại).
- **Trigger `protect_orders`** chặn đổi `order_no/order_type/location_id/created_by`, sửa phiếu đã huỷ, và tăng
  `version` sau `editable_until` (phòng trường hợp bỏ qua tầng service).
- **Lịch sử**: mỗi lần lập/sửa/huỷ ghi `order_revisions` kèm snapshot JSON toàn phiếu; in phiếu tăng
  `printed_count` và ghi `audit_logs` hành động `PRINT`.
- Kiểm tra bắt buộc theo loại phiếu: `order.Validate` (backend) và `orderSchema(type)` trong
  `features/orders/schema.ts` (frontend) phải giữ khớp nhau; khoá lỗi dạng `sender.full_name`, `items.0.quantity`.
- **Frontend** `features/orders/`: `OrderFormPage` (lập/sửa, phím F2 tìm hàng, Enter ở ô số lượng quay lại ô tìm hàng,
  Ctrl+S lưu, Ctrl+Shift+S lưu và lập tiếp: giữ đơn vị + ngày mua, xoá trắng phần còn lại; Ctrl+Enter lưu và in),
  `OrderDetailPage`, `OrdersPage` (bộ lọc nằm trên URL), `OrderPrintPage` (nằm ngoài `AppLayout`, mẫu in do
  backend dựng — xem mục 3e). Ô ngày dùng `DateInput` (dd/mm/yyyy) thay vì `<input type=date>`
  vì trình duyệt tiếng Anh hiện mm/dd/yyyy.

## 3e. Báo cáo & mẫu in (giai đoạn 6, gói `internal/report`)

Mẫu giấy gốc và phân tích: `docs/bao-cao.md`, ảnh trong `docs/mau-bao-cao/`.

- **1 văn bản, 3 đầu ra**: mỗi báo cáo / phiếu được dựng thành 1 `report.Doc` (`doc.go`: khổ giấy + các khối
  header, text, fields, table, signatures, split, spacer; đơn vị mm/pt). Cùng 1 Doc được:
  - trả JSON → frontend vẽ HTML để xem trước và in bằng trình duyệt (`features/reports/components/ReportDocument.tsx`);
  - xuất PDF (`pdf.go`, thư viện `go-pdf/fpdf`, font Liberation Serif nhúng bằng `//go:embed`, OFL 1.1, cùng cỡ
    chữ với Times New Roman, đủ dấu tiếng Việt, hoàn toàn offline). Ngắt trang tự động, lặp tiêu đề cột, số trang
    góc dưới trái; in 2 liên = vẽ cùng nội dung vào 2 nửa tờ A4 ngang;
  - xuất Excel (`xlsx.go`, `xuri/excelize`): lưới cột = hợp mọi ranh giới cột của các khối, mỗi ô là 1 vùng gộp;
    ô số ghi dạng số `#,##0` (cộng trừ được), thiết lập khổ giấy, vừa 1 trang ngang, lặp dòng tiêu đề bảng.
  → **Thêm mẫu mới chỉ cần viết 1 hàm dựng Doc** trong `builders.go` / `tickets.go` rồi khai báo trong `Build`.
- **Số liệu** (`data.go`): chỉ phiếu `COMPLETED`, lọc theo `order_date` (ngày mua) và `location_id`; cộng từ
  bản chụp trên dòng phiếu (`order_items`: nơi mua, đơn giá lúc bán). Hàng chưa bán vẫn liệt kê (theo nơi mua mặc
  định). Thứ tự in: `suppliers.sort_order`, `products.sort_order` (migration 00010), bằng nhau xếp theo tên.
  Bảng giá theo ngày lấy giá từ `product_price_history` (lần đổi cuối trước hết ngày đó, giờ VN).
- **Cấu hình in** (`config.go`): `system_settings.report_config` (JSON) — tên cơ quan, đơn vị, đội, địa danh, ký
  hiệu mẫu TG9, danh sách khu, người ký từng mẫu (chức danh / ghi chú / họ tên, `auto` = để trống thì tự điền người
  lập). Đọc = mặc định + phần đã lưu; số chỗ ký mỗi mẫu cố định theo mặc định.
- **API**: `GET /api/reports/{key}?from&to&location_id&type&date&hide_zero&format=json|pdf|xlsx`
  (`report.view`; pdf/xlsx cần `report.export`), `GET /api/reports/orders/{id}?format=` (`order.view`),
  `GET|PUT /api/reports/config` (xem `report.view`, sửa `report.export`). Mỗi lần xuất file ghi `audit_logs`
  hành động `EXPORT`.
- **Báo cáo doanh thu** (`revenue.go`, mã `revenue`): `?period=month|quarter|year&year=&month=&quarter=&type=TH|TPC|ALL&detail=1`.
  Tháng → theo ngày; quý → theo tháng; năm → theo tháng + dòng "Cộng quý"; kỳ chưa hết chỉ tính tới hôm nay. Có bảng theo
  đơn vị (khi chọn tất cả), theo loại hàng (nhóm như bảng giá), chi tiết mặt hàng (tuỳ chọn, xếp doanh thu giảm dần).
- **Bảng điều khiển** (`dashboard.go`): `GET /api/dashboard?from&to&location_id&type` (`report.view`) trả JSON cho biểu đồ:
  tổng + so với kỳ trước cùng độ dài, xu hướng theo ngày (≤ 62 ngày) hoặc tháng, doanh thu theo nhóm / loại hàng, top 10
  bán chạy (số lượng, doanh thu), theo đơn vị, nơi mua, thứ trong tuần, hàng đang bán mà chưa bán được. Frontend
  `features/dashboard/StatsBoard.tsx` (recharts qua `components/ui/chart.tsx`, bộ lọc trên URL); người không có
  `report.view` chỉ thấy lối tắt.
- **Mã báo cáo**: `revenue` (doanh thu theo kỳ), `goods-summary` (mẫu 1, 2), `price-list` (3), `purchase-proposal` (4), `delivery-list` (6, 7, 9,
  10), `cooked-stats` (11); phiếu: `ticket-general` (mẫu 5, A5 2 liên), `ticket-cooked` (TG9, A4).
- **Frontend** `features/reports/`: `defs.ts` (danh sách báo cáo + bộ lọc cần), `ReportsPage` (chọn mẫu, bộ lọc trên
  URL, xem trước), `ReportViewPage` (`/reports/view/:key`, đúng khổ giấy, `?auto=1` tự in), `ReportConfigPage`,
  `DocViewer` (thanh công cụ In / PDF / Excel dùng chung với `OrderPrintPage`), `print.ts` (`@page` theo khổ giấy).

## 3f. Quản trị hệ thống (giai đoạn 7, gói `internal/system`)
- **Cấu hình** (`GET/PUT /api/system/settings`, quyền `user.manage`): 5 khoá chính sách đăng nhập trong `system_settings`
  (`password_min_length` 6–64, `max_failed_logins` 0–100, `lockout_minutes` 1–1440, `session_idle_minutes` 0–1440,
  `session_max_hours` 1–8760). Giới hạn khai báo 1 chỗ ở `settingRules` (frontend `SettingsPage.tsx` có bản sao để hiện gợi ý).
  Lưu xong gọi `settings.Service.Invalidate()`: `system.NewService` nhận **cùng** đối tượng `st` với `auth` (tạo trong `server.NewRouter`).
  Trigger tự ghi nhật ký giá trị cũ/mới; khoá không đổi thì không ghi.
- **Nhật ký** (`GET /api/system/audit-logs`, `/options`, `/{id}`, quyền `audit.view`): lọc ngày (giờ VN), người, hành động,
  loại bản ghi + id, tìm không dấu trong mô tả / tên đăng nhập / tên bản ghi. `entity_label` lấy từ `new_data`
  (order_no, username, name...); `trash_state` = `deleted` / `restored` khi dòng UPDATE đổi `is_deleted`.
  Nhãn tiếng Việt của hành động, bảng, cột ở `frontend/src/features/system/labels.ts` (mã chưa có nhãn hiện nguyên mã).
- **Thùng rác** (`GET /api/system/trash`, `/summary`, `POST /api/system/trash/{kind}/{id}/restore`): `kind` = tên bảng.
  Mỗi loại cần quyền quản lý của nó (hàng hoá / loại hàng / quy cách: `product.manage`, NCC `supplier.manage`,
  đơn vị `location.manage`, quan hệ `relationship.manage`, người dùng `user.manage`, vai trò `role.manage`);
  vào trang chỉ cần 1 trong các quyền đó và chỉ thấy loại mình có quyền. Không có "xoá vĩnh viễn".
  Khôi phục (`db.RestoreTable`) chặn khi: bản ghi cha (nhóm cha, đơn vị cấp trên, loại hàng, quy cách, NCC mặc định, đơn vị của
  người dùng) còn trong thùng rác (`PARENT_DELETED`); trùng mã/tên với bản ghi đang dùng (`RESTORE_DUPLICATE`, bắt lỗi 23505);
  loại hàng của mặt hàng nay đã có nhóm con / nhóm cha nay đã có mặt hàng; người dùng hoặc vai trò có quyền mà người khôi phục
  không có (chống leo thang). Ghi `audit_logs` hành động `RESTORE`.
- **Thêm bảng xoá mềm mới**: thêm 1 phần tử vào `trashKinds` (`internal/system/trash.go`), quyền vào `TRASH_PERMS`
  (`frontend/src/features/auth/permissions.ts`) và nhãn ở `labels.ts`.

## 3g. Đóng gói Windows (giai đoạn 7)
- `scripts/build-windows.sh`: build frontend → chép vào `backend/internal/webui/dist` → `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=..."` → gom `packaging/windows/*` + `docs/huong-dan-cai-dat.md` (CRLF) → zip trong `dist/`. Dọn `webui/dist` sau khi build (kể cả lỗi).
- `internal/webui`: phục vụ giao diện nhúng; đường dẫn không phải file → `index.html` (SPA), `assets/*` cache vĩnh viễn, `index.html` no-cache; file tĩnh thiếu → 404. Không có giao diện (go run) → trang hướng dẫn.
- `cmd/server`: cờ `--reset-admin`, `--no-browser`; giữ cổng trước khi khởi động CSDL để phát hiện đã chạy sẵn (gọi `/api/health`); phần riêng Windows ở `platform_windows.go` (UTF-8 console, mở trình duyệt, chờ Enter khi lỗi).
- `db.OpenOwner` tự `CREATE DATABASE ... ENCODING 'UTF8' TEMPLATE template0` khi gặp lỗi 3D000. `config.LoadFile` bỏ BOM UTF-8 (Notepad).

## 4. Frontend (`frontend/src/`)

```
app/              App, providers (React Query, toast), router (khai báo mọi route)
components/ui/    component shadcn/ui (sinh bằng CLI, hạn chế sửa tay)
components/common/  component dùng chung tự viết: PageHeader, StatCard, EmptyState, FormField, PasswordInput, FormAlert, PageLoader
components/layout/  AppLayout (menu trái + thanh trên), AppSidebar, GlobalSearch (Ctrl+K), HeaderActions,
                    UserMenu, AuthLayout (trang đăng nhập chia đôi), nav.ts (cấu hình menu + tìm kiếm)
features/<tên>/   mỗi nghiệp vụ 1 thư mục: api.ts, schemas.ts (zod), hooks, pages/, components/
lib/              api.ts (gọi API + ApiError), queryClient.ts, form.ts, utils.ts
pages/            trang chung: Home, NotFound, Error
```

- Gọi API: `api.get/post` trong `lib/api.ts` (tự gửi cookie + header CSRF, đổi lỗi thành `ApiError`).
- Dữ liệu server: TanStack Query (`useQuery` / `useMutation`), không tự lưu vào useState.
- Form: react-hook-form + zod; lỗi theo trường từ backend gắn vào form bằng `applyServerErrors`.
- Quyền truy cập trang: `RequireAuth` / `GuestOnly` / `RequirePermission perm=...` trong `features/auth/guards.tsx`.
- Quyền trong giao diện: mã quyền ở `PERM` (`features/auth/permissions.ts`, khớp backend). Ẩn nút: `<Can perm={PERM.x}>`
  hoặc `const can = useCan(); can(PERM.x)`. Chỉ để giao diện gọn, backend vẫn kiểm tra mọi API.
- Thêm trang: tạo trong `features/<tên>/pages`, khai báo route ở `app/router.tsx` (bọc `RequirePermission` nếu cần quyền),
  bỏ `soon: true` và khai báo `permission` của mục tương ứng trong `components/layout/nav.ts`
  (menu và ô tìm kiếm tự ẩn mục không có quyền). Mỗi trang bắt đầu bằng `<PageHeader>`.
- Thao tác cần xác nhận + lý do: `components/common/ReasonDialog`. Phân trang: `components/common/Pagination`.
- Giao diện: menu trái xanh navy (biến `--sidebar*`), màu nhấn xanh dương (`--primary`) trong `src/index.css`;
  màu thẻ/icon dùng `TONES` trong `lib/tones.ts`. Menu thu gọn: nút trên thanh trên hoặc Ctrl+B.
- Bảng điều khiển không hiển thị số giả: chưa có dữ liệu thì hiện "—" / `EmptyState`.
- Hoàn toàn offline: font (Geist, có tiếng Việt) và icon được đóng gói; không dùng CDN.

## 5. Kiểm thử

| Lệnh | Nội dung |
|---|---|
| `make test` | toàn bộ test backend + frontend |
| `cd backend && go test ./...` | chỉ test đơn vị (test tích hợp tự bỏ qua) |
| `make test-backend` | test backend kèm test tích hợp trên PostgreSQL thật |
| `cd frontend && npm test` | test frontend (vitest) |

Test tích hợp mỗi gói tạo CSDL riêng `tgtg_test_*` và user riêng `app_tgtg_test_*`, không đụng CSDL thật.
Gọi API trong test: `c := testutil.NewClient(t, srv.URL).Login(user, pass, newPass)`,
`c.Expect(c.Do("POST", "/api/x", body), 201, "")` (tham số cuối là mã lỗi mong đợi);
kết quả `Resp` có `ErrCode()`, `Field(...)`, `ID()`, `Items()`.

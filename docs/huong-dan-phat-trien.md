# Hướng dẫn phát triển hệ thống bán hàng TGTG — từ đầu đến cuối

> Tài liệu học tập và tra cứu cho người phát triển / bảo trì. Giải thích **vì sao** hệ thống được thiết kế như
> hiện tại, **cách** từng phần hoạt động, và **từng bước** để tự xây lại, mở rộng, triển khai.
>
> Đọc kèm: `CLAUDE.md` (quy tắc bắt buộc, tóm tắt), `docs/kien-truc.md` (tra cứu nhanh theo module),
> `docs/database.dbml` (thiết kế CSDL chi tiết từng cột), `docs/yeu-cau.md` (nghiệp vụ),
> `docs/bao-cao.md` (mẫu báo cáo), `docs/huong-dan-cai-dat.md` (cài cho người dùng cuối).

## Mục lục

1. [Bài toán và các quyết định nền tảng](#1-bài-toán-và-các-quyết-định-nền-tảng)
2. [Kiến trúc tổng thể](#2-kiến-trúc-tổng-thể)
3. [Chuẩn bị môi trường phát triển](#3-chuẩn-bị-môi-trường-phát-triển)
4. [Kiến trúc cơ sở dữ liệu](#4-kiến-trúc-cơ-sở-dữ-liệu)
5. [Backend Go](#5-backend-go)
6. [Frontend React](#6-frontend-react)
7. [Xây lại hệ thống từ đầu theo 7 giai đoạn](#7-xây-lại-hệ-thống-từ-đầu-theo-7-giai-đoạn)
8. [Công thức: thêm một chức năng mới từ CSDL tới giao diện](#8-công-thức-thêm-một-chức-năng-mới-từ-csdl-tới-giao-diện)
9. [Kiểm thử và CI](#9-kiểm-thử-và-ci)
10. [Triển khai offline (Windows, không internet)](#10-triển-khai-offline-windows-không-internet)
11. [Triển khai online (máy chủ có mạng)](#11-triển-khai-online-máy-chủ-có-mạng)
12. [Bảo trì, quy trình Git, xử lý sự cố](#12-bảo-trì-quy-trình-git-xử-lý-sự-cố)
13. [Hướng phát triển tiếp](#13-hướng-phát-triển-tiếp)
14. [Lộ trình tự học và thuật ngữ](#14-lộ-trình-tự-học-và-thuật-ngữ)

---

## 1. Bài toán và các quyết định nền tảng

### 1.1. Bài toán

Trại tạm giam cần lập **phiếu bán hàng** cho người thân gửi quà / mua hàng cho người bị tạm giam, tạm giữ (TGTG):

- **Phiếu hàng tổng hợp (TH)**: hàng sinh hoạt + thực phẩm đóng gói, in khổ A5, 2 liên.
- **Phiếu thực phẩm nấu chín (TPC)**: theo mẫu TG9, cần thông tin giấy tờ người gửi, in A4.
- **Báo cáo theo mẫu giấy**: bảng kê hàng hoá căn tin, bảng giá, đề xuất mua hàng hộ, bảng kê giao phiếu,
  thống kê thực phẩm chín, doanh thu tháng / quý / năm, bảng điều khiển biểu đồ.
- **Quản trị**: người dùng, vai trò, quyền, nhật ký, thùng rác.

Ràng buộc quan trọng nhất quyết định toàn bộ kiến trúc:

| Ràng buộc | Hệ quả thiết kế |
|---|---|
| Máy chạy **không có internet** | Không CDN, không font/ảnh online, không email/SMS; mọi thứ đóng gói vào 1 file `.exe`. |
| Người dùng không chuyên IT | Cài đặt tối giản: cài PostgreSQL + chạy `.exe`; phần mềm tự tạo CSDL, bảng, dữ liệu mẫu. |
| Dữ liệu mang tính hồ sơ, pháp lý | **Không bao giờ xoá cứng**, ghi nhật ký mọi thay đổi, lưu phiên bản phiếu. |
| Tiền phải chính xác tới từng đồng | Tiền lưu `BIGINT` (đồng), không dùng số thực. |
| Giá thay đổi theo thời gian | Dòng phiếu lưu **bản chụp** (snapshot) giá / tên tại lúc bán. |
| Nhiều chi nhánh dùng chung 1 máy | Số phiếu theo đơn vị + loại + năm; phân quyền theo vai trò. |

### 1.2. Các quyết định công nghệ và lý do

| Thành phần | Chọn | Vì sao |
|---|---|---|
| Ngôn ngữ backend | **Go** | Biên dịch ra 1 file chạy độc lập, không cần cài runtime (khác Node/Java/.NET); biên dịch chéo từ Linux sang Windows bằng 1 lệnh; nhanh, ít tốn RAM; thư viện chuẩn mạnh (HTTP, embed, crypto). |
| Router HTTP | **chi** | Nhẹ, tương thích `net/http` chuẩn, nhóm route + middleware rõ ràng. |
| Truy cập CSDL | **GORM** (CRUD) + **SQL thuần** (báo cáo, sinh số) | GORM giảm code lặp cho thêm/sửa; truy vấn phức tạp viết SQL để kiểm soát hiệu năng và dễ đọc. |
| Migration | **goose** + file `.sql` nhúng | Schema được quản lý bằng file SQL có đánh số, chạy tự động lúc khởi động; **không dùng AutoMigrate** vì nó không biết trigger, CHECK, index đặc biệt và có thể đổi schema ngoài ý muốn. |
| CSDL | **PostgreSQL** | Trigger, JSONB, `GENERATED` column, CHECK, extension `unaccent`/`pg_trgm` cho tìm không dấu; tin cậy, miễn phí. |
| Frontend | **React + Vite + TypeScript** | Hệ sinh thái lớn; Vite build nhanh; TypeScript bắt lỗi kiểu trước khi chạy. |
| Giao diện | **Tailwind CSS + shadcn/ui** | Component đẹp, mã nguồn nằm trong dự án (sửa được, không phụ thuộc CDN). |
| Dữ liệu server ở frontend | **TanStack Query** | Tự cache, tải lại, trạng thái loading/error; không phải tự quản lý bằng `useState`. |
| Form | **react-hook-form + zod** | Form nhanh, kiểm tra dữ liệu khai báo 1 chỗ, gắn lỗi từ backend vào đúng ô. |
| PDF / Excel | **fpdf** / **excelize** (Go) | Sinh file ngay trong backend, font nhúng, không cần Office hay internet. |
| Phiên đăng nhập | **Cookie phiên phía server** | Thu hồi phiên tức thì (khoá tài khoản là đăng xuất ngay), đơn giản hơn JWT, an toàn trước XSS nhờ HttpOnly. |

### 1.3. 9 quy tắc bắt buộc (tóm tắt, chi tiết ở `CLAUDE.md`)

1. Không bao giờ xoá dữ liệu (chỉ `is_active`, `is_deleted`, `status`).
2. Admin gốc (`users.is_system`) không xoá, khoá, đổi vai trò được.
3. Tiền `BIGINT` (đồng), số lượng `INTEGER` theo đơn vị nhỏ; không dùng float.
4. Dòng phiếu lưu snapshot.
5. Phiếu chỉ sửa trong ngày lập, khoá lạc quan `version`, mỗi lần tạo/sửa/huỷ ghi `order_revisions`.
6. Mọi thao tác ghi đều ghi `audit_logs`.
7. Phân quyền theo **mã quyền**, không theo tên vai trò.
8. Mật khẩu băm argon2id; không log mật khẩu, token.
9. Số phiếu sinh bằng `order_sequences` trong cùng transaction, không dùng `MAX()+1`.

Điểm đáng học: **mỗi quy tắc được chặn ở nhiều lớp** (phòng thủ nhiều tầng — defense in depth). Ví dụ quy tắc 1:
(a) GORM callback chặn `Delete()`, (b) user ứng dụng trong PostgreSQL không có quyền `DELETE`,
(c) trigger `prevent_hard_delete` chặn cả khi dùng tài khoản quản trị. Một lớp bị bỏ sót, lớp khác vẫn giữ.

---

## 2. Kiến trúc tổng thể

### 2.1. Sơ đồ

```
┌──────────────────────── Máy Windows ─────────────────────────┐
│                                                              │
│  Trình duyệt (Chrome/Edge)                                   │
│     │  http://127.0.0.1:8080                                 │
│     ▼                                                        │
│  tgtg-sales.exe  (1 file Go)                                 │
│   ├─ /api/*   REST API JSON  ──► các module nghiệp vụ        │
│   │                              auth, useradmin, role,      │
│   │                              catalog, order, report,     │
│   │                              system                      │
│   └─ /*       giao diện React đã build (go:embed)            │
│     │                                                        │
│     │  TCP 5432 (pgx)                                        │
│     ▼                                                        │
│  PostgreSQL 17 (cài riêng)                                   │
│   ├─ owner (postgres): chạy migration, tạo user, cấp quyền   │
│   └─ tgtg_app: ứng dụng dùng khi chạy, KHÔNG có DELETE       │
└──────────────────────────────────────────────────────────────┘
```

Lúc phát triển thì tách làm 2 tiến trình: `go run ./cmd/server` (cổng 8080) và `npm run dev` (Vite, cổng 5173,
chuyển tiếp `/api` sang 8080). Lúc đóng gói thì giao diện được build thành file tĩnh và **nhúng vào** file `.exe`.

### 2.2. Trình tự khởi động (`backend/cmd/server/main.go` → `internal/bootstrap`)

```
1. Đọc config.json (TGTG_CONFIG → ./config.json → cạnh .exe), ghi đè bằng biến môi trường TGTG_*
2. Giữ cổng HTTP (net.Listen). Cổng bận và /api/health trả lời → phần mềm đã chạy → mở trình duyệt rồi thoát
3. Kết nối PostgreSQL bằng tài khoản owner; CSDL chưa có (lỗi 3D000) → CREATE DATABASE
4. Tạo / cập nhật user ứng dụng tgtg_app (EnsureAppRole)
5. Chạy migration goose (các file backend/migrations/*.sql chưa chạy)
6. Cấp quyền SELECT/INSERT/UPDATE cho tgtg_app, thu DELETE/TRUNCATE (GrantAppPrivileges)
7. Đóng kết nối owner; mở GORM bằng tgtg_app
8. Tạo admin gốc nếu chưa có (mật khẩu từ bootstrap.admin_password, bắt đổi lần đầu); ADMIN có mọi quyền
9. Lắp router (internal/server), phục vụ HTTP; bản build tự mở trình duyệt
10. Ctrl+C / SIGTERM → tắt êm (đợi request đang chạy xong)
```

Vì sao owner chỉ dùng lúc khởi động? **Nguyên tắc đặc quyền tối thiểu**: nếu có lỗi bảo mật trong ứng dụng
(ví dụ SQL injection), kẻ tấn công chỉ có quyền của `tgtg_app` — không xoá được bảng, không xoá được nhật ký.

### 2.3. Vòng đời một request

Ví dụ `POST /api/orders` (lập phiếu):

```
Trình duyệt ── fetch('/api/orders', {X-Requested-With, cookie tgtg_session})
   │
chi router
   ├─ middleware.RequestID        gán mã yêu cầu (hiện trong lỗi để tra log)
   ├─ httpx.RequestLogger         ghi log thời gian xử lý
   ├─ httpx.Recoverer             panic → 500, không sập server
   ├─ httpx.APIHeaders            header bảo mật, no-cache
   ├─ httpx.RequireCSRFHeader     request ghi thiếu X-Requested-With → 403
   ├─ authH.RequireAuth           đọc cookie → SHA-256 → tra user_sessions → nạp user + quyền
   ├─ auth.RequirePermission("order.create")
   └─ handler (auth.Handle)       đọc JSON body → gọi service
        └─ order.Service.Create
             ├─ Validate (kiểm tra dữ liệu theo loại phiếu) → lỗi → 422 + lỗi từng ô
             └─ db.WithTx(userID)   BEGIN; set_config('app.user_id', ...)
                  ├─ INSERT order_sequences ... ON CONFLICT ... RETURNING  (số phiếu)
                  ├─ INSERT orders, order_senders, order_detainees, order_items (snapshot)
                  ├─ INSERT order_revisions (bản chụp JSON)
                  └─ COMMIT    ← trigger audit_row_change đã ghi audit_logs cho từng dòng
   ◄── 201 {"id":..., "order_no":"TH-PC11A-2026-000001", ...}
```

### 2.4. Cấu trúc thư mục

```
tgtg-sales/
├─ CLAUDE.md                 quy tắc + quyết định đã chốt (đọc đầu tiên)
├─ Makefile                  lệnh tắt: make test, make lint, make build-windows
├─ .github/workflows/ci.yml  kiểm tra tự động trên GitHub
├─ backend/
│  ├─ cmd/server/            hàm main, cờ dòng lệnh, phần riêng Windows
│  ├─ migrations/            00001_core_functions.sql ... 00011_sender_issue_year.sql + embed.go
│  ├─ config.example.json    mẫu cấu hình (config.json thật bị .gitignore)
│  └─ internal/              mã nguồn (Go cấm gói ngoài module import "internal")
│     ├─ config db bootstrap server apperr httpx settings audit testutil webui health   (hạ tầng)
│     └─ auth user rbac role useradmin catalog order report system                    (nghiệp vụ)
├─ frontend/
│  ├─ src/app/               App, providers, router
│  ├─ src/components/        ui/ (shadcn), common/ (tự viết), layout/ (khung trang)
│  ├─ src/features/<module>/ api.ts, schema.ts, pages/, components/
│  ├─ src/lib/               api.ts, queryClient.ts, form.ts, money.ts, format.ts...
│  └─ vite.config.ts         proxy /api khi dev, cấu hình test
├─ docs/                     tài liệu (file này)
├─ packaging/windows/        config.json mẫu + .bat cho bản phát hành
└─ scripts/build-windows.sh  đóng gói .exe + zip
```

---

## 3. Chuẩn bị môi trường phát triển

### 3.1. Phần mềm cần cài (máy phát triển có internet)

| Phần mềm | Phiên bản dự án dùng | Ghi chú |
|---|---|---|
| Go | xem dòng `go` trong `backend/go.mod` | https://go.dev/dl — kiểm tra: `go version` |
| Node.js | 24.x (qua **nvm**) | `nvm install 24 && nvm use 24`; kiểm tra: `node -v` |
| PostgreSQL | 17 | Cách nhanh nhất: Docker (dưới) |
| Git | bất kỳ | + tài khoản GitHub |
| VS Code | + extension Go, ESLint/oxlint, Tailwind CSS IntelliSense, Prettier | |
| make (tuỳ chọn) | | Windows không có sẵn: dùng Git Bash hoặc gõ lệnh trong `Makefile` |

### 3.2. PostgreSQL bằng Docker

```bash
docker run -d --name my_postgres \
  -e POSTGRES_USER=admin -e POSTGRES_PASSWORD='Admin@123' -e POSTGRES_DB=mydb \
  -p 5432:5432 -v pgdata:/var/lib/postgresql/data postgres:17

# vào psql để xem dữ liệu
docker exec -it my_postgres psql -U admin -d mydb
```

Trong psql: `\dt` (danh sách bảng), `\d orders` (cấu trúc bảng), `\q` (thoát).

> Mật khẩu `Admin@123` chỉ dùng cho máy phát triển. Máy thật phải dùng mật khẩu mạnh, khác nhau.

### 3.3. Chạy dự án lần đầu

```bash
git clone https://github.com/<tài-khoản>/store_tgtg.git tgtg-sales
cd tgtg-sales

# Backend
cp backend/config.example.json backend/config.json   # sửa thông tin kết nối nếu khác
cd backend && go run ./cmd/server                     # → http://127.0.0.1:8080/api/health

# Frontend (terminal khác)
cd frontend && npm ci && npm run dev                  # → http://localhost:5173
```

Đăng nhập bằng `admin` / mật khẩu trong `bootstrap.admin_password`, hệ thống bắt đổi mật khẩu ngay.
Quên mật khẩu admin trên máy dev: `cd backend && go run ./cmd/server --reset-admin`.

### 3.4. Các lệnh kiểm tra hằng ngày

```bash
# Backend: định dạng, phân tích tĩnh, test (kèm test tích hợp trên PostgreSQL thật)
cd backend && gofmt -l . && go vet ./... \
  && TGTG_TEST_DB_OWNER_USER=admin TGTG_TEST_DB_OWNER_PASSWORD='Admin@123' go test -count=1 ./...

# Frontend: lint, kiểm tra kiểu, test, build
cd frontend && npm run lint && npm run typecheck && npm test && npm run build
```

---

## 4. Kiến trúc cơ sở dữ liệu

Nguồn sự thật: **`docs/database.dbml`** (mô tả từng cột, index, ghi chú nghiệp vụ; dán vào https://dbdiagram.io để
xem sơ đồ). Schema thật được tạo bởi các file `backend/migrations/*.sql`.

### 4.1. Nguyên tắc thiết kế

| Nguyên tắc | Cách làm cụ thể |
|---|---|
| Không xoá dữ liệu | Cột `is_active` (ẩn/hiện, dùng cho danh mục đang/ngừng dùng), `is_deleted` + `deleted_at/by` + `delete_reason` (xoá mềm, khôi phục được từ thùng rác), `status` (phiếu COMPLETED/CANCELLED). |
| Truy vết | Mọi bảng có `created_at/by`, `updated_at/by`; trigger tự điền `updated_*` và ghi `audit_logs` (dữ liệu cũ/mới dạng JSONB). |
| Tiền, số lượng | `bigint` (đồng), `int` (đơn vị nhỏ: gói, chai...). Quy đổi "2 thùng 5 gói" chỉ là cách **hiển thị**. |
| Snapshot | `order_items` chép lại tên hàng, đơn vị, tỉ lệ quy đổi, đơn giá, nhóm hàng, nơi mua; `order_senders.relationship_text` chép tên quan hệ. |
| Ràng buộc ở DB | `CHECK` (số lượng > 0, năm 1900–2100...), `UNIQUE` có điều kiện (`WHERE NOT is_deleted`), khoá ngoại, cột tính `GENERATED` (`line_amount = quantity * unit_price`). |
| Tìm không dấu | Extension `unaccent` + hàm `immutable_unaccent()` (bọc lại để dùng được trong index) + `pg_trgm` (index GIN tìm gần đúng). |
| Enum | Dùng `ENUM` của PostgreSQL cho tập giá trị cố định (`order_type`, `order_status`, `gender`...). |

### 4.2. Nhóm bảng

```
auth (xác thực, phân quyền)          catalog (danh mục)              sales (bán hàng)              system
─────────────────────────            ───────────────────             ─────────────────             ─────────────
users                                locations (cây)                 orders                        audit_logs (chỉ INSERT)
roles, permissions                   suppliers                       order_senders   (1-1)         system_settings
role_permissions                     product_categories (cây)        order_detainees (1-1)
user_roles                           units                           order_items
user_permission_overrides            products                        order_sequences
user_sessions                        product_price_history (INSERT)  order_revisions (chỉ INSERT)
login_history                        relationship_types
password_reset_requests
```

### 4.3. Sơ đồ quan hệ chính

```
locations ◄──── users ────► user_roles ───► roles ───► role_permissions ───► permissions
    ▲             │                                                              ▲
    │             └──► user_permission_overrides (ALLOW / DENY) ─────────────────┘
    │
    ├──── orders ──┬── order_senders   (1-1, PK = order_id) ──► relationship_types
    │              ├── order_detainees (1-1, PK = order_id)
    │              ├── order_items (n) ──► products ──► product_categories (cây, parent_id)
    │              │                         │  └────► units
    │              │                         └───────► suppliers (nơi mua mặc định)
    │              └── order_revisions (n)
    └──── order_sequences (PK: location_id + order_type + year)
```

### 4.4. Giải thích các bảng quan trọng

**users** — tài khoản. `status` (PENDING chờ duyệt / ACTIVE / LOCKED / DISABLED), `password_hash` (argon2id),
`must_change_password`, `failed_login_count` + `locked_until` (khoá tạm), `is_system` (admin gốc), `location_id`
(đơn vị mặc định khi lập phiếu).

**roles / permissions / role_permissions / user_roles / user_permission_overrides** — RBAC.
14 quyền theo mã (`order.view`, `order.create`, `order.update`, `order.cancel`, `product.manage`,
`product.price_update`, `supplier.manage`, `report.view`, `report.export`, `location.manage`,
`relationship.manage`, `user.manage`, `role.manage`, `audit.view`). Gỡ quyền không xoá dòng mà đặt
`is_active = false` + `revoked_at/by`. Quyền cuối tính bằng 1 câu SQL (`backend/internal/rbac/rbac.go`):

```sql
SELECT p.code FROM permissions p
WHERE p.is_active
  AND ( EXISTS (quyền qua vai trò đang bật)  OR  EXISTS (ngoại lệ ALLOW) )
  AND NOT EXISTS (ngoại lệ DENY)
```

**user_sessions** — mỗi lần đăng nhập 1 dòng; lưu `token_hash` = SHA-256 của token trong cookie
(lộ CSDL cũng không dùng được token), `expires_at`, `last_seen_at`, `revoked_at`.

**locations** — chi nhánh / trung tâm dạng cây (`parent_id`). `code` tự nhập (≤ 20 ký tự), dùng trong số phiếu.

**product_categories** — loại hàng dạng cây. 4 loại gốc khoá cứng: TONG_HOP → SINH_HOAT, THUC_PHAM; THUC_PHAM_CHIN.
Con kế thừa `order_type` (GENERAL/COOKED_FOOD) của cha; hàng chỉ gắn vào **loại lá**.

**units** — quy cách: `small_unit` (Gói), `large_unit` (Thùng, có thể NULL), `conversion_rate` (30).
`large_unit IS NULL ⇔ conversion_rate = 1` (CHECK).

**products** — `unit_price` là giá **đơn vị nhỏ**. Giá chỉ đổi qua API đổi giá, mỗi lần ghi `product_price_history`
(giá cũ, giá mới, lý do, người đổi) — nhờ vậy bảng giá "tại ngày X" dựng lại được.

**orders** — đầu phiếu: `order_no` (duy nhất), `order_type`, `location_id`, `order_date` (ngày mua), `status`,
`total_quantity`, `total_amount`, `editable_until` (0h ngày hôm sau, giờ VN), `version` (khoá lạc quan),
`cancelled_*`, `printed_count`.

**order_senders / order_detainees** — người gửi / người nhận, quan hệ 1-1 (khoá chính chính là `order_id`).
Ngày sinh lưu 2 cột `birth_date` (đủ ngày) + `birth_year` (khi chỉ biết năm; có ngày thì = năm của ngày).
Ngày cấp giấy tờ tương tự: `id_issue_date` + `id_issue_year` (migration 00011).

**order_items** — dòng hàng với snapshot. `line_amount` là cột `GENERATED ALWAYS AS (quantity * unit_price) STORED`
nên không bao giờ lệch. Bỏ dòng khi sửa phiếu → `is_deleted = true`.

**order_sequences** — bộ đếm số phiếu. Sinh số:

```sql
INSERT INTO order_sequences (location_id, order_type, year, last_number) VALUES (?, ?, ?, 1)
ON CONFLICT (location_id, order_type, year) DO UPDATE SET last_number = order_sequences.last_number + 1
RETURNING last_number;
```

Vì sao không `SELECT MAX(...)+1`? Hai người lưu cùng lúc sẽ đọc cùng MAX → trùng số. `INSERT ... ON CONFLICT`
khoá dòng bộ đếm tới hết transaction, người sau phải chờ → không bao giờ trùng. Transaction lỗi thì ROLLBACK
luôn cả bộ đếm → không nhảy số.

**order_revisions** — mỗi lần tạo / sửa / huỷ: bản chụp JSON toàn phiếu + lý do + người làm. Chỉ INSERT.

**audit_logs** — nhật ký chung: `action` (INSERT / UPDATE / LOGIN / EXPORT / PRINT / RESTORE...), `entity_type`
(tên bảng), `entity_id`, `old_data`, `new_data` (JSONB), `changed_fields`, `ip_address`. Cột nhạy cảm
(`password_hash`...) bị loại khỏi dữ liệu, chỉ ghi tên cột.

**system_settings** — cặp khoá/giá trị: chính sách đăng nhập (`password_min_length`, `max_failed_logins`,
`lockout_minutes`, `session_idle_minutes`, `session_max_hours`), `report_config` (JSON: người ký, tên cơ quan...).

### 4.5. Hạ tầng trong CSDL: trigger dùng chung (migration 00001)

Đây là phần "ma thuật" giúp code Go gọn: các quy tắc được DB tự thực thi.

| Hàm | Vai trò |
|---|---|
| `prevent_hard_delete()` | Trigger BEFORE DELETE / TRUNCATE → báo lỗi "Không được xoá cứng". |
| `set_updated_at()` | Trigger BEFORE UPDATE → tự gán `updated_at = now()`, `updated_by = app_current_user_id()`. |
| `audit_row_change()` | Trigger AFTER INSERT/UPDATE → so sánh dòng cũ/mới, ghi `audit_logs` (bỏ qua nếu không có gì đổi). |
| `app_current_user_id()` | Đọc biến phiên `app.user_id` mà backend gán đầu mỗi transaction. |
| `attach_standard_triggers('ten_bang')` | Gắn cả bộ trigger trên cho 1 bảng — **gọi ở cuối mỗi migration tạo bảng**. |
| `immutable_unaccent(text)` | Bỏ dấu tiếng Việt, dùng được trong index. |

Cơ chế "trigger biết ai đang thao tác": backend chạy mọi lệnh ghi trong `db.WithTx(ctx, gdb, userID, fn)`:

```go
// backend/internal/db/gorm.go (rút gọn)
func WithTx(ctx context.Context, gdb *gorm.DB, userID int64, fn func(tx *gorm.DB) error) error {
    return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // giống SET LOCAL app.user_id = ...: chỉ có hiệu lực trong transaction này
        if err := tx.Exec(`SELECT set_config('app.user_id', ?, true)`, uid).Error; err != nil {
            return err
        }
        return fn(tx) // trả error → ROLLBACK, trả nil → COMMIT
    })
}
```

Trigger đọc lại `current_setting('app.user_id')` để điền `updated_by` và `audit_logs.user_id`.

Các trigger nghiệp vụ riêng (xem từng migration): chặn khoá / xoá / đổi vai trò admin gốc; chặn sửa vai trò hệ
thống; `protect_orders` chặn đổi `order_no/order_type/location_id/created_by`, chặn sửa phiếu đã huỷ và tăng
`version` sau `editable_until` (phòng trường hợp ai đó bỏ qua tầng service).

### 4.6. Hai tài khoản PostgreSQL

| Tài khoản | Dùng khi | Quyền |
|---|---|---|
| owner (`postgres` trên máy thật, `admin` trên máy dev) | Chỉ lúc khởi động | Tạo CSDL, tạo user, chạy migration, cấp quyền |
| `tgtg_app` | Suốt lúc chạy | `SELECT, INSERT, UPDATE` mọi bảng; **không DELETE/TRUNCATE**; bảng chỉ-INSERT (`audit_logs`, `order_revisions`, `product_price_history`, `login_history`...) chỉ có INSERT + SELECT |

Quyền được cấp lại **mỗi lần khởi động** (`db.GrantAppPrivileges` trong `internal/db/approle.go`), nên bảng mới tự
có quyền. Bảng mới chỉ-INSERT phải thêm tên vào `appendOnlyTables` trong file đó.

### 4.7. Migration với goose

- File đặt tên `0000N_mo_ta.sql` trong `backend/migrations/`, nhúng vào binary bằng `//go:embed *.sql` (`embed.go`).
- Cấu trúc 1 file:

```sql
-- Mô tả ngắn. Thiết kế: docs/database.dbml (ten_bang).

-- +goose Up
CREATE TABLE zones (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        varchar(50) NOT NULL,
    is_active   boolean NOT NULL DEFAULT true,
    is_deleted  boolean NOT NULL DEFAULT false,
    deleted_at  timestamptz, deleted_by bigint REFERENCES users(id), delete_reason varchar(255),
    created_at  timestamptz NOT NULL DEFAULT now(), created_by bigint REFERENCES users(id),
    updated_at  timestamptz NOT NULL DEFAULT now(), updated_by bigint REFERENCES users(id)
);
CREATE UNIQUE INDEX uq_zones_name ON zones (lower(name)) WHERE NOT is_deleted;
SELECT attach_standard_triggers('zones');

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu. Muốn thay đổi thì viết migration mới.
```

- Hàm PL/pgSQL có dấu `;` bên trong phải bọc `-- +goose StatementBegin` / `-- +goose StatementEnd`.
- goose ghi phiên bản đã chạy vào bảng `goose_db_version`. **Không bao giờ sửa file đã chạy** (máy thật đã chạy
  bản cũ, sửa file không có tác dụng và làm lệch schema giữa các máy) — luôn thêm file mới.
- Quy trình đổi schema: **sửa `database.dbml` trước** → viết migration → sửa model Go → test → build.

Danh sách migration hiện có:

| File | Nội dung |
|---|---|
| 00001_core_functions | extension, hàm trigger dùng chung, `audit_logs` |
| 00002_users | `users`, trigger bảo vệ admin gốc |
| 00003_auth | phiên, lịch sử đăng nhập, yêu cầu đặt lại mật khẩu |
| 00004_auth_policy | `system_settings` + chính sách mặc định |
| 00005_rbac | vai trò, quyền, seed 14 quyền + 3 vai trò |
| 00006_catalog | địa điểm, NCC, loại hàng, quy cách, hàng hoá, lịch sử giá, quan hệ + seed |
| 00007, 00008 | mã đơn vị tự do, cho dùng lại mã của đơn vị đã xoá |
| 00009_orders | phiếu, người gửi/nhận, dòng hàng, bộ đếm, phiên bản; bỏ `order.update` của CHIEN_SI |
| 00010_report | `sort_order` cho NCC, hàng hoá (thứ tự in) |
| 00011_sender_issue_year | cột năm cấp giấy tờ |

### 4.8. Truy vấn mẫu để tự khám phá dữ liệu

```sql
-- Doanh thu theo ngày, chỉ phiếu đã lập (không tính phiếu huỷ)
SELECT order_date, order_type, count(*) AS so_phieu, sum(total_amount) AS doanh_thu
FROM orders WHERE status = 'COMPLETED' GROUP BY 1, 2 ORDER BY 1 DESC;

-- Ai đã sửa giá hàng nào
SELECT h.changed_at, p.name, h.old_price, h.new_price, h.reason, u.username
FROM product_price_history h JOIN products p ON p.id = h.product_id JOIN users u ON u.id = h.changed_by
ORDER BY h.changed_at DESC;

-- Lịch sử thay đổi của 1 phiếu
SELECT occurred_at, username, action, entity_type, changed_fields
FROM audit_logs WHERE entity_type IN ('orders','order_items') ORDER BY occurred_at DESC LIMIT 50;

-- Tìm không dấu
SELECT name FROM products WHERE immutable_unaccent(lower(name)) LIKE '%' || immutable_unaccent('mi tom') || '%';
```

---

## 5. Backend Go

### 5.1. Khái niệm Go cần nắm (theo thứ tự gặp trong dự án)

| Khái niệm | Ý nghĩa ngắn gọn | Gặp ở đâu |
|---|---|---|
| **module / package** | `go.mod` khai báo module `tgtg-sales`; mỗi thư mục là 1 package; import bằng đường dẫn `tgtg-sales/internal/db`. | mọi file |
| **`internal/`** | Go cấm code ngoài module import package trong `internal` → đóng gói chặt. | `backend/internal` |
| **Chữ hoa = công khai** | `func Create` dùng được từ package khác; `func create` chỉ trong package. | mọi file |
| **struct + tag** | `Name string \`json:"name" gorm:"column:name"\`` — tag báo cho thư viện JSON/GORM tên cột. | `model.go` |
| **con trỏ `*T`** | `*string` có thể `nil` → biểu diễn cột NULL; `&x` lấy địa chỉ. | model, input |
| **error là giá trị** | Hàm trả `(kết quả, error)`; kiểm tra `if err != nil { return err }`. Không có exception. | mọi nơi |
| **`errors.As / Is`, `%w`** | Bọc lỗi giữ lỗi gốc; `apperr.As(err)` lấy lỗi nghiệp vụ ra khỏi chuỗi lỗi. | `apperr`, `httpx.Error` |
| **`defer`** | Chạy khi hàm kết thúc (đóng kết nối, dọn dẹp) kể cả khi lỗi. | `bootstrap.Run` |
| **`context.Context`** | Mang thời hạn / huỷ của request xuống DB; client ngắt thì truy vấn dừng. | tham số đầu mọi hàm service |
| **interface** | Tập method; kiểu nào có đủ method là thoả (ngầm định). `http.Handler`, `error`, `fs.FS`. | router, webui |
| **closure** | Hàm vô danh "nhớ" biến bên ngoài: `db.WithTx(..., func(tx) error {...})`. | service |
| **generics `[T any]`** | Hàm dùng cho nhiều kiểu: `httpx.Handle[B]` đọc body kiểu B; `catalog.writes[In, Out]`. | httpx, catalog |
| **`//go:embed`** | Nhúng file vào binary lúc biên dịch: migration SQL, font PDF, giao diện React. | migrations, report/fonts, webui |
| **build tag** | `//go:build windows` / `!windows` chọn file theo hệ điều hành. | `cmd/server/platform_*.go` |
| **goroutine, signal** | `signal.NotifyContext` nhận Ctrl+C; server chạy trong goroutine, main chờ tín hiệu để tắt êm. | `main.go` |
| **test** | File `*_test.go`, hàm `TestXxx(t *testing.T)`; chạy `go test ./...`; `TestMain` chuẩn bị DB chung cho 1 package. | mọi package |

Tài liệu học: *A Tour of Go* (https://go.dev/tour), *Effective Go*, *Go by Example* (https://gobyexample.com).

### 5.2. Các lớp và luồng phụ thuộc

```
handler.go    đọc request (URL, query, JSON) → gọi service → trả JSON      (không chứa nghiệp vụ)
   ▼
service.go    nghiệp vụ: kiểm tra dữ liệu, quyền chi tiết, transaction       (trả *apperr.Error cho lỗi người dùng)
   ▼
repository.go truy vấn DB (GORM / SQL)                                        (không biết HTTP)
   ▼
PostgreSQL
```

Phụ thuộc **một chiều**; module không import handler của module khác; chỉ `internal/server/server.go` biết mọi
module (nơi "lắp ráp"). Module nhỏ có thể gộp repository vào service (như `catalog`, `order`) — quan trọng là
handler không chứa logic.

### 5.3. Hạ tầng dùng chung

**`config`** — struct `Config{Server, Database, Bootstrap}` đọc từ JSON; `applyEnv` cho phép ghi đè bằng
`TGTG_SERVER_PORT`, `TGTG_DB_NAME`, `TGTG_DB_OWNER_PASSWORD`...; bỏ BOM UTF-8 (Notepad hay thêm); `Validate()`.

**`apperr`** — lỗi nghiệp vụ có `Status` HTTP, `Code` ổn định (frontend dựa vào đây), `Message` tiếng Việt,
`Fields` (lỗi từng ô form):

```go
f := apperr.Fields{}
f.Check(in.Name == "", "name", "Vui lòng nhập tên")          // cond ĐÚNG thì ghi lỗi
f.Check(len(in.Phone) > 20, "phone", "Tối đa 20 ký tự")
if err := f.Err(); err != nil { return nil, err }             // → 422 VALIDATION_FAILED

return nil, apperr.Conflict("ORDER_NOT_EDITABLE", "Phiếu đã quá hạn sửa")   // → 409
```

Lỗi không phải `apperr` (lỗi DB, bug) → `httpx.Error` trả 500 "Lỗi hệ thống" kèm `request_id`, chi tiết chỉ nằm
trong log — không lộ thông tin nội bộ cho người dùng.

**`httpx`** — `JSON`, `Error`, `Decode` (đọc body, giới hạn kích thước, báo lỗi JSON sai), `PageParams`/`Paged[T]`
(phân trang), middleware (`RequestLogger`, `Recoverer`, `APIHeaders`, `RequireCSRFHeader`), và `Handle`:

```go
// Bọc 1 hàm nghiệp vụ thành http.HandlerFunc: tự đọc {id} trên URL, đọc body JSON kiểu B,
// gọi fn, trả JSON (status) hoặc 204 nếu kết quả nil, hoặc lỗi chuẩn.
func Handle[B any](status int, fn func(r *http.Request, id int64, body *B) (any, error)) http.HandlerFunc
```

`auth.Handle` là bản thêm tham số `p *auth.Principal` (người đang đăng nhập + quyền). Nhờ vậy 1 route chỉ 3 dòng:

```go
r.With(auth.RequirePermission(rbac.OrderCancel)).Post("/orders/{id}/cancel",
    auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *CancelInput) (any, error) {
        return h.svc.Cancel(r.Context(), p, id, *in)
    }))
```

**`db`** — `OpenOwner` / `OpenApp`, `Migrate`, `EnsureAppRole`, `GrantAppPrivileges`, `WithTx`,
`NotDeleted` (scope lọc xoá mềm), `SoftDelete`, `Restore`, `RestoreTable`, `RegisterCallbacks` (chặn `Delete()`).

> Bẫy GORM cần nhớ: `Updates(struct)` **bỏ qua giá trị rỗng** (`false`, `0`, `""`). Muốn ghi `is_active = false`
> phải dùng `Updates(map[string]any{"is_active": false})`.

**`settings`** — đọc `system_settings` có cache (TTL); `Invalidate()` xoá cache khi admin lưu cấu hình.
**`audit`** — `audit.Log(...)` ghi sự kiện không phải thay đổi dòng dữ liệu (LOGIN, LOGOUT, EXPORT, PRINT, RESTORE,
RESET_PASSWORD...). Thay đổi dữ liệu thì trigger tự ghi, không cần gọi.
**`testutil`** — tạo CSDL test riêng + client HTTP tiện dụng cho test tích hợp (mục 9).
**`webui`** — phục vụ giao diện nhúng (mục 10.1).

### 5.4. Xác thực (`internal/auth`)

| File | Nội dung |
|---|---|
| `password.go` | băm / kiểm tra argon2id (muối ngẫu nhiên, tham số lưu kèm chuỗi băm) |
| `policy.go` | kiểm tra độ mạnh mật khẩu theo `system_settings` |
| `token.go` | sinh token 256 bit ngẫu nhiên (`crypto/rand`), SHA-256 để lưu DB |
| `ratelimit.go` | giới hạn số lần đăng nhập / phút / IP |
| `service.go` | đăng nhập, đăng xuất, đăng ký, quên mật khẩu, đổi mật khẩu, khoá tạm |
| `middleware.go` | `RequireSession`, `RequireAuth`, `RequirePermission`, `RequireAnyPermission` |
| `temppassword.go` | sinh mật khẩu tạm khi admin tạo tài khoản / đặt lại |

Luồng đăng nhập:

```
POST /api/auth/login {username, password}
 → rate limit theo IP
 → tìm user; kiểm tra status (PENDING/LOCKED/DISABLED), locked_until
 → so mật khẩu argon2id (so sánh thời gian hằng số)
     sai: failed_login_count++; đủ 10 lần → locked_until = now + 15 phút (admin gốc không bị khoá)
     đúng: reset đếm, tạo token, lưu SHA-256 vào user_sessions, ghi login_history + audit LOGIN
 → Set-Cookie: tgtg_session=<token>; HttpOnly; SameSite=Strict; Path=/
 → trả {user, permissions, must_change_password}
```

Mỗi request: `RequireAuth` đọc cookie → băm → tìm phiên chưa hết hạn / chưa thu hồi → kiểm tra user còn ACTIVE →
tính quyền (`rbac.Effective`) → gắn `Principal` vào `context`. `must_change_password = true` thì mọi API nghiệp vụ
trả `403 PASSWORD_CHANGE_REQUIRED`.

Chống CSRF: trình duyệt không cho trang web lạ gửi header tuỳ ý sang domain khác, nên bắt buộc
`X-Requested-With: XMLHttpRequest` với request ghi + cookie `SameSite=Strict` là đủ cho ứng dụng cùng nguồn.

### 5.5. Phân quyền (`internal/rbac`, `internal/role`, `internal/useradmin`)

- Mã quyền là hằng số trong `rbac/rbac.go` (`rbac.OrderCreate = "order.create"`...) và bản sao `PERM` ở frontend.
- Kiểm tra ở route: `auth.RequirePermission(rbac.UserManage)`; kiểm tra trong service: `actor.Permissions.Has(...)`.
- **Chống leo thang đặc quyền**: chỉ cấp/bỏ quyền mình đang có; không quản lý người có quyền mà mình không có;
  không tự khoá / xoá / đổi quyền chính mình; admin gốc bất khả xâm phạm (kiểm tra ở `useradmin.Service.target`
  và trigger DB).
- Quyền tính lại mỗi request → đổi quyền có hiệu lực ngay.

### 5.6. Danh mục (`internal/catalog`)

Một package, mỗi thực thể 1 file (`location.go`, `supplier.go`, `category.go`, `unit.go`, `product.go`,
`relationship.go`), phần dùng chung ở `common.go` (`resource`, `SetActive`, `Delete`, `isUnique`...).
Route ghi đăng ký bằng 1 hàm generic:

```go
// handler.go: mỗi thực thể có sẵn POST /x, PUT /x/{id}, POST /x/{id}/active, POST /x/{id}/delete
writes(r, rbac.SupplierManage, "/suppliers", supplierRes, s.CreateSupplier, s.UpdateSupplier, s)
```

Điểm nghiệp vụ: mã hàng tự sinh `SP00001` (sequence `product_code_seq`); giá chỉ đổi qua
`POST /products/{id}/price` (ghi lịch sử); tìm hàng không dấu + theo chữ cái đầu ("nrc" → "Nước rửa chén");
`FormatQuantity(65, "gói", "thùng", 30)` → "2 thùng 5 gói" (có test `quantity_test.go`).

### 5.7. Phiếu bán hàng (`internal/order`)

| File | Nội dung |
|---|---|
| `model.go` | `Order`, `Sender`, `Detainee`, `Item`, `Detail`, `Revision`, kiểu `Date` (ngày không giờ, JSON "YYYY-MM-DD") |
| `rules.go` | `Validate(type, input, today)`: kiểm tra bắt buộc theo loại phiếu, chuẩn hoá số CCCD, ngày / năm (`dateOrYear`) |
| `service.go` | `Create`, `Update`, `Cancel`, `Printed` (đếm số lần in), `List`, `Get`, `Revisions` |
| `handler.go` | route `/api/orders...` |

Các kỹ thuật đáng học:

1. **Giờ Việt Nam cố định**: `time.FixedZone("ICT", 7*3600)` thay vì `time.LoadLocation("Asia/Ho_Chi_Minh")` —
   Windows có thể thiếu dữ liệu múi giờ (tzdata), FixedZone luôn chạy. `editable_until` = 0h ngày VN kế tiếp.
2. **Kiểm tra trước, ghi sau**: `Validate` chạy trước transaction → lỗi dữ liệu không "ăn" số phiếu.
3. **Khoá lạc quan** (`version`): client gửi `version` đang xem; server `SELECT ... FOR UPDATE`, so sánh,
   khác → `409 ORDER_VERSION_CONFLICT` ("Phiếu vừa được người khác sửa, tải lại"). Đúng → `version + 1`.
4. **Sửa dòng hàng**: dòng có `id` = dòng cũ (giữ nguyên giá đã chụp, chỉ đổi số lượng / nơi mua); dòng không `id`
   = dòng mới (chụp giá hiện tại); dòng cũ không còn trong danh sách = xoá mềm.
5. **Thứ tự kiểm tra khi sửa**: đã huỷ → quá hạn → sai version → đổi sang năm khác (số phiếu gắn với năm).
6. **Rules khớp 2 phía**: `order.Validate` (Go) và `orderSchema(type)` (zod, frontend) cùng logic và cùng khoá lỗi
   (`sender.full_name`, `items.0.quantity`) — sửa 1 bên phải sửa bên kia.

### 5.8. Báo cáo và in (`internal/report`)

Ý tưởng cốt lõi: **1 mô tả văn bản, 3 đầu ra**.

```
builders.go / tickets.go / revenue.go       dựng report.Doc (khổ giấy + các khối)
          │
          ├── JSON  → frontend ReportDocument.tsx vẽ HTML → xem trước, in bằng trình duyệt
          ├── pdf.go  (go-pdf/fpdf, font Liberation Serif nhúng)   → file PDF
          └── xlsx.go (xuri/excelize)                              → file Excel
```

`Doc` (`doc.go`) gồm `Page{Size: "A4"|"A5", Landscape, TwoUp}` và danh sách `Block`: header (quốc hiệu, cơ quan),
text, fields (nhãn: giá trị), table (cột, tiêu đề, dòng, ô gộp `Span`), signatures (chữ ký), split, spacer.
Thêm mẫu mới = viết 1 hàm trả `*Doc` + khai báo trong `Build`. Không phải viết lại PDF/Excel/HTML.

Lớp dữ liệu `data.go`: SQL thuần, chỉ tính phiếu `COMPLETED`, lọc theo `order_date` và `location_id`, cộng từ
snapshot trên `order_items`. `Request` (từ query string: `from`, `to`, `location_id`, `type`, `date`, `hide_zero`,
`period`...) được `ParseRequest` kiểm tra (khoảng tối đa 366 ngày).

Bài học từ lỗi thật (30/12/2026): bảng kê chia 2 cột kiểu báo, hàm ghép dòng chỉ chạy theo cột trái nên mất hàng
khi cột phải dài hơn → sửa bằng `pairColumns` chạy tới cột dài hơn + test tái hiện đúng tình huống. Mỗi lỗi sửa
xong nên có 1 test "khoá" lại.

### 5.9. Quản trị hệ thống (`internal/system`)

- `settings.go`: đọc/lưu chính sách đăng nhập, giới hạn khai báo 1 chỗ (`settingRules`), lưu xong `Invalidate()`.
- `auditlog.go`: lọc nhật ký theo ngày (giờ VN), người, hành động, bảng; tìm không dấu.
- `trash.go`: danh sách `trashKinds` (bảng, quyền, bản ghi cha cần kiểm tra); khôi phục có kiểm tra cha còn trong
  thùng rác, trùng tên/mã (bắt lỗi PostgreSQL 23505), chống leo thang; ghi `RESTORE`.

### 5.10. Điểm vào (`cmd/server`)

- Cờ: `--reset-admin` (đặt lại mật khẩu admin gốc về `bootstrap.admin_password`, ghi nhật ký, thoát),
  `--no-browser`.
- Biến `main.version` gán lúc build bằng `-ldflags "-X main.version=..."`; khác `"dev"` thì bật chế độ phát hành:
  ghi log ra `logs/tgtg-sales-YYYY-MM.log`, tự mở trình duyệt, lỗi thì giữ cửa sổ chờ Enter.
- `platform_windows.go`: bật UTF-8 cho console, mở trình duyệt bằng `rundll32 url.dll,FileProtocolHandler`.

---

## 6. Frontend React

### 6.1. Khái niệm cần nắm

| Khái niệm | Ý nghĩa | Ví dụ trong dự án |
|---|---|---|
| **Component** | Hàm trả về JSX (giao diện); nhận `props`. | `PageHeader`, `FormField` |
| **State / hook** | `useState`, `useEffect`, `useMemo`; hook tự viết bắt đầu bằng `use`. | `useCan`, `useDebounce` |
| **TypeScript** | Khai báo kiểu cho dữ liệu API, props; `npm run typecheck` bắt lỗi trước khi chạy. | `features/orders/api.ts` |
| **SPA + router** | 1 trang HTML, đổi "trang" bằng JavaScript; URL do react-router quản lý. | `app/router.tsx` |
| **Server state** | Dữ liệu từ API được TanStack Query cache theo `queryKey`, tự tải lại khi bị `invalidate`. | `useQuery({queryKey: ['orders', filter]})` |
| **Form có kiểm tra** | react-hook-form giữ giá trị form; zod mô tả luật hợp lệ. | `features/orders/schema.ts` |
| **Tailwind** | Viết CSS bằng class: `flex gap-2 text-sm`. | mọi component |
| **shadcn/ui** | Thư viện component được **chép vào dự án** (`components/ui`), dựa trên Radix UI. | `Button`, `Dialog`, `Select` |

Tài liệu học: https://react.dev/learn, https://www.typescriptlang.org/docs/handbook/,
https://tanstack.com/query, https://react-hook-form.com, https://zod.dev, https://tailwindcss.com/docs, https://ui.shadcn.com.

### 6.2. Cấu trúc `frontend/src`

```
main.tsx                 điểm vào, gắn <App/>
index.css                Tailwind + biến màu giao diện (--primary, --sidebar...)
app/
  App.tsx, providers.tsx React Query, toast (sonner), tooltip...
  router.tsx             khai báo MỌI route (lazy load từng trang)
components/
  ui/                    shadcn (sinh bằng `npx shadcn@latest add <tên>`, hạn chế sửa tay)
  common/                tự viết, dùng chung: PageHeader, FormField, FormDialog, MoneyInput, Pagination,
                         ReasonDialog (xác nhận + lý do), EmptyState, StatCard, PasswordInput...
  layout/                AppLayout (menu trái + thanh trên), AppSidebar, GlobalSearch (Ctrl+K),
                         nav.ts (cấu hình menu + quyền), AuthLayout (trang đăng nhập)
features/
  auth/                  đăng nhập, useAuth, guards (RequireAuth/GuestOnly/RequirePermission), PERM, Can
  users/ roles/          quản lý người dùng, vai trò
  catalog/               danh mục (api.ts chung cho 6 loại, useSave, các trang)
  orders/                lập/sửa/xem/in phiếu (schema.ts khớp order.Validate)
  reports/               chọn mẫu, bộ lọc, xem trước (ReportDocument vẽ Doc JSON), in/PDF/Excel
  dashboard/             bảng điều khiển biểu đồ (recharts)
  system/                cấu hình, nhật ký, thùng rác, kiểm tra kết nối
lib/
  api.ts                 fetch wrapper + ApiError + queryString
  queryClient.ts         cấu hình React Query (hết phiên → về trang đăng nhập)
  form.ts                applyServerErrors: gắn lỗi từng ô từ backend vào form
  money.ts, format.ts    gõ tắt tiền (35k, 1tr2), định dạng số/ngày kiểu Việt Nam
pages/                   Home, NotFound, Error
```

### 6.3. Gọi API

Mọi request qua `lib/api.ts`:

```ts
// tự gửi cookie (credentials: 'same-origin') + header chống CSRF; lỗi → ApiError{status, code, message, fields}
export const api = {
  get:  <T>(path: string, signal?: AbortSignal) => apiRequest<T>('GET', path, undefined, signal),
  post: <T>(path: string, body?: unknown) => apiRequest<T>('POST', path, body ?? {}),
  put:  <T>(path: string, body: unknown) => apiRequest<T>('PUT', path, body),
}
```

Mỗi feature có `api.ts` khai báo **kiểu dữ liệu** (khớp JSON backend) và hàm gọi:

```ts
export type Relationship = { id: number; name: string; sort_order: number; is_active: boolean }
export const relationshipsApi = {
  list: () => api.get<{ items: Relationship[] }>('/relationship-types'),
  create: (input: { name: string; sort_order: number }) => api.post<Relationship>('/relationship-types', input),
}
```

### 6.4. Đọc và ghi dữ liệu với TanStack Query

```tsx
// Đọc: có cache theo queryKey, tự có isPending / error
const { data, isPending, error } = useQuery({
  queryKey: ['catalog', 'relationships'],
  queryFn: () => relationshipsApi.list(),
})

// Ghi: xong thì "invalidate" để danh sách tự tải lại
const qc = useQueryClient()
const save = useMutation({
  mutationFn: relationshipsApi.create,
  onSuccess: () => {
    toast.success('Đã thêm quan hệ')
    void qc.invalidateQueries({ queryKey: ['catalog', 'relationships'] })
  },
})
```

Quy ước: **không chép dữ liệu server vào `useState`** (sẽ lệch khi dữ liệu đổi); `queryKey` đặt theo cấp
`[module, loại, bộ lọc]` để invalidate cả nhóm. `queryClient.ts` xử lý chung: lỗi hết phiên → về đăng nhập;
lỗi 4xx không thử lại; bị đổi quyền → tải lại `/auth/me`.

### 6.5. Form

```tsx
const schema = z.object({ name: z.string().trim().min(1, 'Nhập tên').max(50, 'Tối đa 50 ký tự') })
type Values = z.infer<typeof schema>

const form = useForm<Values>({ resolver: zodResolver(schema), defaultValues: { name: '' } })
const onSubmit = form.handleSubmit((v) =>
  save.mutate(v, { onError: (e) => setAlert(applyServerErrors(e, form.setError)) }),
)
```

- Luật ở frontend chỉ để **báo lỗi sớm cho tiện**; backend luôn kiểm tra lại (không tin client).
- Ô phức tạp (chọn từ danh sách, ngày, tiền) dùng `<Controller>` bọc component riêng: `DateInput`,
  `DateOrYearInput`, `MoneyInput`, `QuantityInput`, `LocationSelect`...
- Lỗi từ backend dạng `fields: {"sender.full_name": "..."}` → `applyServerErrors` gắn vào ô cùng tên.

### 6.6. Route, quyền, menu

```tsx
// app/router.tsx (rút gọn)
{ element: <RequireAuth />, children: [              // chưa đăng nhập → /login; phải đổi mật khẩu → /change-password
  { element: <AppLayout />, children: [
    { element: <RequirePermission perm={PERM.orderView} />, children: [
      { path: '/orders', element: <OrdersPage /> },
    ]},
  ]},
]}
```

- `PERM` (`features/auth/permissions.ts`) là bản sao mã quyền backend.
- Ẩn nút: `<Can perm={PERM.orderCancel}>...</Can>` hoặc `const can = useCan(); can(PERM.x)`.
- Menu `components/layout/nav.ts`: mỗi mục khai báo `to` + `permission`; không có quyền thì menu và ô tìm kiếm
  (Ctrl+K) tự ẩn.
- **Ẩn trên giao diện chỉ để gọn; bảo mật thật nằm ở backend** (`RequirePermission` trên mọi route API).

### 6.7. In ấn

Backend trả `Doc` JSON; `ReportDocument.tsx` vẽ thành HTML đúng khổ giấy (mm); `print.ts` sinh `@page { size: A4 }`
theo khổ; nút In gọi `window.print()`. PDF/Excel tải từ backend (`?format=pdf|xlsx`). Trang in
(`OrderPrintPage`, `ReportViewPage`) nằm **ngoài** `AppLayout` để không in menu. `?auto=1` mở trang là tự in.

### 6.8. Giao diện và trải nghiệm

- Màu: biến CSS trong `index.css` (menu navy `--sidebar*`, nhấn xanh `--primary`); `lib/tones.ts` cho màu thẻ.
- Font Geist đóng gói qua `@fontsource-variable/geist` (offline, đủ tiếng Việt).
- Lập phiếu tối ưu bàn phím: F2 tìm hàng, Enter ở ô số lượng quay về ô tìm, Ctrl+S lưu, Ctrl+Shift+S lưu và lập
  tiếp, Ctrl+Enter lưu và in.
- Ô ngày dùng `DateInput` (dd/mm/yyyy) thay `<input type="date">` vì trình duyệt tiếng Anh hiện mm/dd/yyyy.
- Bộ lọc danh sách, báo cáo lưu trên URL (`?from=&to=&location_id=`) → F5 hoặc gửi link vẫn giữ bộ lọc.

---

## 7. Xây lại hệ thống từ đầu theo 7 giai đoạn

Phần này là "bài tập lớn": làm lại từng giai đoạn trên thư mục trống để hiểu sâu. Mỗi giai đoạn **chạy được và
có test** rồi mới sang giai đoạn sau. Đối chiếu với code thật trong repo khi bí.

### Giai đoạn 1 — Khung dự án

Mục tiêu: `GET /api/health` trả trạng thái kết nối CSDL; migration tự chạy; trang kiểm tra kết nối.

```bash
mkdir tgtg-sales && cd tgtg-sales && git init
mkdir -p backend/{cmd/server,migrations,internal/{config,db,bootstrap,server,httpx,apperr,health}}
cd backend && go mod init tgtg-sales
go get github.com/go-chi/chi/v5 gorm.io/gorm gorm.io/driver/postgres github.com/jackc/pgx/v5 github.com/pressly/goose/v3
```

1. `internal/config`: struct + đọc `config.json` + `Validate()`; test đọc file mẫu.
2. `internal/db/connect.go`: DSN, `OpenOwner` (database/sql + pgx), `OpenApp` (GORM), thông báo lỗi dễ hiểu.
3. `migrations/embed.go`:
   ```go
   package migrations
   import "embed"
   //go:embed *.sql
   var FS embed.FS
   ```
   `internal/db/migrate.go`: `goose.SetBaseFS(migrations.FS)`, `goose.SetDialect("postgres")`, `goose.Up(db, ".")`.
4. `00001_core_functions.sql`: extension, `prevent_hard_delete`, `set_updated_at`, `audit_logs`,
   `audit_row_change`, `attach_standard_triggers` (chép từ repo, đọc hiểu từng dòng).
5. `internal/db/approle.go`: tạo `tgtg_app`, cấp quyền không DELETE.
6. `internal/bootstrap`: nối các bước ở mục 2.2.
7. `internal/httpx`, `internal/apperr`: JSON, lỗi chuẩn, middleware.
8. `cmd/server/main.go`: đọc config → bootstrap → `http.Server` → tắt êm khi Ctrl+C.
9. Frontend:
   ```bash
   npm create vite@latest frontend -- --template react-ts
   cd frontend && npm i && npm i -D tailwindcss @tailwindcss/vite
   npx shadcn@latest init        # chọn màu, tạo components/ui, lib/utils
   npm i @tanstack/react-query react-router sonner
   ```
   Cấu hình proxy `/api` trong `vite.config.ts`; trang gọi `/api/health` hiển thị kết quả.
10. Test: config, health; GitHub Actions chạy `go vet`, `go test`, `npm run build`.

### Giai đoạn 2 — Xác thực

Bảng: `users` (00002), `user_sessions`, `login_history`, `password_reset_requests` (00003), `system_settings` (00004).
Backend `internal/auth`: argon2id (`golang.org/x/crypto/argon2`), token + SHA-256, cookie HttpOnly, middleware
`RequireSession`/`RequireAuth`, khoá tạm sau N lần sai, rate limit, đăng ký (PENDING), quên mật khẩu, đổi mật khẩu
bắt buộc. `bootstrap.EnsureSystemAdmin`. Trigger DB bảo vệ admin gốc.
Frontend: `features/auth` (LoginPage, RegisterPage, ForgotPasswordPage, ChangePasswordPage, `useAuth` gọi `/auth/me`),
`guards.tsx`, `AuthLayout`. Test: băm/kiểm mật khẩu, chính sách mật khẩu, khoá tạm, hết phiên.

### Giai đoạn 3 — Phân quyền

Bảng 00005: `roles`, `permissions`, `role_permissions`, `user_roles`, `user_permission_overrides`; seed 14 quyền và
ADMIN/CAN_BO/CHIEN_SI. Backend `rbac` (hằng số + `Effective`), `role`, `useradmin` (duyệt đăng ký, khoá, đặt lại
mật khẩu, gán vai trò, ngoại lệ ALLOW/DENY, chống leo thang). Frontend `features/users`, `features/roles`, `PERM`,
`Can`, `useCan`, `RequirePermission`, menu theo quyền. Test: quyền cuối, chống leo thang, không đụng admin gốc.

### Giai đoạn 4 — Danh mục

Bảng 00006: `locations`, `suppliers`, `product_categories`, `units`, `products`, `product_price_history`,
`relationship_types` + seed. Backend `catalog` với hàm generic `writes`, tìm không dấu, đổi giá có lịch sử,
`FormatQuantity`. Frontend: 6 trang danh mục, `MoneyInput` (gõ tắt 35k), `QuickUnit`, cây loại hàng.
Test: quy đổi đơn vị, trùng tên, không xoá khi còn hàng dùng, loại lá.

### Giai đoạn 5 — Phiếu

Bảng 00009: `orders`, `order_senders`, `order_detainees`, `order_items` (snapshot, `line_amount` GENERATED),
`order_sequences`, `order_revisions`, trigger `protect_orders`. Backend `order`: `Validate` theo loại phiếu,
sinh số phiếu trong transaction, sửa trong ngày + `version`, huỷ có lý do, lịch sử phiên bản.
Frontend: `OrderFormPage` (tìm hàng, phím tắt), `OrdersPage` (bộ lọc trên URL), `OrderDetailPage`, lịch sử.
Test: sinh số không trùng, quá hạn sửa, xung đột version, huỷ, snapshot giá khi đổi giá.

### Giai đoạn 6 — Báo cáo

Thư viện: `go get github.com/go-pdf/fpdf github.com/xuri/excelize/v2`; font TTF nhúng (`report/fonts`).
Backend `report`: `Doc` → JSON/PDF/Excel, các mẫu (`builders.go`, `tickets.go`, `revenue.go`), `dashboard.go`,
cấu hình người ký. Frontend `features/reports` (`defs.ts` khai báo mẫu + bộ lọc), `ReportDocument`, `DocViewer`,
`features/dashboard` (recharts). Test: số liệu đúng, không tính phiếu huỷ, lọc đơn vị, xuất PDF/Excel hợp lệ.

### Giai đoạn 7 — Quản trị và đóng gói

Backend `system` (cấu hình, nhật ký, thùng rác), `webui` (nhúng giao diện), cờ `--reset-admin`, log ra file,
tự tạo CSDL. Script `build-windows.sh`, `packaging/windows`, tài liệu cài đặt. Test: khôi phục, webui phục vụ SPA.

---

## 8. Công thức: thêm một chức năng mới từ CSDL tới giao diện

Ví dụ xuyên suốt: **danh mục "Khu giam"** (`zones`) để chọn khu trên phiếu thay vì gõ tay. (Ví dụ minh hoạ —
chưa có trong hệ thống.) Làm đúng thứ tự dưới đây.

**Bước 0 — Hỏi lại người dùng** nếu là thay đổi lớn về schema (quy tắc trong `CLAUDE.md`).

**Bước 1 — Thiết kế**: thêm `Table zones {...}` vào `docs/database.dbml` (cột, index, ghi chú nghiệp vụ).

**Bước 2 — Migration** `backend/migrations/00012_zones.sql` (mẫu ở mục 4.7). Nhớ `attach_standard_triggers('zones')`.
Cần quyền mới thì thêm trong migration:

```sql
INSERT INTO permissions (code, module, name, description, sort_order)
VALUES ('zone.manage', 'Danh mục', 'Quản lý khu giam', 'Thêm, sửa, ẩn khu giam', 45);
```

(cột của bảng `permissions`: xem migration 00005), thêm hằng số `rbac.ZoneManage`, và `PERM.zoneManage`
ở frontend. ADMIN tự có mọi quyền lúc khởi động.

**Bước 3 — Model Go** (`internal/catalog/model.go`):

```go
type Zone struct {
    ID        int64  `json:"id"`
    Name      string `json:"name"`
    SortOrder int    `json:"sort_order"`
    Meta             // is_active, is_deleted, created_*, updated_*... (struct nhúng dùng chung)
}
func (Zone) TableName() string { return "zones" }
```

**Bước 4 — Service** (`internal/catalog/zone.go`, chép khuôn `relationship.go`):

```go
var ErrZoneNotFound = notFound("ZONE_NOT_FOUND", "khu giam")
var zoneRes = resource{model: &Zone{}, label: "khu giam", notFound: ErrZoneNotFound}

type ZoneInput struct { Name string `json:"name"`; SortOrder int `json:"sort_order"` }

func (in *ZoneInput) check() error {
    in.Name = clean(in.Name)
    f := apperr.Fields{}
    checkLen(f, "name", in.Name, "Tên khu", 50, true)
    return f.Err()
}

func (s *Service) Zones(ctx context.Context, activeOnly bool) ([]Zone, error) {
    out := []Zone{}
    q := activeFilter(s.db.WithContext(ctx).Scopes(db.NotDeleted), "zones", activeOnly)
    return out, q.Order("sort_order, id").Find(&out).Error
}

func (s *Service) CreateZone(ctx context.Context, actor *auth.Principal, in ZoneInput) (*Zone, error) {
    if err := in.check(); err != nil { return nil, err }
    v := Zone{Name: in.Name, SortOrder: in.SortOrder, Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
    err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&v).Error })
    if isUnique(err) { return nil, apperr.Conflict("ZONE_NAME_TAKEN", "Tên khu đã tồn tại") }
    return &v, err
}
// UpdateZone tương tự UpdateRelationship (Updates(map[string]any{...}))
```

**Bước 5 — Route** (`internal/catalog/handler.go`):

```go
r.Get("/zones", list(s.Zones))
writes(r, rbac.ZoneManage, "/zones", zoneRes, s.CreateZone, s.UpdateZone, s)
```

Module hoàn toàn mới (không thuộc catalog) thì tạo `internal/<tên>/` và gắn `Routes` trong `internal/server/server.go`.

**Bước 6 — Thùng rác**: thêm phần tử vào `trashKinds` (`internal/system/trash.go`), quyền vào `TRASH_PERMS`,
nhãn vào `features/system/labels.ts`.

**Bước 7 — Test Go** (`catalog_integration_test.go`): tạo, trùng tên → 409, người không quyền → 403, xoá mềm rồi
khôi phục, danh sách không có bản ghi đã xoá.

**Bước 8 — Frontend**:
1. `features/catalog/api.ts`: kiểu `Zone` + mục `zones: { path: '/zones', key: ['catalog','zones'], label: 'khu giam' }`.
2. `features/catalog/pages/ZonesPage.tsx`: chép khuôn `RelationshipsPage.tsx` (bảng + `FormDialog` + `useSave`).
3. `app/router.tsx`: route `/catalog/zones` bọc `RequirePermission perm={PERM.zoneManage}`.
4. `components/layout/nav.ts`: mục menu + `permission`.
5. Test vitest cho hàm thuần (lọc, định dạng) nếu có.

**Bước 9 — Kiểm tra toàn bộ** (mục 3.4), chạy thử trên trình duyệt, cập nhật `docs/kien-truc.md` / `CLAUDE.md`
nếu có quyết định mới, commit.

---

## 9. Kiểm thử và CI

### 9.1. Các loại test

| Loại | Ở đâu | Ví dụ |
|---|---|---|
| Test đơn vị Go | `*_test.go` cạnh code | `order/rules_test.go` (kiểm tra phiếu), `catalog/quantity_test.go`, `report/report_test.go` (chia cột) |
| Test tích hợp Go | `*_integration_test.go` | gọi API thật trên CSDL PostgreSQL thật: lập phiếu, huỷ, phân quyền, xuất PDF |
| Test frontend | `*.test.ts(x)` (vitest + jsdom) | `orders/schema.test.ts`, `lib/money.test.ts`, `reports/defs.test.ts` |
| Thử trên trình duyệt | thủ công (hoặc Playwright) | lập phiếu, in, báo cáo trên CSDL tạm |

### 9.2. Test tích hợp hoạt động thế nào

- Cần biến `TGTG_TEST_DB_OWNER_USER` / `TGTG_TEST_DB_OWNER_PASSWORD`; không đặt → tự bỏ qua (`t.Skip`).
- Mỗi package tạo CSDL riêng `tgtg_test_<tên>` + user riêng, chạy toàn bộ bootstrap (migration, quyền, admin) →
  test giống môi trường thật, không đụng CSDL đang dùng.
- `TestMain` dựng server `httptest` 1 lần cho cả package. Client tiện dụng:

```go
a := testutil.NewClient(t, srvURL).Login("admin", bootstrapPass, "matkhaumoi2026")
r := a.Expect(a.Do("POST", "/api/orders", body), 201, "")          // mong đợi 201, không lỗi
a.Expect(a.Do("PUT", "/api/orders/1", stale), 409, "ORDER_VERSION_CONFLICT")
id := r.ID(); items := a.Do("GET", "/api/orders", nil).Items()
```

### 9.3. Nên test gì

Logic tiền, quy đổi đơn vị, sinh số phiếu, phân quyền, chặn sửa quá ngày (yêu cầu trong `CLAUDE.md`), và **mỗi lỗi
đã sửa** (viết test tái hiện lỗi trước, thấy đỏ, sửa, thấy xanh).

### 9.4. CI trên GitHub (`.github/workflows/ci.yml`)

Chạy khi push lên `main` hoặc tạo pull request: backend (gofmt, go vet, go test kèm service PostgreSQL 17) và
frontend (npm ci, oxlint, tsc, vitest, build). Nhánh khác chỉ chạy CI khi mở pull request.

---

## 10. Triển khai offline (Windows, không internet)

Đây là cách hệ thống đang được dùng. Hướng dẫn cho người dùng cuối (từng bước, có ảnh chữ):
`docs/huong-dan-cai-dat.md` (được chép vào gói với tên `HUONG-DAN-CAI-DAT.txt`).

### 10.1. Giao diện được nhúng vào `.exe` như thế nào

```go
// backend/internal/webui/webui.go
//go:embed all:dist
var distFS embed.FS     // toàn bộ frontend/dist được chép vào đây lúc build
```

- Đường dẫn không phải file (`/orders/5`) → trả `index.html` (React router xử lý) → F5 ở trang con vẫn chạy.
- `assets/*` (tên có mã băm) cache vĩnh viễn; `index.html` không cache → cập nhật bản mới là thấy ngay.
- Chạy `go run` khi chưa build giao diện → trang hướng dẫn chạy `npm run dev`.
- Trong git chỉ có `dist/README.md`; script build chép giao diện vào rồi dọn lại.

### 10.2. Đóng gói

```bash
./scripts/build-windows.sh       # hoặc: make build-windows  (chạy trên Linux/macOS/Git Bash)
```

Các bước script: build frontend → chép vào `backend/internal/webui/dist` →
`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=<ngày>-<commit>"` →
gom `config.json` mẫu (mật khẩu để trống), `Dat-lai-mat-khau-admin.bat`, hướng dẫn (đổi xuống dòng CRLF) →
`dist/tgtg-sales-<phiên bản>-windows.zip`.

Giải thích cờ: `CGO_ENABLED=0` — không dùng C → file chạy độc lập, không cần DLL; `-s -w` — bỏ thông tin gỡ lỗi
(nhỏ hơn); `-trimpath` — không lộ đường dẫn máy build; `-X main.version=` — gán biến lúc biên dịch.

### 10.3. Cài máy mới (tóm tắt)

1. Trên máy có mạng: tải bộ cài PostgreSQL 17 cho Windows (EDB) + file zip phần mềm → chép USB.
2. Máy đích: cài PostgreSQL (ghi nhớ mật khẩu `postgres`, cổng 5432), bỏ qua Stack Builder.
3. Giải nén vào `C:\TGTG`, mở `config.json` điền `owner_password` (mật khẩu postgres), `app_password`,
   `admin_password` (mật khẩu đăng nhập đầu tiên).
4. Chạy `tgtg-sales.exe` → tự tạo CSDL `tgtg_sales`, bảng, dữ liệu mẫu → mở trình duyệt → đăng nhập `admin` → đổi mật khẩu.
5. Vào Danh mục nhập đơn vị (chi nhánh / trung tâm), nhà cung cấp, quy cách, hàng hoá; tạo tài khoản người dùng.
6. Chạy cùng Windows (tuỳ chọn): tạo shortcut `tgtg-sales.exe --no-browser` trong thư mục Startup
   (`Win+R` → `shell:startup`).

### 10.4. Dùng trong mạng nội bộ (LAN)

`config.json`: `"host": "0.0.0.0"` + mở tường lửa cổng 8080 (profile private/domain) + IP tĩnh cho máy chủ; máy
khác vào `http://<IP>:8080`. Chỉ dùng trong mạng nội bộ tin cậy (HTTP không mã hoá).

### 10.5. Nâng cấp phiên bản

Sao lưu → tắt phần mềm → chép đè **chỉ `tgtg-sales.exe`** (giữ `config.json`, `logs/`) → chạy lại (migration mới tự
chạy) → Ctrl+F5 trên trình duyệt. Migration chỉ thêm, không xoá, nên dữ liệu cũ an toàn.

### 10.6. Sao lưu và khôi phục

Sao lưu (hằng tuần, chép ra USB / ổ khác):

```bat
@echo off
rem Tên file theo ngày dạng yyyyMMdd (lấy qua PowerShell, không phụ thuộc định dạng ngày của Windows)
for /f %%d in ('powershell -NoProfile -Command "Get-Date -Format yyyyMMdd"') do set NGAY=%%d
"C:\Program Files\PostgreSQL\17\bin\pg_dump.exe" -U postgres -F c -f "D:\SaoLuu\tgtg_%NGAY%.backup" tgtg_sales
```

Tự động hoá: đặt lệnh trên vào file `.bat`, tạo biến môi trường `PGPASSWORD` cho tài khoản chạy (hoặc file
`%APPDATA%\postgresql\pgpass.conf`), rồi dùng **Task Scheduler** chạy hằng ngày. Kiểm tra định kỳ bản sao lưu mở được.

Khôi phục (vào CSDL **mới**, không ghi đè CSDL đang dùng):

```bat
set PG="C:\Program Files\PostgreSQL\17\bin"
%PG%\createdb.exe -U postgres -T template0 -E UTF8 tgtg_khoiphuc
%PG%\pg_restore.exe -U postgres -d tgtg_khoiphuc --no-owner "D:\SaoLuu\tgtg_20270105.backup"
```

Kiểm tra dữ liệu trong `tgtg_khoiphuc` bằng pgAdmin; đúng thì đổi `"name"` trong `config.json` sang `tgtg_khoiphuc`
và chạy lại phần mềm (khởi động sẽ cấp lại quyền cho `tgtg_app`). Lưu ý: trigger chặn xoá không ảnh hưởng
`pg_restore` vì nó chỉ INSERT vào CSDL trống.

### 10.7. Sự cố thường gặp

Bảng lỗi → cách xử lý có ở cuối `docs/huong-dan-cai-dat.md`. Log: `C:\TGTG\logs\tgtg-sales-YYYY-MM.log`; lỗi 500
trên giao diện có `request_id` → tìm đúng mã đó trong log.

---

## 11. Triển khai online (máy chủ có mạng)

Hệ thống hiện thiết kế cho 1 máy offline. Phần này hướng dẫn nếu sau này cần chạy trên máy chủ (VPS / máy chủ nội
ngành) để nhiều nơi truy cập.

> **Cân nhắc trước**: dữ liệu có thông tin cá nhân (họ tên, CCCD, ngày sinh, người bị tạm giam) — thuộc diện dữ
> liệu cá nhân cần bảo vệ theo quy định hiện hành (Nghị định 13/2023/NĐ-CP và các văn bản thay thế). Ưu tiên
> **mạng nội bộ ngành / VPN** thay vì mở ra internet công cộng; hỏi ý kiến đơn vị phụ trách an ninh mạng.

### 11.1. Kiến trúc đề xuất

```
Người dùng ──HTTPS 443──► Caddy / Nginx (reverse proxy, chứng chỉ TLS)
                              │ http://127.0.0.1:8080
                              ▼
                         tgtg-sales (Linux binary, systemd, --no-browser)
                              │ 127.0.0.1:5432
                              ▼
                         PostgreSQL 17 (chỉ nghe localhost)
```

### 11.2. Việc cần sửa code trước khi lên mạng

| Vấn đề | Vì sao | Cách làm |
|---|---|---|
| IP người dùng | `httpx.ClientIP` cố ý **không tin** `X-Forwarded-For` (chống giả mạo khi chạy trực tiếp). Sau proxy, mọi request có IP của proxy → giới hạn đăng nhập theo IP áp cho tất cả, nhật ký ghi sai IP. | Thêm cấu hình `trusted_proxies`; chỉ khi request đến từ IP proxy tin cậy mới đọc `X-Forwarded-For`. |
| Cookie Secure | Chạy HTTPS thì cookie phải có cờ `Secure`. | Đặt `"secure_cookie": true` trong `server` của `config.json` (đã hỗ trợ). |
| Giới hạn đăng nhập | Mạng mở có tấn công dò mật khẩu. | Giữ rate limit + khoá tạm; cân nhắc thêm fail2ban ở proxy. |
| Sao lưu | Máy chủ cần sao lưu tự động ra nơi khác. | cron + `pg_dump` (mục 11.6). |

### 11.3. Build bản Linux

```bash
cd frontend && npm ci && npm run build && cd ..
cp -r frontend/dist/. backend/internal/webui/dist/
(cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w -X main.version=$(date +%Y.%m.%d)-$(git rev-parse --short HEAD)" \
  -o ../dist/tgtg-sales ./cmd/server)
find backend/internal/webui/dist -mindepth 1 ! -name README.md -exec rm -rf {} +   # dọn lại như script Windows
```

(Có thể viết `scripts/build-linux.sh` theo khuôn `build-windows.sh`.) Máy chủ ARM thì đổi `GOARCH=arm64`.

### 11.4. Cài trên máy chủ Ubuntu

```bash
# PostgreSQL 17 (kho chính thức apt.postgresql.org), chỉ nghe localhost (mặc định)
sudo apt install -y postgresql-17
sudo -u postgres psql -c "CREATE ROLE tgtg_owner LOGIN PASSWORD '<mật-khẩu-mạnh>' CREATEDB CREATEROLE;"

# Người dùng hệ thống riêng, không đăng nhập được
sudo useradd --system --home /opt/tgtg --shell /usr/sbin/nologin tgtg
sudo mkdir -p /opt/tgtg && sudo cp dist/tgtg-sales /opt/tgtg/
sudo cp backend/config.example.json /opt/tgtg/config.json   # sửa: owner_user tgtg_owner, mật khẩu mạnh, secure_cookie true
sudo chown -R tgtg:tgtg /opt/tgtg && sudo chmod 600 /opt/tgtg/config.json
```

Tài khoản owner cần tạo được CSDL, user và extension `unaccent`, `pg_trgm` (trên PostgreSQL ≥ 13 đây là extension
"trusted", chủ CSDL tạo được). Nếu gặp lỗi quyền, tạo sẵn CSDL + extension bằng `postgres` rồi giao quyền sở hữu
CSDL cho `tgtg_owner`.

`/etc/systemd/system/tgtg.service`:

```ini
[Unit]
Description=TGTG sales
After=network.target postgresql.service

[Service]
User=tgtg
WorkingDirectory=/opt/tgtg
ExecStart=/opt/tgtg/tgtg-sales --no-browser
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/opt/tgtg

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload && sudo systemctl enable --now tgtg
journalctl -u tgtg -f          # xem log (bản build cũng ghi /opt/tgtg/logs)
curl http://127.0.0.1:8080/api/health
```

### 11.5. Reverse proxy HTTPS với Caddy

`/etc/caddy/Caddyfile`:

```
tgtg.ten-mien-cua-don-vi.vn {
    reverse_proxy 127.0.0.1:8080
    encode gzip
}
```

Caddy tự xin và gia hạn chứng chỉ Let's Encrypt (cần tên miền trỏ về máy chủ, mở cổng 80/443). Mạng nội bộ không có
tên miền công khai: dùng chứng chỉ nội bộ (`tls internal`) và cài CA lên các máy trạm. Tường lửa: chỉ mở 22 (SSH,
nên giới hạn IP), 80, 443; **không mở 5432, 8080**.

```bash
sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable
```

### 11.6. Sao lưu tự động trên Linux

```bash
sudo install -d -o postgres -g postgres -m 700 /var/backups/tgtg     # thư mục chứa bản sao lưu
# /etc/cron.d/tgtg-backup : 2h sáng mỗi ngày, giữ 30 bản
0 2 * * * postgres pg_dump -F c -f /var/backups/tgtg/tgtg_$(date +\%Y\%m\%d).backup tgtg_sales && find /var/backups/tgtg -name '*.backup' -mtime +30 -delete
```

Chép bản sao lưu ra máy khác (rsync / ổ ngoài). Định kỳ thử khôi phục vào CSDL tạm để chắc bản sao lưu dùng được.

### 11.7. Phương án Docker (tham khảo, chưa có trong repo)

```dockerfile
# Dockerfile (build nhiều giai đoạn)
FROM node:24 AS web
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1 AS api
WORKDIR /src/backend
COPY backend/go.* ./
RUN go mod download
COPY backend/ ./
COPY --from=web /src/frontend/dist/ internal/webui/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=docker" -o /tgtg-sales ./cmd/server

FROM gcr.io/distroless/static
COPY --from=api /tgtg-sales /tgtg-sales
ENTRYPOINT ["/tgtg-sales", "--no-browser"]
```

`docker-compose.yml` gồm service `db` (postgres:17, volume dữ liệu) và `app` (image trên, biến môi trường
`TGTG_SERVER_HOST=0.0.0.0`, `TGTG_DB_HOST=db`, `TGTG_DB_OWNER_PASSWORD=...`, mount `config.json`). Lưu ý: bản Docker
không có máy trình duyệt → luôn chạy `--no-browser`; log ghi vào thư mục cạnh file chạy, nên mount một volume cho
`/logs` hoặc đổi sang ghi stdout.

### 11.8. So sánh offline và online

| | Offline (hiện tại) | Online |
|---|---|---|
| Cài đặt | USB, 1 máy Windows | Máy chủ Linux, tên miền / VPN |
| Bảo mật đường truyền | Không cần (localhost) / LAN tin cậy | Bắt buộc HTTPS, `secure_cookie` |
| Rủi ro tấn công | Thấp | Cao: cần cập nhật hệ điều hành, tường lửa, giám sát |
| Sao lưu | Thủ công / Task Scheduler | cron + chép ra nơi khác |
| Cập nhật phiên bản | Chép đè `.exe` | Chép binary + `systemctl restart tgtg` |

---

## 12. Bảo trì, quy trình Git, xử lý sự cố

### 12.1. Quy trình làm một thay đổi

```
1. git checkout main && git pull
2. git checkout -b ten-thay-doi              # không làm trực tiếp trên main
3. Sửa dbml → migration → backend → test → frontend → test
4. Chạy kiểm tra toàn bộ (mục 3.4) + thử trên trình duyệt
5. git add <file cụ thể> && git commit       # thông điệp tiếng Việt, nói rõ "vì sao"
6. git push -u origin ten-thay-doi → tạo pull request → CI xanh → merge vào main
7. Build bản phát hành từ main → ghi lại phiên bản đã cài ở máy thật
```

Không commit: `backend/config.json` (mật khẩu), `docs/mau-bao-cao/` (giấy tờ thật có tên, số điện thoại),
`dist/`. Kiểm tra `git status` trước khi commit.

### 12.2. Đặt tên phiên bản

`YYYY.MM.DD-<commit ngắn>` (ví dụ `2026.12.30-df0e22e`), hiện ở `/api/health` và trang Kiểm tra kết nối → biết
chính xác máy thật đang chạy code nào (`git show df0e22e`).

### 12.3. Nâng cấp thư viện

- Go: `cd backend && go get -u ./... && go mod tidy` rồi chạy toàn bộ test. Nâng Go: sửa dòng `go` trong `go.mod`
  và phiên bản trong CI.
- Node: `npm outdated`, nâng từng nhóm (`npm i react@latest react-dom@latest`), chạy typecheck + test + build.
- PostgreSQL: nâng bản lớn (17 → 18) cần `pg_dump` / `pg_restore` hoặc `pg_upgrade`; test trên CSDL sao chép trước.

### 12.4. Gỡ lỗi

| Triệu chứng | Nơi xem |
|---|---|
| Lỗi 500 trên giao diện | Lấy `request_id` trong thông báo → tìm trong log backend |
| Dữ liệu sai sau một thao tác | `audit_logs` (dữ liệu trước/sau), `order_revisions` (phiếu), trang Nhật ký hệ thống |
| Truy vấn chậm | `EXPLAIN ANALYZE <câu SQL>` trong psql; thêm index bằng migration mới |
| Giao diện không cập nhật sau nâng cấp | Ctrl+F5; kiểm tra phiên bản ở trang Kiểm tra kết nối |
| Lỗi chỉ xảy ra trên Windows | múi giờ (đã dùng FixedZone), đường dẫn, BOM trong `config.json`, quyền thư mục `logs` |

---

## 13. Hướng phát triển tiếp

| Việc | Gợi ý cách làm |
|---|---|
| Sao lưu ngay trong phần mềm | Backend gọi `pg_dump` (đường dẫn cấu hình được) theo lịch + nút "Sao lưu ngay"; trang liệt kê bản sao lưu; cần quyền mới `system.backup`. |
| Tin `X-Forwarded-For` khi có proxy | Cấu hình `trusted_proxies` (mục 11.2). |
| Danh mục khu giam | Công thức mục 8. |
| Tra cứu người nhận đã mua | Index trigram trên `order_detainees.full_name` không dấu + trang tìm kiếm theo số giam / họ tên. |
| Xuất dữ liệu cho cấp trên | Thêm mẫu báo cáo = thêm 1 hàm dựng `Doc` (mục 5.8). |
| Kiểm thử giao diện tự động | Playwright: đăng nhập, lập phiếu, in; chạy trong CI với PostgreSQL service. |
| Đa ngôn ngữ / giao diện tối | Chưa cần; `next-themes` đã có sẵn trong dependency. |

---

## 14. Lộ trình tự học và thuật ngữ

### 14.1. Lộ trình gợi ý (song song với đọc code dự án)

| Tuần | Học | Đọc trong dự án |
|---|---|---|
| 1 | SQL cơ bản, PostgreSQL (SELECT/JOIN/GROUP BY, index, transaction) | `database.dbml`, migration 00001–00006, truy vấn mục 4.8 |
| 2 | Go cơ bản (A Tour of Go), package, error, struct, interface | `internal/config`, `internal/apperr`, `internal/httpx` |
| 3 | HTTP, REST, middleware, cookie, CSRF | `internal/server`, `internal/auth` |
| 4 | GORM, transaction, trigger, khoá lạc quan | `internal/db/gorm.go`, `internal/order/service.go` |
| 5 | TypeScript, React cơ bản (react.dev/learn) | `frontend/src/components/common`, `features/catalog` |
| 6 | TanStack Query, react-hook-form, zod, react-router | `features/orders`, `lib/api.ts`, `app/router.tsx` |
| 7 | Test (Go testing, vitest), Git, GitHub Actions | `*_test.go`, `.github/workflows/ci.yml` |
| 8 | Đóng gói, triển khai, sao lưu | `scripts/build-windows.sh`, `internal/webui`, mục 10–11 |

Bài tập tự luyện: làm danh mục "Khu giam" theo mục 8; thêm báo cáo "Top 10 hàng bán chạy" dạng `Doc`;
viết test cho một lỗi tự nghĩ ra.

### 14.2. Thuật ngữ

| Thuật ngữ | Nghĩa |
|---|---|
| API / REST | Giao diện lập trình qua HTTP; frontend gọi `GET/POST /api/...` nhận JSON |
| SPA | Ứng dụng 1 trang: trình duyệt tải 1 lần, JavaScript đổi nội dung |
| Migration | File thay đổi schema có đánh số, chạy tuần tự, không sửa lại |
| Transaction | Nhóm lệnh DB "hoặc tất cả thành công, hoặc không gì cả" (COMMIT / ROLLBACK) |
| Trigger | Hàm DB tự chạy khi có INSERT/UPDATE/DELETE |
| Xoá mềm | Đánh dấu `is_deleted = true` thay vì xoá thật; khôi phục được |
| Snapshot | Bản chụp dữ liệu tại một thời điểm (giá, tên hàng trên phiếu) |
| Khoá lạc quan | Không khoá trước; lúc lưu so `version`, khác thì báo xung đột |
| RBAC | Phân quyền theo vai trò: người → vai trò → quyền |
| CSRF | Tấn công lợi dụng cookie để gửi request giả từ trang khác |
| XSS | Chèn mã JavaScript độc vào trang; cookie HttpOnly giúp không bị đọc trộm phiên |
| argon2id | Thuật toán băm mật khẩu chậm có chủ đích, chống dò |
| Reverse proxy | Máy chủ trung gian nhận HTTPS rồi chuyển tiếp vào ứng dụng |
| Biên dịch chéo | Build trên Linux ra file chạy cho Windows (`GOOS=windows`) |
| `go:embed` | Nhúng file vào trong file chạy lúc biên dịch |

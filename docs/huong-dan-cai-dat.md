# HƯỚNG DẪN CÀI ĐẶT PHẦN MỀM BÁN HÀNG TGTG TRÊN MÁY WINDOWS

Phần mềm chạy hoàn toàn trên máy, **không cần internet**. Gồm 2 phần:

1. **PostgreSQL**: hệ quản trị cơ sở dữ liệu, nơi lưu toàn bộ dữ liệu (cài 1 lần).
2. **tgtg-sales.exe**: chương trình bán hàng, mở bằng trình duyệt (Edge / Chrome) tại địa chỉ http://127.0.0.1:8080

Yêu cầu máy: Windows 10 hoặc 11, **bản 64-bit**; còn trống ít nhất 2 GB ổ đĩa.
Xem máy 64-bit: bấm phím Windows, gõ "About your PC" (hoặc "Giới thiệu về PC"), xem dòng "System type" phải là "64-bit".

---

## BƯỚC 1. CHUẨN BỊ TRÊN MÁY CÓ INTERNET, CHÉP RA USB

Chép vào USB 2 thứ:

1. **Bộ cài PostgreSQL 17 cho Windows**
   - Vào trang: https://www.enterprisedb.com/downloads/postgres-postgresql-downloads
   - Dòng phiên bản **17.x**, cột **Windows x86-64**, bấm nút tải.
   - Được 1 file tên dạng `postgresql-17.x-windows-x64.exe` (khoảng 350 MB). Đây là bộ cài đầy đủ, cài **không cần mạng**.
2. **Gói phần mềm** `tgtg-sales-<phiên bản>-windows.zip` (do người phát triển gửi).

---

## BƯỚC 2. CÀI POSTGRESQL (trên máy mới)

1. Chép bộ cài từ USB vào máy, **chuột phải → Run as administrator** (Chạy với quyền quản trị).
2. Bấm **Next** qua các bước, lưu ý:
   - **Select Components**: BỎ TÍCH **Stack Builder** (cần internet, không dùng). Giữ PostgreSQL Server, pgAdmin 4, Command Line Tools.
   - **Password**: đặt mật khẩu cho tài khoản quản trị CSDL tên **postgres**.
     **GHI LẠI MẬT KHẨU NÀY** (cần ở bước 3 và khi sao lưu). Không dùng dấu ngoặc kép `"` và dấu `\` trong mật khẩu.
   - **Port**: để mặc định **5432**.
   - **Locale**: để mặc định (Default locale).
3. Bấm **Finish**. Nếu còn ô "Launch Stack Builder at exit" thì **bỏ tích** trước khi bấm.
4. Kiểm tra: bấm phím Windows, gõ **Services**, mở ra, tìm dòng **postgresql-x64-17**: cột Status là **Running**, Startup Type là **Automatic**
   (PostgreSQL tự chạy mỗi khi bật máy).

---

## BƯỚC 3. CÀI PHẦN MỀM BÁN HÀNG

1. Chép file `.zip` vào máy, **chuột phải → Extract All** (Giải nén tất cả) vào thư mục **`C:\TGTG`**.
   Không đặt trong `C:\Program Files` (phần mềm cần ghi file log vào thư mục của nó).
   Trong thư mục có:
   - `tgtg-sales.exe`: chương trình chính
   - `config.json`: file cấu hình (cần điền mật khẩu)
   - `Dat-lai-mat-khau-admin.bat`: dùng khi quên mật khẩu admin
   - `HUONG-DAN-CAI-DAT.txt`: file này
2. Mở `config.json` bằng **Notepad** (chuột phải → Open with → Notepad). Điền 3 mật khẩu vào giữa 2 dấu ngoặc kép `""`:

   | Dòng | Điền gì |
   |---|---|
   | `"owner_password": ""` | Mật khẩu tài khoản **postgres** đã đặt ở bước 2 |
   | `"app_password": ""` | Một mật khẩu **mới, tự nghĩ ra** (ví dụ `TgtgApp@2027`). Phần mềm tự tạo tài khoản CSDL riêng với mật khẩu này, chỉ được đọc/ghi, không được xoá dữ liệu. Không cần nhớ, chỉ cần không đổi về sau |
   | `"admin_password": ""` | Mật khẩu **đăng nhập lần đầu** của tài khoản `admin` trong phần mềm (ví dụ `Admin@2027`). Đăng nhập xong phần mềm bắt đổi sang mật khẩu mới |

   Ví dụ sau khi điền:
   ```
   "owner_password": "MatKhauPostgres123",
   ...
   "app_password": "TgtgApp@2027"
   ...
   "admin_password": "Admin@2027",
   ```
   Giữ nguyên các dấu `"`, `,`, `{`, `}`. Trong mật khẩu không dùng `"` và `\`.
3. **File → Save** (Ctrl+S), đóng Notepad.

---

## BƯỚC 4. CHẠY LẦN ĐẦU

1. Bấm đúp **`tgtg-sales.exe`**.
   - Nếu Windows hiện **"Windows protected your PC"** (do phần mềm nội bộ chưa có chữ ký số): bấm **More info** → **Run anyway**.
2. Một **cửa sổ đen** hiện ra, chạy vài giây: lần đầu phần mềm tự tạo cơ sở dữ liệu `tgtg_sales`, các bảng và tài khoản `admin`.
   Xong thì **trình duyệt tự mở** trang đăng nhập (nếu không, tự mở Edge/Chrome và gõ `http://127.0.0.1:8080`).
3. Đăng nhập: tên **admin**, mật khẩu là `admin_password` đã điền ở bước 3 → đặt mật khẩu mới (ít nhất 8 ký tự, có chữ và số). **Ghi nhớ mật khẩu mới.**
4. Thiết lập ban đầu (trong phần mềm):
   1. **Danh mục chung → Chi nhánh / trung tâm**: thêm các đơn vị (bắt buộc trước khi lập phiếu).
   2. **Người dùng & phân quyền → Người dùng**: tạo tài khoản cho cán bộ, chiến sĩ.
   3. **Hàng hoá**: nhà cung cấp, quy cách đơn vị, hàng hoá và giá bán.
   4. **Báo cáo thống kê → Cấu hình in báo cáo**: tên cơ quan, người ký.
   5. **Quản trị hệ thống → Cấu hình**: chính sách mật khẩu, khoá tài khoản (nếu cần đổi).

> **Lưu ý:** cửa sổ đen là chương trình đang chạy. **ĐỪNG ĐÓNG** khi đang làm việc. Đóng cửa sổ (hoặc bấm Ctrl+C trong đó) là tắt phần mềm.
> Dữ liệu đã lưu không mất khi tắt.

---

## SỬ DỤNG HẰNG NGÀY

- Mở phần mềm: bấm đúp `tgtg-sales.exe` (trình duyệt tự mở). Đang chạy rồi mà bấm lại thì chỉ mở thêm trình duyệt, không sao.
- Tạo lối tắt ra màn hình: chuột phải `tgtg-sales.exe` → **Send to → Desktop (create shortcut)**.
- **Tự chạy khi bật máy** (tuỳ chọn): bấm **Windows + R**, gõ `shell:startup`, Enter → chép lối tắt vào thư mục vừa mở.
  Nếu không muốn tự mở trình duyệt lúc bật máy: chuột phải lối tắt → Properties → ô **Target** thêm ` --no-browser` vào cuối
  (ví dụ `C:\TGTG\tgtg-sales.exe --no-browser`).

---

## DÙNG TỪ NHIỀU MÁY TRONG MẠNG NỘI BỘ (tuỳ chọn)

Mặc định chỉ máy cài phần mềm mới vào được. Muốn máy khác **trong cùng mạng nội bộ (LAN)** dùng chung:

1. Trên máy cài phần mềm, mở `config.json`, đổi `"host": "127.0.0.1"` thành `"host": "0.0.0.0"`, lưu lại, tắt và mở lại phần mềm.
2. Mở tường lửa cổng 8080: bấm phím Windows, gõ `cmd`, chuột phải **Command Prompt → Run as administrator**, gõ:
   ```
   netsh advfirewall firewall add rule name="TGTG 8080" dir=in action=allow protocol=TCP localport=8080 profile=private,domain
   ```
3. Xem địa chỉ IP của máy cài: trong cửa sổ cmd gõ `ipconfig`, xem dòng **IPv4 Address** (ví dụ `192.168.1.10`).
4. Ở máy khác mở trình duyệt vào `http://192.168.1.10:8080` (thay bằng IP vừa xem).

Chỉ làm việc này trong **mạng nội bộ an toàn, không nối internet**. Máy cài phần mềm phải luôn bật khi các máy khác làm việc.
Nên đặt IP tĩnh cho máy cài để địa chỉ không đổi.

---

## QUÊN MẬT KHẨU ADMIN

1. Mở `config.json`, xem (hoặc đổi) mật khẩu ở dòng `"admin_password"`, lưu lại.
2. Bấm đúp **`Dat-lai-mat-khau-admin.bat`** → nhấn phím bất kỳ để xác nhận.
3. Đăng nhập `admin` bằng mật khẩu trong `config.json` → đặt mật khẩu mới.

Việc đặt lại được ghi vào **Nhật ký hệ thống**. Người dùng khác quên mật khẩu thì admin đặt lại trong
**Người dùng & phân quyền → Người dùng** (không cần làm bước trên).

---

## SAO LƯU DỮ LIỆU (nên làm hằng tuần)

Dữ liệu nằm trong PostgreSQL. Máy hỏng ổ cứng là **mất hết** nếu không sao lưu. Nên chép bản sao lưu ra USB hoặc ổ đĩa khác.

**Cách 1: bằng pgAdmin (cài kèm PostgreSQL)**
1. Mở **pgAdmin 4** (phím Windows, gõ pgAdmin), nhập mật khẩu postgres nếu được hỏi.
2. Bên trái: Servers → PostgreSQL 17 → Databases → chuột phải **tgtg_sales** → **Backup...**
3. Filename: chọn nơi lưu, ví dụ `D:\SaoLuu\tgtg_2027-01-05.backup`; Format: **Custom** → **Backup**.

**Cách 2: bằng lệnh** (cmd), thay đường dẫn và ngày cho phù hợp:
```
"C:\Program Files\PostgreSQL\17\bin\pg_dump.exe" -U postgres -F c -f "D:\SaoLuu\tgtg_2027-01-05.backup" tgtg_sales
```
(nhập mật khẩu postgres khi được hỏi)

Khôi phục từ bản sao lưu: liên hệ người phát triển / cán bộ kỹ thuật (cần làm trên CSDL trống để không ghi đè nhầm).

---

## CẬP NHẬT PHIÊN BẢN MỚI

1. **Sao lưu dữ liệu** (mục trên).
2. Tắt phần mềm (đóng cửa sổ đen).
3. Chép **`tgtg-sales.exe` mới** đè lên file cũ trong `C:\TGTG`. **Giữ nguyên `config.json`** và thư mục `logs`.
4. Mở lại phần mềm: nó tự nâng cấp cơ sở dữ liệu nếu cần, dữ liệu cũ giữ nguyên.
5. Trong trình duyệt bấm **Ctrl+F5** để tải giao diện mới.

---

## XỬ LÝ SỰ CỐ

Cửa sổ đen báo lỗi sẽ **không tự đóng**; đọc dòng có chữ `lỗi`. Toàn bộ nhật ký chạy nằm trong thư mục `C:\TGTG\logs`
(gửi file này cho người phát triển khi cần hỗ trợ).

| Thông báo | Cách xử lý |
|---|---|
| `cấu hình không hợp lệ: thiếu database.owner_password ...` | Chưa điền mật khẩu trong `config.json` (bước 3) |
| `file cấu hình ... sai định dạng JSON` | Lỡ xoá dấu `"`, `,` hoặc `}` trong `config.json`. Giải nén lại file gốc từ `.zip` và điền lại |
| `sai tên đăng nhập hoặc mật khẩu PostgreSQL cho user "postgres"` | `owner_password` không đúng mật khẩu postgres đặt lúc cài |
| `không kết nối được PostgreSQL tại localhost:5432` | Dịch vụ PostgreSQL chưa chạy: mở **Services**, chuột phải **postgresql-x64-17 → Start** |
| `không mở được cổng 127.0.0.1:8080` | Có chương trình khác dùng cổng 8080: đổi `"port": 8080` thành `8090` trong `config.json`, rồi vào `http://127.0.0.1:8090` |
| Trình duyệt không tự mở | Tự mở Edge/Chrome, gõ `http://127.0.0.1:8080` |
| Đăng nhập báo tài khoản bị khoá tạm | Nhập sai mật khẩu nhiều lần; chờ hết thời gian khoá hoặc nhờ admin mở khoá. Admin gốc không bị khoá |
| Đổi `app_password` sau khi đã chạy | Không sao: lần chạy sau phần mềm tự cập nhật mật khẩu tài khoản CSDL |

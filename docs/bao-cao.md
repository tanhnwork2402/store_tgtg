# Mẫu báo cáo (giai đoạn 6) — ĐÃ LÀM (2026-12-27)

> Ảnh mẫu gốc nằm trong `docs/mau-bao-cao/`. Cách làm: `docs/kien-truc.md` mục 3e.
>
> **Đã chốt với người dùng:**
> - Tất cả mẫu A4, trừ phiếu bán hàng tổng hợp (mẫu 5) A5 in 2 liên (liên lưu + liên giao người mua) trên 1 tờ A4 ngang.
> - Mọi mẫu có In, Xuất PDF, Xuất Excel. Chức danh / họ tên người ký cấu hình được và để trống được.
> - Khu: in trống để người trong khu tự điền (không thêm ô Khu vào phiếu TH); phiếu TPC có "Khu giam" thì in sẵn.
> - Tên hàng: dùng 1 tên; bảng kê có 2 cột số lượng (đơn vị nhỏ + quy đổi). Mẫu 4 và 11 thêm cột "Quy đổi".
> - Thứ tự: thêm "Thứ tự in" (`sort_order`) cho hàng hoá và nhà cung cấp.
> - Bảng giá: chọn TH / TPC / tất cả; nhóm số La Mã theo loại hàng (Sinh hoạt, Thực phẩm, Thực phẩm nấu chín).
>
> **Đã tự quyết (người dùng có thể đổi):** mẫu 1 = bảng kê khi chọn "Tất cả đơn vị"; hàng chưa bán liệt kê theo nơi
> mua mặc định; dòng phiếu chọn nơi mua khác thì tính vào nơi mua trên phiếu; dòng không có nơi mua vào nhóm "Chưa rõ
> nơi mua"; mẫu 4 đổi giá trong kỳ thì mỗi mức giá 1 dòng; bảng kê giao hàng phiếu chọn được khoảng ngày (nhiều ngày
> thì thêm cột "Ngày mua"), xếp theo ngày rồi số phiếu, năm ở dòng "Ngày nhận" = năm của "đến ngày"; mẫu TG9 bỏ
> "Tên gọi khác" và bảng "Số tiền gửi lưu ký", in 1 liên; viết bằng chữ dùng "nghìn".
>
> **Còn hỏi lại:** chữ "BC" trên mẫu TG9 ("Thực phẩm chín phải có BC"); "ngàn" hay "nghìn".

## Đặc điểm chung của các mẫu bảng kê hàng hoá (mẫu 1, 2)

- Chỉ có **số lượng**, không có cột tiền.
- **Nhóm theo nhà cung cấp (nơi mua)**: mỗi nhóm có 1 dòng tiêu đề "Tên NCC + số điện thoại"
  (ví dụ "Tạp hoá Diễm 0949.564.649"; NCC chưa có số điện thoại thì chỉ hiện tên, ví dụ "Loan").
- Mỗi dòng hàng gồm 3 ô: **Tên hàng | Tổng số lượng theo đơn vị nhỏ | Số lượng quy đổi**.
  - Quy đổi theo quy cách: "Hảo hảo 30" bán 230 gói → "7 thùng 20 gói"; chưa đủ 1 thùng → "17 chai";
    tròn thùng → "1 thùng".
  - Đơn vị lớn không chỉ là thùng: cây (Đường cát 1 cây = 12 kg), lốc (Dầu TQ 1 lốc = 12 chai),
    cây (Giấy An an 1 cây = 5 cặp)... Khớp với mô hình quy cách hiện có (đơn vị lớn / nhỏ / số quy đổi).
  - Đơn vị nhỏ đa dạng: gói, chai, hộp, bịt, cục, phần, kg, cây, cái, đôi, dây, cặp, cuộn, chiếc, bình.
- **Hàng không bán vẫn liệt kê**, số lượng hiện "-" (ví dụ Lược nhựa, Móc nhựa, Xá xị).
  → Danh sách hàng có vẻ là toàn bộ hàng đang dùng của NCC đó (theo nơi mua mặc định), không chỉ hàng có bán.
- Thứ tự hàng trong mỗi NCC là thứ tự cố định do người dùng sắp (không theo ABC).
- Tên hàng thường kèm số quy đổi do người dùng tự đặt ("Hảo hảo 30", "Sữa tươi 48", "B.tâm (cây 60)").
- Trình bày: **A4 dọc, chia 2 cột kiểu báo** (cột trái và cột phải, mỗi cột là Tên hàng | Số lượng | Quy đổi)
  để vừa 1 trang. Tiêu đề cột phải ghi "LOẠI HÀNG" nhưng nội dung là tên hàng.
- Có một vài dòng trống ngăn cách trong danh sách.

## Mẫu 1 — PHIẾU TỔNG HỢP HÀNG HOÁ CĂN TIN

Ảnh: `docs/mau-bao-cao/01-tong-hop-hang-hoa-can-tin.jpg`

- Người dùng mô tả: "danh sách mẫu **tất cả các phiếu hàng tổng hợp**".
- Tiêu đề: `PHIẾU TỔNG HỢP HÀNG HÓA CĂN TIN`, dòng dưới `(Từ ngày: 01 - 08 / 12 / 2026)`.
- Lọc: **khoảng ngày** (từ ngày – đến ngày). Có vẻ cộng **toàn bộ đơn vị** (số lượng lớn hơn mẫu 2).
- NCC trong mẫu: Tạp hoá Diễm, Đồ nhựa Hảo, Nước ngọt Vũ Minh, Linh NPP, Loan.

## Mẫu 2 — BẢNG KÊ HÀNG HOÁ CĂN TIN (theo chi nhánh / trung tâm)

Ảnh: `docs/mau-bao-cao/02-bang-ke-hang-hoa-can-tin-don-vi.jpg`

- Người dùng mô tả: "thống kê những mặt hàng **đã bán được từ ngày nào đến ngày nào dựa theo chi nhánh và
  trung tâm**, có kèm tên nhà cung cấp và số điện thoại".
- Tiêu đề: `BẢNG KÊ HÀNG HOÁ CĂN TIN (Chi nhánh / Trung tâm)` + khoảng ngày. Trên mẫu giấy dòng ngày được sửa tay
  thành "Thứ 3 (1.12.2026)" → có khi lập cho **1 ngày** (khi từ ngày = đến ngày, hiện "Thứ 3 (01/12/2026)").
- Lọc: khoảng ngày + **1 đơn vị** (chi nhánh hoặc trung tâm).
- Bố cục giống mẫu 1. Có thêm hàng "Nước bình", "Vỏ nước bình" (NCC Vũ Minh).
- Các số khoanh đỏ trên ảnh là người dùng tự đánh dấu khi đối chiếu, không phải phần của mẫu.

## Mẫu 3 — BẢNG NIÊM YẾT GIÁ BÁN HÀNG HOÁ CĂN TIN THÁNG mm.yyyy

Ảnh: `docs/mau-bao-cao/03-bang-niem-yet-gia-trang-1.jpg`, `03-bang-niem-yet-gia-trang-2.jpg`

- Người dùng mô tả: "mẫu bảng giá niêm yết **hàng tổng hợp** gồm mặt hàng **sinh hoạt** và **thực phẩm**".
- Văn bản hành chính, **A4 dọc**, nhiều trang:
  - Góc trái: `CÔNG AN TỈNH ĐỒNG THÁP` / `TRẠI TẠM GIAM SỐ 1` (lấy từ tên đơn vị cấu hình).
  - Góc phải: `CỘNG HOÀ XÃ HỘI CHỦ NGHĨA VIỆT NAM` / `Độc lập - Tự do - Hạnh phúc` (gạch chân).
  - Dòng ngày in nghiêng: `Đồng Tháp, ngày 01 tháng 10 năm 2026`.
  - Tiêu đề: `BẢNG NIÊM YẾT GIÁ BÁN HÀNG HÓA CĂN TIN THÁNG 10.2026`.
- Bảng 4 cột: **Stt | Tên hàng | Đơn vị tính | Giá bán (đồng)**.
  - Chia nhóm đánh số La Mã: `I. Hàng phục vụ sinh hoạt` (42 mặt hàng), `II. Mặt hàng thực phẩm` (44 mặt hàng);
    Stt đánh lại từ 1 trong mỗi nhóm.
  - Đơn vị tính = **đơn vị nhỏ** (Chai, Bịch, Cục, Gói, Hộp, Kg, Phần, Con, Trứng, Ổ, Trái lớn/Trái nhỏ...).
  - Giá theo đơn vị nhỏ, định dạng `55.000`, căn phải.
  - Tên hàng ở đây là **tên đầy đủ** ("Mì Hảo hảo (Thùng 30)", "Yến nha đam (Lốc 6)", "Hộp quẹt (Phân trại)"),
    khác tên viết tắt trên mẫu 1, 2 ("Hảo hảo 30").
  - Nhóm II có cả **món nấu chín** (Canh, Thịt kho, Gà luộc, Nấu ăn sáng...) lẫn hàng đóng gói (sữa, mì, bánh...).
- Chân trang: 3 chữ ký **NGƯỜI LẬP | CHỈ HUY ĐỘI TM-HC | THỦ TRƯỞNG ĐƠN VỊ**, bên dưới để trống chỗ ký
  rồi đến cấp bậc + họ tên. Tên và chức danh người ký phải **cấu hình được** (thay người không phải sửa code).
- Giá in ra là giá **đang áp dụng tại ngày lập** (có `product_price_history` để lấy giá theo ngày nếu cần in lại tháng cũ).

## Mẫu 4 — BÁO CÁO ĐỀ XUẤT MUA HÀNG HỘ (theo trung tâm / chi nhánh, theo thời gian)

Ảnh: `docs/mau-bao-cao/04-de-xuat-mua-hang-ho-trang-1.jpg`, `04-de-xuat-mua-hang-ho-trang-2.jpg`

- Người dùng mô tả: "mẫu báo cáo hàng tổng hợp cho chi nhánh và trung tâm theo thời gian".
- Văn bản hành chính A4 dọc, nhiều trang; đầu trang giống mẫu 3 (cơ quan + quốc hiệu, có gạch ngắn dưới mỗi bên,
  dòng "Đồng Tháp, ngày 26 tháng 05 năm 2026").
- Tiêu đề: `BÁO CÁO ĐỀ XUẤT MUA HÀNG HỘ` + tên đơn vị ("Trung tâm" / "Chi nhánh", viết tay trên mẫu),
  dòng dưới `(Tổng hợp theo số lượng bán hàng phiếu tại căn tin)`, rồi `Thứ 3, ngày 26/05/2026` (có thứ trong tuần).
- Bảng 6 cột: **Stt | Tên hàng | ĐVT | Số | Giá mua | Thành tiền**.
  - **Danh sách phẳng**, không chia nhóm NCC; thứ tự giống mẫu 1, 2 (đi theo NCC: Tạp hoá → Đồ nhựa → Nước ngọt → Loan).
  - Liệt kê **toàn bộ** hàng, không bán thì Số = 0 và Thành tiền = 0 (khác mẫu 1, 2 dùng "-").
  - Số lượng **chỉ theo đơn vị nhỏ** (300 gói, không quy đổi ra thùng); ĐVT = đơn vị nhỏ.
  - "Giá mua" thực tế bằng **giá bán niêm yết** (Đường cát 25.000, Hảo hảo 6.000... khớp mẫu 3) — "mua hàng hộ"
    nghĩa là căn tin mua hộ người TGTG, nên giá mua hộ = giá trên phiếu.
  - Thành tiền = Số × Giá mua; dòng cuối **Tổng cộng** (14.462.000) + `Bằng chữ: Mười bốn triệu bốn trăm sáu mươi
    hai ngàn đồng` (mẫu dùng chữ **"ngàn"**, chức năng hiện tại viết "nghìn").
- Chân trang: **CÁN BỘ THỐNG KÊ** (trái) | **KẾ TOÁN ĐƠN VỊ** (phải), dưới là họ tên; tiếp theo **THỦ TRƯỞNG** ở giữa,
  dưới là cấp bậc + họ tên. Người ký cấu hình được.
- Sửa tay trên mẫu: ĐVT "Ngũ cốc" phải là **Bịch** (không phải Hộp) → lỗi dữ liệu, không phải mẫu.
- Lọc: khoảng ngày (mẫu là 1 ngày) + đơn vị (trung tâm hoặc chi nhánh).

## Mẫu 5 — PHIẾU BÁN HÀNG (phiếu hàng tổng hợp in cho từng đơn hàng)

Ảnh: `docs/mau-bao-cao/05-phieu-ban-hang-tong-hop.jpg`

- Người dùng mô tả: "phiếu nhập hàng tổng nhập (đơn hàng)"; chữ viết tay trên bảng: "Hàng hoá tổng hợp".
  → Đây là **mẫu in phiếu TH thật** người dùng hứa gửi ở giai đoạn 5, thay cho mẫu tạm `OrderSheet` hiện tại.
  (Thuộc màn lập phiếu, không phải báo cáo thống kê.)
- Bố cục (giấy nhỏ, khổ dọc):
  - Tiêu đề `PHIẾU BÁN HÀNG`; góc phải `Số: ......` (số phiếu). Có chữ viết tay dưới tiêu đề (có thể là "Nội bộ").
  - Dòng 1: `Người gửi: ...... quan hệ: ...... Ngày: ......`
  - Dòng 2: `Người nhận: ...... năm sinh: ......`
  - Dòng 3: `Địa chỉ: ......`
  - Bảng 4 cột: **STT | Tên mặt hàng | Số lượng | Thành Tiền**, kẻ sẵn 15 dòng.
    Không có cột đơn giá, không có nơi mua.
  - Dưới bảng: `Tổng cộng.` ; `Bằng chữ: ......`
  - 3 chữ ký: **Ký nhận hàng | Người gửi | Người ghi phiếu**.
- Không có tên đơn vị / quốc hiệu trên mẫu.

## Mẫu 6, 7, 9, 10 — BẢNG KÊ GIAO HÀNG PHIẾU (danh sách phiếu theo ngày, theo đơn vị)

Ảnh:
- Mẫu 6 — hàng tổng hợp, Trung tâm: `06-giao-hang-phieu-trung-tam-trang-1.jpg`, `...-trang-2.jpg`
- Mẫu 7 — hàng tổng hợp, Chi nhánh: `07-giao-hang-phieu-chi-nhanh.jpg`
- Mẫu 9 — thực phẩm nấu chín, Trung tâm: `09-giao-hang-phieu-tpc-trung-tam-trang-1.jpg`, `...-trang-2.jpg`
- Mẫu 10 — thực phẩm nấu chín, Chi nhánh: `10-giao-hang-phieu-tpc-chi-nhanh.jpg`

Người dùng mô tả: "bảng kê thống kê bán được từ ngày nào đến ngày nào hàng tổng hợp / thực phẩm chín của trung tâm /
chi nhánh". → **4 mẫu là 1 báo cáo** với 2 tham số: loại phiếu (TH / TPC) × loại đơn vị (Trung tâm / Chi nhánh).

- Mỗi dòng là **1 phiếu** (không phải 1 mặt hàng). Dùng để giao phiếu + quà cho người TGTG và lấy chữ ký nhận.
- Đầu trang khác mẫu 3, 4: trái `TRẠI TẠM GIAM SỐ 1` / `ĐỘI THAM MƯU-HẬU CẦN` (đậm); phải quốc hiệu, tiêu ngữ.
  Không có dòng "Đồng Tháp, ngày...".
- Tiêu đề: `BẢNG KÊ GIAO HÀNG PHIẾU (hàng hóa tổng hợp), Trung tâm` hoặc `(thực phẩm nấu chín), Chi nhánh`
  (trên mẫu in "nấu chính" là lỗi chính tả, phải là "nấu chín").
- Dòng dưới: `Ngày mua hàng: Thứ 3, ngày 03 tháng 12 năm 2026` (1 ngày, có thứ). Người dùng nói "từ ngày nào đến ngày
  nào" → cần hỏi lại có chọn khoảng ngày không.
- A4 dọc, nhiều trang, **lặp lại tiêu đề cột ở mỗi trang**, số trang ở góc dưới trái.
- **Trung tâm** (mẫu 6, 9):
  - Bảng: **Stt | Họ tên người nhận quà | Năm sinh | Khu | Số phiếu | Số tiền**; dòng **Tổng cộng** (cộng Số tiền).
  - Bảng phụ **đếm số phiếu theo khu**: Khu | Số lượng ("... phiếu") | ô trống (ký?). Danh sách khu cố định:
    A, B, C, BX, E1, E2, ... E12. Dưới: `Tổng cộng: ... phiếu`.
  - Bên phải bảng phụ: `Căn tin giao ...... Phiếu cho người phục vụ giam, giữ, bao gồm: Phiếu + Quà.`
    `Ngày nhận ... /..../2027` (năm in sẵn), `Người đại diện nhận` (chỗ ký).
  - Dưới cùng bên phải: `CÁN BỘ QUẢN GIÁO` / `PHÊ DUYỆT`.
- **Chi nhánh** (mẫu 7, 10):
  - Bảng: **Stt | Họ tên người nhận quà | Năm sinh | Số phiếu | Số tiền** (không có cột Khu); dòng Tổng cộng.
  - Dưới: `Căn tin đã giao tổng cộng: ..... Phiếu (gồm phiếu + quà)`; `CÁN BỘ CHI NHÁNH KÝ NHẬN` / `(ký, ghi rõ họ tên)`.
- Dữ liệu: phiếu COMPLETED của đơn vị trong ngày; Họ tên + năm sinh người nhận (`order_detainees`), Khu
  (`order_detainees.zone`), số phiếu, tổng tiền phiếu. Các ô "......" (số phiếu đã giao) có thể điền sẵn bằng số đếm.

## Mẫu 8 — PHIẾU GỬI QUÀ, Mẫu TG9 (in phiếu thực phẩm chín cho từng đơn hàng)

Ảnh: `docs/mau-bao-cao/08-phieu-gui-qua-tg9-thuc-pham-chin.jpg`

- Người dùng mô tả: "phiếu đặt hàng của thực phẩm chín" → **mẫu in phiếu TPC thật**, thay cho mẫu tạm hiện tại.
  Biểu mẫu nhà nước: góc phải `Mẫu TG9` / `BH theo TT số 59/2026/TT-BCA ngày 15/5/2026`.
- Chữ viết tay đầu trang: "Thực phẩm chín phải có BC" (chưa rõ "BC" là gì — cần hỏi).
- Đầu trang: trái `CÔNG AN TỈNH ĐỒNG THÁP` / `TRẠI TẠM GIAM SỐ 1` (gạch chân); giữa `PHIẾU GỬI QUÀ`, `Số phiếu: ......`.
- Phần người gửi (khớp các trường TPC đang có):
  - `Họ và tên người gửi ... Ngày sinh: ../../.... Giới tính: Nam | Nữ` (in cả 2, gạch/khoanh cái đúng hoặc chỉ in giá trị)
  - `Số CCCD/CC/Hộ chiếu ... Ngày cấp ../../.... Nơi cấp ...` (mẫu viết tay sẵn "Cục CS-QLHC" → nên là giá trị mặc định)
  - `Nơi thường trú ...`
  - `Quan hệ với (3) ... được nhận quà: ...` (quan hệ với người TGTG, rồi tên người được nhận quà)
- Phần người nhận: `Họ và tên người nhận ... Ngày sinh ... Giới tính Nam | Nữ`; `Tên gọi khác` (bị **gạch bỏ** trên mẫu
  → không dùng); `Nơi thường trú`; `Hành vi phạm tội`; `Số giam ... Buồng giam ... Khu giam ...`.
- Bảng `SỐ TIỀN GỬI LƯU KÝ | GHI BẰNG CHỮ | GHI CHÚ` bị **gạch chéo** → căn tin không dùng (in trống hoặc bỏ).
- Bảng hàng: **TT | TÊN QUÀ | SỐ LƯỢNG/TRỌNG LƯỢNG | ĐƠN GIÁ | THÀNH TIỀN | MUA Ở CĂNG TIN HOẶC GIA ĐÌNH MANG ĐẾN GỬI**,
  có hàng đánh số cột 1–6. Mẫu giấy in sẵn 5 món (Canh 50.000/phần, Cá kho 50.000/phần, Khô cá lóc chiên 50.000/phần,
  Gà luộc sả (nửa con) 75.000/phần, Chả lụa (0,5kg) 70.000/đòn), cột 6 ghi "Mua ở căng tin"; dòng **Tổng cộng**.
  → Phần mềm in các dòng hàng thực tế của phiếu, số lượng dạng "2 phần", cột 6 luôn "Mua ở căng tin".
- `Đồng Tháp, ngày 24 tháng 11 năm 2026` (ngày lập/ngày mua).
- 6 chữ ký, 2 hàng 3 cột:
  - `KT. GIÁM THỊ` / `PHÓ GIÁM THỊ` (Ký, ghi rõ họ tên, đóng dấu) — có cấp bậc + họ tên in sẵn → cấu hình được;
    `CÁN BỘ TIẾP NHẬN` (Ký, ghi rõ họ tên); `NGƯỜI GỬI` (Ký, ghi rõ họ tên hoặc điểm chỉ).
  - `CÁN BỘ QUẢN GIÁO`; `CÁN BỘ BÁN CĂNG TIN` (có họ tên in sẵn — có thể là người lập phiếu); `NGƯỜI BỊ TG/TG`
    (Ký, ghi rõ họ tên hoặc điểm chỉ).
- Chân trang: `Lưu: Hồ sơ người bị TG/TG.` và chú thích (1) Tên cơ quan cấp trên trực tiếp; (2) Tên cơ quan ban hành
  văn bản; (3) Người bị tạm giữ/người bị tạm giam; (4) Chức danh của người có thẩm quyền.
- A4 dọc, 1 phiếu / tờ (cần xác nhận số liên).

## Mẫu 11 — THỐNG KÊ HÀNG THỰC PHẨM NẤU CHÍN ĐÃ BÁN (chưa có mẫu giấy, tự thiết kế)

Người dùng yêu cầu (2026-12-27): "danh sách thống kê các mặt hàng thực phẩm chín chưa có, hãy tự tạo cho phù hợp:
thời gian từ ngày nào đến ngày nào, trung tâm hay chi nhánh, đơn giá, thành tiền, người tạo, người ký".
**Người dùng sẽ bổ sung thêm thông tin, chờ rồi mới làm.**

Đề xuất thiết kế (bám theo mẫu 4 để đồng bộ):
- Văn bản hành chính A4 dọc: đầu trang như mẫu 3, 4 (`CÔNG AN TỈNH ĐỒNG THÁP` / `TRẠI TẠM GIAM SỐ 1` + quốc hiệu),
  dòng `Đồng Tháp, ngày ... tháng ... năm ...` (ngày lập báo cáo).
- Tiêu đề: `BẢNG THỐNG KÊ HÀNG THỰC PHẨM NẤU CHÍN ĐÃ BÁN` + `Trung tâm` / `Chi nhánh` / `Toàn đơn vị`;
  dòng dưới `Từ ngày 01/12/2026 đến ngày 08/12/2026` (cùng 1 ngày thì in `Thứ 3, ngày 03/12/2026`).
- Bộ lọc: từ ngày – đến ngày; đơn vị (1 trung tâm / 1 chi nhánh / tất cả).
- Bảng: **Stt | Tên món | ĐVT | Số lượng | Đơn giá | Thành tiền**, chia nhóm theo **nơi mua (quán)** — phiếu TPC luôn
  có nơi mua — mỗi nhóm có dòng tiêu đề "Tên quán + SĐT" và dòng cộng nhóm.
  - Đơn giá = giá trên phiếu (giá lúc bán); trong kỳ đổi giá thì mỗi mức giá 1 dòng.
  - Món không bán: hiện số lượng 0 (giống mẫu 4) — có thể bật/tắt "ẩn món không bán".
- Cuối bảng: **Tổng cộng** số lượng + thành tiền; `Bằng chữ: ...`; `Tổng số phiếu: ... phiếu`.
- Chữ ký: **NGƯỜI LẬP** (tự điền họ tên người đang đăng nhập tạo báo cáo) | **KẾ TOÁN ĐƠN VỊ** | **THỦ TRƯỞNG ĐƠN VỊ**
  (chức danh + cấp bậc + họ tên lấy từ phần cấu hình người ký).
- Ghi lại ai tạo/in báo cáo, lúc nào (audit).

## Suy luận nguồn dữ liệu (cần xác nhận khi bắt đầu làm)

- Lấy từ `order_items` của phiếu **hàng tổng hợp (TH)**, trạng thái COMPLETED (bỏ phiếu đã huỷ),
  `order_date` trong khoảng ngày; mẫu 2 lọc thêm `orders.location_id`.
- Nhóm theo NCC trên dòng phiếu (snapshot nơi mua); cộng `quantity` theo đơn vị nhỏ rồi quy đổi.
- Tên/SĐT NCC lấy từ danh mục nhà cung cấp.

## Câu hỏi còn mở

1. Hàng 0 bán vẫn hiện "-": danh sách hàng lấy theo **nơi mua mặc định** của hàng hoá đúng không?
   Dòng phiếu chọn nơi mua khác nơi mặc định thì tính vào NCC trên phiếu hay NCC mặc định?
2. Thứ tự hàng trong NCC: cần thêm ô "thứ tự in" trong danh mục hàng hoá để người dùng tự sắp?
   Thứ tự các NCC cũng tự sắp?
3. Dòng hàng TH không chọn nơi mua thì xếp vào nhóm nào ("Chưa rõ nơi mua")?
4. Mẫu 1 là tổng **tất cả đơn vị** hay cũng chọn được 1 đơn vị? Mẫu 1 và mẫu 2 có khác gì ngoài tiêu đề?
5. Có cần bản tương tự cho **phiếu thực phẩm chín (TPC)** không?
6. Ngoài in, có cần xuất **Excel / PDF** không?
7. Số quy đổi nằm sẵn trong tên hàng ("Hảo hảo 30"), hay báo cáo tự ghép số quy đổi vào sau tên?
8. Tên trên bảng giá (mẫu 3, đầy đủ) khác tên trên bảng kê (mẫu 1, 2, viết tắt): cần **2 tên** cho mỗi mặt hàng
   (tên đầy đủ + tên ngắn) hay dùng chung 1 tên?
9. Món nấu chín (Canh, Gà luộc...) nằm trong nhóm "Mặt hàng thực phẩm" của bảng giá hàng tổng hợp: các món này
   thuộc phiếu **thực phẩm chín (TPC)** hay phiếu **tổng hợp (TH)**? Bảng giá có in chung cả hàng TPC không,
   hay TPC có bảng giá riêng?
10. Hàng ghi "(Phân trại)" chỉ bán ở chi nhánh: có cần bảng giá riêng theo từng đơn vị, hay chỉ ghi chú trong tên?
11. Bảng giá: ngày ghi trên văn bản và tháng ở tiêu đề do người lập chọn? Có in giá của tháng cũ (theo lịch sử giá) không?
12. Có xuất Word/Excel cho bảng giá để chỉnh sửa trước khi in không?
13. Mẫu 4: trong kỳ báo cáo nếu 1 mặt hàng **đổi giá** thì in 2 dòng (mỗi giá 1 dòng) hay 1 dòng với giá mới nhất?
    (Phiếu lưu giá lúc bán nên tổng tiền luôn đúng; chỉ cột "Giá mua" bị ảnh hưởng.)
14. Mẫu 4 có cần bản "tất cả đơn vị" không, hay luôn chọn 1 đơn vị? Chữ "ngàn" hay "nghìn" khi viết bằng chữ?
15. Mẫu 5 (phiếu bán hàng):
    - In mấy phiếu trên 1 tờ, khổ gì (A5 dọc? 2 phiếu A5 trên A4 ngang như hiện tại?).
    - Phiếu quá 15 dòng hàng thì kéo dài bảng hay sang tờ 2?
    - Cột Số lượng ghi kiểu "2 thùng 5 gói" hay "65 gói"? Có cần thêm đơn giá không?
    - Chữ viết tay dưới tiêu đề là gì ("Nội bộ"?), có in ra không? Ngày in là ngày mua?
    - (Đã có: TPC dùng mẫu TG9 — mẫu 8.)
16. Mẫu 6/7/9/10 (bảng kê giao hàng phiếu):
    - Chỉ 1 ngày mua, hay chọn được khoảng ngày?
    - **Khu**: hiện ô "Khu giam" là ô gõ tự do và **phiếu TH chưa có ô Khu**. Cần thêm Khu vào phiếu TH (ít nhất ở
      Trung tâm) và đổi thành **danh sách chọn** cố định (A, B, C, BX, E1–E12, admin sửa được)?
    - Phân biệt "Trung tâm"/"Chi nhánh" theo loại đơn vị (CENTER/BRANCH) của phiếu đúng không?
    - Sắp xếp các dòng theo gì: số phiếu, khu, hay tên người nhận?
    - Năm "/2027" ở dòng "Ngày nhận" là năm hiện tại hay để trống?
17. Mẫu 8 (TG9):
    - "Thực phẩm chín phải có BC" nghĩa là gì?
    - Nơi cấp mặc định "Cục CS-QLHC" (Cục Cảnh sát quản lý hành chính về trật tự xã hội) đúng không?
    - Bỏ "Tên gọi khác" và bảng "Số tiền gửi lưu ký" khỏi bản in, hay in trống?
    - Họ tên in sẵn ở "KT. Giám thị – Phó Giám thị" và "Cán bộ bán căng tin": cấu hình cố định hay lấy người lập phiếu?
    - In 1 hay 2 liên?

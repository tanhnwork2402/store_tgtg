package report_test

// Test tích hợp báo cáo (giai đoạn 6) qua router thật, CSDL tgtg_test_report.

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"tgtg-sales/internal/server"
	"tgtg-sales/internal/testutil"
)

var (
	env     *testutil.Env
	srvURL  string
	skipMsg string
	adminC  *testutil.Client
	fx      *fixture
)

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		env, skipMsg, err = testutil.Setup("tgtg_test_report")
		if err != nil {
			panic(err)
		}
		if env == nil {
			return m.Run()
		}
		defer env.Close()
		h, _, err := server.NewRouter(server.Deps{DB: env.DB, Config: env.Config, Version: "test"})
		if err != nil {
			panic(err)
		}
		srv := httptest.NewServer(h)
		defer srv.Close()
		srvURL = srv.URL
		return m.Run()
	}()
	os.Exit(code)
}

func admin(t *testing.T) *testutil.Client {
	t.Helper()
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	if adminC == nil {
		adminC = testutil.NewClient(t, srvURL).Login("admin", env.Config.Bootstrap.AdminPassword, "Quantri2026")
	}
	adminC.T = t
	return adminC
}

func userWithRole(t *testing.T, username, roleCode string) *testutil.Client {
	a := admin(t)
	var rid float64
	for _, r := range a.Do("GET", "/api/roles", nil).Items() {
		if r["code"] == roleCode {
			rid = r["id"].(float64)
		}
	}
	r := a.Expect(a.Do("POST", "/api/users", map[string]any{"username": username, "full_name": "Người Kiểm Thử", "role_ids": []float64{rid}}), 201, "")
	return testutil.NewClient(t, srvURL).Login(username, r.Body["temp_password"].(string), "matkhau2026")
}

type fixture struct {
	center, branch     int64
	tapHoa, quan       int64
	mi, banh, luoc, ga int64
	orderTH, orderTPC  int64
	totalTH, totalTPC  int64
}

func today() string { return time.Now().In(time.FixedZone("ICT", 7*3600)).Format("2006-01-02") }

func setup(t *testing.T) *fixture {
	a := admin(t)
	if fx != nil {
		return fx
	}
	f := &fixture{}
	f.center = a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "TT", "name": "Trung tâm", "type": "CENTER"}), 201, "").ID()
	f.branch = a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "CN", "name": "Chi nhánh", "type": "BRANCH", "parent_id": f.center}), 201, "").ID()
	f.tapHoa = a.Expect(a.Do("POST", "/api/suppliers", map[string]any{"name": "Tạp hoá Diễm", "address": "Cao Lãnh", "phone": "0949.564.649", "sort_order": 1}), 201, "").ID()
	f.quan = a.Expect(a.Do("POST", "/api/suppliers", map[string]any{"name": "Quán Bà Năm", "address": "Cao Lãnh", "phone": "0909123456", "sort_order": 2}), 201, "").ID()
	rel := int64(a.Do("GET", "/api/relationship-types", nil).Items()[0]["id"].(float64))
	cats := map[string]int64{}
	for _, c := range a.Do("GET", "/api/product-categories", nil).Items() {
		cats[c["code"].(string)] = int64(c["id"].(float64))
	}
	units := map[string]int64{}
	for _, u := range a.Do("GET", "/api/units", nil).Items() {
		units[u["display_name"].(string)] = int64(u["id"].(float64))
	}
	thung := a.Expect(a.Do("POST", "/api/units", map[string]any{"small_unit": "Gói", "large_unit": "Thùng", "conversion_rate": 30}), 201, "").ID()
	mk := func(name, cat string, unit, price, sup int64, sort int) int64 {
		return a.Expect(a.Do("POST", "/api/products", map[string]any{
			"name": name, "category_id": cats[cat], "unit_id": unit, "unit_price": price, "default_supplier_id": sup, "sort_order": sort,
		}), 201, "").ID()
	}
	f.mi = mk("Hảo hảo 30", "THUC_PHAM", thung, 6000, f.tapHoa, 2)
	f.banh = mk("Bánh quy", "THUC_PHAM", units["Gói"], 10000, f.tapHoa, 1) // không bán
	f.luoc = mk("Lược nhựa", "SINH_HOAT", units["Cái"], 5000, f.tapHoa, 3)
	f.ga = mk("Gà luộc sả", "THUC_PHAM_CHIN", units["Suất"], 75000, f.quan, 0)

	sender := map[string]any{"full_name": "Nguyễn Thị Hoa", "permanent_address": "Cao Lãnh, Đồng Tháp", "relationship_type_id": rel}
	o := a.Expect(a.Do("POST", "/api/orders", map[string]any{
		"order_type": "GENERAL", "location_id": f.center, "order_date": today(), "sender": sender,
		"detainee": map[string]any{"full_name": "Trần Văn Bình", "birth_year": 1990},
		"items":    []map[string]any{{"product_id": f.mi, "quantity": 65}, {"product_id": f.luoc, "quantity": 2}},
	}), 201, "")
	f.orderTH, f.totalTH = o.ID(), int64(o.Body["total_amount"].(float64))
	// phiếu đã huỷ: không được tính
	x := a.Expect(a.Do("POST", "/api/orders", map[string]any{
		"order_type": "GENERAL", "location_id": f.center, "order_date": today(), "sender": sender,
		"detainee": map[string]any{"full_name": "Người Huỷ", "birth_year": 1980},
		"items":    []map[string]any{{"product_id": f.mi, "quantity": 300}},
	}), 201, "")
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", x.ID()), map[string]any{"reason": "Lập nhầm"}), 200, "")

	c := a.Expect(a.Do("POST", "/api/orders", map[string]any{
		"order_type": "COOKED_FOOD", "location_id": f.branch, "order_date": today(),
		"sender": map[string]any{
			"full_name": "Lê Thị Mai", "birth_date": "1975-03-04", "gender": "FEMALE", "id_doc_type": "CCCD",
			"id_number": "087175000111", "id_issue_date": "2021-06-01", "id_issue_place": "Cục CS QLHC về TTXH",
			"permanent_address": "Sa Đéc, Đồng Tháp", "relationship_type_id": rel,
		},
		"detainee": map[string]any{
			"full_name": "Lê Văn Tư", "birth_date": "1995-01-02", "gender": "MALE", "permanent_address": "Sa Đéc",
			"offense": "Trộm cắp tài sản",
		},
		"items": []map[string]any{{"product_id": f.ga, "quantity": 2}},
	}), 201, "")
	f.orderTPC, f.totalTPC = c.ID(), int64(c.Body["total_amount"].(float64))
	fx = f
	return f
}

// docText: gom toàn bộ chữ của Doc (JSON) để kiểm tra nội dung.
func docText(r testutil.Resp) string {
	b, _ := json.Marshal(r.Body)
	return string(b)
}

func TestGoodsSummary(t *testing.T) {
	f := setup(t)
	a := admin(t)
	r := a.Expect(a.Do("GET", "/api/reports/goods-summary?from="+today()+"&to="+today(), nil), 200, "")
	s := docText(r)
	for _, want := range []string{"PHIẾU TỔNG HỢP HÀNG HÓA CĂN TIN", "Tạp hoá Diễm 0949.564.649", "Hảo hảo 30", "2 thùng 5 gói", "Bánh quy", "Lược nhựa"} {
		if !strings.Contains(s, want) {
			t.Fatalf("thiếu %q trong %s", want, s)
		}
	}
	if strings.Contains(s, "Gà luộc") || strings.Contains(s, "11 thùng") {
		t.Fatal("không được lẫn hàng TPC / phiếu đã huỷ")
	}
	// thứ tự in: Bánh quy (1) trước Hảo hảo (2) — kiểm tra trên mẫu 4 (danh sách phẳng; mẫu 1 chia 2 cột kiểu báo)
	flat := docText(a.Expect(a.Do("GET", "/api/reports/purchase-proposal", nil), 200, ""))
	if strings.Index(flat, "Bánh quy") > strings.Index(flat, "Hảo hảo 30") {
		t.Fatal("chưa sắp theo thứ tự in")
	}
	// ẩn hàng không bán: Bánh quy (không bán) biến mất, hàng đã bán vẫn còn
	hidden := docText(a.Expect(a.Do("GET", "/api/reports/goods-summary?hide_zero=1&from="+today()+"&to="+today(), nil), 200, ""))
	if strings.Contains(hidden, "Bánh quy") || !strings.Contains(hidden, "Hảo hảo 30") || !strings.Contains(hidden, "Lược nhựa") {
		t.Fatalf("ẩn hàng không bán sai: %s", hidden)
	}
	r = a.Expect(a.Do("GET", testutil.P("/api/reports/goods-summary?location_id=%d", f.branch), nil), 200, "")
	if s := docText(r); !strings.Contains(s, "BẢNG KÊ HÀNG HÓA CĂN TIN (Chi nhánh)") || strings.Contains(s, "2 thùng 5 gói") {
		t.Fatalf("lọc theo đơn vị sai: %s", s)
	}
}

func TestPriceList(t *testing.T) {
	f := setup(t)
	a := admin(t)
	a.Expect(a.Do("POST", testutil.P("/api/products/%d/price", f.luoc), map[string]any{"unit_price": 7000, "reason": "Tăng giá"}), 200, "")
	s := docText(a.Expect(a.Do("GET", "/api/reports/price-list?type=TH", nil), 200, ""))
	for _, want := range []string{"BẢNG NIÊM YẾT GIÁ BÁN HÀNG HÓA CĂN TIN THÁNG", "I. Hàng phục vụ sinh hoạt", "II. Mặt hàng thực phẩm", "7.000", "NGƯỜI LẬP"} {
		if !strings.Contains(s, want) {
			t.Fatalf("thiếu %q trong %s", want, s)
		}
	}
	if strings.Contains(s, "Gà luộc") {
		t.Fatal("bảng giá TH không có món TPC")
	}
	s = docText(a.Expect(a.Do("GET", "/api/reports/price-list?type=ALL", nil), 200, ""))
	if !strings.Contains(s, "III. Thực phẩm nấu chín") || !strings.Contains(s, "75.000") {
		t.Fatalf("bảng giá chung thiếu nhóm TPC: %s", s)
	}
}

func TestPurchaseProposalAndCooked(t *testing.T) {
	f := setup(t)
	a := admin(t)
	s := docText(a.Expect(a.Do("GET", testutil.P("/api/reports/purchase-proposal?location_id=%d", f.center), nil), 200, ""))
	// 65 gói x 6.000 + 2 x 5.000 = 400.000
	if f.totalTH != 400000 || !strings.Contains(s, "400.000") || !strings.Contains(s, "Bốn trăm nghìn đồng") || !strings.Contains(s, "Trung tâm") {
		t.Fatalf("đề xuất mua hàng hộ sai (%d): %s", f.totalTH, s)
	}
	s = docText(a.Expect(a.Do("GET", "/api/reports/cooked-stats?hide_zero=1", nil), 200, ""))
	for _, want := range []string{"BẢNG THỐNG KÊ HÀNG THỰC PHẨM NẤU CHÍN ĐÃ BÁN", "Quán Bà Năm 0909123456", "150.000", "Tổng số phiếu: 1 phiếu", "Toàn đơn vị"} {
		if !strings.Contains(s, want) {
			t.Fatalf("thiếu %q trong %s", want, s)
		}
	}
}

func TestDeliveryList(t *testing.T) {
	f := setup(t)
	a := admin(t)
	r := a.Expect(a.Do("GET", "/api/reports/delivery-list?type=TH", nil), 422, "VALIDATION_FAILED")
	if r.Field("location_id") == "" {
		t.Fatal("phải bắt chọn đơn vị")
	}
	s := docText(a.Expect(a.Do("GET", testutil.P("/api/reports/delivery-list?type=TH&location_id=%d", f.center), nil), 200, ""))
	for _, want := range []string{"BẢNG KÊ GIAO HÀNG PHIẾU (hàng hóa tổng hợp), Trung tâm", "Trần Văn Bình", "1990", "\"Khu\"", "Căn tin giao 1 Phiếu", "E12"} {
		if !strings.Contains(s, want) {
			t.Fatalf("thiếu %q trong %s", want, s)
		}
	}
	if strings.Contains(s, "Người Huỷ") {
		t.Fatal("phiếu huỷ không được lên bảng kê")
	}
	s = docText(a.Expect(a.Do("GET", testutil.P("/api/reports/delivery-list?type=TPC&location_id=%d", f.branch), nil), 200, ""))
	if !strings.Contains(s, "Lê Văn Tư") || strings.Contains(s, "\"Khu\"") || !strings.Contains(s, "Căn tin đã giao tổng cộng: 1 Phiếu") {
		t.Fatalf("bảng kê chi nhánh sai: %s", s)
	}
}

func TestExportAndPermissions(t *testing.T) {
	f := setup(t)
	a := admin(t)
	st, h, b := a.Raw("/api/reports/goods-summary?format=pdf")
	if st != 200 || h.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(b, []byte("%PDF-")) ||
		!strings.Contains(h.Get("Content-Disposition"), "filename*=UTF-8''") {
		t.Fatalf("xuất PDF lỗi: %d %v", st, h)
	}
	st, h, b = a.Raw(testutil.P("/api/reports/delivery-list?type=TH&location_id=%d&format=xlsx", f.center))
	if st != 200 || !strings.Contains(h.Get("Content-Type"), "spreadsheetml") || !bytes.HasPrefix(b, []byte("PK")) {
		t.Fatalf("xuất Excel lỗi: %d %v", st, h)
	}
	for _, id := range []int64{f.orderTH, f.orderTPC} {
		if st, _, b := a.Raw(testutil.P("/api/reports/orders/%d?format=pdf", id)); st != 200 || !bytes.HasPrefix(b, []byte("%PDF-")) {
			t.Fatalf("in phiếu %d lỗi: %d", id, st)
		}
	}
	doc := a.Expect(a.Do("GET", testutil.P("/api/reports/orders/%d", f.orderTH), nil), 200, "")
	if p := doc.Body["page"].(map[string]any); p["two_up"] != true || p["size"] != "A5" {
		t.Fatalf("phiếu TH phải là A5 2 liên: %v", p)
	}
	var n int
	env.DB.Raw(`SELECT count(*) FROM audit_logs WHERE action = 'EXPORT'`).Scan(&n)
	if n < 4 {
		t.Fatalf("xuất file phải ghi nhật ký, có %d", n)
	}

	cs := userWithRole(t, "chiensi_bc", "CHIEN_SI")
	cs.Expect(cs.Do("GET", "/api/reports/goods-summary", nil), 403, "")
	cs.Expect(cs.Do("GET", testutil.P("/api/reports/orders/%d", f.orderTH), nil), 200, "") // được xem phiếu => được in phiếu
	a.Expect(a.Do("GET", "/api/reports/khong-co", nil), 404, "REPORT_NOT_FOUND")
}

func TestConfig(t *testing.T) {
	setup(t)
	a := admin(t)
	cfg := a.Expect(a.Do("GET", "/api/reports/config", nil), 200, "").Body
	if cfg["unit"] != "TRẠI TẠM GIAM SỐ 1" {
		t.Fatalf("mặc định sai: %v", cfg)
	}
	signers := cfg["signers"].(map[string]any)
	pl := signers["price_list"].([]any)
	pl[2].(map[string]any)["name"] = "Đại tá Trần Văn C"
	cfg["place"] = ""
	out := a.Expect(a.Do("PUT", "/api/reports/config", cfg), 200, "").Body
	if out["place"] != "" || out["signers"].(map[string]any)["price_list"].([]any)[2].(map[string]any)["name"] != "Đại tá Trần Văn C" {
		t.Fatalf("lưu cấu hình sai: %v", out)
	}
	s := docText(a.Expect(a.Do("GET", "/api/reports/price-list", nil), 200, ""))
	if !strings.Contains(s, "Đại tá Trần Văn C") || strings.Contains(s, "Đồng Tháp, ngày") {
		t.Fatalf("bảng giá chưa dùng cấu hình mới: %s", s)
	}
	signers["price_list"] = pl[:1]
	r := a.Expect(a.Do("PUT", "/api/reports/config", cfg), 422, "VALIDATION_FAILED")
	if r.Field("price_list") == "" {
		t.Fatalf("sai số chỗ ký phải báo lỗi: %v", r.Body)
	}
}

func TestRevenue(t *testing.T) {
	f := setup(t)
	a := admin(t)
	now := time.Now().In(time.FixedZone("ICT", 7*3600))
	q := testutil.P("/api/reports/revenue?period=year&year=%d&detail=1", now.Year())
	s := docText(a.Expect(a.Do("GET", q, nil), 200, ""))
	total := f.totalTH + f.totalTPC
	for _, want := range []string{
		testutil.P("BÁO CÁO DOANH THU BÁN HÀNG CĂN TIN"), testutil.P("NĂM %d", now.Year()),
		"Tổng số phiếu: 2 phiếu", "Phiếu đã huỷ trong kỳ: 1 phiếu", "Cộng quý", "Trung tâm", "Chi nhánh",
		"Thực phẩm nấu chín", "Hảo hảo 30", "DOANH THU THEO LOẠI HÀNG",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("thiếu %q trong %s", want, s)
		}
	}
	if !strings.Contains(s, "\"num\":"+testutil.P("%d", total)) {
		t.Fatalf("tổng doanh thu phải là %d: %s", total, s)
	}
	// 1 đơn vị, chỉ TPC: không có bảng theo đơn vị
	s = docText(a.Expect(a.Do("GET", testutil.P("/api/reports/revenue?period=month&type=TPC&location_id=%d", f.branch), nil), 200, ""))
	if strings.Contains(s, "THEO CHI NHÁNH") || !strings.Contains(s, "Tổng số phiếu: 1 phiếu") || !strings.Contains(s, "150.000") {
		t.Fatalf("lọc đơn vị / loại sai: %s", s)
	}
	a.Expect(a.Do("GET", "/api/reports/revenue?period=week", nil), 422, "VALIDATION_FAILED")
	if st, _, b := a.Raw(q + "&format=xlsx"); st != 200 || !bytes.HasPrefix(b, []byte("PK")) {
		t.Fatalf("xuất Excel doanh thu lỗi: %d", st)
	}
}

func TestDashboard(t *testing.T) {
	f := setup(t)
	a := admin(t)
	r := a.Expect(a.Do("GET", "/api/dashboard?from="+today()+"&to="+today(), nil), 200, "").Body
	tot := r["totals"].(map[string]any)
	if int64(tot["revenue"].(float64)) != f.totalTH+f.totalTPC || tot["orders"].(float64) != 2 || tot["cancelled"].(float64) != 1 ||
		tot["detainees"].(float64) != 2 {
		t.Fatalf("tổng sai: %v", tot)
	}
	top := r["top_by_qty"].([]any)[0].(map[string]any)
	if top["name"] != "Hảo hảo 30" || top["qty_text"] != "2 thùng 5 gói" {
		t.Fatalf("bán chạy sai: %v", top)
	}
	if u := r["unsold"].(map[string]any); u["count"].(float64) != 1 || u["names"].([]any)[0] != "Bánh quy" {
		t.Fatalf("hàng không bán sai: %v", u)
	}
	if len(r["trend"].([]any)) != 1 || len(r["weekdays"].([]any)) != 7 || len(r["locations"].([]any)) != 2 {
		t.Fatalf("xu hướng / đơn vị sai: %v", r)
	}
	cs := userWithRole(t, "chiensi_db", "CHIEN_SI")
	cs.Expect(cs.Do("GET", "/api/dashboard", nil), 403, "")
}

// Phiếu TPC chỉ biết năm sinh / năm cấp giấy tờ: phiếu in hiện năm; có ngày đầy đủ thì hiện dd/mm/yyyy.
// Đặt cuối file và huỷ phiếu sau khi kiểm tra để không ảnh hưởng số liệu các báo cáo khác.
func TestCookedTicketYearOnly(t *testing.T) {
	f := setup(t)
	a := admin(t)
	full := docText(a.Expect(a.Do("GET", testutil.P("/api/reports/orders/%d", f.orderTPC), nil), 200, ""))
	if !strings.Contains(full, "01/06/2021") || !strings.Contains(full, "04/03/1975") {
		t.Fatalf("phiếu TPC phải in ngày cấp, ngày sinh đầy đủ: %s", full)
	}
	rel := int64(a.Do("GET", "/api/relationship-types", nil).Items()[0]["id"].(float64))
	o := a.Expect(a.Do("POST", "/api/orders", map[string]any{
		"order_type": "COOKED_FOOD", "location_id": f.branch, "order_date": today(),
		"sender": map[string]any{
			"full_name": "Phạm Thị Năm", "birth_year": 1968, "gender": "FEMALE", "id_doc_type": "CCCD",
			"id_number": "087168000222", "id_issue_year": 2019, "id_issue_place": "Cục CS QLHC về TTXH",
			"permanent_address": "Lai Vung, Đồng Tháp", "relationship_type_id": rel,
		},
		"detainee": map[string]any{"full_name": "Phạm Văn Sáu", "birth_year": 1990, "gender": "MALE", "permanent_address": "Lai Vung"},
		"items":    []map[string]any{{"product_id": f.ga, "quantity": 1}},
	}), 201, "")
	snd := o.Body["sender"].(map[string]any)
	if snd["id_issue_year"] != float64(2019) || snd["id_issue_date"] != nil || snd["birth_year"] != float64(1968) {
		t.Fatalf("lưu sai năm cấp / năm sinh: %v", snd)
	}
	doc := docText(a.Expect(a.Do("GET", testutil.P("/api/reports/orders/%d", o.ID()), nil), 200, ""))
	for _, want := range []string{`"2019"`, `"1968"`, `"1990"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("phiếu in thiếu %s: %s", want, doc)
		}
	}
	if st, _, b := a.Raw(testutil.P("/api/reports/orders/%d?format=pdf", o.ID())); st != 200 || !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatalf("in PDF phiếu chỉ có năm lỗi: %d", st)
	}
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", o.ID()), map[string]any{"reason": "Phiếu kiểm thử"}), 200, "")
}

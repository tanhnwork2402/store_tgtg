package order_test

// Test tích hợp phiếu bán hàng (giai đoạn 5) qua router thật, CSDL tgtg_test_order.

import (
	"fmt"
	"net/http/httptest"
	"os"
	"sync"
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
		env, skipMsg, err = testutil.Setup("tgtg_test_order")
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

// fixture: danh mục dùng chung cho các test (tạo 1 lần).
type fixture struct {
	loc, loc2          int64
	sup                int64
	rel                int64
	mi, xaphong, comga int64 // hàng: mì (thùng 30 gói, 4.500đ/gói), xà phòng (15.000đ), cơm gà (TPC, 35.000đ)
}

func setup(t *testing.T) *fixture {
	a := admin(t)
	if fx != nil {
		return fx
	}
	f := &fixture{}
	f.loc = a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "PC11A", "name": "Trại tạm giam số 1", "type": "CENTER"}), 201, "").ID()
	f.loc2 = a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "PC11A-CN", "name": "Chi nhánh", "type": "BRANCH", "parent_id": f.loc}), 201, "").ID()
	f.sup = a.Expect(a.Do("POST", "/api/suppliers", map[string]any{"name": "Quán Bà Năm", "address": "Cao Lãnh", "phone": "0909123456"}), 201, "").ID()
	f.rel = int64(a.Do("GET", "/api/relationship-types", nil).Items()[0]["id"].(float64))
	cats := map[string]int64{}
	for _, c := range a.Do("GET", "/api/product-categories", nil).Items() {
		cats[c["code"].(string)] = int64(c["id"].(float64))
	}
	units := map[string]int64{}
	for _, u := range a.Do("GET", "/api/units", nil).Items() {
		units[u["display_name"].(string)] = int64(u["id"].(float64))
	}
	thung := a.Expect(a.Do("POST", "/api/units", map[string]any{"small_unit": "Gói", "large_unit": "Thùng", "conversion_rate": 30}), 201, "").ID()
	mk := func(name, cat string, unit, price int64, sup any) int64 {
		return a.Expect(a.Do("POST", "/api/products", map[string]any{
			"name": name, "category_id": cats[cat], "unit_id": unit, "unit_price": price, "default_supplier_id": sup,
		}), 201, "").ID()
	}
	f.mi = mk("Mì tôm Hảo Hảo", "THUC_PHAM", thung, 4500, nil)
	f.xaphong = mk("Xà phòng Lifebuoy", "SINH_HOAT", units["Cái"], 15000, nil)
	f.comga = mk("Cơm gà", "THUC_PHAM_CHIN", units["Suất"], 35000, f.sup)
	fx = f
	return f
}

func today() string { return time.Now().In(time.FixedZone("ICT", 7*3600)).Format("2006-01-02") }

func generalOrder(f *fixture, loc int64, items ...map[string]any) map[string]any {
	return map[string]any{
		"order_type": "GENERAL", "location_id": loc, "order_date": today(),
		"sender":   map[string]any{"full_name": "Nguyễn Thị Hoa", "permanent_address": "Cao Lãnh, Đồng Tháp", "relationship_type_id": f.rel},
		"detainee": map[string]any{"full_name": "Trần Văn Bình", "birth_year": 1990},
		"items":    items,
	}
}

func item(product int64, qty int) map[string]any {
	return map[string]any{"product_id": product, "quantity": qty}
}

func items(r testutil.Resp) []map[string]any {
	arr := r.Body["items"].([]any)
	out := make([]map[string]any, len(arr))
	for i, x := range arr {
		out[i] = x.(map[string]any)
	}
	return out
}

func num(v any) int64 { return int64(v.(float64)) }

func TestCreate_NumberingAndTotals(t *testing.T) {
	f := setup(t)
	a := admin(t)
	year := today()[:4]

	o := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, f.loc, item(f.mi, 65), item(f.xaphong, 2))), 201, "")
	if o.Body["order_no"] != "TH-PC11A-"+year+"-000001" {
		t.Fatalf("số phiếu sai: %v", o.Body["order_no"])
	}
	// 65 gói x 4.500 + 2 x 15.000 = 322.500
	if num(o.Body["total_amount"]) != 322500 || num(o.Body["total_quantity"]) != 67 || o.Body["editable"] != true {
		t.Fatalf("tổng sai: %v", o.Body)
	}
	if it := items(o)[0]; it["product_name"] != "Mì tôm Hảo Hảo" || it["large_unit_name"] != "Thùng" || num(it["conversion_rate"]) != 30 ||
		num(it["line_amount"]) != 292500 {
		t.Fatalf("dòng hàng chưa chụp đủ: %v", it)
	}

	// Lỗi dữ liệu => không tốn số phiếu.
	bad := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, f.loc, item(f.comga, 1))), 422, "VALIDATION_FAILED")
	if bad.Field("items.0.product_id") == "" {
		t.Fatalf("hàng TPC trên phiếu TH phải báo lỗi: %v", bad.Body)
	}
	o2 := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, f.loc, item(f.xaphong, 1))), 201, "")
	if o2.Body["order_no"] != "TH-PC11A-"+year+"-000002" {
		t.Fatalf("số phiếu phải liên tục: %v", o2.Body["order_no"])
	}
	// Bộ đếm riêng theo đơn vị.
	o3 := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, f.loc2, item(f.xaphong, 1))), 201, "")
	if o3.Body["order_no"] != "TH-PC11A-CN-"+year+"-000001" {
		t.Fatalf("đơn vị khác đếm riêng: %v", o3.Body["order_no"])
	}
}

func TestCreate_ConcurrentNumbers(t *testing.T) {
	f := setup(t)
	a := admin(t)
	const n = 12
	var wg sync.WaitGroup
	nos := make([]string, n)
	codes := make([]int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := a.Do("POST", "/api/orders", generalOrder(f, f.loc2, item(f.mi, 1)))
			codes[i] = r.Status
			nos[i], _ = r.Body["order_no"].(string)
		}(i)
	}
	wg.Wait()
	seen := map[string]bool{}
	for i := range nos {
		if codes[i] != 201 || seen[nos[i]] {
			t.Fatalf("lập phiếu đồng thời bị lỗi / trùng số: %v %v", codes, nos)
		}
		seen[nos[i]] = true
	}
}

func TestCookedFood(t *testing.T) {
	f := setup(t)
	a := admin(t)
	body := map[string]any{
		"order_type": "COOKED_FOOD", "location_id": f.loc, "order_date": today(),
		"sender": map[string]any{
			"full_name": "Lê Thị Mai", "birth_date": "1975-03-04", "gender": "FEMALE", "id_doc_type": "CCCD",
			"id_number": "087175000111", "id_issue_date": "2021-06-01", "id_issue_place": "Cục CS QLHC về TTXH",
			"permanent_address": "Sa Đéc, Đồng Tháp", "relationship_type_id": f.rel,
		},
		"detainee": map[string]any{
			"full_name": "Lê Văn Tư", "birth_date": "1995-01-02", "gender": "MALE", "permanent_address": "Sa Đéc",
			"detention_no": "G-0123", "cell_no": "B3", "zone": "Khu A", "offense": "Trộm cắp tài sản",
		},
		"items": []map[string]any{item(f.comga, 2)},
	}
	o := a.Expect(a.Do("POST", "/api/orders", body), 201, "")
	if no := o.Body["order_no"].(string); no[:10] != "TPC-PC11A-" {
		t.Fatalf("số phiếu TPC sai: %s", no)
	}
	it := items(o)[0]
	if it["supplier_name"] != "Quán Bà Năm" || num(it["line_amount"]) != 70000 {
		t.Fatalf("nơi mua mặc định / thành tiền sai: %v", it)
	}
	if s := o.Body["sender"].(map[string]any); s["id_number"] != "087175000111" || num(s["birth_year"]) != 1975 {
		t.Fatalf("người gửi sai: %v", s)
	}
	// Tìm theo số CCCD, số giam, tên không dấu.
	for _, q := range []string{"087175000111", "g-0123", "le van tu"} {
		r := a.Expect(a.Do("GET", "/api/orders?q="+urlq(q), nil), 200, "")
		if len(r.Items()) != 1 {
			t.Fatalf("tìm %q phải ra 1 phiếu, có %d", q, len(r.Items()))
		}
	}
}

func urlq(s string) string {
	out := ""
	for _, c := range s {
		if c == ' ' {
			out += "%20"
		} else {
			out += string(c)
		}
	}
	return out
}

func TestUpdate_SnapshotVersionDeadline(t *testing.T) {
	f := setup(t)
	a := admin(t)
	o := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, f.loc, item(f.xaphong, 2), item(f.mi, 10))), 201, "")
	id := o.ID()
	lines := items(o)

	// Đổi giá xà phòng: phiếu cũ không đổi.
	a.Expect(a.Do("POST", testutil.P("/api/products/%d/price", f.xaphong), map[string]any{"unit_price": 20000, "reason": "Tăng giá"}), 200, "")
	got := a.Expect(a.Do("GET", testutil.P("/api/orders/%d", id), nil), 200, "")
	if num(items(got)[0]["unit_price"]) != 15000 {
		t.Fatalf("đổi giá hàng làm thay đổi phiếu cũ: %v", items(got)[0])
	}

	// Sửa: giữ dòng xà phòng (giá cũ 15.000, số lượng 3), bỏ dòng mì, thêm dòng xà phòng mới (giá mới 20.000).
	upd := generalOrder(f, f.loc,
		map[string]any{"id": lines[0]["id"], "product_id": f.xaphong, "quantity": 3},
		item(f.xaphong, 1))
	upd["version"] = 1
	upd["reason"] = "Người nhà mua thêm"
	u := a.Expect(a.Do("PUT", testutil.P("/api/orders/%d", id), upd), 200, "")
	ls := items(u)
	if len(ls) != 2 || num(ls[0]["unit_price"]) != 15000 || num(ls[0]["quantity"]) != 3 || num(ls[1]["unit_price"]) != 20000 ||
		num(u.Body["total_amount"]) != 65000 || num(u.Body["version"]) != 2 || num(ls[1]["line_no"]) != 2 {
		t.Fatalf("sửa phiếu sai: %v", u.Body)
	}
	if u.Body["order_no"] != o.Body["order_no"] {
		t.Fatal("sửa phiếu không được đổi số phiếu")
	}

	// Khoá lạc quan: gửi version cũ => 409.
	a.Expect(a.Do("PUT", testutil.P("/api/orders/%d", id), upd), 409, "ORDER_VERSION_CONFLICT")

	// Lịch sử phiên bản.
	rv := a.Expect(a.Do("GET", testutil.P("/api/orders/%d/revisions", id), nil), 200, "").Items()
	if len(rv) != 2 || rv[0]["action"] != "CREATE" || rv[1]["action"] != "UPDATE" || rv[1]["reason"] != "Người nhà mua thêm" {
		t.Fatalf("lịch sử phiên bản sai: %v", rv)
	}
	if snap := rv[0]["snapshot"].(map[string]any); num(snap["total_amount"]) != 75000 {
		t.Fatalf("bản chụp phiên bản đầu sai: %v", snap["total_amount"])
	}

	// Quá hạn sửa (giả lập: lùi editable_until bằng tài khoản owner).
	if _, err := env.Owner.Exec(`UPDATE orders SET editable_until = now() - interval '1 minute' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	upd["version"] = 2
	a.Expect(a.Do("PUT", testutil.P("/api/orders/%d", id), upd), 409, "ORDER_NOT_EDITABLE")
	if got := a.Do("GET", testutil.P("/api/orders/%d", id), nil); got.Body["editable"] != false {
		t.Fatal("phiếu quá hạn phải editable = false")
	}
	// Trigger DB chặn sửa nội dung khi quá hạn (lớp bảo vệ thứ 2).
	if _, err := env.Owner.Exec(`UPDATE orders SET version = version + 1 WHERE id = $1`, id); err == nil {
		t.Fatal("trigger phải chặn sửa phiếu quá hạn")
	}
	// Không xoá cứng được phiếu.
	if _, err := env.Owner.Exec(`DELETE FROM orders WHERE id = $1`, id); err == nil {
		t.Fatal("trigger phải chặn DELETE phiếu")
	}

	// Quá hạn vẫn huỷ được (kèm lý do).
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", id), map[string]any{"reason": ""}), 422, "VALIDATION_FAILED")
	c := a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", id), map[string]any{"reason": "Nhập nhầm người nhận"}), 200, "")
	if c.Body["status"] != "CANCELLED" || c.Body["cancel_reason"] != "Nhập nhầm người nhận" {
		t.Fatalf("huỷ phiếu sai: %v", c.Body)
	}
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", id), map[string]any{"reason": "lần 2"}), 409, "ORDER_CANCELLED")

	// In: tăng số lần in.
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/print", id), nil), 204, "")
	if got := a.Do("GET", testutil.P("/api/orders/%d", id), nil); num(got.Body["printed_count"]) != 1 {
		t.Fatalf("chưa ghi nhận lần in: %v", got.Body["printed_count"])
	}
}

func TestList_SumExcludesCancelled(t *testing.T) {
	f := setup(t)
	a := admin(t)
	loc := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "TONG", "name": "Đơn vị tính tổng", "type": "CENTER"}), 201, "").ID()
	a.Expect(a.Do("POST", "/api/orders", generalOrder(f, loc, item(f.mi, 2))), 201, "")
	x := a.Expect(a.Do("POST", "/api/orders", generalOrder(f, loc, item(f.mi, 100))), 201, "")
	a.Expect(a.Do("POST", testutil.P("/api/orders/%d/cancel", x.ID()), map[string]any{"reason": "thử"}), 200, "")
	r := a.Expect(a.Do("GET", fmt.Sprintf("/api/orders?location_id=%d", loc), nil), 200, "")
	if num(r.Body["total"]) != 2 || num(r.Body["sum_amount"]) != 9000 {
		t.Fatalf("tổng tiền phải bỏ phiếu huỷ: %v %v", r.Body["total"], r.Body["sum_amount"])
	}
	r = a.Expect(a.Do("GET", fmt.Sprintf("/api/orders?location_id=%d&status=CANCELLED", loc), nil), 200, "")
	if num(r.Body["total"]) != 1 {
		t.Fatalf("lọc phiếu huỷ sai: %v", r.Body["total"])
	}
}

func TestPermissions(t *testing.T) {
	f := setup(t)
	cs := userWithRole(t, "chiensi_phieu", "CHIEN_SI")
	cb := userWithRole(t, "canbo_phieu", "CAN_BO")

	// Chiến sĩ: lập + xem được; không sửa, không huỷ.
	o := cs.Expect(cs.Do("POST", "/api/orders", generalOrder(f, f.loc, item(f.mi, 1))), 201, "")
	cs.Expect(cs.Do("GET", testutil.P("/api/orders/%d", o.ID()), nil), 200, "")
	cs.Expect(cs.Do("GET", "/api/orders", nil), 200, "")
	upd := generalOrder(f, f.loc, item(f.mi, 2))
	upd["version"] = 1
	cs.Expect(cs.Do("PUT", testutil.P("/api/orders/%d", o.ID()), upd), 403, "PERMISSION_DENIED")
	cs.Expect(cs.Do("POST", testutil.P("/api/orders/%d/cancel", o.ID()), map[string]any{"reason": "x"}), 403, "PERMISSION_DENIED")

	// Cán bộ: sửa được phiếu do người khác lập trong ngày.
	u := cb.Expect(cb.Do("PUT", testutil.P("/api/orders/%d", o.ID()), upd), 200, "")
	if num(u.Body["total_amount"]) != 9000 || u.Body["updated_by_name"] != "Người Kiểm Thử" {
		t.Fatalf("cán bộ sửa phiếu sai: %v", u.Body)
	}
	// Chỉ phiếu của tôi.
	if r := cs.Do("GET", "/api/orders?mine=1", nil); num(r.Body["total"]) != 1 {
		t.Fatalf("lọc phiếu của tôi sai: %v", r.Body["total"])
	}
}

package catalog_test

// Test tích hợp danh mục (giai đoạn 4) qua router thật, CSDL tgtg_test_catalog.

import (
	"net/http/httptest"
	"os"
	"testing"

	"tgtg-sales/internal/server"
	"tgtg-sales/internal/testutil"
)

var (
	env     *testutil.Env
	srvURL  string
	skipMsg string
	adminC  *testutil.Client
)

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		env, skipMsg, err = testutil.Setup("tgtg_test_catalog")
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

// userWithRole: admin tạo tài khoản với vai trò code, trả về client đã đăng nhập.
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

func categoryID(t *testing.T, code string) int64 {
	for _, c := range admin(t).Do("GET", "/api/product-categories", nil).Items() {
		if c["code"] == code {
			return int64(c["id"].(float64))
		}
	}
	t.Fatalf("không có loại hàng %s", code)
	return 0
}

func TestLocations(t *testing.T) {
	a := admin(t)
	// Mã nhập tự do (giữ nguyên như người dùng gõ, chỉ bỏ khoảng trắng thừa).
	tt := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "  Trại  1 ", "name": "Trung tâm 1", "type": "CENTER"}), 201, "")
	if tt.Body["code"] != "Trại 1" {
		t.Fatalf("mã phải giữ nguyên, chỉ bỏ khoảng trắng thừa: %v", tt.Body)
	}
	cn := a.Expect(a.Do("POST", "/api/locations", map[string]any{
		"code": "CN01", "name": "Chi nhánh 1", "type": "BRANCH", "parent_id": tt.ID(), "phone": "0277 3851 234",
	}), 201, "")
	// Trùng mã (không phân biệt hoa thường) => lỗi ngay tại ô mã.
	dup := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "cn01", "name": "Trùng", "type": "BRANCH"}), 422, "VALIDATION_FAILED")
	if dup.Field("code") == "" {
		t.Fatalf("thiếu lỗi trùng mã: %v", dup.Body)
	}
	a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": " ", "name": "", "type": "X"}), 422, "VALIDATION_FAILED")
	a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "123456789012345678901", "name": "Dài", "type": "CENTER"}), 422, "VALIDATION_FAILED")
	// Vòng lặp trong cây: trung tâm không được làm con của chi nhánh thuộc chính nó.
	r := a.Expect(a.Do("PUT", testutil.P("/api/locations/%d", tt.ID()), map[string]any{
		"code": "Trại 1", "name": "Trung tâm 1", "type": "CENTER", "parent_id": cn.ID(),
	}), 422, "VALIDATION_FAILED")
	if r.Field("parent_id") == "" {
		t.Fatalf("thiếu lỗi parent_id: %v", r.Body)
	}
	// Còn đơn vị con => không xoá được.
	a.Expect(a.Do("POST", testutil.P("/api/locations/%d/delete", tt.ID()), map[string]any{"reason": "thử"}), 409, "LOCATION_HAS_CHILDREN")

	// Gán người dùng vào chi nhánh => chi nhánh không xoá được.
	u := a.Expect(a.Do("POST", "/api/users", map[string]any{
		"username": "nv_cn01", "full_name": "Nhân Viên", "role_ids": []int{}, "location_id": cn.ID(),
	}), 422, "VALIDATION_FAILED") // chưa chọn vai trò
	_ = u
	var rid float64
	for _, x := range a.Do("GET", "/api/roles", nil).Items() {
		if x["code"] == "CHIEN_SI" {
			rid = x["id"].(float64)
		}
	}
	nu := a.Expect(a.Do("POST", "/api/users", map[string]any{
		"username": "nv_cn01", "full_name": "Nhân Viên", "role_ids": []float64{rid}, "location_id": cn.ID(),
	}), 201, "")
	if nu.Body["user"].(map[string]any)["location_id"].(float64) != float64(cn.ID()) {
		t.Fatalf("chưa gán đơn vị: %v", nu.Body)
	}
	a.Expect(a.Do("POST", testutil.P("/api/locations/%d/delete", cn.ID()), map[string]any{"reason": "thử"}), 409, "LOCATION_HAS_USERS")

	// Ẩn => không có trong danh sách ?active=1 nhưng vẫn ở danh sách quản lý.
	a.Expect(a.Do("POST", testutil.P("/api/locations/%d/active", cn.ID()), map[string]any{"is_active": false}), 204, "")
	if n := len(a.Do("GET", "/api/locations?active=1", nil).Items()); n != 1 {
		t.Fatalf("?active=1 phải còn 1 địa điểm, có %d", n)
	}
	if n := len(a.Do("GET", "/api/locations", nil).Items()); n != 2 {
		t.Fatalf("danh sách quản lý phải có 2, có %d", n)
	}
	// Mã có gạch ngang, chi nhánh trùng tiền tố với trung tâm (VD thực tế: PC11A / PC11A-CN).
	pc := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "PC11A", "name": "Trại tạm giam số 1", "type": "CENTER"}), 201, "")
	pcn := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "PC11A-CN", "name": "Chi nhánh", "type": "BRANCH", "parent_id": pc.ID()}), 201, "")
	// Xoá rồi tạo lại đúng mã đó => được (chỉ tính trùng với đơn vị chưa xoá).
	a.Expect(a.Do("POST", testutil.P("/api/locations/%d/delete", pcn.ID()), map[string]any{"reason": "nhập nhầm"}), 204, "")
	a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "pc11a-cn", "name": "Chi nhánh", "type": "BRANCH", "parent_id": pc.ID()}), 201, "")
	// Mã sửa được; sửa trùng mã đơn vị khác => lỗi tại ô mã; DB cũng chặn trùng không phân biệt hoa thường.
	edit := func(code string) testutil.Resp {
		return a.Do("PUT", testutil.P("/api/locations/%d", cn.ID()), map[string]any{
			"code": code, "name": "Chi nhánh 1", "type": "BRANCH", "parent_id": tt.ID(),
		})
	}
	if r := a.Expect(edit("Phân trại Cao Lãnh"), 200, ""); r.Body["code"] != "Phân trại Cao Lãnh" {
		t.Fatalf("chưa đổi được mã: %v", r.Body)
	}
	a.Expect(edit("TRẠI 1"), 422, "VALIDATION_FAILED")
	if _, err := env.Owner.Exec(`UPDATE locations SET code = 'trại 1' WHERE id = $1`, cn.ID()); err == nil {
		t.Fatal("unique index phải chặn mã trùng không phân biệt hoa thường")
	}
}

func TestUnitsAndCategories(t *testing.T) {
	a := admin(t)
	u := a.Expect(a.Do("POST", "/api/units", map[string]any{"small_unit": "Gói", "large_unit": "Thùng", "conversion_rate": 30}), 201, "")
	if u.Body["display_name"] != "Thùng 30 gói" {
		t.Fatalf("tên hiển thị sai: %v", u.Body)
	}
	a.Expect(a.Do("POST", "/api/units", map[string]any{"small_unit": "gói", "large_unit": "thùng", "conversion_rate": 30}), 409, "UNIT_DUPLICATE")
	a.Expect(a.Do("POST", "/api/units", map[string]any{"small_unit": "Gói", "large_unit": "Thùng", "conversion_rate": 1}), 422, "VALIDATION_FAILED")

	// Nhóm hàng con của "Mặt hàng thực phẩm": mã tự sinh, kế thừa loại phiếu.
	c := a.Expect(a.Do("POST", "/api/product-categories", map[string]any{
		"parent_id": categoryID(t, "THUC_PHAM"), "name": "Bánh kẹo", "order_type": "COOKED_FOOD",
	}), 201, "")
	if c.Body["code"] != "BANH_KEO" || c.Body["order_type"] != "GENERAL" {
		t.Fatalf("nhóm con sai: %v", c.Body)
	}
	// Nhóm mặc định được bảo vệ.
	a.Expect(a.Do("POST", testutil.P("/api/product-categories/%d/delete", categoryID(t, "SINH_HOAT")), map[string]any{"reason": "x"}), 409, "PROTECTED_RECORD")
	a.Expect(a.Do("POST", testutil.P("/api/product-categories/%d/active", categoryID(t, "THUC_PHAM_CHIN")), map[string]any{"is_active": false}), 409, "PROTECTED_RECORD")
	a.Expect(a.Do("POST", testutil.P("/api/product-categories/%d/delete", categoryID(t, "THUC_PHAM")), map[string]any{"reason": "x"}), 409, "PROTECTED_RECORD")

	// Hàng chỉ gắn vào nhóm lá: TONG_HOP có nhóm con => từ chối.
	r := a.Expect(a.Do("POST", "/api/products", map[string]any{
		"name": "Mì tôm", "category_id": categoryID(t, "TONG_HOP"), "unit_id": u.ID(),
	}), 422, "VALIDATION_FAILED")
	if r.Field("category_id") == "" {
		t.Fatalf("thiếu lỗi category_id: %v", r.Body)
	}
	p := a.Expect(a.Do("POST", "/api/products", map[string]any{
		"name": "Bánh quy", "category_id": c.ID(), "unit_id": u.ID(), "unit_price": 5000,
	}), 201, "")
	// Nhóm đang có hàng => không thêm nhóm con được; đơn vị đang dùng => không đổi tỷ lệ, không xoá.
	a.Expect(a.Do("POST", "/api/product-categories", map[string]any{"parent_id": c.ID(), "name": "Con"}), 422, "VALIDATION_FAILED")
	a.Expect(a.Do("PUT", testutil.P("/api/units/%d", u.ID()), map[string]any{"small_unit": "Gói", "large_unit": "Thùng", "conversion_rate": 24}), 409, "UNIT_IN_USE")
	a.Expect(a.Do("PUT", testutil.P("/api/units/%d", u.ID()), map[string]any{"small_unit": "Gói", "large_unit": "Két", "conversion_rate": 30}), 200, "")
	a.Expect(a.Do("POST", testutil.P("/api/units/%d/delete", u.ID()), map[string]any{"reason": "x"}), 409, "UNIT_IN_USE")
	a.Expect(a.Do("POST", testutil.P("/api/product-categories/%d/delete", c.ID()), map[string]any{"reason": "x"}), 409, "CATEGORY_IN_USE")
	// Xoá hàng rồi thì xoá được nhóm và quy cách.
	a.Expect(a.Do("POST", testutil.P("/api/products/%d/delete", p.ID()), map[string]any{"reason": "Ngừng bán"}), 204, "")
	a.Expect(a.Do("POST", testutil.P("/api/units/%d/delete", u.ID()), map[string]any{"reason": "x"}), 204, "")
	a.Expect(a.Do("POST", testutil.P("/api/product-categories/%d/delete", c.ID()), map[string]any{"reason": "x"}), 204, "")
}

func TestProducts_PriceAndPermissions(t *testing.T) {
	a := admin(t)
	// Tên, địa chỉ, điện thoại đều bắt buộc.
	bad := a.Expect(a.Do("POST", "/api/suppliers", map[string]any{"name": "Tạp hoá Minh Anh"}), 422, "VALIDATION_FAILED")
	if bad.Field("address") == "" || bad.Field("phone") == "" {
		t.Fatalf("thiếu lỗi địa chỉ / điện thoại: %v", bad)
	}
	sup := a.Expect(a.Do("POST", "/api/suppliers", map[string]any{"name": "Tạp hoá Minh Anh", "address": "Cao Lãnh", "phone": "0909123456"}), 201, "")
	var unitID float64
	for _, u := range a.Do("GET", "/api/units?active=1", nil).Items() {
		if u["display_name"] == "Suất" {
			unitID = u["id"].(float64)
		}
	}
	p := a.Expect(a.Do("POST", "/api/products", map[string]any{
		"name": "  Cơm   gà xối mỡ ", "category_id": categoryID(t, "THUC_PHAM_CHIN"), "unit_id": unitID,
		"unit_price": 35000, "default_supplier_id": sup.ID(),
	}), 201, "")
	if p.Body["name"] != "Cơm gà xối mỡ" || p.Body["order_type"] != "COOKED_FOOD" || p.Body["supplier_name"] != "Tạp hoá Minh Anh" {
		t.Fatalf("hàng hoá sai: %v", p.Body)
	}
	if code, _ := p.Body["code"].(string); len(code) != 7 || code[:2] != "SP" {
		t.Fatalf("mã tự sinh phải dạng SP00001: %v", p.Body["code"])
	}
	id := p.ID()

	// Nhà cung cấp đang là nơi mua mặc định => không xoá được.
	a.Expect(a.Do("POST", testutil.P("/api/suppliers/%d/delete", sup.ID()), map[string]any{"reason": "x"}), 409, "SUPPLIER_IN_USE")

	// Tìm không dấu
	found := a.Do("GET", "/api/products?q=com%20ga", nil).Items()
	if len(found) != 1 || found[0]["id"].(float64) != float64(id) {
		t.Fatalf("tìm không dấu không ra: %v", found)
	}
	// Tìm theo chữ cái đầu mỗi từ: "cgxm" / "CGXM" => "Cơm gà xối mỡ"; số giữ nguyên.
	nrc := a.Expect(a.Do("POST", "/api/products", map[string]any{
		"name": "Nước rửa chén Sunlight (Chai 750)", "category_id": categoryID(t, "THUC_PHAM_CHIN"), "unit_id": unitID, "unit_price": 30000,
	}), 201, "").ID()
	for q, want := range map[string]float64{"cgxm": float64(id), "CGXM": float64(id), "nrc": float64(nrc), "nrcsc750": float64(nrc)} {
		found = a.Do("GET", "/api/products?q="+q, nil).Items()
		if len(found) != 1 || found[0]["id"].(float64) != want {
			t.Fatalf("tìm chữ cái đầu %q sai: %v", q, found)
		}
	}

	// Đổi giá: ghi lịch sử, trùng giá => lỗi.
	a.Expect(a.Do("POST", testutil.P("/api/products/%d/price", id), map[string]any{"unit_price": 35000}), 422, "VALIDATION_FAILED")
	r := a.Expect(a.Do("POST", testutil.P("/api/products/%d/price", id), map[string]any{"unit_price": 38000, "reason": "Giá gạo tăng"}), 200, "")
	if r.Body["unit_price"].(float64) != 38000 {
		t.Fatalf("giá chưa đổi: %v", r.Body)
	}
	h := a.Do("GET", testutil.P("/api/products/%d/price-history", id), nil).Items()
	if len(h) != 2 || h[0]["new_price"].(float64) != 38000 || h[0]["old_price"].(float64) != 35000 || h[1]["old_price"] != nil {
		t.Fatalf("lịch sử giá sai: %v", h)
	}
	// Sửa thông tin không đổi giá.
	r = a.Expect(a.Do("PUT", testutil.P("/api/products/%d", id), map[string]any{
		"code": "COMGA", "name": "Cơm gà", "category_id": categoryID(t, "THUC_PHAM_CHIN"), "unit_id": unitID,
	}), 200, "")
	if r.Body["unit_price"].(float64) != 38000 || r.Body["supplier_name"] != nil {
		t.Fatalf("sửa hàng sai: %v", r.Body)
	}

	// Chiến sĩ: xem được danh mục (để lập phiếu), không sửa được.
	cs := userWithRole(t, "chiensi_dm", "CHIEN_SI")
	cs.Expect(cs.Do("GET", "/api/products?active=1", nil), 200, "")
	cs.Expect(cs.Do("GET", "/api/relationship-types?active=1", nil), 200, "")
	cs.Expect(cs.Do("POST", "/api/suppliers", map[string]any{"name": "X"}), 403, "PERMISSION_DENIED")
	cs.Expect(cs.Do("POST", testutil.P("/api/products/%d/price", id), map[string]any{"unit_price": 1}), 403, "PERMISSION_DENIED")
	// Cán bộ: đổi giá được.
	cb := userWithRole(t, "canbo_dm", "CAN_BO")
	cb.Expect(cb.Do("POST", testutil.P("/api/products/%d/price", id), map[string]any{"unit_price": 40000}), 200, "")

	// Lịch sử giá chỉ INSERT: user ứng dụng không UPDATE được.
	if err := env.DB.Exec(`UPDATE product_price_history SET new_price = 1`).Error; err == nil {
		t.Fatal("product_price_history phải chỉ cho INSERT")
	}
}

func TestRelationships(t *testing.T) {
	a := admin(t)
	items := a.Do("GET", "/api/relationship-types", nil).Items()
	if len(items) != 13 || items[0]["name"] != "Bố" || items[len(items)-1]["name"] != "Khác" {
		t.Fatalf("dữ liệu mẫu quan hệ sai: %v", items)
	}
	a.Expect(a.Do("POST", "/api/relationship-types", map[string]any{"name": "bố"}), 409, "RELATIONSHIP_NAME_TAKEN")
	r := a.Expect(a.Do("POST", "/api/relationship-types", map[string]any{"name": "Cô", "sort_order": 115}), 201, "")
	a.Expect(a.Do("POST", testutil.P("/api/relationship-types/%d/delete", r.ID()), map[string]any{"reason": "Nhập nhầm"}), 204, "")
	a.Expect(a.Do("POST", "/api/relationship-types", map[string]any{"name": "Cô"}), 201, "") // tên đã xoá dùng lại được
}

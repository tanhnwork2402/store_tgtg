package system_test

// Test tích hợp quản trị hệ thống (giai đoạn 7) qua router thật, CSDL tgtg_test_system.

import (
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
)

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		env, skipMsg, err = testutil.Setup("tgtg_test_system")
		if err != nil {
			panic(err)
		}
		if env == nil {
			return m.Run()
		}
		defer env.Close()
		// Cache cấu hình 1 giờ: kiểm tra lưu cấu hình phải xoá cache thì chính sách mới có hiệu lực ngay.
		h, _, err := server.NewRouter(server.Deps{DB: env.DB, Config: env.Config, Version: "test", SettingsTTL: time.Hour})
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

func userWithRole(t *testing.T, username, roleCode string) (*testutil.Client, int64) {
	a := admin(t)
	var rid float64
	for _, r := range a.Do("GET", "/api/roles", nil).Items() {
		if r["code"] == roleCode {
			rid = r["id"].(float64)
		}
	}
	r := a.Expect(a.Do("POST", "/api/users", map[string]any{"username": username, "full_name": "Người Kiểm Thử", "role_ids": []float64{rid}}), 201, "")
	return testutil.NewClient(t, srvURL).Login(username, r.Body["temp_password"].(string), "matkhau2026"), num(r.Body["user"].(map[string]any)["id"])
}

func num(v any) int64 { f, _ := v.(float64); return int64(f) }

func TestSettings(t *testing.T) {
	a := admin(t)
	cur := a.Expect(a.Do("GET", "/api/system/settings", nil), 200, "").Body
	if num(cur["password_min_length"]) != 8 || num(cur["max_failed_logins"]) != 10 || num(cur["session_max_hours"]) != 720 {
		t.Fatalf("cấu hình mặc định sai: %v", cur)
	}
	// nạp cache chính sách trước khi đổi
	a.Expect(a.Do("GET", "/api/auth/policy", nil), 200, "")

	bad := map[string]any{"password_min_length": 3, "max_failed_logins": 10, "lockout_minutes": 0, "session_idle_minutes": 0, "session_max_hours": 720}
	r := a.Expect(a.Do("PUT", "/api/system/settings", bad), 422, "VALIDATION_FAILED")
	if r.Field("password_min_length") == "" || r.Field("lockout_minutes") == "" {
		t.Fatalf("thiếu lỗi theo trường: %v", r.Body)
	}

	good := map[string]any{"password_min_length": 10, "max_failed_logins": 5, "lockout_minutes": 30, "session_idle_minutes": 0, "session_max_hours": 720}
	r = a.Expect(a.Do("PUT", "/api/system/settings", good), 200, "")
	if num(r.Body["password_min_length"]) != 10 || num(r.Body["lockout_minutes"]) != 30 {
		t.Fatalf("lưu không đúng: %v", r.Body)
	}
	pol := a.Expect(a.Do("GET", "/api/auth/policy", nil), 200, "").Body
	if num(pol["password_min_length"]) != 10 {
		t.Fatalf("chính sách chưa có hiệu lực ngay (cache chưa xoá): %v", pol)
	}

	// Nhật ký ghi giá trị cũ / mới của khoá đã đổi; khoá không đổi thì không ghi.
	var logs []map[string]any // chỉ lấy dòng do admin vừa sửa (migration cũng có ghi nhật ký)
	for _, it := range a.Expect(a.Do("GET", "/api/system/audit-logs?entity_type=system_settings", nil), 200, "").Items() {
		if it["username"] == "admin" {
			logs = append(logs, it)
		}
	}
	if len(logs) != 3 { // password_min_length, max_failed_logins, lockout_minutes
		t.Fatalf("muốn 3 dòng nhật ký cấu hình, có %d: %v", len(logs), logs)
	}
	d := a.Expect(a.Do("GET", testutil.P("/api/system/audit-logs/%d", num(logs[0]["id"])), nil), 200, "").Body
	if d["old_data"] == nil || d["new_data"] == nil || d["username"] != "admin" {
		t.Fatalf("chi tiết nhật ký thiếu dữ liệu: %v", d)
	}

	// trả lại mặc định cho các test khác
	a.Expect(a.Do("PUT", "/api/system/settings", map[string]any{
		"password_min_length": 8, "max_failed_logins": 10, "lockout_minutes": 15, "session_idle_minutes": 0, "session_max_hours": 720,
	}), 200, "")

	cs, _ := userWithRole(t, "cs_settings", "CHIEN_SI")
	cs.Expect(cs.Do("GET", "/api/system/settings", nil), 403, "")
	cs.Expect(cs.Do("GET", "/api/system/audit-logs", nil), 403, "")
	cs.Expect(cs.Do("GET", "/api/system/trash", nil), 403, "")
}

func TestAuditLogFilters(t *testing.T) {
	a := admin(t)
	a.Expect(a.Do("POST", "/api/relationship-types", map[string]any{"name": "Chú họ xa"}), 201, "")

	r := a.Expect(a.Do("GET", "/api/system/audit-logs?q=chu%20ho%20xa", nil), 200, "") // tìm không dấu
	if num(r.Body["total"]) < 1 || r.Items()[0]["entity_label"] != "Chú họ xa" || r.Items()[0]["action"] != "INSERT" {
		t.Fatalf("tìm nhật ký theo tên bản ghi sai: %v", r.Body)
	}
	r = a.Expect(a.Do("GET", "/api/system/audit-logs?action=LOGIN&page_size=5", nil), 200, "")
	for _, it := range r.Items() {
		if it["action"] != "LOGIN" {
			t.Fatalf("lọc hành động sai: %v", it)
		}
	}
	if num(r.Body["total"]) < 1 {
		t.Fatal("phải có nhật ký đăng nhập")
	}
	today := time.Now().In(time.FixedZone("ICT", 7*3600))
	r = a.Expect(a.Do("GET", "/api/system/audit-logs?from="+today.Format("2006-01-02")+"&to="+today.Format("2006-01-02"), nil), 200, "")
	if num(r.Body["total"]) < 1 {
		t.Fatal("lọc theo ngày hôm nay phải có dữ liệu")
	}
	r = a.Expect(a.Do("GET", "/api/system/audit-logs?from="+today.AddDate(0, 0, 1).Format("2006-01-02"), nil), 200, "")
	if num(r.Body["total"]) != 0 {
		t.Fatal("lọc từ ngày mai phải rỗng")
	}
	a.Expect(a.Do("GET", "/api/system/audit-logs?from=2026-13-40", nil), 422, "VALIDATION_FAILED")
	a.Expect(a.Do("GET", "/api/system/audit-logs/999999999", nil), 404, "AUDIT_NOT_FOUND")

	opt := a.Expect(a.Do("GET", "/api/system/audit-logs/options", nil), 200, "").Body
	if acts, _ := opt["actions"].([]any); len(acts) == 0 {
		t.Fatalf("thiếu danh sách hành động: %v", opt)
	}
}

func TestTrashRestore(t *testing.T) {
	a := admin(t)
	del := func(path string, id int64) {
		t.Helper()
		a.Expect(a.Do("POST", testutil.P(path+"/%d/delete", id), map[string]any{"reason": "Kiểm thử thùng rác"}), 204, "")
	}
	restore := func(c *testutil.Client, kind string, id int64, status int, code string) {
		t.Helper()
		c.Expect(c.Do("POST", testutil.P("/api/system/trash/%s/%d/restore", kind, id), nil), status, code)
	}

	// Đơn vị cha / con: khôi phục con khi cha còn trong thùng rác => báo khôi phục cha trước.
	center := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "TTR", "name": "Trung tâm rác", "type": "CENTER"}), 201, "").ID()
	branch := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "CNR", "name": "Chi nhánh rác", "type": "BRANCH", "parent_id": center}), 201, "").ID()
	del("/api/locations", branch)
	del("/api/locations", center)

	r := a.Expect(a.Do("GET", "/api/system/trash?kind=locations", nil), 200, "")
	if num(r.Body["total"]) != 2 || r.Items()[0]["delete_reason"] != "Kiểm thử thùng rác" || r.Items()[0]["deleted_by_name"] == nil {
		t.Fatalf("thùng rác địa điểm sai: %v", r.Body)
	}
	restore(a, "locations", branch, 409, "PARENT_DELETED")
	restore(a, "locations", center, 204, "")
	restore(a, "locations", branch, 204, "")
	restore(a, "locations", branch, 404, "TRASH_NOT_FOUND") // đã khôi phục rồi
	restore(a, "nope", 1, 400, "TRASH_KIND_INVALID")

	// Mã trùng: đã có đơn vị khác dùng lại mã của bản ghi đã xoá.
	x := a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "DUP", "name": "Cũ", "type": "CENTER"}), 201, "").ID()
	del("/api/locations", x)
	a.Expect(a.Do("POST", "/api/locations", map[string]any{"code": "dup", "name": "Mới", "type": "CENTER"}), 201, "")
	restore(a, "locations", x, 409, "RESTORE_DUPLICATE")

	// Hàng hoá: loại hàng của nó nay đã có nhóm con => không khôi phục được.
	cats := map[string]int64{}
	for _, c := range a.Do("GET", "/api/product-categories", nil).Items() {
		cats[c["code"].(string)] = num(c["id"])
	}
	units := map[string]int64{}
	for _, u := range a.Do("GET", "/api/units", nil).Items() {
		units[u["display_name"].(string)] = num(u["id"])
	}
	cat := a.Expect(a.Do("POST", "/api/product-categories", map[string]any{"name": "Đồ nhựa", "parent_id": cats["SINH_HOAT"]}), 201, "").ID()
	p := a.Expect(a.Do("POST", "/api/products", map[string]any{"name": "Ca nhựa", "category_id": cat, "unit_id": units["Cái"], "unit_price": 8000}), 201, "").ID()
	p2 := a.Expect(a.Do("POST", "/api/products", map[string]any{"name": "Rổ nhựa", "category_id": cat, "unit_id": units["Cái"], "unit_price": 9000}), 201, "").ID()
	del("/api/products", p)
	del("/api/products", p2)
	sub := a.Expect(a.Do("POST", "/api/product-categories", map[string]any{"name": "Nhựa nhỏ", "parent_id": cat}), 201, "").ID()
	restore(a, "products", p, 409, "CATEGORY_NOT_LEAF")
	del("/api/product-categories", sub)
	restore(a, "products", p, 204, "")
	// nhóm cha có lại mặt hàng => nhóm con đã xoá không thêm lại được
	restore(a, "product_categories", sub, 409, "PARENT_HAS_PRODUCTS")
	found := false
	for _, it := range a.Do("GET", "/api/products?q=ca%20nhua", nil).Items() {
		found = found || num(it["id"]) == p
	}
	if !found {
		t.Fatal("hàng đã khôi phục phải hiện lại trong danh sách")
	}
	logs := a.Expect(a.Do("GET", testutil.P("/api/system/audit-logs?action=RESTORE&entity_type=products&entity_id=%d", p), nil), 200, "").Items()
	if len(logs) != 1 || !strings.HasPrefix(logs[0]["description"].(string), "Khôi phục hàng hoá SP") ||
		!strings.HasSuffix(logs[0]["description"].(string), " - Ca nhựa") {
		t.Fatalf("thiếu nhật ký khôi phục: %v", logs)
	}

	states := map[any]int{}
	for _, it := range a.Do("GET", testutil.P("/api/system/audit-logs?entity_type=products&entity_id=%d&action=UPDATE", p), nil).Items() {
		states[it["trash_state"]]++
	}
	if states["deleted"] != 1 || states["restored"] != 1 {
		t.Fatalf("nhật ký phải đánh dấu 1 lần xoá + 1 lần khôi phục: %v", states)
	}

	// Cán bộ: chỉ thấy loại thuộc quyền của mình, không khôi phục được người dùng.
	cb, _ := userWithRole(t, "cb_trash", "CAN_BO")
	sum := cb.Expect(cb.Do("GET", "/api/system/trash/summary", nil), 200, "").Items()
	kinds := map[string]int64{}
	for _, k := range sum {
		kinds[k["key"].(string)] = num(k["count"])
	}
	if _, ok := kinds["users"]; ok || kinds["products"] != 1 {
		t.Fatalf("cán bộ thấy sai loại: %v", kinds)
	}
	for _, it := range cb.Do("GET", "/api/system/trash", nil).Items() {
		if it["kind"] == "locations" || it["kind"] == "users" {
			t.Fatalf("cán bộ không được thấy %v", it)
		}
	}
	cs, csID := userWithRole(t, "cs_trash", "CHIEN_SI")
	_ = cs
	a.Expect(a.Do("POST", testutil.P("/api/users/%d/delete", csID), map[string]any{"reason": "Nghỉ việc"}), 204, "")
	restore(cb, "users", csID, 403, "")
	restore(cb, "products", p2, 204, "")

	// Admin khôi phục người dùng: đăng nhập lại được.
	restore(a, "users", csID, 204, "")
	testutil.NewClient(t, srvURL).Login("cs_trash", "matkhau2026", "matkhau2027")
}

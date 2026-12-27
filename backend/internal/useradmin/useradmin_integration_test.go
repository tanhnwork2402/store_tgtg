package useradmin_test

// Test tích hợp phân quyền (giai đoạn 3) qua router thật của ứng dụng, CSDL tgtg_test_admin:
// vai trò, duyệt đăng ký, đặt lại mật khẩu, khoá, quyền riêng, và các chốt chặn leo thang quyền.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"tgtg-sales/internal/server"
	"tgtg-sales/internal/testutil"
)

var (
	env     *testutil.Env
	srv     *httptest.Server
	skipMsg string
	admin   *client // admin gốc, đã đổi mật khẩu
)

const adminPassword = "Quantri2026"

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		env, skipMsg, err = testutil.Setup("tgtg_test_admin")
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
		srv = httptest.NewServer(h)
		defer srv.Close()
		return m.Run()
	}()
	os.Exit(code)
}

// ---------------------------------------------------------------- tiện ích

type client struct {
	t *testing.T
	c *http.Client
}

type resp struct {
	Status int
	Body   map[string]any
}

func (r resp) errCode() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

func (r resp) items() []map[string]any {
	arr, _ := r.Body["items"].([]any)
	out := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		out = append(out, x.(map[string]any))
	}
	return out
}

func (r resp) strs(key string) []string {
	arr, _ := r.Body[key].([]any)
	out := []string{}
	for _, x := range arr {
		out = append(out, x.(string))
	}
	return out
}

func newClient(t *testing.T) *client {
	t.Helper()
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	jar, _ := cookiejar.New(nil)
	return &client{t: t, c: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any) resp {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, srv.URL+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	res, err := c.c.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	out := resp{Status: res.StatusCode, Body: map[string]any{}}
	_ = json.NewDecoder(res.Body).Decode(&out.Body)
	return out
}

func expect(t *testing.T, r resp, status int, code string) resp {
	t.Helper()
	if r.Status != status || (code != "" && r.errCode() != code) {
		t.Fatalf("muốn %d %s, nhận %d %v", status, code, r.Status, r.Body)
	}
	return r
}

// loginAs đăng nhập; nếu bị bắt đổi mật khẩu thì đổi sang newPassword.
func loginAs(t *testing.T, username, password, newPassword string) *client {
	t.Helper()
	c := newClient(t)
	r := expect(t, c.do("POST", "/api/auth/login", map[string]string{"username": username, "password": password}), 200, "")
	u := r.Body["user"].(map[string]any)
	if u["must_change_password"] == true {
		expect(t, c.do("POST", "/api/auth/change-password", map[string]string{
			"current_password": password, "new_password": newPassword,
		}), 200, "")
	}
	return c
}

func adminClient(t *testing.T) *client {
	t.Helper()
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	if admin == nil {
		admin = loginAs(t, "admin", env.Config.Bootstrap.AdminPassword, adminPassword)
	}
	admin.t = t
	return admin
}

var seq int

func uniq(prefix string) string {
	seq++
	return fmt.Sprintf("%s%d_%d", prefix, seq, time.Now().UnixNano()%100000)
}

// roleID tìm id vai trò theo mã.
func roleID(t *testing.T, code string) int64 {
	t.Helper()
	for _, r := range adminClient(t).do("GET", "/api/roles", nil).items() {
		if r["code"] == code {
			return int64(r["id"].(float64))
		}
	}
	t.Fatalf("không có vai trò %s", code)
	return 0
}

func permID(t *testing.T, code string) int64 {
	t.Helper()
	for _, p := range adminClient(t).do("GET", "/api/permissions", nil).items() {
		if p["code"] == code {
			return int64(p["id"].(float64))
		}
	}
	t.Fatalf("không có quyền %s", code)
	return 0
}

// createUser: admin gốc tạo tài khoản với các vai trò => (id, mật khẩu tạm).
func createUser(t *testing.T, username string, roles ...string) (int64, string) {
	t.Helper()
	ids := []int64{}
	for _, code := range roles {
		ids = append(ids, roleID(t, code))
	}
	r := expect(t, adminClient(t).do("POST", "/api/users", map[string]any{
		"username": username, "full_name": "Nguyễn Văn Kiểm Thử", "role_ids": ids,
	}), 201, "")
	u := r.Body["user"].(map[string]any)
	return int64(u["id"].(float64)), r.Body["temp_password"].(string)
}

func register(t *testing.T, username, fullName string) int64 {
	t.Helper()
	c := newClient(t)
	r := expect(t, c.do("POST", "/api/auth/register", map[string]string{
		"username": username, "password": "matkhau123", "full_name": fullName,
	}), 201, "")
	return int64(r.Body["user"].(map[string]any)["id"].(float64))
}

func path(format string, a ...any) string { return fmt.Sprintf(format, a...) }

// ---------------------------------------------------------------- test

func TestRoles_CRUDAndProtection(t *testing.T) {
	a := adminClient(t)
	perms := a.do("GET", "/api/permissions", nil).items()
	if len(perms) != 14 {
		t.Fatalf("muốn 14 quyền, có %d", len(perms))
	}
	for _, r := range a.do("GET", "/api/roles", nil).items() {
		if r["code"] == "ADMIN" && (r["permission_count"].(float64) != 14 || r["user_count"].(float64) < 1) {
			t.Fatalf("vai trò ADMIN phải đủ 14 quyền và có admin gốc: %v", r)
		}
	}

	reportView := permID(t, "report.view")
	r := expect(t, a.do("POST", "/api/roles", map[string]any{
		"code": "ke_toan", "name": "  Kế   toán ", "permission_ids": []int64{reportView},
	}), 201, "")
	if r.Body["code"] != "KE_TOAN" || r.Body["name"] != "Kế toán" {
		t.Fatalf("chuẩn hoá mã/tên sai: %v", r.Body)
	}
	id := int64(r.Body["id"].(float64))
	expect(t, a.do("POST", "/api/roles", map[string]any{"code": "KE_TOAN", "name": "X"}), 409, "ROLE_CODE_TAKEN")
	expect(t, a.do("POST", "/api/roles", map[string]any{"code": "có dấu", "name": ""}), 422, "VALIDATION_FAILED")
	expect(t, a.do("POST", "/api/roles", map[string]any{"code": "XX", "name": "X", "permission_ids": []int64{99999}}), 422, "VALIDATION_FAILED")

	// Sửa: thêm quyền, ngừng dùng
	r = expect(t, a.do("PUT", path("/api/roles/%d", id), map[string]any{
		"name": "Kế toán", "is_active": false, "permission_ids": []int64{reportView, permID(t, "report.export")},
	}), 200, "")
	if len(r.Body["permission_ids"].([]any)) != 2 || r.Body["is_active"] != false {
		t.Fatalf("sửa vai trò sai: %v", r.Body)
	}

	// Vai trò mặc định được DB bảo vệ.
	admin := roleID(t, "ADMIN")
	expect(t, a.do("PUT", path("/api/roles/%d", admin), map[string]any{
		"name": "Quản trị viên", "permission_ids": []int64{reportView},
	}), 409, "PROTECTED_RECORD")
	expect(t, a.do("PUT", path("/api/roles/%d", roleID(t, "CHIEN_SI")), map[string]any{
		"name": "Chiến sĩ", "is_active": false, "permission_ids": []int64{},
	}), 409, "PROTECTED_RECORD")
	expect(t, a.do("POST", path("/api/roles/%d/delete", roleID(t, "CAN_BO")), map[string]any{"reason": "thử"}), 409, "PROTECTED_RECORD")

	// Xoá mềm vai trò tự tạo; đang gán cho người dùng thì phải gỡ trước.
	uid, _ := createUser(t, uniq("ketoan"), "CHIEN_SI")
	expect(t, a.do("PUT", path("/api/users/%d/roles", uid), map[string]any{"role_ids": []int64{id}}), 422, "VALIDATION_FAILED") // đang ngừng dùng
	expect(t, a.do("PUT", path("/api/roles/%d", id), map[string]any{
		"name": "Kế toán", "is_active": true, "permission_ids": []int64{reportView},
	}), 200, "")
	expect(t, a.do("PUT", path("/api/users/%d/roles", uid), map[string]any{"role_ids": []int64{id}}), 200, "")
	expect(t, a.do("POST", path("/api/roles/%d/delete", id), map[string]any{"reason": "thử"}), 409, "ROLE_IN_USE")
	expect(t, a.do("PUT", path("/api/users/%d/roles", uid), map[string]any{"role_ids": []int64{}}), 200, "")
	expect(t, a.do("POST", path("/api/roles/%d/delete", id), map[string]any{"reason": ""}), 422, "VALIDATION_FAILED")
	expect(t, a.do("POST", path("/api/roles/%d/delete", id), map[string]any{"reason": "Không dùng nữa"}), 204, "")
	expect(t, a.do("GET", path("/api/roles/%d", id), nil), 404, "ROLE_NOT_FOUND")
}

func TestUsers_ApproveResetLockOverrides(t *testing.T) {
	a := adminClient(t)
	username := uniq("chiensi")
	uid := register(t, username, "Trần Văn Bình")

	if n := a.do("GET", "/api/users/pending-counts", nil).Body["pending_users"].(float64); n < 1 {
		t.Fatalf("phải có tài khoản chờ duyệt")
	}
	// Tìm không dấu
	found := a.do("GET", "/api/users?status=PENDING&q=tran%20van%20binh", nil).items()
	if !slices.ContainsFunc(found, func(u map[string]any) bool { return u["username"] == username }) {
		t.Fatalf("tìm không dấu không ra: %v", found)
	}

	expect(t, a.do("POST", path("/api/users/%d/approve", uid), map[string]any{"role_ids": []int64{}}), 422, "VALIDATION_FAILED")
	r := expect(t, a.do("POST", path("/api/users/%d/approve", uid), map[string]any{
		"role_ids": []int64{roleID(t, "CHIEN_SI")},
	}), 200, "")
	if r.Body["status"] != "ACTIVE" {
		t.Fatalf("duyệt xong phải ACTIVE: %v", r.Body)
	}
	expect(t, a.do("POST", path("/api/users/%d/approve", uid), map[string]any{"role_ids": []int64{roleID(t, "CHIEN_SI")}}), 409, "USER_NOT_PENDING")

	// Chiến sĩ: có quyền lập phiếu, không vào được quản lý người dùng.
	u := loginAs(t, username, "matkhau123", "")
	me := expect(t, u.do("GET", "/api/auth/me", nil), 200, "")
	if p := me.strs("permissions"); !slices.Contains(p, "order.create") || slices.Contains(p, "user.manage") {
		t.Fatalf("quyền chiến sĩ sai: %v", p)
	}
	expect(t, u.do("GET", "/api/users", nil), 403, "PERMISSION_DENIED")
	expect(t, u.do("GET", "/api/roles", nil), 403, "PERMISSION_DENIED")

	// Quyền riêng: cấm lập phiếu, cho xem thống kê => có hiệu lực ngay, không cần đăng nhập lại.
	r = expect(t, a.do("PUT", path("/api/users/%d/permissions", uid), map[string]any{"overrides": []map[string]any{
		{"permission_id": permID(t, "order.create"), "effect": "DENY", "reason": "Tạm dừng"},
		{"permission_id": permID(t, "report.view"), "effect": "ALLOW"},
	}}), 200, "")
	if len(r.Body["overrides"].([]any)) != 2 {
		t.Fatalf("ngoại lệ sai: %v", r.Body)
	}
	p := u.do("GET", "/api/auth/me", nil).strs("permissions")
	if slices.Contains(p, "order.create") || !slices.Contains(p, "report.view") {
		t.Fatalf("quyền cuối phải = vai trò + ALLOW - DENY: %v", p)
	}
	expect(t, a.do("PUT", path("/api/users/%d/permissions", uid), map[string]any{"overrides": []any{}}), 200, "")
	if p := u.do("GET", "/api/auth/me", nil).strs("permissions"); !slices.Contains(p, "order.create") {
		t.Fatalf("gỡ ngoại lệ phải trả lại quyền: %v", p)
	}

	// Quên mật khẩu -> admin cấp mật khẩu tạm -> phiên cũ bị đăng xuất, mật khẩu tạm phải đổi.
	expect(t, newClient(t).do("POST", "/api/auth/forgot-password", map[string]string{"username": username}), 202, "")
	if n := a.do("GET", "/api/users/pending-counts", nil).Body["pending_resets"].(float64); n < 1 {
		t.Fatal("phải có yêu cầu đặt lại mật khẩu")
	}
	r = expect(t, a.do("POST", path("/api/users/%d/reset-password", uid), nil), 200, "")
	temp := r.Body["temp_password"].(string)
	expect(t, u.do("GET", "/api/auth/me", nil), 401, "")
	resets := a.do("GET", "/api/password-resets?status=PENDING", nil).items()
	if slices.ContainsFunc(resets, func(x map[string]any) bool { return x["username"] == username }) {
		t.Fatal("yêu cầu đặt lại mật khẩu phải được đóng sau khi cấp mật khẩu tạm")
	}
	u = newClient(t)
	expect(t, u.do("POST", "/api/auth/login", map[string]string{"username": username, "password": "matkhau123"}), 401, "")
	expect(t, u.do("POST", "/api/auth/login", map[string]string{"username": username, "password": temp}), 200, "")
	expect(t, u.do("GET", "/api/users", nil), 403, "PASSWORD_CHANGE_REQUIRED")

	// Khoá: đăng xuất ngay, không đăng nhập được; mở khoá thì vào lại được.
	expect(t, a.do("POST", path("/api/users/%d/lock", uid), map[string]any{"reason": ""}), 422, "VALIDATION_FAILED")
	expect(t, a.do("POST", path("/api/users/%d/lock", uid), map[string]any{"reason": "Chuyển công tác"}), 200, "")
	expect(t, u.do("GET", "/api/auth/me", nil), 401, "")
	expect(t, newClient(t).do("POST", "/api/auth/login", map[string]string{"username": username, "password": temp}), 403, "ACCOUNT_DISABLED")
	expect(t, a.do("POST", path("/api/users/%d/unlock", uid), nil), 200, "")
	expect(t, a.do("POST", path("/api/users/%d/unlock", uid), nil), 409, "USER_NOT_LOCKED")
	loginAs(t, username, temp, "matkhaumoi1")

	// Lịch sử đăng nhập
	if h := a.do("GET", path("/api/users/%d/login-history", uid), nil); h.Body["total"].(float64) < 3 {
		t.Fatalf("lịch sử đăng nhập thiếu: %v", h.Body)
	}

	// Xoá mềm: biến khỏi danh sách, không đăng nhập được.
	expect(t, a.do("POST", path("/api/users/%d/delete", uid), map[string]any{"reason": "Nghỉ hưu"}), 204, "")
	expect(t, a.do("GET", path("/api/users/%d", uid), nil), 404, "USER_NOT_FOUND")
	expect(t, newClient(t).do("POST", "/api/auth/login", map[string]string{"username": username, "password": "matkhaumoi1"}), 401, "")
	var deleted bool
	if err := env.Owner.QueryRow(`SELECT is_deleted FROM users WHERE id = $1`, uid).Scan(&deleted); err != nil || !deleted {
		t.Fatalf("dòng dữ liệu phải còn và is_deleted = true: %v %v", deleted, err)
	}
}

func TestUsers_RejectFreesUsername(t *testing.T) {
	a := adminClient(t)
	username := uniq("xinvao")
	uid := register(t, username, "Lê Thị C")
	expect(t, a.do("POST", path("/api/users/%d/reject", uid), map[string]any{"reason": "Không phải cán bộ của đơn vị"}), 204, "")
	expect(t, a.do("GET", path("/api/users/%d", uid), nil), 404, "")
	register(t, username, "Lê Thị C") // đăng ký lại được
}

func TestUsers_Guards(t *testing.T) {
	a := adminClient(t)
	rootID := int64(a.do("GET", "/api/auth/me", nil).Body["user"].(map[string]any)["id"].(float64))

	// Admin gốc: không tự khoá, không đổi vai trò, không đặt quyền riêng.
	expect(t, a.do("POST", path("/api/users/%d/lock", rootID), map[string]any{"reason": "x"}), 403, "SYSTEM_USER_PROTECTED")
	expect(t, a.do("PUT", path("/api/users/%d/roles", rootID), map[string]any{"role_ids": []int64{}}), 403, "SYSTEM_USER_PROTECTED")
	expect(t, a.do("PUT", path("/api/users/%d", rootID), map[string]any{"full_name": "Quản trị hệ thống"}), 200, "")

	// "Tổ trưởng": vai trò CÁN BỘ + được cho thêm quyền quản lý người dùng.
	mgrName := uniq("totruong")
	mgrID, temp := createUser(t, mgrName, "CAN_BO")
	expect(t, a.do("PUT", path("/api/users/%d/permissions", mgrID), map[string]any{"overrides": []map[string]any{
		{"permission_id": permID(t, "user.manage"), "effect": "ALLOW"},
	}}), 200, "")
	m := loginAs(t, mgrName, temp, "totruong2026")

	expect(t, m.do("GET", "/api/roles", nil), 200, "") // xem được để chọn vai trò khi duyệt
	expect(t, m.do("POST", "/api/roles", map[string]any{"code": "ABC", "name": "x"}), 403, "PERMISSION_DENIED")
	expect(t, m.do("POST", path("/api/users/%d/lock", rootID), map[string]any{"reason": "x"}), 403, "SYSTEM_USER_PROTECTED")
	expect(t, m.do("POST", path("/api/users/%d/lock", mgrID), map[string]any{"reason": "x"}), 403, "SELF_ACTION_FORBIDDEN")
	expect(t, m.do("PUT", path("/api/users/%d/permissions", mgrID), map[string]any{"overrides": []any{}}), 403, "SELF_ACTION_FORBIDDEN")

	// Không được cấp vai trò / quyền vượt quá quyền của mình.
	pending := register(t, uniq("moi"), "Phạm Văn D")
	expect(t, m.do("POST", path("/api/users/%d/approve", pending), map[string]any{"role_ids": []int64{roleID(t, "ADMIN")}}), 403, "PERMISSION_ESCALATION")
	expect(t, m.do("POST", path("/api/users/%d/approve", pending), map[string]any{"role_ids": []int64{roleID(t, "CHIEN_SI")}}), 200, "")
	expect(t, m.do("PUT", path("/api/users/%d/permissions", pending), map[string]any{"overrides": []map[string]any{
		{"permission_id": permID(t, "audit.view"), "effect": "ALLOW"},
	}}), 403, "PERMISSION_ESCALATION")
	expect(t, m.do("PUT", path("/api/users/%d/permissions", pending), map[string]any{"overrides": []map[string]any{
		{"permission_id": permID(t, "report.view"), "effect": "ALLOW"},
	}}), 200, "")
	expect(t, m.do("POST", "/api/users", map[string]any{
		"username": uniq("x"), "full_name": "X", "role_ids": []int64{roleID(t, "ADMIN")},
	}), 403, "PERMISSION_ESCALATION")

	// Không quản lý được người có nhiều quyền hơn mình (một quản trị viên khác).
	otherAdmin, _ := createUser(t, uniq("quantri"), "ADMIN")
	expect(t, m.do("POST", path("/api/users/%d/lock", otherAdmin), map[string]any{"reason": "x"}), 403, "TARGET_MORE_PRIVILEGED")
	expect(t, m.do("POST", path("/api/users/%d/reset-password", otherAdmin), nil), 403, "TARGET_MORE_PRIVILEGED")
	expect(t, m.do("POST", path("/api/users/%d/lock", pending), map[string]any{"reason": "x"}), 200, "")
}

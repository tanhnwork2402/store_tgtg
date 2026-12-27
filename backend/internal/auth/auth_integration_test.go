package auth_test

// Test toàn luồng xác thực qua HTTP thật (cookie, CSRF, middleware) trên CSDL tgtg_test_auth.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/settings"
	"tgtg-sales/internal/testutil"
)

var (
	env     *testutil.Env
	svc     *auth.Service
	srv     *httptest.Server
	skipMsg string
)

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		env, skipMsg, err = testutil.Setup("tgtg_test_auth")
		if err != nil {
			panic(err)
		}
		if env == nil {
			return m.Run()
		}
		defer env.Close()

		svc, err = auth.NewService(env.DB, settings.New(env.DB, 0))
		if err != nil {
			panic(err)
		}
		h := auth.NewHandler(svc, auth.Options{LoginLimit: 1000})
		r := chi.NewRouter()
		r.Use(httpx.RequireCSRFHeader)
		r.Route("/api/auth", h.Routes)
		// Route giả lập 1 API nghiệp vụ để kiểm tra middleware RequireAuth.
		r.With(h.RequireAuth).Get("/api/protected", func(w http.ResponseWriter, r *http.Request) {
			httpx.JSON(w, 200, map[string]string{"user": auth.PrincipalFrom(r.Context()).User.Username})
		})
		srv = httptest.NewServer(r)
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

func newClient(t *testing.T) *client {
	t.Helper()
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	jar, _ := cookiejar.New(nil)
	return &client{t: t, c: &http.Client{Jar: jar}}
}

type resp struct {
	Status int
	Body   map[string]any
}

// errCode lấy error.code trong phản hồi lỗi.
func (r resp) errCode() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

func (r resp) field(name string) string {
	e, _ := r.Body["error"].(map[string]any)
	f, _ := e["fields"].(map[string]any)
	s, _ := f[name].(string)
	return s
}

func (r resp) user() map[string]any {
	u, _ := r.Body["user"].(map[string]any)
	return u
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

func (c *client) login(username, password string) resp {
	c.t.Helper()
	return c.do("POST", "/api/auth/login", map[string]string{"username": username, "password": password})
}

func expect(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && r.errCode() != code) {
		t.Fatalf("muốn %d %s, nhận %d %v", status, code, r.Status, r.Body)
	}
}

var seq int

// newActiveUser đăng ký 1 tài khoản mới rồi duyệt (giả lập admin duyệt) => trả về username.
func newActiveUser(t *testing.T, password string) string {
	t.Helper()
	seq++
	username := fmt.Sprintf("user%d_%d", seq, time.Now().UnixNano()%100000)
	c := newClient(t)
	r := c.do("POST", "/api/auth/register", map[string]string{
		"username": username, "password": password, "full_name": "Nguyễn Văn Test",
	})
	expect(t, r, 201, "")
	if _, err := env.Owner.Exec(`UPDATE users SET status = 'ACTIVE' WHERE username = $1`, username); err != nil {
		t.Fatal(err)
	}
	return username
}

// setClock giả lập thời gian trôi thêm d, tự trả lại đồng hồ thật khi test kết thúc.
func setClock(t *testing.T, d time.Duration) {
	svc.SetClock(func() time.Time { return time.Now().Add(d) })
	t.Cleanup(func() { svc.SetClock(time.Now) })
}

// ---------------------------------------------------------------- test

func TestCSRFHeaderRequired(t *testing.T) {
	newClient(t)
	res, err := http.Post(srv.URL+"/api/auth/login", "application/json",
		bytes.NewBufferString(`{"username":"admin","password":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("thiếu header CSRF phải bị 403, nhận %d", res.StatusCode)
	}
}

func TestLogin_Validation(t *testing.T) {
	c := newClient(t)
	r := c.login("", "")
	expect(t, r, 422, "VALIDATION_FAILED")
	if r.field("username") == "" || r.field("password") == "" {
		t.Errorf("thiếu lỗi theo trường: %v", r.Body)
	}
	expect(t, c.do("POST", "/api/auth/login", map[string]string{"username": "a", "hack": "1"}), 400, "INVALID_JSON")
	expect(t, c.login("khong_ton_tai", "abc12345"), 401, "INVALID_CREDENTIALS")
}

func TestAdmin_MustChangePasswordFlow(t *testing.T) {
	c := newClient(t)
	r := c.login("ADMIN", testutil.AdminPassword) // không phân biệt hoa thường
	expect(t, r, 200, "")
	if r.user()["must_change_password"] != true || r.user()["is_system"] != true {
		t.Fatalf("admin gốc phải bị bắt đổi mật khẩu: %v", r.Body)
	}
	expect(t, c.do("GET", "/api/protected", nil), 403, "PASSWORD_CHANGE_REQUIRED")
	expect(t, c.do("GET", "/api/auth/me", nil), 200, "")

	r = c.do("POST", "/api/auth/change-password", map[string]string{"current_password": "sai", "new_password": "MatKhauMoi1"})
	expect(t, r, 422, "VALIDATION_FAILED")
	if r.field("current_password") == "" {
		t.Errorf("phải báo sai mật khẩu hiện tại: %v", r.Body)
	}
	r = c.do("POST", "/api/auth/change-password", map[string]string{"current_password": testutil.AdminPassword, "new_password": "ngan1"})
	expect(t, r, 422, "VALIDATION_FAILED")

	r = c.do("POST", "/api/auth/change-password", map[string]string{"current_password": testutil.AdminPassword, "new_password": "MatKhauMoi1"})
	expect(t, r, 200, "")
	if r.user()["must_change_password"] != false {
		t.Fatalf("sau khi đổi phải tắt cờ: %v", r.Body)
	}
	expect(t, c.do("GET", "/api/protected", nil), 200, "")

	expect(t, newClient(t).login("admin", testutil.AdminPassword), 401, "INVALID_CREDENTIALS")
	expect(t, newClient(t).login("admin", "MatKhauMoi1"), 200, "")

	// Nhật ký: có dòng LOGIN và CHANGE_PASSWORD, lịch sử đăng nhập có cả thành công và thất bại.
	var n int
	_ = env.Owner.QueryRow(`SELECT count(*) FROM audit_logs WHERE action IN ('LOGIN','CHANGE_PASSWORD') AND username = 'admin'`).Scan(&n)
	if n < 3 {
		t.Errorf("thiếu nhật ký LOGIN/CHANGE_PASSWORD: %d", n)
	}
	_ = env.Owner.QueryRow(`SELECT count(*) FROM login_history WHERE lower(username_attempted) = 'admin' AND NOT success`).Scan(&n)
	if n < 1 {
		t.Error("thiếu lịch sử đăng nhập thất bại")
	}
}

func TestRegister_PendingUntilApproved(t *testing.T) {
	c := newClient(t)
	expect(t, c.do("GET", "/api/auth/policy", nil), 200, "")

	r := c.do("POST", "/api/auth/register", map[string]string{"username": "có dấu", "password": "123", "full_name": ""})
	expect(t, r, 422, "VALIDATION_FAILED")
	for _, f := range []string{"username", "password", "full_name"} {
		if r.field(f) == "" {
			t.Errorf("thiếu lỗi trường %s: %v", f, r.Body)
		}
	}

	r = c.do("POST", "/api/auth/register", map[string]string{
		"username": "chiensi01", "password": "abc12345", "full_name": "  Trần   Văn  B ", "phone": "0912 345 678",
	})
	expect(t, r, 201, "")
	if r.user()["status"] != "PENDING" || r.user()["full_name"] != "Trần Văn B" {
		t.Fatalf("đăng ký sai: %v", r.Body)
	}
	expect(t, c.do("POST", "/api/auth/register", map[string]string{
		"username": "ChienSi01", "password": "abc12345", "full_name": "X",
	}), 409, "USERNAME_TAKEN")

	expect(t, c.login("chiensi01", "sai12345"), 401, "INVALID_CREDENTIALS")
	expect(t, c.login("chiensi01", "abc12345"), 403, "ACCOUNT_PENDING")

	if _, err := env.Owner.Exec(`UPDATE users SET status = 'ACTIVE' WHERE username = 'chiensi01'`); err != nil {
		t.Fatal(err)
	}
	expect(t, c.login("chiensi01", "abc12345"), 200, "")
	expect(t, c.do("GET", "/api/protected", nil), 200, "")
}

func TestLockout_AfterTooManyFailures(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	c := newClient(t)
	for i := 1; i <= 9; i++ {
		expect(t, c.login(username, "sai12345"), 401, "INVALID_CREDENTIALS")
	}
	expect(t, c.login(username, "sai12345"), 423, "ACCOUNT_LOCKED")  // lần thứ 10 => khoá
	expect(t, c.login(username, "dung12345"), 423, "ACCOUNT_LOCKED") // đúng mật khẩu vẫn bị khoá

	setClock(t, 16*time.Minute) // qua 15 phút khoá
	expect(t, c.login(username, "dung12345"), 200, "")
}

func TestSystemAdmin_NeverLocked(t *testing.T) {
	c := newClient(t)
	for i := 0; i < 12; i++ {
		expect(t, c.login("admin", "sai12345"), 401, "INVALID_CREDENTIALS")
	}
}

func TestSession_Logout(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	c := newClient(t)
	expect(t, c.login(username, "dung12345"), 200, "")
	expect(t, c.do("GET", "/api/auth/me", nil), 200, "")
	expect(t, c.do("POST", "/api/auth/logout", nil), 204, "")
	expect(t, c.do("GET", "/api/auth/me", nil), 401, "SESSION_INVALID")
}

// Chính sách đã chốt: không tự đăng xuất khi không thao tác, phiên tối đa 30 ngày.
func TestSession_NoIdleTimeout_ExpiresAfter30Days(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	c := newClient(t)
	r := c.login(username, "dung12345")
	expect(t, r, 200, "")
	exp, _ := time.Parse(time.RFC3339Nano, r.Body["expires_at"].(string))
	if d := time.Until(exp); d < 29*24*time.Hour || d > 30*24*time.Hour+time.Minute {
		t.Fatalf("phiên phải hết hạn sau 30 ngày, còn %v", d)
	}

	setClock(t, 29*24*time.Hour) // 29 ngày không thao tác vẫn còn đăng nhập
	expect(t, c.do("GET", "/api/auth/me", nil), 200, "")

	setClock(t, 31*24*time.Hour) // quá 30 ngày => hết hạn
	expect(t, c.do("GET", "/api/auth/me", nil), 401, "SESSION_INVALID")
}

// Nếu sau này bật lại session_idle_minutes thì cơ chế tự đăng xuất vẫn hoạt động.
func TestSession_IdleTimeoutWhenEnabled(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	if _, err := env.Owner.Exec(`UPDATE system_settings SET value = '60' WHERE key = 'session_idle_minutes'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = env.Owner.Exec(`UPDATE system_settings SET value = '0' WHERE key = 'session_idle_minutes'`)
	})
	c := newClient(t)
	expect(t, c.login(username, "dung12345"), 200, "")
	setClock(t, 61*time.Minute)
	expect(t, c.do("GET", "/api/auth/me", nil), 401, "SESSION_IDLE_TIMEOUT")
	svc.SetClock(time.Now)
	expect(t, c.do("GET", "/api/auth/me", nil), 401, "SESSION_INVALID") // phiên đã bị thu hồi hẳn
}

func TestChangePassword_RevokesOtherSessions(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	a, b := newClient(t), newClient(t)
	expect(t, a.login(username, "dung12345"), 200, "")
	expect(t, b.login(username, "dung12345"), 200, "")

	expect(t, a.do("POST", "/api/auth/change-password",
		map[string]string{"current_password": "dung12345", "new_password": "moi123456"}), 200, "")
	expect(t, a.do("GET", "/api/auth/me", nil), 200, "")                // phiên hiện tại giữ nguyên
	expect(t, b.do("GET", "/api/auth/me", nil), 401, "SESSION_INVALID") // phiên khác bị đăng xuất
}

func TestForgotPassword_SingleRequestNoEnumeration(t *testing.T) {
	username := newActiveUser(t, "dung12345")
	c := newClient(t)
	expect(t, c.do("POST", "/api/auth/forgot-password", map[string]string{"username": "khong_ton_tai"}), 202, "")
	for i := 0; i < 2; i++ {
		expect(t, c.do("POST", "/api/auth/forgot-password", map[string]string{"username": username, "note": "quên"}), 202, "")
	}
	var n int
	_ = env.Owner.QueryRow(`SELECT count(*) FROM password_reset_requests r JOIN users u ON u.id = r.user_id
		WHERE u.username = $1 AND r.status = 'PENDING'`, username).Scan(&n)
	if n != 1 {
		t.Fatalf("phải có đúng 1 yêu cầu đang chờ, có %d", n)
	}
}

func TestRateLimit_Login(t *testing.T) {
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	h := auth.NewHandler(svc, auth.Options{LoginLimit: 2})
	r := chi.NewRouter()
	r.Route("/api/auth", h.Routes)
	s := httptest.NewServer(r)
	defer s.Close()
	codes := []int{}
	for i := 0; i < 3; i++ {
		res, err := http.Post(s.URL+"/api/auth/login", "application/json", bytes.NewBufferString(`{"username":"x","password":"y"}`))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		codes = append(codes, res.StatusCode)
	}
	if codes[2] != 429 {
		t.Fatalf("lần 3 phải bị 429, nhận %v", codes)
	}
}

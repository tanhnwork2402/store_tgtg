package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tgtg-sales/internal/server"
	"tgtg-sales/internal/testutil"
)

// Kiểm tra router lắp ráp đúng: health, lỗi JSON chuẩn, header bảo mật, CSRF.
func TestRouter(t *testing.T) {
	env, skip, err := testutil.Setup("tgtg_test_server")
	if err != nil {
		t.Fatal(err)
	}
	if skip != "" {
		t.Skip(skip)
	}
	defer env.Close()

	h, _, err := server.NewRouter(server.Deps{DB: env.DB, Config: env.Config, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	get := func(path string) (*http.Response, map[string]any) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&body)
		return res, body
	}

	res, body := get("/api/health")
	if res.StatusCode != 200 || body["status"] != "ok" {
		t.Fatalf("health: %d %v", res.StatusCode, body)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("X-Request-Id") == "" && res.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("thiếu header bảo mật: %v", res.Header)
	}

	res, body = get("/api/khong-co")
	errObj, _ := body["error"].(map[string]any)
	if res.StatusCode != 404 || errObj["code"] != "NOT_FOUND" || errObj["request_id"] == "" {
		t.Fatalf("404 phải trả JSON chuẩn: %d %v", res.StatusCode, body)
	}

	res, _ = get("/api/auth/me")
	if res.StatusCode != 401 {
		t.Fatalf("/me chưa đăng nhập phải 401, nhận %d", res.StatusCode)
	}

	r, _ := http.Post(srv.URL+"/api/auth/login", "application/json", strings.NewReader(`{}`))
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatalf("POST thiếu header CSRF phải 403, nhận %d", r.StatusCode)
	}
}

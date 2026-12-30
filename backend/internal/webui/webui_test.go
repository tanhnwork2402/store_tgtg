package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestHandler_SPA(t *testing.T) {
	h := handlerFS(fstest.MapFS{
		"index.html":      {Data: []byte("<html>APP</html>")},
		"assets/app-1.js": {Data: []byte("console.log(1)")},
		"logo.svg":        {Data: []byte("<svg/>")},
	})
	cases := []struct {
		path, body, cache string
		code              int
	}{
		{"/", "APP", "no-cache", 200},
		{"/orders/12", "APP", "no-cache", 200}, // đường dẫn của React Router => index.html
		{"/system/audit?q=x", "APP", "no-cache", 200},
		{"/assets/app-1.js", "console.log", "immutable", 200},
		{"/logo.svg", "<svg", "", 200},
		{"/assets/khong-co.js", "", "", 404}, // file tĩnh thiếu => 404 thật
	}
	for _, c := range cases {
		w := get(h, c.path)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) || !strings.Contains(w.Header().Get("Cache-Control"), c.cache) {
			t.Errorf("%s: mã %d, cache %q, nội dung %q", c.path, w.Code, w.Header().Get("Cache-Control"), w.Body.String())
		}
	}
}

func TestHandler_NoUI(t *testing.T) {
	w := get(handlerFS(fstest.MapFS{"README.md": {Data: []byte("x")}}), "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "chưa kèm giao diện") {
		t.Fatalf("thiếu trang hướng dẫn chế độ phát triển: %d %s", w.Code, w.Body.String())
	}
}

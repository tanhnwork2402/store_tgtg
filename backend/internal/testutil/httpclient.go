package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"testing"
)

// Client: trình duyệt giả cho test tích hợp (giữ cookie đăng nhập, tự gửi header chống CSRF).
type Client struct {
	T    *testing.T
	Base string
	c    *http.Client
}

func NewClient(t *testing.T, base string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{T: t, Base: base, c: &http.Client{Jar: jar}}
}

// Resp: phản hồi đã giải mã JSON.
type Resp struct {
	Status int
	Body   map[string]any
}

func (r Resp) ErrCode() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

func (r Resp) Field(name string) string {
	e, _ := r.Body["error"].(map[string]any)
	f, _ := e["fields"].(map[string]any)
	s, _ := f[name].(string)
	return s
}

// ID: trường "id" (số) của đối tượng trả về.
func (r Resp) ID() int64 {
	v, _ := r.Body["id"].(float64)
	return int64(v)
}

func (r Resp) Items() []map[string]any {
	arr, _ := r.Body["items"].([]any)
	out := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		out = append(out, x.(map[string]any))
	}
	return out
}

func (c *Client) Do(method, path string, body any) Resp {
	c.T.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, c.Base+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	res, err := c.c.Do(req)
	if err != nil {
		c.T.Fatal(err)
	}
	defer res.Body.Close()
	out := Resp{Status: res.StatusCode, Body: map[string]any{}}
	_ = json.NewDecoder(res.Body).Decode(&out.Body)
	return out
}

// Expect dừng test nếu phản hồi không đúng mã HTTP / mã lỗi mong muốn (code "" = không kiểm tra mã lỗi).
func (c *Client) Expect(r Resp, status int, code string) Resp {
	c.T.Helper()
	if r.Status != status || (code != "" && r.ErrCode() != code) {
		c.T.Fatalf("muốn %d %s, nhận %d %v", status, code, r.Status, r.Body)
	}
	return r
}

// Login đăng nhập; nếu bị bắt đổi mật khẩu thì đổi sang newPassword.
func (c *Client) Login(username, password, newPassword string) *Client {
	c.T.Helper()
	r := c.Expect(c.Do("POST", "/api/auth/login", map[string]string{"username": username, "password": password}), 200, "")
	if u, _ := r.Body["user"].(map[string]any); u["must_change_password"] == true {
		c.Expect(c.Do("POST", "/api/auth/change-password", map[string]string{
			"current_password": password, "new_password": newPassword,
		}), 200, "")
	}
	return c
}

func P(format string, a ...any) string { return fmt.Sprintf(format, a...) }

// Raw gọi GET và trả nguyên byte (tải file PDF/Excel).
func (c *Client) Raw(path string) (int, http.Header, []byte) {
	c.T.Helper()
	req, _ := http.NewRequest("GET", c.Base+path, nil)
	res, err := c.c.Do(req)
	if err != nil {
		c.T.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, b
}

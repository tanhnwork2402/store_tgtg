// Package webui phục vụ giao diện React đã build, được NHÚNG vào file chạy (.exe) bằng //go:embed.
// Nhờ vậy chỉ cần 1 file .exe, không cần cài Node.js hay chép thư mục giao diện kèm theo.
//
// Lúc phát triển (go run) thư mục dist chỉ có README.md => trả trang hướng dẫn, giao diện chạy riêng bằng npm run dev.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// "all:" để nhúng cả file bắt đầu bằng dấu chấm/gạch dưới (nếu có).
//
//go:embed all:dist
var files embed.FS

// Available cho biết bản build này có kèm giao diện không (có index.html).
func Available() bool {
	_, err := fs.Stat(files, "dist/index.html")
	return err == nil
}

// Handler phục vụ file tĩnh; đường dẫn không phải file (ví dụ /orders/12) trả index.html
// để React Router tự xử lý (ứng dụng 1 trang - SPA).
func Handler() http.Handler {
	sub, _ := fs.Sub(files, "dist")
	return handlerFS(sub)
}

// handlerFS tách riêng để test với bộ file giả (fstest.MapFS).
func handlerFS(sub fs.FS) http.Handler {
	static := http.FileServerFS(sub)
	_, err := fs.Stat(sub, "index.html")
	hasUI := err == nil
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hasUI {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(devPage))
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" && p != "index.html" {
			if st, err := fs.Stat(sub, p); err == nil && !st.IsDir() {
				// File trong assets/ có mã băm trong tên => cache lâu dài; đổi phiên bản là đổi tên file.
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				static.ServeHTTP(w, r)
				return
			}
			if path.Ext(p) != "" { // tìm file (.js, .png...) không có => 404 thật, không trả index.html
				http.NotFound(w, r)
				return
			}
		}
		// index.html không cache: cập nhật phiên bản mới là trình duyệt tải ngay.
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFileFS(w, r, sub, "index.html")
	})
}

const devPage = `<!doctype html><html lang="vi"><meta charset="utf-8"><title>TGTG</title>
<body style="font-family:sans-serif;max-width:40rem;margin:4rem auto;line-height:1.6">
<h2>Bản chạy này chưa kèm giao diện</h2>
<p>Đang chạy chế độ phát triển: mở giao diện bằng <code>cd frontend &amp;&amp; npm run dev</code> rồi vào
<a href="http://localhost:5173">http://localhost:5173</a>.</p>
<p>Bản đóng gói (.exe) build bằng <code>scripts/build-windows.sh</code> sẽ có sẵn giao diện.</p>
<p><a href="/api/health">Kiểm tra API</a></p></body></html>`

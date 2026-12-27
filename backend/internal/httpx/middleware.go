package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"tgtg-sales/internal/apperr"
)

// Middleware = hàm bọc ngoài handler, chạy trước/sau mọi request (ghi log, bắt panic, kiểm tra header...).

// RequestLogger ghi 1 dòng log cho mỗi request: method, đường dẫn, mã trả về, thời gian xử lý.
// Không ghi query string / body để tránh lộ dữ liệu nhạy cảm.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		level := slog.LevelInfo
		if ww.Status() >= 500 {
			level = slog.LevelError
		}
		slog.Log(r.Context(), level, "http",
			"method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"ms", time.Since(start).Milliseconds(), "ip", ClientIP(r),
			"request_id", middleware.GetReqID(r.Context()))
	})
}

// Recoverer bắt panic (lỗi lập trình làm sập goroutine), ghi log kèm stack trace,
// trả 500 dạng JSON chuẩn thay vì làm chết cả server.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.Error("panic", "giá_trị", rec, "stack", string(debug.Stack()))
				Error(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// APIHeaders: header bảo mật + không cache cho mọi phản hồi API.
func APIHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// CSRFHeader là tên header bắt buộc với request ghi (POST/PUT/PATCH/DELETE).
const CSRFHeader = "X-Requested-With"

// RequireCSRFHeader chống tấn công CSRF: trang web lạ có thể khiến trình duyệt gửi form kèm cookie
// đăng nhập, nhưng KHÔNG thể tự thêm header tuỳ ý (trình duyệt chặn nếu server không bật CORS).
// Frontend luôn gửi "X-Requested-With: XMLHttpRequest". Kết hợp cookie SameSite=Strict.
func RequireCSRFHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get(CSRFHeader) != "XMLHttpRequest" {
				Error(w, r, apperr.Forbidden("CSRF_REJECTED", "Yêu cầu bị từ chối (thiếu header bảo mật)"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// NotFound / MethodNotAllowed trả JSON chuẩn cho đường dẫn API không tồn tại.
func NotFound(w http.ResponseWriter, r *http.Request) {
	Error(w, r, apperr.NotFound("NOT_FOUND", "Không tìm thấy đường dẫn API"))
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	Error(w, r, apperr.New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Phương thức không được hỗ trợ"))
}

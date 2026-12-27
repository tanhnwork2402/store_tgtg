// Package httpx: tiện ích HTTP dùng chung (trả JSON, trả lỗi chuẩn, đọc body, middleware).
//
// Định dạng lỗi thống nhất cho mọi API:
//
//	{"error": {"code": "VALIDATION_FAILED", "message": "...", "fields": {"username": "..."}, "request_id": "..."}}
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgconn"

	"tgtg-sales/internal/apperr"
)

const maxBodyBytes = 1 << 20 // 1 MB: đủ cho form, chặn request quá lớn

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// JSON ghi v thành JSON với mã status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// NoContent trả 204 (thành công, không có dữ liệu).
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Error đổi err thành phản hồi lỗi chuẩn. Lỗi không phải *apperr.Error => 500 + ghi log đầy đủ.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	reqID := middleware.GetReqID(r.Context())
	ae, ok := apperr.As(err)
	var pgErr *pgconn.PgError
	if !ok && errors.As(err, &pgErr) && pgErr.Code == "23001" {
		// restrict_violation: trigger bảo vệ dữ liệu (chặn xoá, bảo vệ admin gốc...) - thông báo đã là tiếng Việt.
		ae, ok = apperr.Conflict("PROTECTED_RECORD", pgErr.Message), true
	}
	if !ok {
		slog.Error("lỗi hệ thống", "request_id", reqID, "method", r.Method, "path", r.URL.Path, "lỗi", err)
		ae = apperr.New(http.StatusInternalServerError, "INTERNAL_ERROR",
			"Đã xảy ra lỗi hệ thống. Vui lòng thử lại hoặc báo quản trị viên kèm mã yêu cầu.")
	} else if ae.Status >= 500 {
		slog.Error("lỗi hệ thống", "request_id", reqID, "path", r.URL.Path, "lỗi", err)
	}
	JSON(w, ae.Status, errorBody{Error: errorPayload{
		Code: ae.Code, Message: ae.Message, Fields: ae.Fields, RequestID: reqID,
	}})
}

// Decode đọc body JSON vào dst. Từ chối trường lạ và body quá lớn.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return apperr.New(http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "Dữ liệu gửi lên quá lớn")
		}
		return apperr.BadRequest("INVALID_JSON", "Dữ liệu gửi lên không đúng định dạng").Wrap(err)
	}
	// Chỉ chấp nhận đúng 1 đối tượng JSON.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.BadRequest("INVALID_JSON", "Dữ liệu gửi lên không đúng định dạng")
	}
	return nil
}

// ClientIP lấy IP máy gọi từ kết nối TCP. Cố ý KHÔNG tin header X-Forwarded-For
// vì ứng dụng chạy trực tiếp, không qua proxy (header đó giả mạo được).
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return host
}

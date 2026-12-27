// Package apperr định nghĩa lỗi nghiệp vụ dùng chung cho toàn bộ backend.
//
// Tầng service trả về *apperr.Error (mã lỗi + thông báo tiếng Việt cho người dùng),
// tầng HTTP (httpx.Error) tự đổi thành JSON + mã HTTP. Lỗi khác (lỗi DB, lỗi lập trình)
// được coi là lỗi hệ thống 500: ghi log chi tiết, người dùng chỉ thấy thông báo chung.
package apperr

import (
	"errors"
	"net/http"
)

type Error struct {
	Status  int               // mã HTTP
	Code    string            // mã lỗi ổn định cho frontend xử lý: INVALID_CREDENTIALS, ...
	Message string            // thông báo tiếng Việt hiển thị cho người dùng
	Fields  map[string]string // lỗi theo từng trường của form (nếu có)
	Err     error             // lỗi gốc (chỉ ghi log, không trả ra ngoài)
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

// Unwrap cho phép errors.Is / errors.As nhìn xuyên qua tới lỗi gốc.
func (e *Error) Unwrap() error { return e.Err }

// Wrap trả về bản sao có gắn lỗi gốc (không sửa biến dùng chung).
func (e *Error) Wrap(err error) *Error {
	c := *e
	c.Err = err
	return &c
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(code, msg string) *Error   { return New(http.StatusBadRequest, code, msg) }
func Unauthorized(code, msg string) *Error { return New(http.StatusUnauthorized, code, msg) }
func Forbidden(code, msg string) *Error    { return New(http.StatusForbidden, code, msg) }
func NotFound(code, msg string) *Error     { return New(http.StatusNotFound, code, msg) }
func Conflict(code, msg string) *Error     { return New(http.StatusConflict, code, msg) }
func Locked(code, msg string) *Error       { return New(http.StatusLocked, code, msg) }
func TooManyRequests(msg string) *Error {
	return New(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", msg)
}

// Validation: lỗi dữ liệu form. fields: tên trường (theo JSON) -> thông báo.
func Validation(fields map[string]string) *Error {
	return &Error{
		Status:  http.StatusUnprocessableEntity,
		Code:    "VALIDATION_FAILED",
		Message: "Dữ liệu chưa hợp lệ, vui lòng kiểm tra lại",
		Fields:  fields,
	}
}

// As lấy *Error ra khỏi chuỗi lỗi (nếu có).
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

// Fields giúp gom lỗi từng trường khi kiểm tra form:
//
//	f := apperr.Fields{}
//	f.Check(name == "", "full_name", "Vui lòng nhập họ tên")
//	if err := f.Err(); err != nil { return err }
type Fields map[string]string

// Check ghi lỗi cho field nếu cond đúng (chỉ giữ lỗi đầu tiên của mỗi trường).
func (f Fields) Check(cond bool, field, msg string) {
	if cond {
		if _, exists := f[field]; !exists {
			f[field] = msg
		}
	}
}

// Err trả về lỗi Validation nếu có trường sai, ngược lại nil.
func (f Fields) Err() error {
	if len(f) == 0 {
		return nil
	}
	return Validation(f)
}

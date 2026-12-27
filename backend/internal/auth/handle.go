package auth

import (
	"net/http"

	"tgtg-sales/internal/httpx"
)

// Handle = httpx.Handle kèm người dùng đang đăng nhập (dùng trong route đã qua RequireAuth).
func Handle[B any](status int, fn func(r *http.Request, p *Principal, id int64, body *B) (any, error)) http.HandlerFunc {
	return httpx.Handle(status, func(r *http.Request, id int64, body *B) (any, error) {
		return fn(r, PrincipalFrom(r.Context()), id, body)
	})
}

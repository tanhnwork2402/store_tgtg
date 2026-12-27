package auth

import (
	"context"
	"net/http"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/httpx"
)

// contextKey: kiểu riêng làm khoá cho context, tránh trùng với khoá của gói khác.
type contextKey struct{}

// PrincipalFrom lấy người dùng đang đăng nhập từ context của request (nil nếu chưa đăng nhập).
func PrincipalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(contextKey{}).(*Principal)
	return p
}

// RequireSession: bắt buộc đã đăng nhập (kể cả khi đang bị bắt đổi mật khẩu).
// Chỉ dùng cho các API: thông tin bản thân, đổi mật khẩu, đăng xuất.
func (h *Handler) RequireSession(next http.Handler) http.Handler {
	return h.authenticate(next, true)
}

// RequireAuth: bắt buộc đã đăng nhập VÀ đã đổi mật khẩu (nếu bị yêu cầu).
// Dùng cho mọi API nghiệp vụ.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return h.authenticate(next, false)
}

func (h *Handler) authenticate(next http.Handler, allowMustChange bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie(SessionCookieName); err == nil {
			token = c.Value
		}
		p, err := h.svc.Authenticate(r.Context(), token)
		if err != nil {
			if ae, ok := apperr.As(err); ok && ae.Status == http.StatusUnauthorized && token != "" {
				h.clearCookie(w) // cookie hỏng/hết hạn => xoá luôn ở trình duyệt
			}
			httpx.Error(w, r, err)
			return
		}
		if p.User.MustChangePassword && !allowMustChange {
			httpx.Error(w, r, ErrMustChangePassword)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, p)))
	})
}

// ErrForbidden: đã đăng nhập nhưng không có quyền.
var ErrForbidden = apperr.Forbidden("PERMISSION_DENIED", "Bạn không có quyền thực hiện chức năng này")

// RequirePermission chỉ cho đi tiếp nếu người dùng có ĐỦ các quyền trong codes.
// Phải đặt SAU RequireAuth. Ví dụ: r.With(auth.RequirePermission(rbac.UserManage)).Get(...)
func RequirePermission(codes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFrom(r.Context())
			if p == nil {
				httpx.Error(w, r, ErrSessionInvalid)
				return
			}
			if !p.Permissions.HasAll(codes) {
				httpx.Error(w, r, ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyPermission chỉ cho đi tiếp nếu người dùng có ÍT NHẤT 1 quyền trong codes.
func RequireAnyPermission(codes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFrom(r.Context())
			if p == nil {
				httpx.Error(w, r, ErrSessionInvalid)
				return
			}
			for _, c := range codes {
				if p.Permissions.Has(c) {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, r, ErrForbidden)
		})
	}
}

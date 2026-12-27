package auth

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/user"
)

// SessionCookieName: tên cookie chứa token phiên.
const SessionCookieName = "tgtg_session"

// Handler: tầng HTTP của module auth. Chỉ đọc request, gọi service, trả JSON - không chứa nghiệp vụ.
type Handler struct {
	svc          *Service
	secureCookie bool

	loginLimiter    *RateLimiter
	registerLimiter *RateLimiter
	forgotLimiter   *RateLimiter
}

// Options cấu hình Handler. Giá trị 0 => dùng mặc định.
type Options struct {
	SecureCookie  bool
	LoginLimit    int // số lần đăng nhập / phút / IP (mặc định 30)
	RegisterLimit int // số lần đăng ký / giờ / IP (mặc định 10)
	ForgotLimit   int // số yêu cầu quên mật khẩu / giờ / IP (mặc định 10)
}

func NewHandler(svc *Service, o Options) *Handler {
	or := func(v, def int) int {
		if v > 0 {
			return v
		}
		return def
	}
	return &Handler{
		svc:             svc,
		secureCookie:    o.SecureCookie,
		loginLimiter:    NewRateLimiter(or(o.LoginLimit, 30), time.Minute),
		registerLimiter: NewRateLimiter(or(o.RegisterLimit, 10), time.Hour),
		forgotLimiter:   NewRateLimiter(or(o.ForgotLimit, 10), time.Hour),
	}
}

// Routes gắn các API vào /api/auth.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/policy", h.policy)
	r.Post("/login", h.login)
	r.Post("/register", h.register)
	r.Post("/forgot-password", h.forgotPassword)

	r.Group(func(r chi.Router) {
		r.Use(h.RequireSession)
		r.Get("/me", h.me)
		r.Post("/logout", h.logout)
		r.Post("/change-password", h.changePassword)
	})
}

var errTooMany = apperr.TooManyRequests("Bạn thao tác quá nhiều lần. Vui lòng đợi một lúc rồi thử lại")

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type sessionResponse struct {
	User        user.Profile `json:"user"`
	Permissions []string     `json:"permissions"`
	ExpiresAt   time.Time    `json:"expires_at,omitzero"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.loginLimiter.Allow(httpx.ClientIP(r)) {
		httpx.Error(w, r, errTooMany)
		return
	}
	var req loginRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	res, err := h.svc.Login(r.Context(), LoginInput{Username: req.Username, Password: req.Password, Client: client(r)})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    res.Token,
		Path:     "/",
		Expires:  res.ExpiresAt,
		HttpOnly: true,                    // JavaScript không đọc được => chống đánh cắp token qua XSS
		SameSite: http.SameSiteStrictMode, // trang web khác không gửi kèm được cookie
		Secure:   h.secureCookie,          // chỉ bật khi chạy HTTPS
	})
	httpx.JSON(w, http.StatusOK, sessionResponse{
		User: res.User.Profile(), Permissions: res.Permissions.List(), ExpiresAt: res.ExpiresAt,
	})
}

// policy trả về chính sách mật khẩu để form đăng ký / đổi mật khẩu hiển thị gợi ý.
func (h *Handler) policy(w http.ResponseWriter, r *http.Request) {
	p := h.svc.Policy(r.Context())
	httpx.JSON(w, http.StatusOK, map[string]any{
		"password_min_length":  p.PasswordMinLength,
		"session_idle_minutes": int(p.IdleTimeout.Minutes()),
	})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFrom(r.Context())
	httpx.JSON(w, http.StatusOK, sessionResponse{User: p.User.Profile(), Permissions: p.Permissions.List()})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Logout(r.Context(), PrincipalFrom(r.Context()), client(r)); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.clearCookie(w)
	httpx.NoContent(w)
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Rank     string `json:"rank"`
	Position string `json:"position"`
	Phone    string `json:"phone"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if !h.registerLimiter.Allow(httpx.ClientIP(r)) {
		httpx.Error(w, r, errTooMany)
		return
	}
	var req registerRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	u, err := h.svc.Register(r.Context(), RegisterInput(req))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"user":    u.Profile(),
		"message": "Đăng ký thành công. Vui lòng chờ quản trị viên duyệt tài khoản",
	})
}

type forgotRequest struct {
	Username string `json:"username"`
	Note     string `json:"note"`
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	if !h.forgotLimiter.Allow(httpx.ClientIP(r)) {
		httpx.Error(w, r, errTooMany)
		return
	}
	var req forgotRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.svc.RequestPasswordReset(r.Context(), req.Username, req.Note); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, map[string]string{
		"message": "Đã gửi yêu cầu. Vui lòng liên hệ quản trị viên để nhận mật khẩu tạm",
	})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	p := PrincipalFrom(r.Context())
	err := h.svc.ChangePassword(r.Context(), p, ChangePasswordInput{
		CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword, Client: client(r),
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	u := p.User
	u.MustChangePassword = false
	httpx.JSON(w, http.StatusOK, sessionResponse{User: u.Profile(), Permissions: p.Permissions.List()})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: h.secureCookie,
	})
}

// ClientOf: IP + trình duyệt của request (module khác dùng để ghi nhật ký).
func ClientOf(r *http.Request) ClientInfo { return client(r) }

func client(r *http.Request) ClientInfo {
	return ClientInfo{IP: httpx.ClientIP(r), UserAgent: r.UserAgent()}
}

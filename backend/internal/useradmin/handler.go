package useradmin

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes: mọi API quản lý người dùng đều cần quyền user.manage.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequirePermission(rbac.UserManage))

		r.Get("/users", h.list)
		r.Post("/users", h.create)
		r.Get("/users/pending-counts", h.pendingCounts)
		r.Get("/users/{id}", h.get)
		r.Put("/users/{id}", h.updateProfile)
		r.Put("/users/{id}/roles", h.setRoles)
		r.Put("/users/{id}/permissions", h.setOverrides)
		r.Post("/users/{id}/approve", h.approve)
		r.Post("/users/{id}/reject", h.reject)
		r.Post("/users/{id}/lock", h.lock)
		r.Post("/users/{id}/unlock", h.unlock)
		r.Post("/users/{id}/reset-password", h.resetPassword)
		r.Post("/users/{id}/delete", h.delete)
		r.Get("/users/{id}/login-history", h.loginHistory)

		r.Get("/password-resets", h.resets)
		r.Post("/password-resets/{id}/reject", h.rejectReset)
	})
}

type reasonBody struct {
	Reason string `json:"reason"`
}

type rolesBody struct {
	RoleIDs []int64 `json:"role_ids"`
}

type overridesBody struct {
	Overrides []OverrideInput `json:"overrides"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := h.svc.List(r.Context(), ListInput{Query: q.Get("q"), Status: q.Get("status"), Page: httpx.PageParams(r)})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) pendingCounts(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.PendingCounts(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) resets(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Resets(r.Context(), r.URL.Query().Get("status"), httpx.PageParams(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		return h.svc.Get(r.Context(), id)
	})(w, r)
}

func (h *Handler) loginHistory(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		return h.svc.LoginHistory(r.Context(), id, httpx.PageParams(r))
	})(w, r)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	auth.Handle(201, func(r *http.Request, p *auth.Principal, _ int64, in *CreateInput) (any, error) {
		return h.svc.Create(r.Context(), p, *in, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *ProfileInput) (any, error) {
		return h.svc.UpdateProfile(r.Context(), p, id, *in)
	})(w, r)
}

func (h *Handler) setRoles(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *rolesBody) (any, error) {
		return h.svc.SetRoles(r.Context(), p, id, in.RoleIDs)
	})(w, r)
}

func (h *Handler) setOverrides(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *overridesBody) (any, error) {
		return h.svc.SetOverrides(r.Context(), p, id, in.Overrides)
	})(w, r)
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *rolesBody) (any, error) {
		return h.svc.Approve(r.Context(), p, id, in.RoleIDs, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) reject(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *reasonBody) (any, error) {
		return nil, h.svc.Reject(r.Context(), p, id, in.Reason, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) lock(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *reasonBody) (any, error) {
		return h.svc.Lock(r.Context(), p, id, in.Reason, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		return h.svc.Unlock(r.Context(), p, id, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		return h.svc.ResetPassword(r.Context(), p, id, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *reasonBody) (any, error) {
		return nil, h.svc.Delete(r.Context(), p, id, in.Reason, auth.ClientOf(r))
	})(w, r)
}

func (h *Handler) rejectReset(w http.ResponseWriter, r *http.Request) {
	auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *reasonBody) (any, error) {
		return nil, h.svc.RejectReset(r.Context(), p, id, in.Reason)
	})(w, r)
}

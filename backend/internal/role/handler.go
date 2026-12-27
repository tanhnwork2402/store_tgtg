package role

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes gắn API vào router đã qua RequireAuth.
//   - Xem danh sách vai trò / quyền: cần role.manage HOẶC user.manage (để gán vai trò cho người dùng).
//   - Tạo / sửa / xoá vai trò: cần role.manage.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAnyPermission(rbac.RoleManage, rbac.UserManage))
		r.Get("/permissions", h.permissions)
		r.Get("/roles", h.list)
	})
	r.Group(func(r chi.Router) {
		r.Use(auth.RequirePermission(rbac.RoleManage))
		r.Post("/roles", h.create)
		r.Get("/roles/{id}", h.get)
		r.Put("/roles/{id}", h.update)
		r.Post("/roles/{id}/delete", h.delete)
	})
}

func (h *Handler) permissions(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Permissions(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.List(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.IDParam(r, "id")
	if err == nil {
		var d *Detail
		if d, err = h.svc.Get(r.Context(), id); err == nil {
			httpx.JSON(w, http.StatusOK, d)
			return
		}
	}
	httpx.Error(w, r, err)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	d, err := h.svc.Create(r.Context(), auth.PrincipalFrom(r.Context()), in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.IDParam(r, "id")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	var in Input
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	d, err := h.svc.Update(r.Context(), auth.PrincipalFrom(r.Context()), id, in)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

type reasonRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.IDParam(r, "id")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	var req reasonRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.svc.Delete(r.Context(), auth.PrincipalFrom(r.Context()), id, req.Reason); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

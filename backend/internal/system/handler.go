package system

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
	"tgtg-sales/internal/settings"
)

// Service gom 3 chức năng quản trị. settings là bộ cache cấu hình dùng chung với auth
// (phải là CÙNG 1 đối tượng để Invalidate có tác dụng).
type Service struct {
	db       *gorm.DB
	settings *settings.Service
}

func NewService(gdb *gorm.DB, st *settings.Service) *Service {
	return &Service{db: gdb, settings: st}
}

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// trashPerms: có 1 trong các quyền quản lý danh mục là vào được thùng rác (chỉ thấy loại mình có quyền).
func trashPerms() []string {
	out := []string{}
	for _, k := range trashKinds {
		out = append(out, k.Perm)
	}
	return out
}

// Routes (router đã qua RequireAuth):
//
//	GET  /system/settings                   cấu hình (user.manage)
//	PUT  /system/settings                   lưu cấu hình (user.manage)
//	GET  /system/audit-logs                 nhật ký (audit.view) ?from=&to=&user_id=&action=&entity_type=&entity_id=&q=&page=
//	GET  /system/audit-logs/options         giá trị cho ô lọc (audit.view)
//	GET  /system/audit-logs/{id}            chi tiết (audit.view)
//	GET  /system/trash                      thùng rác ?kind=&q=&page= (1 trong các quyền quản lý)
//	GET  /system/trash/summary              số bản ghi theo loại
//	POST /system/trash/{kind}/{id}/restore  khôi phục (quyền quản lý của loại đó)
func (h *Handler) Routes(r chi.Router) {
	s := h.svc
	r.Route("/system", func(r chi.Router) {
		r.With(auth.RequirePermission(rbac.UserManage)).Group(func(r chi.Router) {
			r.Get("/settings", auth.Handle(200, func(r *http.Request, _ *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
				return s.GetSettings(r.Context())
			}))
			r.Put("/settings", auth.Handle(200, func(r *http.Request, p *auth.Principal, _ int64, in *Settings) (any, error) {
				return s.SaveSettings(r.Context(), p, *in)
			}))
		})
		r.With(auth.RequirePermission(rbac.AuditView)).Group(func(r chi.Router) {
			r.Get("/audit-logs", h.auditLogs)
			r.Get("/audit-logs/options", auth.Handle(200, func(r *http.Request, _ *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
				return s.AuditOptions(r.Context())
			}))
			r.Get("/audit-logs/{id}", auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
				return s.AuditLog(r.Context(), id)
			}))
		})
		r.With(auth.RequireAnyPermission(trashPerms()...)).Group(func(r chi.Router) {
			r.Get("/trash", auth.Handle(200, func(r *http.Request, p *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
				q := r.URL.Query()
				return s.Trash(r.Context(), p, TrashFilter{Kind: q.Get("kind"), Query: q.Get("q"), Page: httpx.PageParams(r)})
			}))
			r.Get("/trash/summary", auth.Handle(200, func(r *http.Request, p *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
				items, err := s.TrashSummary(r.Context(), p)
				return map[string]any{"items": items}, err
			}))
			r.Post("/trash/{kind}/{id}/restore", auth.Handle(http.StatusNoContent, func(r *http.Request, p *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
				return nil, s.Restore(r.Context(), p, chi.URLParam(r, "kind"), id, auth.ClientOf(r))
			}))
		})
	})
}

func (h *Handler) auditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := AuditFilter{
		From: q.Get("from"), To: q.Get("to"), Action: q.Get("action"), EntityType: q.Get("entity_type"),
		Query: q.Get("q"), Page: httpx.PageParams(r),
	}
	f.UserID, _ = strconv.ParseInt(q.Get("user_id"), 10, 64)
	f.EntityID, _ = strconv.ParseInt(q.Get("entity_id"), 10, 64)
	res, err := h.svc.AuditLogs(r.Context(), f)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

package order

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes gắn API phiếu (router đã qua RequireAuth):
//
//	GET  /orders                  danh sách (order.view)  ?q=&type=&status=&location_id=&from=&to=&mine=1&page=
//	GET  /orders/{id}             chi tiết (order.view)
//	GET  /orders/{id}/revisions   các phiên bản (order.view)
//	POST /orders/{id}/print       ghi nhận đã in (order.view)
//	POST /orders                  lập phiếu (order.create)
//	PUT  /orders/{id}             sửa trong ngày (order.update)
//	POST /orders/{id}/cancel      huỷ kèm lý do (order.cancel)
func (h *Handler) Routes(r chi.Router) {
	s := h.svc
	r.Route("/orders", func(r chi.Router) {
		r.With(auth.RequirePermission(rbac.OrderView)).Group(func(r chi.Router) {
			r.Get("/", h.list)
			r.Get("/{id}", auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
				return s.Get(r.Context(), id)
			}))
			r.Get("/{id}/revisions", auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
				items, err := s.Revisions(r.Context(), id)
				return map[string]any{"items": items}, err
			}))
			r.Post("/{id}/print", auth.Handle(http.StatusNoContent, func(r *http.Request, p *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
				return nil, s.Printed(r.Context(), p, id, auth.ClientOf(r))
			}))
		})
		r.With(auth.RequirePermission(rbac.OrderCreate)).Post("/",
			auth.Handle(http.StatusCreated, func(r *http.Request, p *auth.Principal, _ int64, in *Input) (any, error) {
				return s.Create(r.Context(), p, *in)
			}))
		r.With(auth.RequirePermission(rbac.OrderUpdate)).Put("/{id}",
			auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *Input) (any, error) {
				return s.Update(r.Context(), p, id, *in)
			}))
		r.With(auth.RequirePermission(rbac.OrderCancel)).Post("/{id}/cancel",
			auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *CancelInput) (any, error) {
				return s.Cancel(r.Context(), p, id, *in)
			}))
	})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := httpx.PageParams(r)
	f := Filter{
		Query: q.Get("q"), OrderType: q.Get("type"), Status: q.Get("status"),
		From: dateParam(q.Get("from")), To: dateParam(q.Get("to")),
	}
	if f.OrderType != TypeGeneral && f.OrderType != TypeCookedFood {
		f.OrderType = ""
	}
	if f.Status != StatusCompleted && f.Status != StatusCancelled {
		f.Status = ""
	}
	f.LocationID, _ = strconv.ParseInt(q.Get("location_id"), 10, 64)
	if q.Get("mine") == "1" {
		f.CreatedBy = auth.PrincipalFrom(r.Context()).User.ID
	}
	res, err := h.svc.List(r.Context(), f, page.Page, page.Size)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

// dateParam: chỉ nhận YYYY-MM-DD hợp lệ, sai thì bỏ qua bộ lọc.
func dateParam(s string) string {
	if _, err := ParseDate(s); err != nil {
		return ""
	}
	return s
}

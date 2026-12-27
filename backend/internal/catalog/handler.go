package catalog

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes gắn API danh mục (router đã qua RequireAuth).
//   - Đọc (GET): mọi người đã đăng nhập (màn hình lập phiếu cần danh mục). ?active=1 => chỉ mục đang hiện.
//   - Ghi: theo quyền của từng danh mục.
func (h *Handler) Routes(r chi.Router) {
	s := h.svc
	r.Get("/locations", list(s.Locations))
	r.Get("/suppliers", list(s.Suppliers))
	r.Get("/product-categories", list(s.Categories))
	r.Get("/units", list(s.Units))
	r.Get("/relationship-types", list(s.Relationships))
	r.Get("/products", h.products)
	r.Get("/products/{id}", auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		return s.Product(r.Context(), id)
	}))
	r.Get("/products/{id}/price-history", auth.Handle(200, func(r *http.Request, _ *auth.Principal, id int64, _ *httpx.NoBody) (any, error) {
		items, err := s.PriceHistory(r.Context(), id)
		return map[string]any{"items": items}, err
	}))

	writes(r, rbac.LocationManage, "/locations", locationRes, s.CreateLocation, s.UpdateLocation, s)
	writes(r, rbac.SupplierManage, "/suppliers", supplierRes, s.CreateSupplier, s.UpdateSupplier, s)
	writes(r, rbac.ProductManage, "/product-categories", categoryRes, s.CreateCategory, s.UpdateCategory, s)
	writes(r, rbac.ProductManage, "/units", unitRes, s.CreateUnit, s.UpdateUnit, s)
	writes(r, rbac.RelationshipManage, "/relationship-types", relationshipRes, s.CreateRelationship, s.UpdateRelationship, s)
	writes(r, rbac.ProductManage, "/products", productRes, s.CreateProduct, s.UpdateProduct, s)
	r.With(auth.RequirePermission(rbac.ProductPriceUpdate)).Post("/products/{id}/price",
		auth.Handle(200, func(r *http.Request, p *auth.Principal, id int64, in *PriceInput) (any, error) {
			return s.ChangePrice(r.Context(), p, id, *in)
		}))
}

// list: GET danh sách đơn giản (không phân trang - danh mục nhỏ) => {"items": [...]}.
func list[T any](fn func(ctx context.Context, activeOnly bool) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := fn(r.Context(), activeOnly(r))
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

func activeOnly(r *http.Request) bool {
	v := r.URL.Query().Get("active")
	return v == "1" || v == "true"
}

type activeBody struct {
	IsActive bool `json:"is_active"`
}

type reasonBody struct {
	Reason string `json:"reason"`
}

// writes gắn 4 API ghi chuẩn của 1 danh mục, cùng 1 quyền:
//
//	POST {path}               tạo
//	PUT  {path}/{id}          sửa
//	POST {path}/{id}/active   ẩn / hiện  {"is_active": false}
//	POST {path}/{id}/delete   xoá mềm    {"reason": "..."}
func writes[In, Out any](r chi.Router, perm, path string, res resource,
	create func(context.Context, *auth.Principal, In) (Out, error),
	update func(context.Context, *auth.Principal, int64, In) (Out, error), s *Service,
) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequirePermission(perm))
		r.Post(path, auth.Handle(http.StatusCreated, func(r *http.Request, p *auth.Principal, _ int64, in *In) (any, error) {
			return create(r.Context(), p, *in)
		}))
		r.Put(path+"/{id}", auth.Handle(http.StatusOK, func(r *http.Request, p *auth.Principal, id int64, in *In) (any, error) {
			return update(r.Context(), p, id, *in)
		}))
		r.Post(path+"/{id}/active", auth.Handle(http.StatusOK, func(r *http.Request, p *auth.Principal, id int64, in *activeBody) (any, error) {
			return nil, s.SetActive(r.Context(), p, res, id, in.IsActive)
		}))
		r.Post(path+"/{id}/delete", auth.Handle(http.StatusOK, func(r *http.Request, p *auth.Principal, id int64, in *reasonBody) (any, error) {
			return nil, s.Delete(r.Context(), p, res, id, in.Reason)
		}))
	})
}

func (h *Handler) products(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cat, _ := strconv.ParseInt(q.Get("category_id"), 10, 64)
	out, err := h.svc.Products(r.Context(), ProductFilter{
		Query: q.Get("q"), CategoryID: cat, OrderType: q.Get("order_type"), Active: q.Get("active"), Page: httpx.PageParams(r),
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

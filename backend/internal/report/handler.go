package report

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/go-chi/chi/v5"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/rbac"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes:
//
//	GET /reports/config              cấu hình in (report.view)
//	PUT /reports/config              lưu cấu hình in (report.export)
//	GET /reports/orders/{id}         bản in 1 phiếu (order.view)          ?format=json|pdf|xlsx
//	GET /reports/{key}               báo cáo (report.view; pdf/xlsx cần report.export)
//	    ?from=&to=&location_id=&type=TH|TPC|ALL&date=&hide_zero=1&format=json|pdf|xlsx
func (h *Handler) Routes(r chi.Router) {
	// GET /dashboard?from=&to=&location_id=&type=TH|TPC|ALL  số liệu bảng điều khiển (report.view)
	r.With(auth.RequirePermission(rbac.ReportView)).Get("/dashboard",
		auth.Handle(200, func(r *http.Request, _ *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
			req, err := ParseRequest(r.URL.Query().Get, h.svc.now())
			if err != nil {
				return nil, err
			}
			return h.svc.Dashboard(r.Context(), req)
		}))
	r.Route("/reports", func(r chi.Router) {
		r.With(auth.RequirePermission(rbac.ReportView)).Get("/config",
			auth.Handle(200, func(r *http.Request, _ *auth.Principal, _ int64, _ *httpx.NoBody) (any, error) {
				return LoadConfig(r.Context(), h.svc.db)
			}))
		r.With(auth.RequirePermission(rbac.ReportExport)).Put("/config",
			auth.Handle(200, func(r *http.Request, p *auth.Principal, _ int64, in *Config) (any, error) {
				return SaveConfig(r.Context(), h.svc.db, p.User.ID, *in)
			}))
		r.With(auth.RequirePermission(rbac.OrderView)).Get("/orders/{id}", h.order)
		r.With(auth.RequirePermission(rbac.ReportView)).Get("/{key}", h.report)
	})
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	format := formatOf(r)
	if format != "json" && !p.Permissions.Has(rbac.ReportExport) {
		httpx.Error(w, r, apperr.Forbidden("FORBIDDEN", "Bạn không có quyền xuất báo cáo"))
		return
	}
	req, err := ParseRequest(r.URL.Query().Get, h.svc.now())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	req.UserName = signerName(p)
	doc, err := h.svc.Build(r.Context(), chi.URLParam(r, "key"), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.write(w, r, p, doc, format, "reports", 0)
}

func (h *Handler) order(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	id, err := httpx.IDParam(r, "id")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	doc, err := h.svc.BuildOrder(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.write(w, r, p, doc, formatOf(r), "orders", id)
}

func formatOf(r *http.Request) string {
	switch f := strings.ToLower(r.URL.Query().Get("format")); f {
	case "pdf", "xlsx":
		return f
	}
	return "json"
}

// signerName: "Thiếu tá Nguyễn Văn A" (họ tên tự điền ở chỗ ký "Người lập").
func signerName(p *auth.Principal) string {
	if p == nil {
		return ""
	}
	return PersonName(p.User.Rank, p.User.FullName)
}

func (h *Handler) write(w http.ResponseWriter, r *http.Request, p *auth.Principal, doc *Doc, format, entity string, id int64) {
	if format == "json" {
		httpx.JSON(w, http.StatusOK, doc)
		return
	}
	var (
		data []byte
		err  error
		mime string
	)
	if format == "pdf" {
		mime = "application/pdf"
		data, err = RenderPDF(doc)
	} else {
		mime = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		data, err = RenderXLSX(doc)
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := logExport(r.Context(), h.svc.db, p, auth.ClientOf(r), entity, id, doc.Title+"."+format); err != nil {
		httpx.Error(w, r, err)
		return
	}
	name := doc.Title + "." + format
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", `attachment; filename="`+asciiName(name)+`"; filename*=UTF-8''`+url.PathEscape(name))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func logExport(ctx context.Context, gdb *gorm.DB, p *auth.Principal, c auth.ClientInfo, entity string, id int64, name string) error {
	return db.WithTx(ctx, gdb, p.User.ID, func(tx *gorm.DB) error {
		return audit.Log(tx, audit.Entry{UserID: p.User.ID, Username: p.User.Username, Action: audit.ActionExport,
			EntityType: entity, EntityID: id, Description: "Xuất " + name, IP: c.IP, UserAgent: c.UserAgent})
	})
}

// asciiName: tên file không dấu cho trình duyệt cũ ("Bảng kê" => "Bang ke").
func asciiName(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case r == 'đ':
			b.WriteRune('d')
		case r == 'Đ':
			b.WriteRune('D')
		case r < 128 && r != '"' && r != '\\' && r != '/' && unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

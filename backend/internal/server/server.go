// Package server lắp ráp ứng dụng: tạo service của từng module và gắn vào router.
// Đây là nơi DUY NHẤT biết tới mọi module => thêm module mới chỉ cần sửa ở đây.
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"

	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/catalog"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/health"
	"tgtg-sales/internal/httpx"
	"tgtg-sales/internal/order"
	"tgtg-sales/internal/report"
	"tgtg-sales/internal/role"
	"tgtg-sales/internal/settings"
	"tgtg-sales/internal/system"
	"tgtg-sales/internal/useradmin"
	"tgtg-sales/internal/webui"
)

// Deps: các phụ thuộc dùng chung truyền vào khi tạo router.
type Deps struct {
	DB      *gorm.DB
	Config  config.Config
	Version string
	// SettingsTTL: thời gian cache system_settings (0 = luôn đọc mới, dùng trong test).
	SettingsTTL time.Duration
}

// Services: các service đã khởi tạo (trả ra để test có thể dùng trực tiếp, ví dụ chỉnh đồng hồ).
type Services struct {
	Settings *settings.Service
	Auth     *auth.Service
}

// NewRouter tạo http.Handler cho toàn bộ ứng dụng.
func NewRouter(d Deps) (http.Handler, *Services, error) {
	st := settings.New(d.DB, d.SettingsTTL)
	authSvc, err := auth.NewService(d.DB, st)
	if err != nil {
		return nil, nil, err
	}
	authH := auth.NewHandler(authSvc, auth.Options{SecureCookie: d.Config.Server.SecureCookie})

	r := chi.NewRouter()
	r.Use(middleware.RequestID, httpx.RequestLogger, httpx.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Use(httpx.APIHeaders, httpx.RequireCSRFHeader)
		r.NotFound(httpx.NotFound)
		r.MethodNotAllowed(httpx.MethodNotAllowed)

		// API công khai
		r.Get("/health", health.Handler(d.DB, d.Version))
		r.Route("/auth", authH.Routes)

		// API nghiệp vụ: bắt buộc đăng nhập + đã đổi mật khẩu.
		// Các module sau (user, role, product, order...) gắn vào nhóm này.
		// Mỗi module tự gắn kiểm tra quyền (auth.RequirePermission) cho route của mình.
		r.Group(func(r chi.Router) {
			r.Use(authH.RequireAuth)
			role.NewHandler(role.NewService(d.DB)).Routes(r)
			useradmin.NewHandler(useradmin.NewService(d.DB)).Routes(r)
			catalog.NewHandler(catalog.NewService(d.DB)).Routes(r)
			order.NewHandler(order.NewService(d.DB)).Routes(r)
			report.NewHandler(report.NewService(d.DB)).Routes(r)
			system.NewHandler(system.NewService(d.DB, st)).Routes(r) // dùng chung st với auth để lưu cấu hình có hiệu lực ngay
		})
	})

	// Mọi đường dẫn khác /api: giao diện React nhúng sẵn trong file chạy.
	r.Handle("/*", webui.Handler())

	return r, &Services{Settings: st, Auth: authSvc}, nil
}

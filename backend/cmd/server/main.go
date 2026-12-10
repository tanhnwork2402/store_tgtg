// Chương trình chính: đọc cấu hình -> chuẩn bị CSDL -> chạy HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tgtg-sales/internal/bootstrap"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/health"
)

// version được gán lúc build: go build -ldflags "-X main.version=1.0.0"
var version = "dev"

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log); err != nil {
		log.Error("chương trình dừng do lỗi", "lỗi", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	// ctx bị huỷ khi người dùng bấm Ctrl+C (hoặc Windows gửi tín hiệu tắt) => tắt server êm.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, path, err := config.Load()
	if err != nil {
		return err
	}
	log.Info("đã đọc cấu hình", "file", path)

	gdb, err := bootstrap.Run(ctx, cfg, log)
	if err != nil {
		return err
	}
	if sqlDB, err := gdb.DB(); err == nil {
		defer sqlDB.Close()
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	r.Route("/api", func(r chi.Router) {
		r.Get("/health", health.Handler(gdb, version))
	})

	addr := net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Chạy server ở goroutine riêng (giống 1 luồng chạy song song), luồng chính chờ tín hiệu tắt.
	errCh := make(chan error, 1)
	go func() {
		log.Info("server đang chạy", "địa_chỉ", fmt.Sprintf("http://%s", addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("không mở được cổng %s (có thể đang bị chương trình khác dùng): %w", addr, err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("đang tắt server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

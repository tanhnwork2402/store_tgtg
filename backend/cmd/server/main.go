// Chương trình chính: đọc cấu hình -> chuẩn bị CSDL -> chạy HTTP server (kèm giao diện nhúng sẵn).
//
// Cách chạy (bản đóng gói Windows):
//
//	tgtg-sales.exe                 chạy bình thường, tự mở trình duyệt
//	tgtg-sales.exe --no-browser    chạy nhưng không mở trình duyệt (ví dụ chạy khi khởi động máy)
//	tgtg-sales.exe --reset-admin   đặt lại mật khẩu admin gốc về bootstrap.admin_password trong config.json rồi thoát
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"tgtg-sales/internal/bootstrap"
	"tgtg-sales/internal/config"
	"tgtg-sales/internal/server"
)

// version được gán lúc build: go build -ldflags "-X main.version=1.0.0".
// "dev" = đang phát triển (go run): không mở trình duyệt, không ghi file log.
var version = "dev"

type options struct {
	resetAdmin bool
	noBrowser  bool
}

func main() {
	var opt options
	flag.BoolVar(&opt.resetAdmin, "reset-admin", false, "đặt lại mật khẩu admin gốc về bootstrap.admin_password trong config.json rồi thoát")
	flag.BoolVar(&opt.noBrowser, "no-browser", false, "không tự mở trình duyệt")
	flag.Parse()

	setupConsole() // Windows: cho cửa sổ dòng lệnh hiện đúng tiếng Việt (UTF-8)

	out := io.Writer(os.Stdout)
	if version != "dev" {
		if f := openLogFile(); f != nil {
			defer f.Close()
			out = io.MultiWriter(os.Stdout, f) // vừa hiện trên màn hình vừa ghi file để tra lỗi về sau
		}
	}
	log := slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log) // các gói khác dùng slog.Default() sẽ ghi cùng định dạng
	log.Info("Hệ thống bán hàng TGTG", "phiên_bản", version)

	if err := run(log, opt); err != nil {
		log.Error("chương trình dừng do lỗi", "lỗi", err)
		waitBeforeExit() // bấm đúp mở .exe mà lỗi thì cửa sổ không tự đóng, để còn đọc được lỗi
		os.Exit(1)
	}
	if opt.resetAdmin {
		waitBeforeExit()
	}
}

func run(log *slog.Logger, opt options) error {
	// ctx bị huỷ khi người dùng bấm Ctrl+C (hoặc Windows gửi tín hiệu tắt) => tắt server êm.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, path, err := config.Load()
	if err != nil {
		return err
	}
	log.Info("đã đọc cấu hình", "file", path)

	addr := net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	url := browserURL(cfg.Server.Host, cfg.Server.Port)

	// Giữ cổng NGAY từ đầu: nếu chương trình đã chạy sẵn (bấm đúp 2 lần) thì chỉ mở trình duyệt rồi thoát.
	var ln net.Listener
	if !opt.resetAdmin {
		ln, err = net.Listen("tcp", addr)
		if err != nil {
			if alreadyRunning(url) {
				log.Info("chương trình đã chạy sẵn, mở trình duyệt", "địa_chỉ", url)
				if !opt.noBrowser {
					openBrowser(url)
				}
				return nil
			}
			return fmt.Errorf("không mở được cổng %s (có thể đang bị chương trình khác dùng, đổi server.port trong config.json): %w", addr, err)
		}
		defer ln.Close()
	}

	gdb, err := bootstrap.Run(ctx, cfg, log)
	if err != nil {
		return err
	}
	if sqlDB, err := gdb.DB(); err == nil {
		defer sqlDB.Close()
	}

	if opt.resetAdmin {
		name, err := bootstrap.ResetSystemAdmin(ctx, gdb, cfg.Bootstrap)
		if err != nil {
			return err
		}
		log.Warn("ĐÃ ĐẶT LẠI mật khẩu admin gốc về bootstrap.admin_password trong config.json. Đăng nhập rồi đổi mật khẩu mới ngay.",
			"tài_khoản", name)
		return nil
	}

	handler, _, err := server.NewRouter(server.Deps{
		DB: gdb, Config: cfg, Version: version, SettingsTTL: 30 * time.Second,
	})
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	// Chạy server ở goroutine riêng (giống 1 luồng chạy song song), luồng chính chờ tín hiệu tắt.
	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	log.Info("server đang chạy - mở trình duyệt vào địa chỉ này để dùng. ĐỪNG ĐÓNG cửa sổ này khi đang làm việc.", "địa_chỉ", url)
	if version != "dev" && !opt.noBrowser {
		openBrowser(url)
	}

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

// browserURL: địa chỉ mở trên chính máy chủ. Nghe ở 0.0.0.0 (cho máy khác trong mạng LAN vào) thì máy này vẫn mở 127.0.0.1.
func browserURL(host string, port int) string {
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port))
}

// alreadyRunning: cổng đang bận có phải do chính chương trình này (đã chạy trước đó) không.
func alreadyRunning(url string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	res, err := c.Get(url + "/api/health")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var body struct {
		AppVersion string `json:"app_version"`
	}
	return json.NewDecoder(res.Body).Decode(&body) == nil && body.AppVersion != ""
}

// openLogFile mở (ghi nối) file log theo tháng ở thư mục logs cạnh file .exe. Lỗi thì bỏ qua (chỉ in màn hình).
func openLogFile() *os.File {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	dir := filepath.Join(filepath.Dir(exe), "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(dir, "tgtg-sales-"+time.Now().Format("2006-01")+".log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	return f
}

//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func setupConsole() {}

func openBrowser(url string) {
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	_ = exec.Command(cmd, url).Start()
}

// Linux/macOS chạy từ terminal nên không cần giữ cửa sổ.
func waitBeforeExit() {}

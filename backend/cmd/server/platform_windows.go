package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// setupConsole chuyển cửa sổ dòng lệnh sang bảng mã UTF-8 (65001), nếu không chữ tiếng Việt sẽ bị lỗi font.
func setupConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(65001)
	_, _, _ = kernel32.NewProc("SetConsoleCP").Call(65001)
}

// openBrowser mở địa chỉ bằng trình duyệt mặc định của Windows.
func openBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// waitBeforeExit giữ cửa sổ lại cho tới khi bấm Enter (khi bấm đúp mở .exe, cửa sổ tự đóng ngay lúc thoát).
func waitBeforeExit() {
	fmt.Println()
	fmt.Println("Nhấn Enter để đóng cửa sổ...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

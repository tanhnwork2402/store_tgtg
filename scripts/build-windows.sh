#!/usr/bin/env bash
# Đóng gói bản chạy Windows (64-bit): 1 file tgtg-sales.exe đã nhúng sẵn giao diện + file cấu hình mẫu + hướng dẫn.
# Chạy trên Linux/macOS/Git Bash (cần Go và Node.js 24):  ./scripts/build-windows.sh
# Kết quả: dist/tgtg-sales-<phiên bản>-windows/ và file .zip cùng tên (chép sang máy Windows bằng USB).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${VERSION:-$(date +%Y.%m.%d)-$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo local)}"
NAME="tgtg-sales-$VERSION-windows"
OUT="$ROOT/dist/$NAME"
WEB="$ROOT/backend/internal/webui/dist"

# Sau khi build xong (kể cả lỗi giữa chừng) dọn giao diện đã chép, để chế độ phát triển (go run) không dùng bản cũ.
cleanup() { find "$WEB" -mindepth 1 ! -name README.md -exec rm -rf {} +; }
trap cleanup EXIT

echo "==> 1/4 Build giao diện (frontend)"
( cd "$ROOT/frontend" && { [ -d node_modules ] || npm ci; } && npm run build )

echo "==> 2/4 Nhúng giao diện vào backend"
cleanup
cp -r "$ROOT/frontend/dist/." "$WEB/"

echo "==> 3/4 Biên dịch tgtg-sales.exe (Windows 64-bit, phiên bản $VERSION)"
rm -rf "$OUT" "$ROOT/dist/$NAME.zip"
mkdir -p "$OUT"
# CGO_ENABLED=0: không cần trình biên dịch C, file .exe chạy độc lập (không cần cài thêm thư viện).
# -s -w: bỏ thông tin gỡ lỗi cho file nhỏ hơn; -trimpath: không lộ đường dẫn thư mục máy build.
( cd "$ROOT/backend" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$OUT/tgtg-sales.exe" ./cmd/server )

echo "==> 4/4 Gom file cấu hình, hướng dẫn, nén zip"
cp "$ROOT/packaging/windows/config.json" "$OUT/config.json"
cp "$ROOT/packaging/windows/Dat-lai-mat-khau-admin.bat" "$OUT/"
# Hướng dẫn: đổi xuống dòng sang kiểu Windows (CRLF) để mở bằng Notepad cũ vẫn đúng.
sed 's/$/\r/' "$ROOT/docs/huong-dan-cai-dat.md" > "$OUT/HUONG-DAN-CAI-DAT.txt"
( cd "$ROOT/dist" && zip -qr "$NAME.zip" "$NAME" )

echo
echo "Xong: $ROOT/dist/$NAME.zip"
ls -la "$OUT"

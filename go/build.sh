#!/bin/sh
# Linux / macOS / Git Bash on Windows
# 用法:
#   sh go/build.sh
#   sh go/build.sh --windows   # 额外编译本机 Windows 调试版

set -e

# UGOS sets GODEBUG=tlskyber=0. Go 1.27 removed that setting and exits at
# startup, so keep production builds on the last compatible toolchain.
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.4}"

WINDOWS_BUILD=0
if [ "$1" = "--windows" ] || [ "$1" = "-w" ]; then
  WINDOWS_BUILD=1
fi

ROOT=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
GO_DIR="$ROOT/go"
OUT_AMD64="$ROOT/frpc/rootfs_amd64/bin/frpc-server"
OUT_ARM64="$ROOT/frpc/rootfs_arm64/bin/frpc-server"

mkdir -p "$(dirname "$OUT_AMD64")" "$(dirname "$OUT_ARM64")"

build_linux() {
  arch=$1
  out=$2
  echo "==> build frpc-server (linux/$arch)"
  (
    cd "$GO_DIR"
    GOOS=linux GOARCH="$arch" CGO_ENABLED=0 \
      go build -trimpath -ldflags="-s -w" -o "$out" .
  )
}

build_linux amd64 "$OUT_AMD64"
build_linux arm64 "$OUT_ARM64"

chmod +x "$OUT_AMD64" "$OUT_ARM64"
for f in "$ROOT/frpc/rootfs_amd64/bin/frpc" "$ROOT/frpc/rootfs_arm64/bin/frpc"; do
  if [ -f "$f" ]; then
    chmod +x "$f"
  fi
done

if [ "$WINDOWS_BUILD" -eq 1 ]; then
  case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
      echo "==> build frpc-server (windows/amd64)"
      (
        cd "$GO_DIR"
        CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$GO_DIR/frpc-server.exe" .
      )
      ;;
    *)
      echo "skip windows build: not running on Windows shell"
      ;;
  esac
fi

echo ""
echo "done:"
ls -lh "$OUT_AMD64" "$OUT_ARM64" 2>/dev/null || dir "$OUT_AMD64" "$OUT_ARM64"
echo ""
echo "remember to copy frpc client binary to:"
echo "  frpc/rootfs_amd64/bin/frpc"
echo "  frpc/rootfs_arm64/bin/frpc"

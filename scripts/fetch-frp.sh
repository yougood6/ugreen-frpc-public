#!/bin/sh
set -eu

VERSION="${1:-0.72.1}"
ROOT=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
CACHE="${TMPDIR:-/tmp}/frp-$VERSION"
mkdir -p "$CACHE"

download() {
  name="$1"
  file="$CACHE/$name"
  if [ ! -f "$file" ]; then
    url="https://github.com/fatedier/frp/releases/download/v$VERSION/$name"
    echo "downloading $url"
    if command -v curl >/dev/null 2>&1; then
      curl -L --fail --retry 3 -o "$file" "$url"
    else
      wget -O "$file" "$url"
    fi
  fi
  echo "$file"
}

for arch in amd64 arm64; do
  name="frp_${VERSION}_linux_${arch}.tar.gz"
  file=$(download "$name")
  dir="$CACHE/linux-$arch"
  mkdir -p "$dir"
  tar -xzf "$file" -C "$dir"
  frpc=$(find "$dir" -type f -name frpc | head -n 1)
  if [ -z "$frpc" ]; then
    echo "frpc not found in $name" >&2
    exit 1
  fi
  install -m 755 "$frpc" "$ROOT/frpc/rootfs_$arch/bin/frpc"
  echo "  -> $ROOT/frpc/rootfs_$arch/bin/frpc"
done

echo ""
echo "done. frpc downloaded to rootfs_amd64 and rootfs_arm64."

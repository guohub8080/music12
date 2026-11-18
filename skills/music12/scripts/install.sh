#!/usr/bin/env bash
# music12 CLI 安装脚本——从 GitHub Releases 下载预编译二进制，带 sha256 校验。
# 无 Go 工具链依赖；支持 darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64。
set -euo pipefail

REPO="guohub8080/music12"
INSTALL_DIR="${MUSIC12_INSTALL_DIR:-$HOME/.local/bin}"

# ---- 定位最新版本（无 jq 依赖，grep 切第一个 tag 名）----
LATEST_URL="https://api.github.com/repos/${REPO}/releases/latest"
VERSION="$(curl -fsSL "$LATEST_URL" | grep -m1 '"tag_name"' | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/')"
if [ -z "$VERSION" ]; then
  echo "无法获取最新版本号（网络或 API 限流）" >&2
  exit 1
fi

# ---- 平台探测 ----
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$OS:$ARCH" in
  darwin:arm64)  PLATFORM="darwin_arm64" ;;
  darwin:x86_64) PLATFORM="darwin_amd64" ;;
  darwin:aarch64) PLATFORM="darwin_arm64" ;;
  linux:x86_64)  PLATFORM="linux_amd64" ;;
  linux:aarch64) PLATFORM="linux_arm64" ;;
  linux:arm64)   PLATFORM="linux_arm64" ;;
  MINGW*:x86_64) PLATFORM="windows_amd64" ;;
  *)
    echo "不支持的平台: $OS $ARCH" >&2
    echo "可用平台: darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64" >&2
    exit 1
    ;;
esac

# ---- 下载与校验 ----
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
ARCHIVE="music12_${VERSION#v}_${PLATFORM}.tar.gz"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "下载 ${ARCHIVE} …"
curl -fsSL -o "$TMP_DIR/$ARCHIVE" "${BASE_URL}/${ARCHIVE}"
curl -fsSL -o "$TMP_DIR/checksums.txt" "${BASE_URL}/checksums.txt"

(cd "$TMP_DIR" && grep " $ARCHIVE\$" checksums.txt | shasum -a 256 --check --status) || {
  echo "sha256 校验失败" >&2
  exit 1
}

tar -xzf "$TMP_DIR/$ARCHIVE" -C "$TMP_DIR"
mkdir -p "$INSTALL_DIR"
INSTALL_TARGET="$INSTALL_DIR/music12"
if [ "$PLATFORM" = "windows_amd64" ]; then
  INSTALL_TARGET="$INSTALL_DIR/music12.exe"
fi
mv "$TMP_DIR/music12" "$INSTALL_TARGET"
chmod +x "$INSTALL_TARGET"

echo "已安装 → $INSTALL_TARGET"
echo "版本: $VERSION"
if ! command -v "$INSTALL_TARGET" >/dev/null 2>&1 && ! echo ":$PATH:" | grep -q ":$INSTALL_DIR:"; then
  echo "提示: $INSTALL_DIR 不在 PATH 中，请自行加入" >&2
fi
"$INSTALL_TARGET" version

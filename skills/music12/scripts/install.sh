#!/usr/bin/env bash
# music12 CLI 安装脚本——从 GitHub Releases 下载预编译二进制，带 sha256 校验。
# 无 Go 工具链依赖；支持 darwin/linux/windows × amd64/arm64（对齐 .goreleaser.yml）。
set -euo pipefail

REPO="guohub8080/music12"
INSTALL_DIR="${MUSIC12_INSTALL_DIR:-$HOME/.local/bin}"

# ---- 定位最新版本（支持 MUSIC12_VERSION 显式指定，无 jq 依赖）----
VERSION="${MUSIC12_VERSION:-}"
if [ -z "$VERSION" ]; then
  LATEST_URL="https://api.github.com/repos/${REPO}/releases/latest"
  VERSION="$(curl -fsSL "$LATEST_URL" | grep -m1 '"tag_name"' | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/')"
fi
if [ -z "$VERSION" ]; then
  echo "无法获取最新版本号（网络或 API 限流，可通过 MUSIC12_VERSION=v6.0.0 显式指定）" >&2
  exit 1
fi

# ---- 平台探测（对齐 .goreleaser.yml: {{ title .Os }}_{{ .Arch }}）----
RAW_OS="$(uname -s)"
RAW_ARCH="$(uname -m)"

case "$RAW_OS" in
  Darwin|darwin) OS_TITLE="Darwin" ;;
  Linux|linux)   OS_TITLE="Linux" ;;
  MINGW*|MSYS*|CYGWIN*|Windows_NT) OS_TITLE="Windows" ;;
  *)
    echo "不支持的操作系统: $RAW_OS" >&2
    exit 1
    ;;
esac

case "$RAW_ARCH" in
  x86_64|amd64)  ARCH_NAME="amd64" ;;
  arm64|aarch64) ARCH_NAME="arm64" ;;
  *)
    echo "不支持的 CPU 架构: $RAW_ARCH" >&2
    exit 1
    ;;
esac

# ---- 下载 checksums.txt 并匹配精确归档文件名（兼容大小写）----
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

curl -fsSL -o "$WORK_DIR/checksums.txt" "${BASE_URL}/checksums.txt"

EXPECTED_REGEX="music12_${VERSION#v}_${OS_TITLE}_${ARCH_NAME}\\.tar\\.gz$"
ARCHIVE="$(grep -iE " ${EXPECTED_REGEX}" "$WORK_DIR/checksums.txt" | awk '{print $2}' | head -n 1 || true)"
if [ -z "$ARCHIVE" ]; then
  ARCHIVE="music12_${VERSION#v}_${OS_TITLE}_${ARCH_NAME}.tar.gz"
fi

echo "下载 ${ARCHIVE} (${VERSION}) …"
curl -fsSL -o "$WORK_DIR/$ARCHIVE" "${BASE_URL}/${ARCHIVE}"

# ---- SHA-256 校验（兼容 Linux sha256sum 与 macOS shasum）----
MATCH_LINE="$(grep -F " ${ARCHIVE}" "$WORK_DIR/checksums.txt" | head -n 1 || true)"
if [ -z "$MATCH_LINE" ]; then
  echo "在 checksums.txt 中未找到 ${ARCHIVE} 的校验记录" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  (cd "$WORK_DIR" && printf '%s\n' "$MATCH_LINE" | sha256sum --check --status) || {
    echo "sha256 校验失败" >&2
    exit 1
  }
elif command -v shasum >/dev/null 2>&1; then
  (cd "$WORK_DIR" && printf '%s\n' "$MATCH_LINE" | shasum -a 256 --check --status) || {
    echo "sha256 校验失败" >&2
    exit 1
  }
else
  echo "未检测到 sha256sum 或 shasum，无法执行完整性校验" >&2
  exit 1
fi

tar -xzf "$WORK_DIR/$ARCHIVE" -C "$WORK_DIR"
mkdir -p "$INSTALL_DIR"

BIN_NAME="music12"
if [ "$OS_TITLE" = "Windows" ]; then
  BIN_NAME="music12.exe"
fi

if [ -f "$WORK_DIR/$BIN_NAME" ]; then
  SRC_BIN="$WORK_DIR/$BIN_NAME"
elif [ -f "$WORK_DIR/music12" ]; then
  SRC_BIN="$WORK_DIR/music12"
else
  echo "归档内未找到可执行文件 ${BIN_NAME}" >&2
  exit 1
fi

INSTALL_TARGET="$INSTALL_DIR/$BIN_NAME"
mv "$SRC_BIN" "$INSTALL_TARGET"
chmod +x "$INSTALL_TARGET"

echo "已安装 → $INSTALL_TARGET"
echo "版本: $VERSION"
if ! echo ":$PATH:" | grep -q ":$INSTALL_DIR:"; then
  echo "提示: $INSTALL_DIR 不在 PATH 中，请将其加入 PATH" >&2
fi
"$INSTALL_TARGET" version

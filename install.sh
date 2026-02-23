#!/usr/bin/env sh
set -eu

REPO="${REPO:-YOUR_ORG/codemagic}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

uname_s="$(uname -s)"
uname_m="$(uname -m)"

case "$uname_s" in
  Darwin) os="darwin" ;;
  Linux) os="linux" ;;
  *) echo "unsupported OS: $uname_s" >&2; exit 1 ;;
esac

case "$uname_m" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) echo "unsupported architecture: $uname_m" >&2; exit 1 ;;
esac

if [ -n "${VERSION:-}" ]; then
  version="$VERSION"
else
  version="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
fi

if [ -z "${version:-}" ]; then
  echo "failed to resolve release version" >&2
  exit 1
fi

archive="codemagic_${version#v}_${os}_${arch}.tar.gz"
url="https://github.com/$REPO/releases/download/$version/$archive"

mkdir -p "$INSTALL_DIR"
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

curl -fsSL "$url" -o "$tmpdir/$archive"
tar -xzf "$tmpdir/$archive" -C "$tmpdir"

install "$tmpdir/codemagic" "$INSTALL_DIR/codemagic"
if [ -f "$tmpdir/cmg" ]; then
  install "$tmpdir/cmg" "$INSTALL_DIR/cmg"
fi

echo "installed: $INSTALL_DIR/codemagic"
echo "optional alias: $INSTALL_DIR/cmg"
echo "make sure $INSTALL_DIR is in PATH"

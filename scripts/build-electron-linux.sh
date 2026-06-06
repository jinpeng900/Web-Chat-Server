#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DESKTOP_DIR="$ROOT_DIR/desktop"
RES_DIR="$DESKTOP_DIR/resources"

rm -rf "$RES_DIR"
mkdir -p "$RES_DIR/bin" "$RES_DIR/config" "$RES_DIR/web" "$RES_DIR/uploads"

echo "Building Go backend for Linux..."
(
  cd "$ROOT_DIR/code"
  GOCACHE="${GOCACHE:-/tmp/go-build-cache}" go build -buildvcs=false -o "$RES_DIR/bin/chat-server" ./cmd/api
)

echo "Copying desktop resources..."
cp -a "$ROOT_DIR/web/." "$RES_DIR/web/"
cp -a "$ROOT_DIR/config/." "$RES_DIR/config/"

if [ -f "$ROOT_DIR/code/.env" ]; then
  cp "$ROOT_DIR/code/.env" "$RES_DIR/.env"
fi

if [ -d "$ROOT_DIR/uploads" ]; then
  cp -a "$ROOT_DIR/uploads/." "$RES_DIR/uploads/"
fi

chmod +x "$RES_DIR/bin/chat-server"

echo "Installing Electron dependencies..."
(
  cd "$DESKTOP_DIR"
  NPM_CONFIG_CACHE="${NPM_CONFIG_CACHE:-/tmp/npm-cache}" \
    ELECTRON_MIRROR="${ELECTRON_MIRROR:-https://npmmirror.com/mirrors/electron/}" \
    npm install --registry="${NPM_REGISTRY:-https://registry.npmmirror.com}" --foreground-scripts

  NPM_CONFIG_CACHE="${NPM_CONFIG_CACHE:-/tmp/npm-cache}" \
    ELECTRON_MIRROR="${ELECTRON_MIRROR:-https://npmmirror.com/mirrors/electron/}" \
    npm run dist:linux
)

echo "Electron Linux package created:"
find "$ROOT_DIR/dist-electron" -maxdepth 2 -type f -o -type d | sort

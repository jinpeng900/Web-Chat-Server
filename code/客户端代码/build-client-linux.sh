#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLIENT_DIR="$ROOT_DIR/desktop-client"

rm -rf "$ROOT_DIR/dist-client-electron"

echo "Installing Electron client dependencies..."
(
  cd "$CLIENT_DIR"
  NPM_CONFIG_CACHE="${NPM_CONFIG_CACHE:-/tmp/npm-cache}" \
    ELECTRON_MIRROR="${ELECTRON_MIRROR:-https://npmmirror.com/mirrors/electron/}" \
    npm install --registry="${NPM_REGISTRY:-https://registry.npmmirror.com}" --foreground-scripts

  NPM_CONFIG_CACHE="${NPM_CONFIG_CACHE:-/tmp/npm-cache}" \
    ELECTRON_MIRROR="${ELECTRON_MIRROR:-https://npmmirror.com/mirrors/electron/}" \
    npm run dist:linux
)

cp "$CLIENT_DIR/client.env" "$ROOT_DIR/dist-client-electron/client.env"
tar -C "$ROOT_DIR/dist-client-electron" -czf "$ROOT_DIR/dist-client-electron/ChatClient-linux-unpacked.tar.gz" linux-unpacked client.env

echo "Client Linux package created:"
ls -lh "$ROOT_DIR"/dist-client-electron/ChatClient-*.AppImage "$ROOT_DIR"/dist-client-electron/ChatClient-linux-unpacked.tar.gz

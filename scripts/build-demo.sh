#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist/chat-demo"
WIN_DIST_DIR="$ROOT_DIR/dist/chat-demo-windows"

rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR/bin" "$DIST_DIR/config" "$DIST_DIR/web" "$DIST_DIR/uploads"

echo "Building chat-server..."
(
  cd "$ROOT_DIR/code"
  GOCACHE="${GOCACHE:-/tmp/go-build-cache}" go build -buildvcs=false -o "$DIST_DIR/bin/chat-server" ./cmd/api
)

echo "Copying web assets and config..."
cp -a "$ROOT_DIR/web/." "$DIST_DIR/web/"
cp -a "$ROOT_DIR/config/." "$DIST_DIR/config/"

if [ -f "$ROOT_DIR/code/.env" ]; then
  cp "$ROOT_DIR/code/.env" "$DIST_DIR/.env"
fi

if [ -d "$ROOT_DIR/uploads" ]; then
  cp -a "$ROOT_DIR/uploads/." "$DIST_DIR/uploads/"
fi

cat > "$DIST_DIR/start.sh" <<'SCRIPT'
#!/usr/bin/env bash
set -euo pipefail

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

export CHAT_CONFIG="${CHAT_CONFIG:-$APP_DIR/config/config.yaml}"
export CHAT_WEB_DIR="${CHAT_WEB_DIR:-$APP_DIR/web}"
export CHAT_UPLOAD_DIR="${CHAT_UPLOAD_DIR:-$APP_DIR/uploads}"

cd "$APP_DIR/bin"
exec ./chat-server
SCRIPT

cat > "$DIST_DIR/chat-demo.sh" <<'SCRIPT'
#!/usr/bin/env bash
set -euo pipefail

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RUNTIME_DIR="$APP_DIR/runtime"
LOG_DIR="$APP_DIR/logs"
PID_FILE="$RUNTIME_DIR/chat-server.pid"
LOG_FILE="$LOG_DIR/chat-server.log"
ADDR_FILE="$RUNTIME_DIR/api_addr"

mkdir -p "$RUNTIME_DIR" "$LOG_DIR"

api_addr() {
  if [ -n "${CHAT_API_ADDR:-}" ]; then
    printf '%s\n' "$CHAT_API_ADDR"
    return
  fi
  if [ -f "$ADDR_FILE" ]; then
    local saved_addr
    saved_addr="$(cat "$ADDR_FILE")"
    if [ -n "$saved_addr" ]; then
      printf '%s\n' "$saved_addr"
      return
    fi
  fi
  if [ -f "$APP_DIR/.env" ]; then
    local env_addr
    env_addr="$(grep -E '^CHAT_API_ADDR=' "$APP_DIR/.env" | tail -n 1 | cut -d= -f2- || true)"
    if [ -n "$env_addr" ]; then
      printf '%s\n' "$env_addr"
      return
    fi
  fi
  printf '127.0.0.1:8080\n'
}

public_url() {
  local addr host port
  addr="$(api_addr)"
  host="${addr%:*}"
  port="${addr##*:}"
  if [ "$host" = "0.0.0.0" ] || [ "$host" = "::" ]; then
    host="127.0.0.1"
  fi
  printf 'http://%s:%s/\n' "$host" "$port"
}

is_running() {
  if [ ! -f "$PID_FILE" ]; then
    return 1
  fi
  local pid
  pid="$(cat "$PID_FILE")"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

start() {
  if is_running; then
    echo "chat-demo is already running: $(public_url)"
    echo "pid: $(cat "$PID_FILE")"
    return
  fi

  export CHAT_CONFIG="${CHAT_CONFIG:-$APP_DIR/config/config.yaml}"
  export CHAT_WEB_DIR="${CHAT_WEB_DIR:-$APP_DIR/web}"
  export CHAT_UPLOAD_DIR="${CHAT_UPLOAD_DIR:-$APP_DIR/uploads}"
  printf '%s\n' "$(api_addr)" > "$ADDR_FILE"

  (
    cd "$APP_DIR/bin"
    nohup ./chat-server >> "$LOG_FILE" 2>&1 &
    echo $! > "$PID_FILE"
  )

  sleep 0.5
  if ! is_running; then
    echo "chat-demo failed to start. Recent logs:"
    tail -n 30 "$LOG_FILE" 2>/dev/null || true
    rm -f "$PID_FILE"
    return 1
  fi

  echo "chat-demo started."
  echo "url: $(public_url)"
  echo "pid: $(cat "$PID_FILE")"
  echo "log: $LOG_FILE"
}

stop() {
  if ! is_running; then
    echo "chat-demo is not running."
    rm -f "$PID_FILE"
    return
  fi
  local pid
  pid="$(cat "$PID_FILE")"
  kill "$pid" 2>/dev/null || true
  for _ in $(seq 1 20); do
    if ! kill -0 "$pid" 2>/dev/null; then
      rm -f "$PID_FILE"
      echo "chat-demo stopped."
      return
    fi
    sleep 0.1
  done
  kill -9 "$pid" 2>/dev/null || true
  rm -f "$PID_FILE"
  echo "chat-demo stopped."
}

status() {
  if is_running; then
    echo "chat-demo is running."
    echo "url: $(public_url)"
    echo "pid: $(cat "$PID_FILE")"
    echo "log: $LOG_FILE"
    return
  fi
  echo "chat-demo is not running."
}

logs() {
  touch "$LOG_FILE"
  tail -n "${2:-80}" "$LOG_FILE"
}

case "${1:-start}" in
  start)
    start
    ;;
  stop)
    stop
    ;;
  restart)
    stop
    start
    ;;
  status)
    status
    ;;
  logs)
    logs "$@"
    ;;
  url)
    public_url
    ;;
  *)
    echo "Usage: $0 {start|stop|restart|status|logs|url}"
    exit 2
    ;;
esac
SCRIPT

cat > "$DIST_DIR/README.md" <<'README'
# Chat Demo

这个 demo 包复用本机已有 MySQL 和 Redis，不会初始化或覆盖数据库。

## 前置条件

- MySQL 已启动，且 `config/config.yaml` 中的 DSN 可连接。
- Redis 已启动，默认 `127.0.0.1:6379`。
- 数据库表结构已经存在。

## 启动

后台启动，推荐：

```bash
./chat-demo.sh start
```

查看状态：

```bash
./chat-demo.sh status
```

停止：

```bash
./chat-demo.sh stop
```

查看日志：

```bash
./chat-demo.sh logs
```

前台启动，适合调试：

```bash
./start.sh
```

浏览器访问：

```text
http://127.0.0.1:8080/
```

## 配置

默认读取：

```text
config/config.yaml
```

如果包根目录存在 `.env`，会自动覆盖本机敏感配置，例如 MySQL 用户名和密码。

如果要临时覆盖配置：

```bash
CHAT_CONFIG=/path/to/config.yaml ./chat-demo.sh start
```

如果默认端口被占用：

```bash
CHAT_API_ADDR=127.0.0.1:18080 ./chat-demo.sh start
```
README

chmod +x "$DIST_DIR/start.sh" "$DIST_DIR/bin/chat-server"
chmod +x "$DIST_DIR/chat-demo.sh"

echo "Demo package created:"
echo "$DIST_DIR"

echo "Building Windows demo..."
rm -rf "$WIN_DIST_DIR"
mkdir -p "$WIN_DIST_DIR/bin" "$WIN_DIST_DIR/config" "$WIN_DIST_DIR/web" "$WIN_DIST_DIR/uploads"
(
  cd "$ROOT_DIR/code"
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOCACHE="${GOCACHE:-/tmp/go-build-cache}" go build -buildvcs=false -o "$WIN_DIST_DIR/bin/chat-server.exe" ./cmd/api
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOCACHE="${GOCACHE:-/tmp/go-build-cache}" go build -buildvcs=false -o "$WIN_DIST_DIR/chat-demo.exe" ./cmd/demo-launcher
)

cp -a "$ROOT_DIR/web/." "$WIN_DIST_DIR/web/"
cp -a "$ROOT_DIR/config/." "$WIN_DIST_DIR/config/"

if [ -f "$ROOT_DIR/code/.env" ]; then
  cp "$ROOT_DIR/code/.env" "$WIN_DIST_DIR/.env"
fi

if [ -d "$ROOT_DIR/uploads" ]; then
  cp -a "$ROOT_DIR/uploads/." "$WIN_DIST_DIR/uploads/"
fi

cat > "$WIN_DIST_DIR/README.md" <<'README'
# Chat Demo Windows

这个包提供 Windows 可双击启动器：

```text
chat-demo.exe
```

双击后会启动 `bin/chat-server.exe`，等待服务可用后自动打开浏览器。

## 前置条件

- MySQL 已启动，且 `.env` 或 `config/config.yaml` 中的 DSN 可连接。
- Redis 已启动，默认 `127.0.0.1:6379`。
- 数据库表结构已经存在。

## 端口

默认读取 `.env` 中的 `CHAT_API_ADDR`。如果端口被占用，可以修改 `.env`：

```env
CHAT_API_ADDR=127.0.0.1:18080
```

## 日志

运行日志在：

```text
logs/chat-server.log
```

## 注意

这个包复用本机已有 MySQL 和 Redis，不会初始化或覆盖数据库。
README

echo "Windows demo package created:"
echo "$WIN_DIST_DIR"

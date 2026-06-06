# Go 后端说明

这个目录用于实现聊天服务器后端逻辑。前端 JavaScript 只负责调用 HTTP API 和处理页面交互，不直接实现注册、登录、忘记密码、数据库读写等核心业务。

## 当前已实现

- `cmd/api/main.go`：HTTP API 服务入口，同时托管 `../web` 静态页面。
- `internal/config`：读取 `../config/config.yaml`，也支持环境变量覆盖。
- `internal/db`：初始化 MySQL 连接池。
- `internal/handler`：接收 HTTP 请求、解析 JSON、返回统一响应。
- `internal/service`：实现注册、登录、当前用户、忘记密码、重置密码业务规则。
- `internal/repository`：封装 `users` 表的 MySQL 读写。
- `internal/pkg/password`：密码哈希和校验，密码不会明文入库。
- `internal/pkg/token`：登录令牌生成和校验。

## 已开放接口

```text
POST /api/register
POST /api/login
POST /api/password/forgot
POST /api/password/reset
GET  /api/users/me
```

## 启动方式

先执行数据库初始化脚本：

```bash
mysql -u root -p < ../migrations/001_init.sql
```

复制 `.env.example` 为 `.env`，并填写本机 MySQL 账号密码：

```bash
cp .env.example .env
```

常用配置：

```env
CHAT_MYSQL_HOST=127.0.0.1
CHAT_MYSQL_PORT=3306
CHAT_MYSQL_USER=root
CHAT_MYSQL_PASSWORD=你的MySQL密码
CHAT_MYSQL_DATABASE=chat_server
CHAT_JWT_SECRET=please-change-this-secret
```

如果你更熟悉 MySQL DSN，也可以直接在 `.env` 中写：

```env
CHAT_MYSQL_DSN=root:你的MySQL密码@tcp(127.0.0.1:3306)/chat_server?charset=utf8mb4&parseTime=true&loc=Local
```

配置优先级：

```text
系统环境变量 > code/.env > config/config.yaml > 默认配置
```

联网环境中第一次启动前整理依赖：

```bash
go mod tidy
```

启动 API 服务：

```bash
go run ./cmd/api
```

浏览器访问：

```text
http://127.0.0.1:8080/
```

## 前后端边界

- Go 后端负责参数校验、密码哈希、token、数据库连接、数据库读写、业务错误码。
- JS 负责表单校验、发送 `fetch` 请求、保存 `access_token`、页面跳转和错误提示。
- 前端不能直接连接 MySQL，也不能在 JS 中决定用户是否登录成功。

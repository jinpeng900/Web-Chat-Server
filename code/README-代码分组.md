# code 代码分组说明

为了上传和查看更清楚，`code/` 里新增了两个整理目录：

```text
服务端代码/
客户端代码/
```

## 服务端代码

```text
服务端代码/
```

内容：

- Go API 服务
- WebSocket 服务
- MySQL 访问
- Redis 在线状态
- 文件上传接口
- 群聊、好友、聊天业务

启动方式：

```bash
cd 服务端代码
go run ./cmd/api
```

注意：

- 已排除本机敏感配置 `.env`。
- 需要按实际环境创建 `.env` 或修改配置。
- 服务端需要 MySQL 和 Redis。

## 客户端代码

```text
客户端代码/
```

内容：

- 纯客户端 Electron 壳
- 只连接远程服务端地址
- 不启动 Go 后端
- 不需要 MySQL
- 不需要 Redis

客户端配置：

```text
客户端代码/client.env
```

打包方式：

```bash
cd 客户端代码
npm install
npm run dist:linux
```

或者使用项目根目录脚本：

```bash
./scripts/build-client-linux.sh
```

## 原始代码目录

`code/` 根目录下原有的：

```text
cmd/
internal/
go.mod
go.sum
```

仍然保留，用于当前项目现有构建和开发，不建议直接删除。

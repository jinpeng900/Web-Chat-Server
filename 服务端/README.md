# 服务端

这个目录是聊天系统服务端部分，负责：

- 提供网页静态资源
- 提供 `/api` 接口
- 提供 `/ws` 实时通信
- 连接 MySQL
- 连接 Redis
- 保存和读取上传文件

## 目录

```text
后端源码/    Go 后端源码
网页前端/    HTML / CSS / JS 页面
配置/        config.yaml 示例配置
数据库/      MySQL 初始化 SQL
Redis部署/   Redis docker-compose 和 redis.conf
脚本/        服务端相关打包脚本
```

## 本机启动

先准备 MySQL 和 Redis，然后进入：

```bash
cd 后端源码
go run ./cmd/api
```

当前建议监听：

```env
CHAT_API_ADDR=0.0.0.0:18081
```

本机访问：

```text
http://127.0.0.1:18081/
```

局域网访问：

```text
http://服务端电脑IP:18081/
```

## 注意

- `后端源码/.env` 没有复制进来，避免上传本机数据库密码。
- 上传前请根据实际服务器创建 `.env`。
- MySQL 和 Redis 不建议暴露到公网。

# Redis 配置说明

## 1. 配置文件位置

后端服务读取统一配置：

```text
config/config.yaml
```

Redis 本地部署配置：

```text
deploy/redis/redis.conf
deploy/redis/docker-compose.yml
```

## 2. 后端 Redis 配置

`config/config.yaml` 中 Redis 配置如下：

```yaml
redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0
  key_prefix: "chat:"
  pool_size: 20
  min_idle_conns: 5
  dial_timeout_seconds: 5
  read_timeout_seconds: 3
  write_timeout_seconds: 3
  online_ttl_seconds: 60
  dedup_ttl_seconds: 86400
  rate_limit_ttl_seconds: 60
```

字段说明：

- `addr`：Redis 地址。
- `password`：Redis 密码，本地开发可以为空。
- `db`：Redis 数据库编号。
- `key_prefix`：业务 key 前缀，避免和其他项目冲突。
- `pool_size`：连接池大小。
- `min_idle_conns`：最小空闲连接数。
- `dial_timeout_seconds`：连接超时时间。
- `read_timeout_seconds`：读超时时间。
- `write_timeout_seconds`：写超时时间。
- `online_ttl_seconds`：在线状态 TTL。
- `dedup_ttl_seconds`：消息幂等去重 TTL。
- `rate_limit_ttl_seconds`：限流 key TTL。

## 3. Redis Key 约定

实际 key 统一加 `chat:` 前缀。

### 3.1 用户在线状态

```text
chat:online:user:{user_id} -> node_id
```

示例：

```text
chat:online:user:10001 -> ws-node-1
```

TTL：

```text
60 秒
```

用途：

- 判断用户是否在线。
- 判断用户连接在哪个 WebSocket 节点。

### 3.2 节点在线用户集合

```text
chat:online:node:{node_id} -> Set(user_id)
```

示例：

```text
chat:online:node:ws-node-1
```

用途：

- 统计节点在线人数。
- 节点退出时批量清理在线用户。

### 3.3 消息幂等去重

```text
chat:msg:dedup:{sender_id}:{client_msg_id} -> message_id
```

TTL：

```text
86400 秒
```

用途：

- 防止浏览器断线重发导致重复消息。
- 如果 key 已存在，直接返回已有 `message_id`。

### 3.4 限流

```text
chat:rate:{action}:{id}:{window} -> count
```

示例：

```text
chat:rate:send_message:10001:20260601165000
chat:rate:group_message:40001:20260601165000
```

用途：

- 限制单用户发送消息频率。
- 限制单群消息入口频率。
- 限制文件上传频率。

## 4. 本地启动 Redis

进入 Redis 部署目录：

```bash
cd 网络聊天服务器-基于go/deploy/redis
```

使用 Docker Compose 启动：

```bash
docker compose up -d
```

查看容器：

```bash
docker ps
```

测试连接：

```bash
redis-cli -h 127.0.0.1 -p 6379 ping
```

返回：

```text
PONG
```

## 5. 不使用 Docker 的启动方式

如果本机已经安装 Redis：

```bash
redis-server 网络聊天服务器-基于go/deploy/redis/redis.conf
```

测试：

```bash
redis-cli ping
```

## 6. Go 客户端建议

推荐使用：

```text
github.com/redis/go-redis/v9
```

初始化示例：

```go
rdb := redis.NewClient(&redis.Options{
    Addr:         cfg.Redis.Addr,
    Password:     cfg.Redis.Password,
    DB:           cfg.Redis.DB,
    PoolSize:     cfg.Redis.PoolSize,
    MinIdleConns: cfg.Redis.MinIdleConns,
})
```

连接测试：

```go
if err := rdb.Ping(ctx).Err(); err != nil {
    return err
}
```

## 7. 在线状态写入示例

用户 WebSocket 建连后：

```text
SET chat:online:user:{user_id} {node_id} EX 60
SADD chat:online:node:{node_id} {user_id}
```

心跳成功后：

```text
EXPIRE chat:online:user:{user_id} 60
```

连接断开后：

```text
DEL chat:online:user:{user_id}
SREM chat:online:node:{node_id} {user_id}
```

## 8. 开发环境建议

- 本地开发可以不设置 Redis 密码。
- 如果 Redis 暴露到公网，必须设置密码并限制访问来源。
- Redis 只保存临时状态，核心数据必须写入 MySQL。
- Redis key 必须设置合理 TTL，避免长期堆积。

# Redis 设计文档

## 1. 设计目标

Redis 用于承载聊天系统中的高频、临时、可重建数据，降低 MySQL 压力，并支持多实例部署下的在线状态和跨节点路由。

Redis 不作为最终数据源。用户、好友、群、消息、文件、通知等核心数据仍以 MySQL 为准。

适合放入 Redis 的数据：

- 用户在线状态
- 用户连接所在 WebSocket 节点
- 用户最近会话列表缓存
- 登录 token 或 session
- 短期验证码、限流计数
- 消息幂等去重 key

## 2. Redis 使用边界

Redis 保存的是缓存和运行态数据：

```text
MySQL：长期可靠存储
Redis：高频缓存、在线状态、临时状态
```

不能只存在 Redis 的数据：

- 正式聊天消息
- 文件元数据
- 好友关系
- 群成员关系
- 全站通知正文

这些数据必须写入 MySQL。

## 3. Key 设计

### 3.1 用户在线状态

```text
online:user:{user_id} -> node_id
```

示例：

```text
online:user:10001 -> ws-node-1
```

说明：

- 表示用户当前在哪个 WebSocket 节点在线。
- 设置 TTL，例如 60 秒。
- WebSocket 节点通过心跳定期续期。
- 连接断开时主动删除。
- 如果节点异常退出，TTL 到期后自动下线。

### 3.2 节点连接用户集合

```text
online:node:{node_id} -> Set(user_id)
```

示例：

```text
online:node:ws-node-1 = {10001, 10002, 10003}
```

用途：

- 统计某个节点上的在线用户。
- 节点下线时批量清理在线状态。
- 监控连接分布是否均衡。

### 3.3 登录 token

```text
token:{token} -> user_id
```

说明：

- 如果使用 JWT，可以不依赖 Redis 保存 token。
- 如果使用服务端 Session，可以用 Redis 保存 token 到用户 ID 的映射。
- 需要设置过期时间。

### 3.4 消息幂等去重

```text
msg:dedup:{sender_id}:{client_msg_id} -> message_id
```

说明：

- 浏览器发送消息时携带 `client_msg_id`。
- 服务端先检查该 key 是否存在。
- 如果存在，说明重复发送，直接返回之前的 `message_id`。
- 如果不存在，正常落库后写入该 key。
- 设置较短 TTL，例如 24 小时。

### 3.5 接口限流

```text
rate:{action}:{user_id}:{window} -> count
```

示例：

```text
rate:send_message:10001:202606011030 -> 18
```

用途：

- 限制用户短时间内发送消息过快。
- 限制文件上传频率。
- 限制登录失败次数。

## 4. 在线状态流程

### 4.1 WebSocket 建连

1. 浏览器携带 token 建立 WebSocket。
2. 服务端校验 token，得到 `user_id`。
3. 当前 WebSocket 节点生成或读取 `node_id`。
4. 写入 Redis：

```text
SET online:user:{user_id} {node_id} EX 60
SADD online:node:{node_id} {user_id}
```

5. 节点本地连接管理器保存 `user_id -> connection`。

### 4.2 心跳续期

客户端或服务端定期发送 ping/pong。

每次心跳成功后续期：

```text
EXPIRE online:user:{user_id} 60
```

如果连接断开：

```text
DEL online:user:{user_id}
SREM online:node:{node_id} {user_id}
```

### 4.3 查询用户是否在线

```text
GET online:user:{user_id}
```

返回值为空表示离线。

返回节点 ID 表示在线，并且可以知道应该向哪个 WebSocket 节点投递消息。

## 5. 多实例路由

多实例部署时，一个用户可能连接在任意 WebSocket 节点上。

发送消息时：

1. 消息服务查询 Redis：

```text
GET online:user:{target_user_id}
```

2. 如果返回 `ws-node-1`，说明用户连接在 `ws-node-1`。
3. 当前节点如果就是 `ws-node-1`，直接本地推送。
4. 如果不是，需要通过消息队列或 Redis Pub/Sub 通知目标节点推送。

## 6. Redis 高可用

开发环境可以单机 Redis。

生产环境建议：

- Redis Sentinel
- Redis Cluster
- 云厂商托管 Redis

注意事项：

- Redis 宕机时，不能影响 MySQL 中的核心数据。
- Redis 中的在线状态可以重建。
- 所有 Redis key 应设置合理过期时间，避免长期堆积。

## 7. 不适合 Redis 的内容

以下内容不建议只保存在 Redis：

- 聊天历史消息
- 图片、视频、文件
- 好友关系
- 群成员关系
- 账号密码
- 全站通知正文

Redis 适合快，但不适合作为本系统唯一可靠存储。

# API 接口设计文档

## 1. 统一约定

### 1.1 基础路径

HTTP API 基础路径：

```text
/api
```

WebSocket 连接路径：

```text
/ws
```

当前实现：

```text
/ws?token=<access_token>
```

连接成功后服务端会推送：

```json
{
  "type": "connected",
  "data": {
    "user_id": 10001
  }
}
```

当其他用户给当前用户所在会话发送消息时，服务端主动推送：

```json
{
  "type": "chat_message",
  "data": {
    "id": 50001,
    "conversation_id": 80001,
    "sender_id": 10002,
    "message_type": 1,
    "content": "你好",
    "status": 1,
    "created_at": "2026-06-04T11:52:06+08:00"
  }
}
```

### 1.2 数据格式

请求和响应默认使用 JSON：

```http
Content-Type: application/json
```

文件上传使用：

```http
Content-Type: multipart/form-data
```

### 1.3 鉴权方式

登录成功后，服务端返回 `access_token`。

HTTP 请求通过请求头携带：

```http
Authorization: Bearer <access_token>
```

WebSocket 连接通过查询参数携带：

```text
/ws?token=<access_token>
```

### 1.4 统一响应格式

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

失败响应：

```json
{
  "code": 10001,
  "message": "未登录",
  "data": null
}
```

分页响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [],
    "next_cursor": "10001",
    "has_more": true
  }
}
```

### 1.5 常见错误码

```text
0       成功
10001   未登录
10002   token 无效
10003   token 已过期
10004   没有权限
10005   请求参数错误

20001   用户不存在
20002   用户名已存在
20003   密码错误
20004   用户已被禁用
20005   重置验证码无效

30001   好友关系不存在
30002   已经是好友
30003   好友申请不存在
30004   不能添加自己为好友

40001   群不存在
40002   不在群内
40003   群权限不足
40004   用户已经在群内
40005   群聊已解散

50001   会话不存在
50002   消息不存在
50003   不能发送消息
50004   消息已撤回
50005   消息超过撤回时间

60001   文件过大
60002   文件类型不支持
60003   文件不存在
60004   文件已过期

70001   通知不存在
70002   通知已撤销
```

## 2. 用户接口

### 2.1 注册

```http
POST /api/register
```

请求：

```json
{
  "username": "zhangsan",
  "password": "123456",
  "nickname": "张三",
  "avatar_url": "/uploads/avatar/10001_1780588000_abcd.png"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "user_id": 10001,
    "username": "zhangsan",
    "nickname": "张三"
  }
}
```

说明：

- `username` 必须唯一。
- 密码不能明文保存，后端需要保存哈希值。
- `avatar_url` 可为空；为空表示无头像，前端显示昵称或账号名文字占位。
- 如果注册时选择头像，前端应先调用头像上传接口，拿到 `avatar_url` 后再注册。

### 2.2 登录

```http
POST /api/login
```

请求：

```json
{
  "username": "zhangsan",
  "password": "123456"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "token-string",
    "expires_in": 86400,
    "user": {
      "id": 10001,
      "username": "zhangsan",
      "nickname": "张三",
      "avatar_url": ""
    }
  }
}
```

### 2.3 发送密码重置请求

```http
POST /api/password/forgot
```

请求：

```json
{
  "username": "zhangsan"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "reset_token_sent": true
  }
}
```

说明：

- 真实项目中可以通过邮箱、短信或管理员审批发送验证码。
- 当前前端已经预留该接口，后端实现时需要限制请求频率。

### 2.4 重置密码

```http
POST /api/password/reset
```

请求：

```json
{
  "username": "zhangsan",
  "reset_code": "123456",
  "new_password": "new-password"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 新密码必须重新哈希后保存。
- 重置验证码需要设置过期时间，并且使用后失效。

### 2.5 获取当前用户信息

```http
GET /api/users/me
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 10001,
    "username": "zhangsan",
    "nickname": "张三",
    "avatar_url": "/uploads/avatar/a.png",
    "bio": "hello",
    "last_online_at": "2026-06-01T10:30:00+08:00"
  }
}
```

### 2.6 修改当前用户信息

```http
PUT /api/users/me
```

请求：

```json
{
  "username": "zhangsan_new",
  "nickname": "张三",
  "avatar_url": "/uploads/avatar/a.png",
  "bio": "hello"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- `username` 可以修改，但必须保持唯一。
- 修改 `username` 不影响当前登录态，因为 token 绑定用户 ID。
- 如果新用户名已存在，返回 `20002 用户名已存在`。

### 2.7 上传头像

```http
POST /api/avatars/upload
Content-Type: multipart/form-data
```

表单字段：

```text
avatar: 图片文件
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "avatar_url": "/uploads/avatar/10001_1780588000_abcd.png",
    "width": 256,
    "height": 256
  }
}
```

说明：

- 支持 `jpg`、`jpeg`、`png`、`webp`。
- 原图建议不超过 `2 MB`。
- 后端必须解码图片，按中心裁剪为正方形，并缩放为 `256 x 256`。
- 前端头像预览和右上角展示均使用圆形显示。

### 2.8 删除当前用户头像

```http
DELETE /api/users/me/avatar
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 服务端将 `users.avatar_url` 置空。
- 前端刷新当前用户信息后，右上角改为文字占位。

### 2.9 搜索用户

```http
GET /api/users/search?keyword=zhang
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 10001,
        "username": "zhangsan",
        "nickname": "张三",
        "avatar_url": ""
      }
    ]
  }
}
```

## 3. 好友接口

### 3.1 发送好友申请

```http
POST /api/friend-requests
```

请求：

```json
{
  "to_user_id": 10002,
  "message": "我是张三"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "request_id": 30001
  }
}
```

### 3.2 查询好友申请

```http
GET /api/friend-requests?type=received
```

参数：

```text
type: received 收到的申请，sent 发出的申请
```

说明：

- 当前实现只返回 `status = 0` 的待处理申请。
- 同意后状态变为 `1`，拒绝后状态变为 `2`，再次查询不会继续显示。
- 前端好友页只展示待处理申请，历史申请暂不展示。

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 30001,
        "from_user": {
          "id": 10001,
          "nickname": "张三",
          "avatar_url": ""
        },
        "to_user": {
          "id": 10002,
          "nickname": "李四",
          "avatar_url": ""
        },
        "message": "我是张三",
        "status": 0,
        "created_at": "2026-06-01T10:30:00+08:00"
      }
    ]
  }
}
```

### 3.3 同意好友申请

```http
POST /api/friend-requests/{id}/accept
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 同意后需要向 `friendships` 写入两条记录：`A -> B` 和 `B -> A`。
- 建议放在同一个数据库事务中执行。

### 3.4 拒绝好友申请

```http
POST /api/friend-requests/{id}/reject
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

### 3.5 好友列表

```http
GET /api/friends
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 10002,
        "nickname": "李四",
        "avatar_url": "",
        "remark": "同学",
        "online": true
      }
    ]
  }
}
```

### 3.6 好友详情

```http
GET /api/friends/{friend_id}
```

说明：

- 只允许查看自己的好友资料。
- 如果对方不是好友，返回 `30001 好友关系不存在`。
- 好友页点击好友预览、聊天页加载私聊对象时使用该接口。

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 10002,
    "username": "lisi",
    "nickname": "李四",
    "avatar_url": "",
    "bio": "hello",
    "remark": "同学",
    "created_at": "2026-06-04T10:21:04+08:00"
  }
}
```

### 3.7 删除好友

```http
DELETE /api/friends/{friend_id}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 删除好友时必须同时删除 `A -> B` 和 `B -> A` 两条关系。

## 4. 群组接口

### 4.1 创建群

```http
POST /api/groups
```

请求：

```json
{
  "name": "项目讨论群",
  "avatar_url": "",
  "notice": "接口和页面讨论",
  "member_ids": [10002, 10003]
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 40001,
    "group_no": "83920017",
    "name": "项目讨论群",
    "avatar_url": "",
    "notice": "接口和页面讨论",
    "owner_id": 10001,
    "status": 1,
    "member_count": 3,
    "conversation_id": 80001,
    "created_at": "2026-06-06T10:00:00+08:00",
    "updated_at": "2026-06-06T10:00:00+08:00"
  }
}
```

说明：

- 创建者默认为群主。
- 服务端自动生成唯一 `group_no`，前端不能指定群号。
- 创建群后同步创建 `conversations.type = 2` 的群会话。
- 第一阶段只会邀请当前用户的好友入群，非好友 ID 会被过滤。

### 4.2 查询我的群列表

```http
GET /api/groups
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 40001,
        "group_no": "83920017",
        "name": "项目讨论群",
        "avatar_url": "",
        "notice": "接口和页面讨论",
        "owner_id": 10001,
        "status": 1,
        "member_count": 3,
        "conversation_id": 80001
      }
    ]
  }
}
```

### 4.3 按群名或群号搜索我的群

```http
GET /api/groups/search?keyword=项目讨论
```

说明：

- `keyword` 支持群名或群号。
- 当前实现只搜索当前用户已经加入的群，避免泄露其他群资料。
- 已解散群不会出现在搜索结果中。
- 搜索结果可以进入群聊天或查看群资料。

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 40001,
        "group_no": "83920017",
        "name": "项目讨论群",
        "avatar_url": "/uploads/groups/a.png",
        "notice": "接口和页面讨论",
        "owner_id": 10001,
        "status": 1,
        "member_count": 3,
        "conversation_id": 80001
      }
    ]
  }
}
```

### 4.4 查询群详情

```http
GET /api/groups/{group_id}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 40001,
    "group_no": "83920017",
    "name": "项目讨论群",
    "avatar_url": "",
    "notice": "欢迎讨论",
    "owner_id": 10001,
    "status": 1,
    "member_count": 3,
    "conversation_id": 80001
  }
}
```

### 4.5 修改群信息

```http
PUT /api/groups/{group_id}
```

请求：

```json
{
  "name": "新群名",
  "avatar_url": "",
  "notice": "新公告"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 40001,
    "group_no": "83920017",
    "name": "新群名",
    "avatar_url": "",
    "notice": "新公告",
    "owner_id": 10001,
    "status": 1,
    "member_count": 3,
    "conversation_id": 80001
  }
}
```

说明：

- 当前实现第一阶段只允许群主修改。
- `group_no` 不允许修改。

### 4.6 上传群头像

```http
POST /api/groups/{group_id}/avatar
Content-Type: multipart/form-data
```

表单字段：

```text
avatar: 图片文件
```

说明：

- 支持 `jpg`、`jpeg`、`png`、`webp`。
- 后端中心裁剪并缩放为 `256 x 256`。
- 当前实现第一阶段只允许群主上传群头像。

### 4.7 查询群成员

```http
GET /api/groups/{group_id}/members
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "user_id": 10001,
        "username": "zhangsan",
        "nickname": "张三",
        "avatar_url": "",
        "role": 1,
        "joined_at": "2026-06-06T10:00:00+08:00"
      }
    ]
  }
}
```

### 4.8 添加群成员

```http
POST /api/groups/{group_id}/members
```

请求：

```json
{
  "user_ids": [10004, 10005]
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 40001,
    "group_no": "83920017",
    "name": "项目讨论群",
    "member_count": 5,
    "conversation_id": 80001
  }
}
```

说明：

- 当前实现允许群主或管理员邀请成员。
- 第一阶段只会邀请当前用户的好友入群。

### 4.9 移除群成员

```http
DELETE /api/groups/{group_id}/members/{user_id}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 群主和管理员可以移除普通成员。
- 群主不能被管理员移除。

### 4.10 退出群聊

```http
POST /api/groups/{group_id}/quit
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

说明：

- 普通成员和管理员可以退出。
- 群主不能直接退出，第一阶段需要通过解散群聊结束群。

### 4.11 群主解散群聊

```http
POST /api/groups/{group_id}/dismiss
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "group_id": 40001,
    "dismissed": true,
    "dismissed_at": "2026-06-06T10:30:00+08:00"
  }
}
```

说明：

- 只有群主可以解散群聊。
- 解散后 `groups.status = 2`。
- 解散后不能继续发送群消息，发送接口返回 `40005 群聊已解散`。
- 历史消息保留。
- 在线成员会收到 `group_dismissed` WebSocket 推送。

## 5. 会话接口

### 5.1 会话列表

```http
GET /api/conversations
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 80001,
        "type": 1,
        "peer": {
          "id": 10002,
          "username": "lisi",
          "nickname": "李四",
          "avatar_url": ""
        },
        "last_message": "你好",
        "last_message_at": "2026-06-01T10:30:00+08:00"
      }
    ]
  }
}
```

### 5.2 打开或创建私聊会话

```http
POST /api/conversations/private
```

请求：

```json
{
  "friend_id": 10002
}
```

说明：

- 只能和自己的好友创建私聊会话。
- 如果会话已存在，直接返回已有会话。
- 如果会话不存在，创建 `conversations` 和两个 `conversation_members` 记录。

### 5.3 查询历史消息

```http
GET /api/conversations/{conversation_id}/messages
```

参数：

```text
before_id: 查询小于该消息 ID 的历史消息，第一页可以不传
limit: 每页数量，默认 20，最大 100
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 50001,
        "conversation_id": 80001,
        "sender_id": 10001,
        "message_type": 1,
        "content": "你好",
        "status": 1,
        "created_at": "2026-06-01T10:30:00+08:00"
      }
    ]
  }
}
```

说明：

- 当前实现返回最近 50 条消息，并按时间正序展示。
- 后续消息量变大后再接入 `before_id + limit` 游标分页。

### 5.4 发送聊天消息

```http
POST /api/conversations/{conversation_id}/messages
```

文本消息请求：

```json
{
  "message_type": 1,
  "content": "你好"
}
```

图片消息请求：

```json
{
  "message_type": 2,
  "file_id": 90001
}
```

视频消息请求：

```json
{
  "message_type": 3,
  "file_id": 90002
}
```

普通文件消息请求：

```json
{
  "message_type": 4,
  "file_id": 90003
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 50001,
    "conversation_id": 80001,
    "sender_id": 10001,
    "message_type": 2,
    "content": {
      "file_id": 90001,
      "file_type": "image",
      "original_name": "a.png",
      "url": "/uploads/images/2026/06/04/a.png",
      "thumb_url": "/uploads/images/2026/06/04/a.png",
      "mime_type": "image/png",
      "file_ext": "png",
      "size": 204800,
      "width": 1280,
      "height": 720,
      "expires_at": "2026-09-04T10:30:00+08:00"
    },
    "status": 1,
    "created_at": "2026-06-04T10:30:00+08:00"
  }
}
```

说明：

- 当前实现支持文本、图片、视频、普通文件消息。
- `message_type` 为空时默认按文本消息处理。
- 发送图片、视频、普通文件消息前，需要先调用 `/api/files/upload`，再把返回的 `file_id` 传给发送消息接口。
- 服务端校验当前用户必须是会话成员。
- 消息写入 `messages` 表。
- 会话的 `last_message_id` 和 `last_message_at` 会同步更新。
- 如果会话内其他成员在线，服务端会通过 WebSocket 推送 `chat_message`；客户端不需要把文件二进制放进 WebSocket。

## 6. 消息接口

### 6.1 撤回消息

```http
POST /api/messages/{message_id}/recall
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "message_id": 50001,
    "recalled_at": "2026-06-01T10:32:00+08:00"
  }
}
```

说明：

- 只有发送者本人可以撤回。
- 发送后 3 分钟内可以撤回。
- 超过 3 分钟返回 `50005`。
- 撤回成功后通过 WebSocket 通知会话内在线成员。

## 7. 文件接口

### 7.1 上传文件

```http
POST /api/files/upload
```

请求：

```text
multipart/form-data
file: 文件内容
file_type: image | video | file
conversation_id: 当前会话ID
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "file_id": 90001,
    "file_type": "image",
    "original_name": "a.png",
    "url": "/uploads/images/2026/06/04/a.png",
    "thumb_url": "/uploads/images/2026/06/04/a.png",
    "mime_type": "image/png",
    "file_ext": "png",
    "size": 204800,
    "width": 1280,
    "height": 720,
    "expires_at": "2026-09-04T10:30:00+08:00"
  }
}
```

说明：

- 上传前必须已经进入一个会话，服务端会校验上传者是否是 `conversation_id` 对应会话成员。
- 文件上传成功只表示文件本体和元数据已保存，不等于聊天消息已发送；前端需要继续调用发送聊天消息接口。
- 当前本地实现把文件保存到项目外层 `uploads/` 目录，并通过 `/uploads/...` 静态路径访问。
- 图片最大 10 MB，视频最大 200 MB，普通文件最大 50 MB。
- 图片、视频、普通文件默认保留 3 个月。
- 文件过期后，历史消息仍保留，但文件不可预览或下载。
- 大文件建议上传到对象存储。

### 7.2 查询文件信息

当前接口文档保留该能力设计，代码第一阶段暂未开放独立查询接口；聊天消息会直接返回文件元数据。

```http
GET /api/files/{file_id}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 90001,
    "original_name": "a.png",
    "url": "/uploads/images/2026/06/01/a.png",
    "thumb_url": "/uploads/images/2026/06/01/a-thumb.png",
    "mime_type": "image/png",
    "size": 204800,
    "storage_status": 1,
    "expires_at": "2026-09-01T10:30:00+08:00"
  }
}
```

如果文件已过期：

```json
{
  "code": 60004,
  "message": "文件已过期",
  "data": {
    "file_id": 90001,
    "storage_status": 2
  }
}
```

## 8. 全站通知接口

### 8.1 管理员创建通知

```http
POST /api/admin/system-notifications
```

请求：

```json
{
  "title": "系统维护通知",
  "content": "今晚 23:00-23:30 系统维护",
  "notice_type": 4,
  "priority": 2,
  "expires_at": "2026-06-08T00:00:00+08:00"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "notification_id": 70001
  }
}
```

### 8.2 修改通知

```http
PUT /api/admin/system-notifications/{notification_id}
```

请求：

```json
{
  "title": "系统维护通知",
  "content": "维护时间调整为 23:30-24:00",
  "notice_type": 4,
  "priority": 2,
  "expires_at": "2026-06-08T00:00:00+08:00"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

### 8.3 发布通知

```http
POST /api/admin/system-notifications/{notification_id}/publish
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "published_at": "2026-06-01T10:30:00+08:00"
  }
}
```

说明：

- 发布后在线用户可以收到 WebSocket 通知提醒。

### 8.4 撤销通知

```http
POST /api/admin/system-notifications/{notification_id}/revoke
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

### 8.5 查询通知列表

```http
GET /api/system-notifications?cursor=70010&limit=20
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 70001,
        "title": "系统维护通知",
        "notice_type": 4,
        "priority": 2,
        "published_at": "2026-06-01T10:30:00+08:00",
        "expires_at": "2026-06-08T00:00:00+08:00"
      }
    ],
    "next_cursor": "70001",
    "has_more": false
  }
}
```

说明：

- 普通用户只能看到已发布、未过期的通知。
- 当前设计不维护通知已读/未读状态。

### 8.6 查询通知详情

```http
GET /api/system-notifications/{notification_id}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 70001,
    "title": "系统维护通知",
    "content": "今晚 23:00-23:30 系统维护",
    "notice_type": 4,
    "priority": 2,
    "published_at": "2026-06-01T10:30:00+08:00",
    "expires_at": "2026-06-08T00:00:00+08:00"
  }
}
```

## 9. WebSocket 接口

### 9.1 建立连接

```text
GET /ws?token=<access_token>
```

连接成功后，服务端记录用户在线状态：

```text
online:user:{user_id} -> node_id
```

### 9.2 聊天消息实时推送

当前实现中，客户端通过 HTTP 接口发送消息：

```http
POST /api/conversations/{conversation_id}/messages
```

服务端写入 MySQL 后，通过 WebSocket 主动推送给在线接收方。文本推送示例：

```json
{
  "type": "chat_message",
  "data": {
    "id": 50001,
    "conversation_id": 80001,
    "sender_id": 10001,
    "message_type": 1,
    "content": "你好",
    "status": 1,
    "created_at": "2026-06-04T10:30:00+08:00"
  }
}
```

图片推送示例：

```json
{
  "type": "chat_message",
  "data": {
    "id": 50002,
    "conversation_id": 80001,
    "sender_id": 10001,
    "message_type": 2,
    "content": {
      "file_id": 90001,
      "file_type": "image",
      "original_name": "a.png",
      "url": "/uploads/images/2026/06/04/a.png",
      "thumb_url": "/uploads/images/2026/06/04/a.png",
      "mime_type": "image/png",
      "file_ext": "png",
      "size": 204800,
      "width": 1280,
      "height": 720,
      "expires_at": "2026-09-04T10:30:00+08:00"
    },
    "status": 1,
    "created_at": "2026-06-04T10:31:00+08:00"
  }
}
```

说明：

- WebSocket 当前主要负责服务端到客户端的实时推送。
- 文件本体始终通过 HTTP 上传和访问，不通过 WebSocket 传输。
- 离线用户不会实时收到 WebSocket 推送，重新登录后通过历史消息接口拉取。

### 9.3 撤回消息推送

```json
{
  "type": "message_recalled",
  "message_id": 50001,
  "conversation_id": 80001,
  "recalled_at": "2026-06-01T10:32:00+08:00"
}
```

### 9.4 全站通知推送

```json
{
  "type": "system_notification",
  "notification": {
    "id": 70001,
    "title": "系统维护通知",
    "notice_type": 4,
    "priority": 2,
    "published_at": "2026-06-01T10:30:00+08:00"
  }
}
```

### 9.5 心跳

客户端发送：

```json
{
  "type": "ping",
  "time": 1780309800
}
```

服务端返回：

```json
{
  "type": "pong",
  "time": 1780309800
}
```

## 10. 限流建议

建议使用 Redis 做基础限流。

```text
单用户发送消息：每秒最多 3 条
单用户上传文件：每分钟最多 10 个
单群消息入口：每秒最多 200 条
登录失败：每 5 分钟最多 5 次
```

超过限制时返回：

```json
{
  "code": 10006,
  "message": "请求过于频繁",
  "data": null
}
```

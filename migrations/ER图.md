# 网络聊天服务器 ER 图

## 1. ER 图

```mermaid
erDiagram
    users {
        BIGINT id PK
        VARCHAR username UK
        VARCHAR password_hash
        VARCHAR nickname
        VARCHAR avatar_url
        VARCHAR bio
        TINYINT status
        DATETIME last_online_at
        DATETIME created_at
        DATETIME updated_at
    }

    friendships {
        BIGINT id PK
        BIGINT user_id FK
        BIGINT friend_id FK
        VARCHAR remark
        TINYINT status
        DATETIME created_at
        DATETIME updated_at
    }

    friend_requests {
        BIGINT id PK
        BIGINT from_user_id FK
        BIGINT to_user_id FK
        VARCHAR message
        TINYINT status
        DATETIME created_at
        DATETIME updated_at
    }

    groups {
        BIGINT id PK
        VARCHAR group_no UK
        VARCHAR name
        VARCHAR avatar_url
        VARCHAR notice
        BIGINT owner_id FK
        TINYINT status
        DATETIME dismissed_at
        DATETIME created_at
        DATETIME updated_at
    }

    group_members {
        BIGINT id PK
        BIGINT group_id FK
        BIGINT user_id FK
        TINYINT role
        VARCHAR nickname
        DATETIME muted_until
        DATETIME joined_at
        DATETIME left_at
    }

    files {
        BIGINT id PK
        BIGINT uploader_id FK
        VARCHAR original_name
        VARCHAR storage_path
        VARCHAR url
        VARCHAR thumb_url
        VARCHAR mime_type
        VARCHAR file_ext
        BIGINT size
        INT width
        INT height
        INT duration
        TINYINT storage_status
        DATETIME expires_at
        DATETIME deleted_at
        DATETIME created_at
    }

    conversations {
        BIGINT id PK
        TINYINT type
        BIGINT target_id
        BIGINT last_message_id FK
        DATETIME last_message_at
        DATETIME created_at
        DATETIME updated_at
    }

    conversation_members {
        BIGINT id PK
        BIGINT conversation_id FK
        BIGINT user_id FK
        DATETIME deleted_at
        DATETIME created_at
        DATETIME updated_at
    }

    messages {
        BIGINT id PK
        BIGINT conversation_id FK
        TINYINT conversation_type
        BIGINT sender_id FK
        TINYINT message_type
        JSON content
        TINYINT status
        DATETIME recalled_at
        DATETIME created_at
    }

    system_notifications {
        BIGINT id PK
        BIGINT publisher_id FK
        VARCHAR title
        TEXT content
        TINYINT notice_type
        TINYINT priority
        TINYINT status
        DATETIME published_at
        DATETIME expires_at
        DATETIME created_at
        DATETIME updated_at
    }

    users ||--o{ friendships : "user_id"
    users ||--o{ friendships : "friend_id"

    users ||--o{ friend_requests : "from_user_id"
    users ||--o{ friend_requests : "to_user_id"

    users ||--o{ groups : "owner_id"
    users ||--o{ group_members : "user_id"
    groups ||--o{ group_members : "group_id"

    users ||--o{ files : "uploader_id"

    users ||--o{ conversation_members : "user_id"
    conversations ||--o{ conversation_members : "conversation_id"

    users ||--o{ messages : "sender_id"
    conversations ||--o{ messages : "conversation_id"

    users ||--o{ system_notifications : "publisher_id"

    messages ||--o{ conversations : "last_message_id"
```

## 2. 核心关系说明

- `users` 是核心用户表，好友、群、文件、会话、消息都围绕用户展开。
- `friendships` 保存好友关系，当前设计为双向保存：A 和 B 是好友时，需要保存 `A -> B` 和 `B -> A` 两条记录。
- `friend_requests` 保存好友申请，区分申请发起人 `from_user_id` 和接收人 `to_user_id`。
- `groups` 保存群信息，`group_members` 保存群成员关系。
- `conversations` 保存聊天会话，单聊和群聊统一放在这张表中。
- `conversation_members` 保存用户属于哪些会话。
- `messages` 保存聊天消息，文字、图片、视频、文件都通过 `message_type` 和 `content` 区分。
- 消息撤回通过 `messages.status = 2` 表示，`recalled_at` 保存撤回时间；是否允许撤回由 `created_at` 计算，超过 3 分钟不能撤回。
- `files` 保存文件元数据，图片和视频文件本体不直接存入 MySQL；文件资源默认 3 个月过期，过期后保留消息记录。
- `system_notifications` 保存全站通知，通知不依赖好友关系，也不写入普通聊天会话。

## 3. 关系重点

### 3.1 好友关系

好友关系是用户表到好友表的两条关系：

```text
users.id -> friendships.user_id
users.id -> friendships.friend_id
```

例如用户 10001 和用户 10002 是好友：

```text
friendships: user_id = 10001, friend_id = 10002
friendships: user_id = 10002, friend_id = 10001
```

删除好友时必须同时删除两条记录。

### 3.2 群聊关系

群聊通过 `groups` 和 `group_members` 表表示：

```text
users.id  -> group_members.user_id
groups.id -> group_members.group_id
```

一个用户可以加入多个群，一个群也可以有多个用户，所以用户和群之间是多对多关系。

### 3.3 会话和消息关系

聊天记录通过会话组织：

```text
conversations.id -> messages.conversation_id
```

一个会话可以有多条消息，一条消息只属于一个会话。

用户和会话之间通过 `conversation_members` 连接：

```text
users.id -> conversation_members.user_id
conversations.id -> conversation_members.conversation_id
```

这样单聊和群聊都可以统一处理：

- 单聊会话：两个 `conversation_members`。
- 群聊会话：多个 `conversation_members`。

### 3.4 文件和消息关系

`files` 表和 `messages` 表没有直接外键，因为消息内容保存在 JSON 中。

图片消息示例：

```json
{
  "file_id": 90001,
  "url": "/uploads/2026/06/01/a.png",
  "width": 1280,
  "height": 720
}
```

这种设计方便扩展不同类型消息，但后端业务逻辑需要保证 `content.file_id` 对应的文件真实存在。

### 3.5 全站通知关系

全站通知通过独立表实现：

```text
users.id -> system_notifications.publisher_id
```

发布全站通知时，只需要向 `system_notifications` 插入一条记录，不需要给所有用户批量创建消息，也不需要系统账号成为所有人的好友。

当前简化版本不维护通知阅读状态，用户直接按发布时间查看已发布且未过期的通知。

-- 创建或更新私聊会话，使用 target_id 确保两人之间唯一会话
-- name: chat_private_conversation_upsert
INSERT INTO conversations (type, target_id)
VALUES (1, ?)
ON DUPLICATE KEY UPDATE updated_at = CURRENT_TIMESTAMP

-- 查询私聊会话ID
-- name: chat_private_conversation_id
SELECT id
FROM conversations
WHERE type = 1 AND target_id = ?

-- 双向写入私聊会话成员，如果已存在则恢复已删除标记
-- name: chat_private_members_upsert
INSERT INTO conversation_members (conversation_id, user_id)
VALUES (?, ?), (?, ?)
ON DUPLICATE KEY UPDATE deleted_at = NULL

-- 查询用户的会话列表，包含单聊和群聊，按最后消息时间降序
-- name: chat_list_conversations
SELECT c.id, c.type, c.last_message_at, c.created_at,
       u.id, u.username, u.nickname, u.avatar_url, u.bio, u.created_at,
       g.id, g.group_no, g.name, g.avatar_url, g.notice, g.owner_id, g.status, g.dismissed_at, g.created_at, g.updated_at,
       COALESCE(member_count.count_value, 0) AS member_count,
       CASE
         WHEN m.message_type = 1 THEN COALESCE(JSON_UNQUOTE(JSON_EXTRACT(m.content, '$.text')), '')
         WHEN m.message_type = 2 THEN '[图片]'
         WHEN m.message_type = 3 THEN '[视频]'
         WHEN m.message_type = 4 THEN '[文件]'
         WHEN m.message_type = 5 THEN COALESCE(JSON_UNQUOTE(JSON_EXTRACT(m.content, '$.text')), '[系统消息]')
         ELSE ''
       END AS last_message
FROM conversation_members cm
INNER JOIN conversations c ON c.id = cm.conversation_id
LEFT JOIN conversation_members pcm ON pcm.conversation_id = c.id AND pcm.user_id <> ? AND pcm.deleted_at IS NULL AND c.type = 1
LEFT JOIN users u ON u.id = pcm.user_id
LEFT JOIN `groups` g ON g.id = c.target_id AND c.type = 2
LEFT JOIN (
    SELECT group_id, COUNT(*) AS count_value
    FROM group_members
    WHERE left_at IS NULL
    GROUP BY group_id
) member_count ON member_count.group_id = g.id
LEFT JOIN messages m ON m.id = c.last_message_id
WHERE cm.user_id = ? AND cm.deleted_at IS NULL
ORDER BY c.last_message_at DESC, c.updated_at DESC

-- 查询会话类型，1为单聊，2为群聊
-- name: chat_conversation_type
SELECT type
FROM conversations
WHERE id = ?

-- 判断用户是否为会话成员
-- name: chat_is_conversation_member
SELECT id
FROM conversation_members
WHERE conversation_id = ? AND user_id = ? AND deleted_at IS NULL
LIMIT 1

-- 用户删除会话，将 deleted_at 标记为当前时间
-- name: chat_delete_conversation_for_user
UPDATE conversation_members
SET deleted_at = NOW()
WHERE conversation_id = ? AND user_id = ? AND deleted_at IS NULL

-- 查询会话的所有成员ID列表
-- name: chat_conversation_member_ids
SELECT user_id
FROM conversation_members
WHERE conversation_id = ? AND deleted_at IS NULL

-- 查询会话的历史消息列表，按ID倒序取最新N条
-- name: chat_list_messages
SELECT m.id, m.conversation_id, m.sender_id, m.message_type, m.content, m.status, m.created_at,
       u.username, u.nickname, u.avatar_url, u.bio, u.created_at
FROM messages m
INNER JOIN users u ON u.id = m.sender_id
WHERE m.conversation_id = ?
ORDER BY m.id DESC
LIMIT ?

-- 创建消息记录，同时从 conversations 表获取会话类型
-- name: chat_message_create
INSERT INTO messages (conversation_id, conversation_type, sender_id, message_type, content)
SELECT id, type, ?, ?, ?
FROM conversations
WHERE id = ?

-- 更新会话的最后一条消息ID和时间
-- name: chat_conversation_update_last_message
UPDATE conversations
SET last_message_id = ?, last_message_at = ?
WHERE id = ?

-- 根据消息ID查询消息详情，包含发送者信息
-- name: chat_message_get
SELECT m.id, m.conversation_id, m.sender_id, m.message_type, m.content, m.status, m.created_at,
       u.username, u.nickname, u.avatar_url, u.bio, u.created_at
FROM messages m
INNER JOIN users u ON u.id = m.sender_id
WHERE m.id = ?

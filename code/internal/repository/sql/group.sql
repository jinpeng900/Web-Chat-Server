-- 创建群聊，保存群号、名称、头像、公告和群主
-- name: group_create
INSERT INTO `groups` (group_no, name, avatar_url, notice, owner_id)
VALUES (?, ?, ?, ?, ?)

-- 插入群主为群成员，角色为群主
-- name: group_member_owner_upsert
INSERT INTO group_members (group_id, user_id, role)
VALUES (?, ?, 1)
ON DUPLICATE KEY UPDATE role = 1, left_at = NULL

-- 插入普通成员到群，如果之前已退出则重新加入
-- name: group_member_upsert
INSERT INTO group_members (group_id, user_id, role)
VALUES (?, ?, 3)
ON DUPLICATE KEY UPDATE left_at = NULL

-- 为群创建对应的群聊会话
-- name: group_conversation_create
INSERT INTO conversations (type, target_id)
VALUES (2, ?)

-- 将群内所有在线成员同步到会话成员表
-- name: group_conversation_members_from_group
INSERT INTO conversation_members (conversation_id, user_id)
SELECT ?, user_id
FROM group_members
WHERE group_id = ? AND left_at IS NULL
ON DUPLICATE KEY UPDATE deleted_at = NULL

-- 查询当前用户加入的所有群列表
-- name: group_list_by_user
SELECT g.id, g.group_no, g.name, g.avatar_url, g.notice, g.owner_id, g.status,
       g.dismissed_at, g.created_at, g.updated_at, c.id,
       COUNT(active_members.user_id) AS member_count
FROM group_members gm
INNER JOIN `groups` g ON g.id = gm.group_id
INNER JOIN conversations c ON c.type = 2 AND c.target_id = g.id
LEFT JOIN group_members active_members ON active_members.group_id = g.id AND active_members.left_at IS NULL
WHERE gm.user_id = ? AND gm.left_at IS NULL
GROUP BY g.id, c.id
ORDER BY g.updated_at DESC

-- 搜索当前用户已加入的群，按群号或群名称模糊匹配
-- name: group_search_by_user
SELECT g.id, g.group_no, g.name, g.avatar_url, g.notice, g.owner_id, g.status,
       g.dismissed_at, g.created_at, g.updated_at, c.id,
       COUNT(active_members.user_id) AS member_count
FROM group_members gm
INNER JOIN `groups` g ON g.id = gm.group_id
INNER JOIN conversations c ON c.type = 2 AND c.target_id = g.id
LEFT JOIN group_members active_members ON active_members.group_id = g.id AND active_members.left_at IS NULL
WHERE gm.user_id = ?
  AND gm.left_at IS NULL
  AND g.status = 1
  AND (g.group_no LIKE ? OR g.name LIKE ?)
GROUP BY g.id, c.id
ORDER BY g.updated_at DESC
LIMIT ?

-- 查询群详情，要求查询者是群成员
-- name: group_get_by_id_for_user
SELECT g.id, g.group_no, g.name, g.avatar_url, g.notice, g.owner_id, g.status,
       g.dismissed_at, g.created_at, g.updated_at, c.id,
       COUNT(active_members.user_id) AS member_count
FROM `groups` g
INNER JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = ? AND gm.left_at IS NULL
INNER JOIN conversations c ON c.type = 2 AND c.target_id = g.id
LEFT JOIN group_members active_members ON active_members.group_id = g.id AND active_members.left_at IS NULL
WHERE g.id = ?
GROUP BY g.id, c.id

-- 查询用户在群内的角色
-- name: group_member_role
SELECT role
FROM group_members
WHERE group_id = ? AND user_id = ? AND left_at IS NULL

-- 更新群名称、头像和公告
-- name: group_update
UPDATE `groups`
SET name = ?, avatar_url = ?, notice = ?
WHERE id = ? AND status = 1

-- 更新群头像地址
-- name: group_update_avatar
UPDATE `groups`
SET avatar_url = ?
WHERE id = ? AND status = 1

-- 查询群成员列表，按角色升序、入群时间升序排列
-- name: group_list_members
SELECT u.id, u.username, u.nickname, u.avatar_url, gm.role, gm.joined_at
FROM group_members gm
INNER JOIN users u ON u.id = gm.user_id
WHERE gm.group_id = ? AND gm.left_at IS NULL
ORDER BY gm.role ASC, gm.joined_at ASC

-- 查询群对应的会话ID
-- name: group_conversation_id
SELECT id
FROM conversations
WHERE type = 2 AND target_id = ?

-- 将用户加入到群的会话成员中
-- name: group_conversation_member_upsert
INSERT INTO conversation_members (conversation_id, user_id)
VALUES (?, ?)
ON DUPLICATE KEY UPDATE deleted_at = NULL

-- 用户离开群，记录离开时间
-- name: group_member_leave
UPDATE group_members
SET left_at = NOW()
WHERE group_id = ? AND user_id = ? AND left_at IS NULL

-- 用户退出群聊会话
-- name: group_conversation_member_delete
UPDATE conversation_members
SET deleted_at = NOW()
WHERE conversation_id = ? AND user_id = ? AND deleted_at IS NULL

-- 查询群状态和会话ID并加行锁，用于解散群前的校验
-- name: group_dismiss_get_for_update
SELECT g.status, c.id
FROM `groups` g
INNER JOIN conversations c ON c.type = 2 AND c.target_id = g.id
WHERE g.id = ? AND g.owner_id = ?
FOR UPDATE

-- 解散群聊，将群状态设为已解散
-- name: group_dismiss
UPDATE `groups`
SET status = 2, dismissed_at = NOW()
WHERE id = ?

-- 群解散时向群会话写入系统消息
-- name: group_dismiss_system_message
INSERT INTO messages (conversation_id, conversation_type, sender_id, message_type, content)
VALUES (?, 2, ?, 5, ?)

-- 检查用户是否可以向指定会话发送消息，群已解散则不允许
-- name: group_can_send_to_conversation
SELECT gm.id
FROM conversations c
INNER JOIN `groups` g ON g.id = c.target_id AND c.type = 2
INNER JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = ? AND gm.left_at IS NULL
WHERE c.id = ? AND g.status = 1
LIMIT 1

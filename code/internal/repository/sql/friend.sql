-- 搜索用户，按用户名或昵称模糊匹配，排除当前用户自身
-- name: friend_search_users
SELECT id, username, nickname, avatar_url, bio, created_at
FROM users
WHERE id <> ?
  AND status = 1
  AND (username LIKE ? OR nickname LIKE ?)
ORDER BY id DESC
LIMIT ?

-- 查询当前用户的好友列表，包含好友信息和备注名
-- name: friend_list
SELECT u.id, u.username, u.nickname, u.avatar_url, u.bio, f.remark, f.created_at
FROM friendships f
INNER JOIN users u ON u.id = f.friend_id
WHERE f.user_id = ? AND f.status = 1 AND u.status = 1
ORDER BY f.created_at DESC

-- 查询指定好友的详细信息
-- name: friend_get
SELECT u.id, u.username, u.nickname, u.avatar_url, u.bio, f.remark, f.created_at
FROM friendships f
INNER JOIN users u ON u.id = f.friend_id
WHERE f.user_id = ? AND f.friend_id = ? AND f.status = 1 AND u.status = 1
LIMIT 1

-- 判断两个用户是否为好友关系
-- name: friend_is_friend
SELECT id
FROM friendships
WHERE user_id = ? AND friend_id = ? AND status = 1
LIMIT 1

-- 创建好友申请，状态默认为待处理
-- name: friend_request_create
INSERT INTO friend_requests (from_user_id, to_user_id, message, status)
VALUES (?, ?, ?, 0)

-- 查询收到的好友申请列表，仅包含待处理状态的申请
-- name: friend_requests_received
SELECT fr.id, fr.from_user_id, fr.to_user_id, fr.message, fr.status, fr.created_at, fr.updated_at,
       fu.id, fu.username, fu.nickname, fu.avatar_url, fu.bio, fu.created_at,
       tu.id, tu.username, tu.nickname, tu.avatar_url, tu.bio, tu.created_at
FROM friend_requests fr
INNER JOIN users fu ON fu.id = fr.from_user_id
INNER JOIN users tu ON tu.id = fr.to_user_id
WHERE fr.to_user_id = ? AND fr.status = 0
ORDER BY fr.created_at DESC
LIMIT 50

-- 查询发出的好友申请列表，仅包含待处理状态的申请
-- name: friend_requests_sent
SELECT fr.id, fr.from_user_id, fr.to_user_id, fr.message, fr.status, fr.created_at, fr.updated_at,
       fu.id, fu.username, fu.nickname, fu.avatar_url, fu.bio, fu.created_at,
       tu.id, tu.username, tu.nickname, tu.avatar_url, tu.bio, tu.created_at
FROM friend_requests fr
INNER JOIN users fu ON fu.id = fr.from_user_id
INNER JOIN users tu ON tu.id = fr.to_user_id
WHERE fr.from_user_id = ? AND fr.status = 0
ORDER BY fr.created_at DESC
LIMIT 50

-- 获取好友申请并加行锁，防止并发修改同一申请
-- name: friend_request_get_for_update
SELECT id, from_user_id, to_user_id, message, status, created_at, updated_at
FROM friend_requests
WHERE id = ?
FOR UPDATE

-- 同意好友申请，将申请状态更新为已同意
-- name: friend_request_accept
UPDATE friend_requests
SET status = 1
WHERE id = ?

-- 双向写入好友关系，A和B互为好友时写入两条记录
-- name: friendships_upsert_pair
INSERT INTO friendships (user_id, friend_id, status)
VALUES (?, ?, 1), (?, ?, 1)
ON DUPLICATE KEY UPDATE status = 1

-- 拒绝好友申请，仅待处理状态的申请可拒绝
-- name: friend_request_reject
UPDATE friend_requests
SET status = 2
WHERE id = ? AND to_user_id = ? AND status = 0

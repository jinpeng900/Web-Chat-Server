-- 创建新用户，保存用户名、加密密码、昵称和头像地址
-- name: user_create
INSERT INTO users (username, password_hash, nickname, avatar_url)
VALUES (?, ?, ?, ?)

-- 更新用户个人资料，包括用户名、昵称、个人简介和头像
-- name: user_update_profile
UPDATE users
SET username = ?, nickname = ?, bio = ?, avatar_url = ?
WHERE id = ?

-- 清除用户头像，将头像地址设为 NULL
-- name: user_clear_avatar
UPDATE users
SET avatar_url = NULL
WHERE id = ?

-- 根据用户名查询用户完整信息
-- name: user_get_by_username
SELECT id, username, password_hash, nickname, avatar_url, bio, status, last_online_at, created_at, updated_at
FROM users
WHERE username = ?

-- 根据用户ID查询用户完整信息
-- name: user_get_by_id
SELECT id, username, password_hash, nickname, avatar_url, bio, status, last_online_at, created_at, updated_at
FROM users
WHERE id = ?

-- 根据用户名更新密码哈希
-- name: user_update_password
UPDATE users
SET password_hash = ?
WHERE username = ?

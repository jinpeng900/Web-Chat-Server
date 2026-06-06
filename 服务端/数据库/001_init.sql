-- 创建聊天系统数据库。
-- utf8mb4 可以完整支持中文、emoji 和其他 Unicode 字符。
CREATE DATABASE IF NOT EXISTS chat_server
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE chat_server;

SET NAMES utf8mb4;

-- 初始化脚本用于开发和测试环境。
-- 由于表之间存在外键关系，删除旧表前先临时关闭外键检查。
SET FOREIGN_KEY_CHECKS = 0;

-- 按依赖关系从子表到父表删除，方便重复执行初始化脚本。
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversation_members;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS system_notifications;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS group_members;
DROP TABLE IF EXISTS `groups`;
DROP TABLE IF EXISTS friend_requests;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS users;

SET FOREIGN_KEY_CHECKS = 1;

-- 用户表：保存注册用户的基础资料和登录相关信息。
CREATE TABLE users (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '用户ID',
  username VARCHAR(64) NOT NULL UNIQUE COMMENT '登录用户名，必须唯一',
  password_hash VARCHAR(255) NOT NULL COMMENT '加密后的密码，不能保存明文密码',
  nickname VARCHAR(64) NOT NULL COMMENT '用户昵称',
  avatar_url VARCHAR(512) DEFAULT NULL COMMENT '头像地址',
  bio VARCHAR(255) DEFAULT NULL COMMENT '个人简介',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 2禁用',
  last_online_at DATETIME DEFAULT NULL COMMENT '最后在线时间',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  INDEX idx_users_nickname (nickname),
  INDEX idx_users_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 好友关系表：采用双向存储。
-- A 和 B 是好友时，需要保存 A->B 和 B->A 两条记录。
-- 删除好友时，也必须同时删除这两条记录。
-- 不能添加自己为好友由后端接口校验，不使用 CHECK，避免与 MySQL 外键级联动作冲突。
CREATE TABLE friendships (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '好友关系ID',
  user_id BIGINT UNSIGNED NOT NULL COMMENT '当前用户ID',
  friend_id BIGINT UNSIGNED NOT NULL COMMENT '好友用户ID',
  remark VARCHAR(64) DEFAULT NULL COMMENT '好友备注',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 2拉黑',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  UNIQUE KEY uk_user_friend (user_id, friend_id),
  INDEX idx_friend_id (friend_id),
  CONSTRAINT fk_friendships_user
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_friendships_friend
    FOREIGN KEY (friend_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 好友申请表：保存添加好友的申请记录。
-- 不能向自己发送好友申请由后端接口校验，不使用 CHECK，避免与 MySQL 外键级联动作冲突。
CREATE TABLE friend_requests (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '好友申请ID',
  from_user_id BIGINT UNSIGNED NOT NULL COMMENT '申请发起人ID',
  to_user_id BIGINT UNSIGNED NOT NULL COMMENT '申请接收人ID',
  message VARCHAR(255) DEFAULT NULL COMMENT '申请备注',
  status TINYINT NOT NULL DEFAULT 0 COMMENT '0待处理 1已同意 2已拒绝 3已取消',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  INDEX idx_to_user_status (to_user_id, status),
  INDEX idx_from_user (from_user_id),
  CONSTRAINT fk_friend_requests_from_user
    FOREIGN KEY (from_user_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_friend_requests_to_user
    FOREIGN KEY (to_user_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 群表：保存群聊基础信息。
-- groups 在部分数据库语境中容易和关键字冲突，因此使用反引号包裹表名。
CREATE TABLE `groups` (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '群ID',
  group_no VARCHAR(32) NOT NULL UNIQUE COMMENT '群号，面向用户展示的唯一编号',
  name VARCHAR(128) NOT NULL COMMENT '群名称',
  avatar_url VARCHAR(512) DEFAULT NULL COMMENT '群头像地址',
  notice VARCHAR(1024) DEFAULT NULL COMMENT '群公告',
  owner_id BIGINT UNSIGNED NOT NULL COMMENT '群主用户ID',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 2解散',
  dismissed_at DATETIME DEFAULT NULL COMMENT '解散时间，未解散时为NULL',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  INDEX idx_owner_id (owner_id),
  INDEX idx_groups_status (status),
  CONSTRAINT fk_groups_owner
    FOREIGN KEY (owner_id) REFERENCES users (id)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 群成员表：保存用户和群之间的多对多关系。
CREATE TABLE group_members (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '群成员记录ID',
  group_id BIGINT UNSIGNED NOT NULL COMMENT '群ID',
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  role TINYINT NOT NULL DEFAULT 3 COMMENT '1群主 2管理员 3成员',
  nickname VARCHAR(64) DEFAULT NULL COMMENT '群内昵称',
  muted_until DATETIME DEFAULT NULL COMMENT '禁言截止时间',
  joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '入群时间',
  left_at DATETIME DEFAULT NULL COMMENT '离群时间，NULL表示仍在群内',
  UNIQUE KEY uk_group_user (group_id, user_id),
  INDEX idx_user_id (user_id),
  INDEX idx_group_role (group_id, role),
  CONSTRAINT fk_group_members_group
    FOREIGN KEY (group_id) REFERENCES `groups` (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_group_members_user
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 全站通知表：保存系统面向所有用户发布的公告或通知。
-- 全站通知不依赖好友关系，也不写入普通聊天会话。
CREATE TABLE system_notifications (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '全站通知ID',
  publisher_id BIGINT UNSIGNED DEFAULT NULL COMMENT '发布者用户ID，系统自动发布时可以为空',
  title VARCHAR(128) NOT NULL COMMENT '通知标题',
  content TEXT NOT NULL COMMENT '通知正文',
  notice_type TINYINT NOT NULL DEFAULT 1 COMMENT '1普通通知 2公告 3安全提醒 4系统维护',
  priority TINYINT NOT NULL DEFAULT 1 COMMENT '优先级，1普通 2重要 3紧急',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1草稿 2已发布 3已撤销',
  published_at DATETIME DEFAULT NULL COMMENT '发布时间',
  expires_at DATETIME DEFAULT NULL COMMENT '过期时间，NULL表示不过期',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  INDEX idx_status_published (status, published_at),
  INDEX idx_expires_at (expires_at),
  CONSTRAINT fk_system_notifications_publisher
    FOREIGN KEY (publisher_id) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 文件表：保存图片、视频、普通文件的元数据。
-- 文件本体不存入 MySQL，只保存路径、URL、大小、类型等信息。
CREATE TABLE files (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '文件ID',
  uploader_id BIGINT UNSIGNED NOT NULL COMMENT '上传者用户ID',
  original_name VARCHAR(255) NOT NULL COMMENT '原始文件名',
  storage_path VARCHAR(512) NOT NULL COMMENT '文件在本地或对象存储中的保存路径',
  url VARCHAR(512) NOT NULL COMMENT '浏览器访问文件的URL',
  thumb_url VARCHAR(512) DEFAULT NULL COMMENT '缩略图URL，常用于图片和视频封面',
  mime_type VARCHAR(128) NOT NULL COMMENT '文件MIME类型',
  file_ext VARCHAR(32) DEFAULT NULL COMMENT '文件后缀',
  size BIGINT UNSIGNED NOT NULL COMMENT '文件大小，单位字节',
  width INT UNSIGNED DEFAULT NULL COMMENT '图片或视频宽度',
  height INT UNSIGNED DEFAULT NULL COMMENT '图片或视频高度',
  duration INT UNSIGNED DEFAULT NULL COMMENT '视频或音频时长，单位秒',
  storage_status TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 2已过期 3已删除 4已归档',
  expires_at DATETIME DEFAULT NULL COMMENT '文件资源过期时间，默认上传后3个月',
  deleted_at DATETIME DEFAULT NULL COMMENT '文件本体删除时间，未删除时为NULL',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '上传时间',
  INDEX idx_uploader_id (uploader_id),
  INDEX idx_created_at (created_at),
  INDEX idx_storage_status_expires (storage_status, expires_at),
  CONSTRAINT fk_files_uploader
    FOREIGN KEY (uploader_id) REFERENCES users (id)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 会话表：单聊和群聊统一抽象为会话。
-- type=1 表示单聊，type=2 表示群聊。
CREATE TABLE conversations (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '会话ID',
  type TINYINT NOT NULL COMMENT '1单聊 2群聊',
  target_id BIGINT UNSIGNED NOT NULL COMMENT '单聊为较小用户ID组合生成的目标ID或群ID',
  last_message_id BIGINT UNSIGNED DEFAULT NULL COMMENT '最后一条消息ID',
  last_message_at DATETIME DEFAULT NULL COMMENT '最后一条消息时间',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  UNIQUE KEY uk_type_target (type, target_id),
  INDEX idx_last_message_at (last_message_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 会话成员表：保存用户和会话之间的关系。
-- 单聊一般有两个成员，群聊可以有多个成员。
CREATE TABLE conversation_members (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '会话成员记录ID',
  conversation_id BIGINT UNSIGNED NOT NULL COMMENT '会话ID',
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  deleted_at DATETIME DEFAULT NULL COMMENT '用户删除该会话的时间，NULL表示未删除',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  UNIQUE KEY uk_conversation_user (conversation_id, user_id),
  INDEX idx_user_updated (user_id, updated_at),
  CONSTRAINT fk_conversation_members_conversation
    FOREIGN KEY (conversation_id) REFERENCES conversations (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_conversation_members_user
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 消息表：保存所有聊天消息。
-- content 使用 JSON，便于同时支持文字、图片、视频、文件等不同消息内容。
CREATE TABLE messages (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '消息ID',
  conversation_id BIGINT UNSIGNED NOT NULL COMMENT '所属会话ID',
  conversation_type TINYINT NOT NULL COMMENT '1单聊 2群聊',
  sender_id BIGINT UNSIGNED NOT NULL COMMENT '发送者用户ID',
  message_type TINYINT NOT NULL COMMENT '1文本 2图片 3视频 4文件 5系统消息',
  content JSON NOT NULL COMMENT '消息内容，JSON格式',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 2撤回 3删除',
  recalled_at DATETIME DEFAULT NULL COMMENT '撤回时间，未撤回时为NULL',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '发送时间',
  INDEX idx_conversation_id_id (conversation_id, id),
  INDEX idx_sender_id (sender_id),
  INDEX idx_created_at (created_at),
  CONSTRAINT fk_messages_conversation
    FOREIGN KEY (conversation_id) REFERENCES conversations (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_messages_sender
    FOREIGN KEY (sender_id) REFERENCES users (id)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- conversations.last_message_id 依赖 messages.id。
-- 由于 conversations 和 messages 互相引用，先建表，再通过 ALTER TABLE 添加该外键。
ALTER TABLE conversations
  ADD CONSTRAINT fk_conversations_last_message
    FOREIGN KEY (last_message_id) REFERENCES messages (id)
    ON DELETE SET NULL ON UPDATE CASCADE;

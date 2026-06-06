-- 创建文件记录，保存上传文件的元数据信息
-- name: file_create
INSERT INTO files (
    uploader_id, original_name, storage_path, url, thumb_url, mime_type, file_ext,
    size, width, height, duration, expires_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

-- 根据文件ID查询文件元数据，只返回正常状态的文件
-- name: file_get_by_id
SELECT id, original_name, url, thumb_url, mime_type, file_ext, size, width, height, duration, expires_at
FROM files
WHERE id = ? AND storage_status = 1

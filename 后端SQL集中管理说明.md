# 后端 SQL 集中管理说明

## 1. 目标

后端业务 SQL 统一放在：

```text
code/internal/repository/sql/
```

Go 代码不再直接写大段 SQL 字符串，而是通过查询名称调用：

```go
sqlQuery("chat_list_conversations")
```

这样可以让 repository 代码更清晰，也方便后续集中修改 SQL、排查慢查询和维护索引。

## 2. 文件分类

当前按业务模块拆分：

```text
code/internal/repository/sql/user.sql
code/internal/repository/sql/friend.sql
code/internal/repository/sql/chat.sql
code/internal/repository/sql/group.sql
code/internal/repository/sql/file.sql
```

建表、改表、加索引仍然放在：

```text
migrations/
```

区别：

- `migrations/*.sql`：数据库结构和初始化。
- `repository/sql/*.sql`：后端业务查询和写入语句。

## 3. SQL 命名格式

每条 SQL 使用 `-- name:` 标记：

```sql
-- name: group_list_by_user
SELECT ...
FROM group_members gm
WHERE gm.user_id = ?
```

规则：

- 名称必须唯一。
- 建议使用 `模块_动作` 命名。
- 不要在一个 `-- name:` 下写多条需要分别执行的 SQL。
- 参数仍然使用 `?` 占位，避免 SQL 注入。

## 4. Go 调用方式

repository 中通过 `sqlQuery(name)` 获取 SQL：

```go
rows, err := r.db.QueryContext(ctx, sqlQuery("group_list_by_user"), userID)
```

事务中也一样：

```go
_, err := tx.ExecContext(ctx, sqlQuery("group_member_upsert"), groupID, userID)
```

如果名称不存在，程序会 panic，开发阶段可以尽早发现 SQL 名字写错。

## 5. 加载方式

`code/internal/repository/sql_store.go` 使用 Go `embed`：

```go
//go:embed sql/*.sql
var sqlFiles embed.FS
```

优点：

- SQL 文件会编译进 Go 程序。
- 部署时不需要额外复制 SQL 文件。
- 仍然可以在项目中单独查看和维护 SQL。

## 6. 后续建议

- 复杂查询优先放入 SQL 文件。
- 简单查询也可以统一放入 SQL 文件，当前项目已经按这个方式整理。
- 后续可以给 SQL 加注释，说明索引依赖和业务含义。
- 如果项目继续变大，可以引入 `sqlc` 这类工具生成类型安全代码。

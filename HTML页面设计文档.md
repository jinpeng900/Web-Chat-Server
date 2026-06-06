# HTML 页面设计文档

## 1. 设计目标

本项目浏览器端采用 HTML、CSS、JavaScript 实现聊天系统页面。页面需要支持用户登录注册、聊天主界面、个人资料管理、好友管理、群聊管理、全站通知、文件预览和错误提示。

页面设计原则：

- 页面按功能分类存放，避免所有 HTML 混在一个目录。
- 公共 CSS、JS、图片资源统一放在 `assets/`。
- 错误页面单独归类，便于 Nginx 或 Go 服务按状态码返回。
- 登录、注册、欢迎页属于未登录页面。
- 聊天、个人管理、群聊、通知属于登录后页面。
- 图片、视频、文件预览由聊天页面触发，不单独存储业务数据。

## 2. 推荐目录结构

```text
web/
  index.html
  auth/
    login.html
    register.html
    forgot.html
  main/
    welcome.html
    chat.html
  user/
    profile.html
    settings.html
  friend/
    friends.html
    friend_requests.html
  group/
    groups.html
    group_detail.html
  notification/
    notifications.html
    notification_detail.html
  preview/
    image_preview.html
    video_preview.html
    file_preview.html
  errors/
    400.html
    403.html
    404.html
    405.html
    error.html
  assets/
    css/
      base.css
      auth.css
      chat.css
      user.css
      error.css
    js/
      api.js
      auth.js
      websocket.js
      chat.js
      upload.js
      user.js
      group.js
      notification.js
    images/
      logo.png
      default-avatar.png
      file-icon.png
```

说明：

- `index.html`：入口页，根据登录状态跳转。
- `auth/`：登录注册相关页面。
- `main/`：欢迎页和聊天主界面。
- `user/`：个人资料和个人设置。
- `friend/`：好友和好友申请。
- `group/`：群列表和群详情。
- `notification/`：全站通知列表和详情。
- `preview/`：图片、视频、文件预览页面。
- `errors/`：错误页面。
- `assets/`：公共静态资源。

## 3. 页面分类总览

| 分类 | 页面 | 说明 |
| --- | --- | --- |
| 入口 | `index.html` | 判断登录状态，跳转欢迎页或登录页 |
| 认证 | `auth/login.html` | 用户登录 |
| 认证 | `auth/register.html` | 用户注册 |
| 认证 | `auth/forgot.html` | 忘记密码和重置密码 |
| 首页 | `main/welcome.html` | 登录后的欢迎页或引导页 |
| 聊天 | `main/chat.html` | 私聊、群聊、消息列表、输入框 |
| 用户 | `user/profile.html` | 查看和编辑个人资料 |
| 用户 | `user/settings.html` | 账号设置、安全设置 |
| 好友 | `main/friends.html` | 好友列表、搜索用户、待处理好友申请 |
| 群聊 | `group/groups.html` | 我的群聊列表 |
| 群聊 | `group/group_detail.html` | 群详情、群成员、群公告 |
| 通知 | `notification/notifications.html` | 全站通知列表 |
| 通知 | `notification/notification_detail.html` | 全站通知详情 |
| 预览 | `preview/image_preview.html` | 图片大图预览 |
| 预览 | `preview/video_preview.html` | 视频播放 |
| 预览 | `preview/file_preview.html` | 文件详情和下载 |
| 错误 | `errors/400.html` | 请求参数错误 |
| 错误 | `errors/403.html` | 无权限访问 |
| 错误 | `errors/404.html` | 页面不存在 |
| 错误 | `errors/405.html` | 请求方法不允许 |
| 错误 | `errors/error.html` | 通用错误页 |

## 4. 入口页面

### 4.1 `index.html`

用途：

- 作为浏览器访问系统的默认入口。
- 检查本地是否存在 token。
- 如果未登录，跳转到 `auth/login.html`。
- 如果已登录，跳转到 `main/chat.html` 或 `main/welcome.html`。

页面逻辑：

```text
读取 localStorage.access_token
  |
  |-- 不存在 -> auth/login.html
  |-- 存在 -> 调用 /api/users/me 校验
        |
        |-- 校验成功 -> main/chat.html
        |-- 校验失败 -> 清理 token -> auth/login.html
```

## 5. 认证页面

### 5.1 `auth/login.html`

用途：

- 用户登录。
- 登录成功后保存 token。
- 跳转到聊天主页。

页面元素：

- 用户名输入框。
- 密码输入框。
- 登录按钮。
- 注册入口。
- 错误提示区域。

调用接口：

```text
POST /api/login
```

成功后：

```text
localStorage.setItem("access_token", token)
location.href = "../main/chat.html"
```

常见错误：

- 用户不存在。
- 密码错误。
- 用户已被禁用。
- 网络异常。

### 5.2 `auth/register.html`

用途：

- 用户注册。
- 注册成功后跳转登录页，或直接登录进入聊天页。

页面元素：

- 用户名输入框。
- 昵称输入框。
- 密码输入框。
- 确认密码输入框。
- 头像选择区域。
- 圆形头像预览。
- 无头像选项。
- 注册按钮。
- 返回登录入口。

调用接口：

```text
POST /api/register
```

前端校验：

- 用户名不能为空。
- 昵称不能为空。
- 密码长度不能太短。
- 两次密码必须一致。
- 头像文件只能选择图片。
- 头像原图建议不超过 2 MB。

头像交互：

- 未选择头像时，预览区显示昵称首字或用户名首字。
- 选择头像后，预览区立即以圆形展示。
- 注册提交前先上传头像，成功后把 `avatar_url` 一起提交给注册接口。
- 用户选择无头像时，注册请求中的 `avatar_url` 为空。

### 5.3 `auth/forgot.html`

用途：

- 发送密码重置请求。
- 输入重置验证码。
- 设置新密码。

页面元素：

- 用户名输入框。
- 重置验证码输入框。
- 新密码输入框。
- 发送重置请求按钮。
- 重置密码按钮。
- 返回登录入口。

调用接口：

```text
POST /api/password/forgot
POST /api/password/reset
```

前端校验：

- 用户名格式必须正确。
- 重置密码时验证码不能为空。
- 新密码至少 6 位。

## 6. 主页面

### 6.1 `main/welcome.html`

用途：

- 登录后的欢迎页。
- 展示用户昵称、系统入口和最近使用入口。

页面元素：

- 顶部导航。
- 当前用户信息。
- 进入聊天按钮。
- 好友管理入口。
- 群聊管理入口。
- 全站通知入口。

说明：

- 如果项目希望登录后直接进入聊天页，也可以让 `welcome.html` 只作为简短过渡页。

### 6.2 `main/chat.html`

用途：

- 系统核心页面。
- 支持私聊、群聊、文字消息、图片消息、视频消息、文件消息。

页面布局：

```text
+------------------------------------------------+
| 顶部栏：Logo / 当前用户 / 通知 / 设置 / 退出   |
+------------+----------------------+------------+
| 会话列表   | 消息列表             | 详情栏     |
|            |                      |            |
| 私聊会话   | 聊天记录             | 好友信息   |
| 群聊会话   | 图片/视频/文件消息   | 群成员     |
|            |                      | 群公告     |
+------------+----------------------+------------+
| 输入区：文本框 / 图片 / 视频 / 文件 / 发送     |
+------------------------------------------------+
```

页面模块：

- 会话列表。
- 消息列表。
- 消息输入框。
- 图片上传按钮。
- 视频上传按钮。
- 文件上传按钮。
- 当前会话详情。
- WebSocket 状态提示。

调用接口：

```text
GET  /api/conversations
GET  /api/conversations/{conversation_id}/messages
POST /api/files/upload
POST /api/messages/{message_id}/recall
GET  /ws?token=<access_token>
```

WebSocket 事件：

```text
chat_message
message_ack
message_recalled
system_notification
ping
pong
```

消息展示规则：

- 自己发送的消息靠右。
- 他人发送的消息靠左。
- 群聊消息展示发送者头像和昵称。
- 文本消息直接显示文本。
- 图片消息默认显示缩略图，点击进入大图预览。
- 视频消息默认显示封面、时长和大小，点击播放。
- 文件消息显示文件名、大小和下载按钮。
- 文件过期时显示“文件已过期”。
- 撤回消息显示“消息已撤回”。

## 7. 好友管理页面

### 7.1 `main/friends.html`

用途：

- 搜索用户并发送好友申请。
- 查看待处理好友申请。
- 同意或拒绝好友申请。
- 查看好友列表。
- 点击好友查看好友资料预览。
- 从好友资料预览进入聊天页。

页面元素：

- 添加好友搜索框。
- 搜索结果列表。
- 待处理申请列表。
- 我的好友列表。
- 当前用户右上角圆形头像入口。
- 好友资料预览弹窗。
- 发消息按钮。

调用接口：

```text
GET  /api/users/search?keyword={keyword}
GET  /api/friends
GET  /api/friends/{friend_id}
POST /api/friend-requests
GET  /api/friend-requests?type=received
POST /api/friend-requests/{id}/accept
POST /api/friend-requests/{id}/reject
```

说明：

- 好友申请处理后不再展示在待处理列表中。
- 同意申请后后端会写入 `A -> B` 和 `B -> A` 两条好友关系。
- 聊天页只保留聊天工作台，不展示好友申请模块。
- 点击好友的“发消息”后跳转到 `main/chat.html?friend_id={friend_id}`，由聊天页加载对应聊天框。

## 8. 个人管理页面

### 8.1 `user/profile.html`

用途：

- 查看和编辑个人资料。

页面元素：

- 圆形头像预览。
- 用户名。
- 昵称。
- 个人简介。
- 最后在线时间。
- 上传头像按钮。
- 删除头像按钮。
- 保存按钮。

调用接口：

```text
GET /api/users/me
PUT /api/users/me
POST /api/avatars/upload
DELETE /api/users/me/avatar
```

说明：

- 用户名允许修改，但必须保持唯一，格式仍为 4 到 32 位字母、数字或下划线。
- 头像通过头像专用接口上传，后端需要裁剪为正方形并缩放为固定尺寸。
- 有头像时显示圆形图片，无头像时显示昵称或用户名文字占位。
- 点击聊天主页右上角头像或文字占位，也可以打开个人资料面板。

### 8.2 `user/settings.html`

用途：

- 账号设置和安全设置。

页面元素：

- 修改密码入口。
- 退出登录按钮。
- 清除本地缓存按钮。
- 账号状态展示。

说明：

- 当前 API 文档暂未设计修改密码接口，可以后续补充。
- 退出登录时前端清理 token，并跳转登录页。

## 8. 好友页面

### 8.1 `friend/friends.html`

用途：

- 展示好友列表。
- 搜索用户。
- 发起好友申请。
- 删除好友。

页面元素：

- 好友列表。
- 搜索框。
- 用户搜索结果。
- 发送好友申请按钮。
- 删除好友按钮。

调用接口：

```text
GET    /api/friends
GET    /api/users/search
POST   /api/friend-requests
DELETE /api/friends/{friend_id}
```

说明：

- 删除好友时后端必须同时删除双向关系。

### 8.2 `friend/friend_requests.html`

用途：

- 查看收到的好友申请。
- 查看发出的好友申请。
- 同意或拒绝申请。

调用接口：

```text
GET  /api/friend-requests
POST /api/friend-requests/{id}/accept
POST /api/friend-requests/{id}/reject
```

## 9. 群聊页面

### 9.1 `group/groups.html`

用途：

- 展示用户加入的群聊。
- 创建新群。

调用接口：

```text
GET  /api/groups
POST /api/groups
```

### 9.2 `group/group_detail.html`

用途：

- 查看群资料。
- 修改群名称、头像、公告。
- 查看群成员。
- 邀请成员。
- 移除成员。
- 退出群聊。

调用接口：

```text
GET    /api/groups/{group_id}
PUT    /api/groups/{group_id}
POST   /api/groups/{group_id}/members
DELETE /api/groups/{group_id}/members/{user_id}
POST   /api/groups/{group_id}/quit
```

权限规则：

- 群主和管理员可以修改群信息。
- 群主和管理员可以邀请或移除成员。
- 普通成员只能查看群信息和退出群聊。

## 10. 通知页面

### 10.1 `notification/notifications.html`

用途：

- 展示全站通知列表。

调用接口：

```text
GET /api/system-notifications
```

展示规则：

- 只展示已发布且未过期的通知。
- 重要通知可以置顶或高亮。
- 当前设计不维护已读/未读状态。

### 10.2 `notification/notification_detail.html`

用途：

- 展示通知正文。

调用接口：

```text
GET /api/system-notifications/{notification_id}
```

## 11. 预览页面

### 11.1 `preview/image_preview.html`

用途：

- 展示图片原图。
- 支持缩放、关闭、下载。

入口：

- 用户在聊天页面点击图片缩略图。

### 11.2 `preview/video_preview.html`

用途：

- 播放视频。
- 展示视频封面、时长、大小。

入口：

- 用户在聊天页面点击视频消息。

说明：

- 视频播放会占用较多网络资源。
- 推荐文件走对象存储或 CDN。

### 11.3 `preview/file_preview.html`

用途：

- 展示文件名称、大小、类型、过期时间。
- 提供下载按钮。

入口：

- 用户在聊天页面点击文件消息。

文件状态：

```text
storage_status = 1：正常下载
storage_status = 2：文件已过期
storage_status = 3：文件已删除
storage_status = 4：文件已归档
```

## 12. 错误页面

### 12.1 `errors/400.html`

状态码：

```text
400 Bad Request
```

用途：

- 请求参数错误。
- 表单字段缺失。
- URL 参数格式不正确。

页面提示：

```text
请求参数错误，请检查后重试。
```

### 12.2 `errors/403.html`

状态码：

```text
403 Forbidden
```

用途：

- 未登录访问受保护页面。
- 登录用户没有权限。
- 普通成员访问管理员功能。

页面提示：

```text
没有权限访问该页面。
```

### 12.3 `errors/404.html`

状态码：

```text
404 Not Found
```

用途：

- 页面不存在。
- 资源不存在。
- 路由不存在。

页面提示：

```text
页面不存在或已被删除。
```

### 12.4 `errors/405.html`

状态码：

```text
405 Method Not Allowed
```

用途：

- 请求方法错误。
- 例如用 `GET` 访问只允许 `POST` 的接口。

页面提示：

```text
请求方法不被允许。
```

### 12.5 `errors/error.html`

用途：

- 通用错误页面。
- 服务内部错误。
- 网络异常。
- 未知错误。

页面提示：

```text
系统出现异常，请稍后重试。
```

## 13. 页面跳转关系

```text
index.html
  |-- 未登录 -> auth/login.html
  |-- 已登录 -> main/chat.html

auth/login.html
  |-- 登录成功 -> main/chat.html
  |-- 注册账号 -> auth/register.html
  |-- 忘记密码 -> auth/forgot.html

auth/register.html
  |-- 注册成功 -> auth/login.html

auth/forgot.html
  |-- 重置成功 -> auth/login.html

main/chat.html
  |-- 个人资料 -> user/profile.html
  |-- 好友管理 -> friend/friends.html
  |-- 好友申请 -> friend/friend_requests.html
  |-- 群聊管理 -> group/groups.html
  |-- 全站通知 -> notification/notifications.html
  |-- 图片预览 -> preview/image_preview.html
  |-- 视频预览 -> preview/video_preview.html
  |-- 文件预览 -> preview/file_preview.html
```

## 14. 前端公共 JS 设计

### 14.1 `assets/js/api.js`

职责：

- 封装 HTTP 请求。
- 自动携带 token。
- 统一处理错误码。
- token 过期时跳转登录页。

### 14.2 `assets/js/auth.js`

职责：

- 登录。
- 注册。
- 退出登录。
- token 保存和清理。

### 14.3 `assets/js/websocket.js`

职责：

- WebSocket 建连。
- 断线重连。
- 心跳 ping/pong。
- 消息事件分发。

### 14.4 `assets/js/chat.js`

职责：

- 会话列表。
- 历史消息加载。
- 发送消息。
- 接收消息。
- 撤回消息。
- 消息渲染。

### 14.5 `assets/js/upload.js`

职责：

- 图片上传。
- 视频上传。
- 文件上传。
- 上传进度展示。
- 上传大小和类型校验。

## 15. 权限与登录拦截

需要登录的页面：

```text
main/chat.html
main/welcome.html
user/profile.html
user/settings.html
friend/friends.html
friend/friend_requests.html
group/groups.html
group/group_detail.html
notification/notifications.html
notification/notification_detail.html
preview/*
```

不需要登录的页面：

```text
auth/login.html
auth/register.html
auth/forgot.html
errors/*
```

前端进入需要登录的页面时：

1. 检查本地 token。
2. 没有 token，跳转 `auth/login.html`。
3. 有 token，调用 `/api/users/me` 校验。
4. 校验失败，清理 token 并跳转登录页。

## 16. 页面与后端服务对应关系

```text
auth/login.html             -> api-server /api/login
auth/register.html          -> api-server /api/register
main/chat.html              -> api-server + ws-server
user/profile.html           -> api-server /api/users/me
friend/friends.html         -> api-server /api/friends
group/groups.html           -> api-server /api/groups
notification/*.html         -> api-server /api/system-notifications
preview/*.html              -> api-server /api/files/{file_id} 或对象存储/CDN
errors/*.html               -> Nginx 或 Go 服务返回
```

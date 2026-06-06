package apperror

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

var (
	ErrUnauthorized     = New(10001, "未登录")
	ErrInvalidToken     = New(10002, "token 无效")
	ErrBadRequest       = New(10005, "请求参数错误")
	ErrUserNotFound     = New(20001, "用户不存在")
	ErrUsernameExists   = New(20002, "用户名已存在")
	ErrPasswordWrong    = New(20003, "密码错误")
	ErrUserDisabled     = New(20004, "用户已被禁用")
	ErrResetCodeInvalid = New(20005, "重置验证码无效")
	ErrFriendNotFound   = New(30001, "好友关系不存在")
	ErrAlreadyFriend    = New(30002, "已经是好友")
	ErrFriendReqMissing = New(30003, "好友申请不存在")
	ErrAddSelfFriend    = New(30004, "不能添加自己为好友")
	ErrFriendReqHandled = New(30005, "好友申请已处理")
	ErrGroupNotFound    = New(40001, "群不存在")
	ErrNotGroupMember   = New(40002, "不在群内")
	ErrGroupForbidden   = New(40003, "群权限不足")
	ErrAlreadyInGroup   = New(40004, "用户已经在群内")
	ErrGroupDismissed   = New(40005, "群聊已解散")
	ErrFileTooLarge     = New(60001, "文件过大")
	ErrFileType         = New(60002, "文件类型不支持")
	ErrFileMissing      = New(60003, "文件不存在")
)

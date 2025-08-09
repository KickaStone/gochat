package errs

const (
	OK                   string = "OK"                     // 成功
	SessionNotFound      string = "SESSION_NOT_FOUND"      // 会话不存在
	SessionAlreadyExists string = "SESSION_ALREADY_EXISTS" // 会话已存在
	SessionCreateFailed  string = "SESSION_CREATE_FAILED"  // 会话创建失败
	SessionDeleteFailed  string = "SESSION_DELETE_FAILED"  // 会话删除失败
	SessionCreateAllowed string = "SESSION_CREATE_ALLOWED" // 可以创建会话
)

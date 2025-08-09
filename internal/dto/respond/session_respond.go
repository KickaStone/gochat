package respond

type UserSessionListRespond struct {
	SessionID string `json:"session_id"`
	Avatar    string `json:"avatar"`
	UserId    string `json:"user_id"`
	UserName  string `json:"user_name"`
}

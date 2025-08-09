package respond

type UserSessionListRespond struct {
	SessionID string `json:"session_id"`
	Avatar    string `json:"avatar"`
	UserID    string `json:"user_id"`
	UserName  string `json:"user_name"`
}

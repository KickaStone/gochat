package request

type GetUserSessionListRequest struct {
	OwnerID string `json:"owner_id"`
}

type OpenSessionRequest struct {
	SendID    string `json:"send_id"`
	ReceiveID string `json:"receive_id"`
}

type CreateSessionRequest struct {
	SendID    string `json:"send_id"`
	ReceiveID string `json:"receive_id"`
}

type DeleteSessionRequest struct {
	OwnerID   string `json:"owner_id"`
	SessionID string `json:"session_id"`
}

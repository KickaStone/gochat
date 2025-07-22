package respond

type LoadMyGroupRespond struct {
	GroupUUID string `json:"group_uuid"`
	GroupName string `json:"group_name"`
	Avatar    string `json:"avatar"`
}

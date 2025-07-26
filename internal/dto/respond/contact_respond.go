package respond

import "time"

type MyUserListRespond struct {
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Avatar   string `json:"avatar"`
}

type MyGroupListRespond struct {
	GroupID   string `json:"group_id"`
	GroupName string `json:"group_name"`
	Avatar    string `json:"avatar"`
}

type GetContactInfoRespond struct {
	ContactID        string `json:"contact_id"`
	ContactName      string `json:"contact_name"`
	ContactAvatar    string `json:"contact_avatar"`
	ContactBirthday  string `json:"contact_birthday"`
	ContactEmail     string `json:"contact_email"`
	ContactPhone     string `json:"contact_phone"`
	ContactGender    int8   `json:"contact_gender"`
	ContactSignature string `json:"contact_signature"`
}

type GetContactApplyListRespond struct {
	ApplyID       string    `json:"apply_id"`
	ApplyType     int8      `json:"apply_type"`
	ApplyStatus   int8      `json:"apply_status"`
	ApplyMessage  string    `json:"apply_message"`
	ApplyTime     time.Time `json:"apply_time"`
	ContactName   string    `json:"contact_name"`
	ContactAvatar string    `json:"contact_avatar"`
	ContactID     string    `json:"contact_id"`
}

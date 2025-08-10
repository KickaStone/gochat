package model

import (
	"database/sql"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// uuid是唯一索引
type UserInfo struct {
	ID            int64          `gorm:"column:id;primaryKey;comment:用户ID"`
	UUID          string         `gorm:"column:uuid;uniqueIndex;type:char(36);comment:用户UUID"`
	Nickname      string         `gorm:"column:nickname;type:varchar(20);comment:用户昵称"`
	Telephone     string         `gorm:"column:telephone;index;not null;type:char(11);comment:手机号码"`
	Email         string         `gorm:"column:email;type:char(30);comment:邮箱"`
	Avatar        string         `gorm:"column:avatar;type:char(255);default:https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png;not null;comment:头像"`
	Gender        int8           `gorm:"column:gender;comment:性别 0:男 1:女"`
	Signature     string         `gorm:"column:signature;type:varchar(100);comment:个性签名"`
	Password      string         `gorm:"column:password;type:char(18);comment:密码"`
	Birthday      string         `gorm:"column:birthday;type:char(8);comment:生日"`
	CreatedAt     time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
	IsAdmin       int8           `gorm:"column:is_admin;not null;comment:是否管理员，0:否，1:是"`
	LastOnlineAt  sql.NullTime   `gorm:"column:last_online_at;type:datetime;comment:上次登录时间"`
	LastOfflineAt sql.NullTime   `gorm:"column:last_offline_at;type:datetime;comment:最近离线时间"`
	Status        int8           `gorm:"column:status;not null;comment:用户状态，0:禁用，1:正常"`
}

type GroupInfo struct {
	ID        int64           `gorm:"column:id;primaryKey;comment:群组ID"`
	UUID      string          `gorm:"column:uuid;uniqueIndex;type:char(36);comment:群组UUID"`
	Name      string          `gorm:"column:name;type:varchar(20);not null;comment:群组名称"`
	Notice    string          `gorm:"column:notice;type:varchar(255);comment:群公告"`
	Members   json.RawMessage `gorm:"column:members;type:json;comment:群成员列表"`
	MemberCnt int             `gorm:"column:member_cnt;default:1;comment:群成员数量"`
	OwnerID   string          `gorm:"column:owner_id;comment:群主ID"`
	AddMode   int8            `gorm:"column:add_mode;default:0;comment:加群方式 0:直接加入 1:需要验证"`
	Avatar    string          `gorm:"column:avatar;type:char(255);https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png;not null;comment:群头像"`
	Status    int8            `gorm:"column:status;not null;default:0;comment:群状态 0:正常 1:禁用 2:解散"`
	CreatedAt time.Time       `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	UpdatedAt time.Time       `gorm:"column:updated_at;index;type:datetime;not null;comment:更新时间"`
	DeletedAt gorm.DeletedAt  `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
}

// UserContact 联系人
type UserContact struct {
	ID          int64          `gorm:"column:id;primaryKey;comment:联系人ID，自增"`
	UserID      string         `gorm:"column:user_id;index;type:char(36);not null;comment:用户id"`
	ContactID   string         `gorm:"column:contact_id;index;type:char(36);not null;comment:联系人UUID"`
	ContactType int8           `gorm:"column:contact_type;not null;;comment:联系人类型 0:好友 1:群组"`
	Status      int8           `gorm:"column:status;not null;default:0;comment:状态 0:正常 1:拉黑 2:被拉黑 3:删除好友 4:被删除好友 5:被禁言 6:退出群聊 7:被踢出群聊"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:datetime;not null;comment:创建时间"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:datetime;not null;comment:更新时间"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index;comment:删除时间"`
}

// ContractApply
type ContactApply struct {
	ID          int64          `gorm:"column:id;primaryKey;comment:申请ID"`
	UUID        string         `gorm:"column:uuid;uniqueIndex;type:char(36);comment:申请UUID"`
	UserID      string         `gorm:"column:user_id;index;type:char(36);not null;comment:申请人ID"`
	ContactID   string         `gorm:"column:contact_id;index;type:char(36);not null;comment:被申请人ID"`
	ContactType int8           `gorm:"column:contact_type;not null;comment:申请类型"`
	Status      int8           `gorm:"column:status;not null;comment:申请状态 0:待处理 1:已同意 2:已拒绝"`
	Message     string         `gorm:"column:message;type:varchar(100);comment:申请消息"`
	LastApplyAt time.Time      `gorm:"column:last_apply_at;type:datetime;not null;comment:最后申请时间"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index;comment:删除时间"`
}

// Session
type Session struct {
	ID          int64          `gorm:"column:id;primaryKey;comment:会话ID"`
	UUID        string         `gorm:"column:uuid;uniqueIndex;type:char(36);comment:会话UUID"`
	SendID      string         `gorm:"column:send_id;index;type:char(36);not null;comment:发送者ID"`
	ReceiveID   string         `gorm:"column:receive_id;index;type:char(36);not null;comment:接收者ID"`
	ReceiveName string         `gorm:"column:receive_name;type:varchar(20);not null;comment:接收者名称"`
	Avatar      string         `gorm:"column:avatar;type:char(255);default:default_avatar.png;not null;comment:头像"`
	CreatedAt   time.Time      `gorm:"column:created_at;index;type:datetime;comment:创建时间"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index;comment:删除时间"`
}

// Message
type Message struct {
	ID         int64        `gorm:"column:id;primaryKey;comment:自增id"`
	UUID       string       `gorm:"column:uuid;uniqueIndex;type:char(36);not null;comment:消息uuid"`
	SessionID  string       `gorm:"column:session_id;index;type:char(36);not null;comment:会话uuid"`
	Type       int8         `gorm:"column:type;not null;comment:消息类型，0.文本，1.语音，2.文件，3.通话"` // 通话不用存消息内容或者url
	Content    string       `gorm:"column:content;type:TEXT;comment:消息内容"`
	URL        string       `gorm:"column:url;type:char(255);comment:消息url"`
	SendID     string       `gorm:"column:send_id;index;type:char(36);not null;comment:发送者uuid"`
	SendName   string       `gorm:"column:send_name;type:varchar(20);not null;comment:发送者昵称"`
	SendAvatar string       `gorm:"column:send_avatar;type:varchar(255);not null;comment:发送者头像"`
	ReceiveID  string       `gorm:"column:receive_id;index;type:char(36);not null;comment:接受者uuid"`
	FileType   string       `gorm:"column:file_type;type:char(10);comment:文件类型"`
	FileName   string       `gorm:"column:file_name;type:varchar(50);comment:文件名"`
	FileSize   string       `gorm:"column:file_size;type:char(20);comment:文件大小"`
	Status     int8         `gorm:"column:status;not null;comment:状态，0.未发送，1.已发送"`
	CreatedAt  time.Time    `gorm:"column:created_at;not null;comment:创建时间"`
	SendAt     sql.NullTime `gorm:"column:send_at;comment:发送时间"`
	AVdata     string       `gorm:"column:av_data;comment:通话传递数据"`
}

func (Message) TableName() string {
	return "message"
}

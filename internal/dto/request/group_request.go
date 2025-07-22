package request

type CreateGroupRequest struct {
	Name    string `json:"name" binding:"required"`     // 群组名称
	Notice  string `json:"notice"`                      // 群公告
	OwnerID string `json:"owner_id" binding:"required"` // 群主ID
	AddMode int8   `json:"add_mode"`                    // 加群方式 0:直接加入 1:需要验证
	Avatar  string `json:"avatar"`                      // 群头像
}

type OwnlistRequest struct {
	OwnerID string `json:"owner_id" binding:"required"` // 群主ID
}

type CheckGroupAddModeRequest struct {
	GroupUUID string `json:"group_uuid" binding:"required"` // 群组UUID
}

type EnterGroupDirectlyRequest struct {
	GroupUUID string `json:"group_uuid" binding:"required"` // 群组UUID
	UserUUID  string `json:"user_uuid" binding:"required"`  // 用户UUID
}

type LeaveGroupRequest struct {
	GroupUUID string `json:"group_uuid" binding:"required"` // 群组UUID
	UserUUID  string `json:"user_uuid" binding:"required"`  // 用户UUID
}

type DismissGroupRequest struct {
}

type GetGroupInfoRequest struct {
}

type UpdateGroupInfoRequest struct {
}

type GetGroupMembersRequest struct {
}

type RemoveGroupMemberRequest struct {
}

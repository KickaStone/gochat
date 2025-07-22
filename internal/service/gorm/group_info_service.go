package gorm

import (
	"encoding/json"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/internal/model"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
)

type groupInfoService struct{}

var GroupInfoService = &groupInfoService{}

func (g *groupInfoService) CreateGroup(req request.CreateGroupRequest) (string, int) {
	group := model.GroupInfo{
		UUID:      random.GetUUID(),
		Name:      req.Name,
		Notice:    req.Notice,
		OwnerID:   req.OwnerID,
		MemberCnt: 1,
		AddMode:   req.AddMode,
		Avatar:    req.Avatar,
		Status:    enum.GROUP_STATUS_NORMAL,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	var members []string
	members = append(members, req.OwnerID)
	membersJSON, err := json.Marshal(members)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	group.Members = membersJSON
	if err := dao.GormDB.Create(&group).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 添加联系人
	contact := model.UserContact{
		UserID:      req.OwnerID,
		ContactID:   group.UUID,
		ContactType: enum.CONTACT_TYPE_GROUP,
		Status:      enum.CONTACT_STATUS_NORMAL,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := dao.GormDB.Create(&contact).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "群组创建成功", 0
}

// LoadMyGroup 加载我的群组
func (g *groupInfoService) LoadMyGroup(ownerID string) (string, []respond.LoadMyGroupRespond, int) {
	// 从GroupInfo表中查询ownerID为ownerID的群组，按创建时间降序
	var groupList []model.GroupInfo
	res := dao.GormDB.Order("created_at desc").Where("owner_id = ?", ownerID).Find(&groupList)

	if res.RowsAffected == 0 {
		return "没有找到群组", nil, 0
	}

	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var groupResponds []respond.LoadMyGroupRespond
	for _, group := range groupList {
		groupResponds = append(groupResponds, respond.LoadMyGroupRespond{
			GroupUUID: group.UUID,
			GroupName: group.Name,
			Avatar:    group.Avatar,
		})
	}

	return "加载群组成功", groupResponds, 0
}

// CheckGroupAddMode 获取群组加群方式
func (g *groupInfoService) CheckGroupAddMode(groupUUID string) (string, int8, int) {
	var group model.GroupInfo
	res := dao.GormDB.Where("uuid = ?", groupUUID).First(&group)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1, -1
	}
	return "获取群组加群方式成功", group.AddMode, 0
}

// EnterGroupDirectly 直接加入群组
func (g *groupInfoService) EnterGroupDirectly(groupUUID, userUUID string) (string, int) {
	var group model.GroupInfo
	res := dao.GormDB.Where("uuid = ?", groupUUID).First(&group)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	members = append(members, userUUID)
	membersJSON, err := json.Marshal(members)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	group.Members = membersJSON
	if err := dao.GormDB.Save(&group).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "加入群组成功", 0
}

// LeaveGroup 离开群组
func (g *groupInfoService) LeaveGroup(groupUUID, userUUID string) (string, int) {
	var group model.GroupInfo
	res := dao.GormDB.Where("uuid = ?", groupUUID).First(&group)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	var members []string
	if err := json.Unmarshal(group.Members, &members); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	for i, member := range members {
		if member == userUUID {
			members = append(members[:i], members[i+1:]...)
			break
		}
	}

	membersJSON, err := json.Marshal(members)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	group.Members = membersJSON
	if err := dao.GormDB.Save(&group).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "离开群组成功", 0
}

package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/service/gorm"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

func CreateGroup(c *gin.Context) {
	var req request.CreateGroupRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.GroupInfoService.CreateGroup(req)
	JSONBack(c, message, ret, nil)
}

func LoadMyGroup(c *gin.Context) {
	var loadMyGroupReq request.OwnlistRequest
	if err := c.BindJSON(&loadMyGroupReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, rsp, ret := gorm.GroupInfoService.LoadMyGroup(loadMyGroupReq.OwnerID)
	JSONBack(c, message, ret, rsp)
}

func CheckGroupAddMode(c *gin.Context) {
	var checkGroupAddModeReq request.CheckGroupAddModeRequest
	if err := c.BindJSON(&checkGroupAddModeReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, rsp, ret := gorm.GroupInfoService.CheckGroupAddMode(checkGroupAddModeReq.GroupUUID)
	JSONBack(c, message, ret, rsp)
}

func EnterGroupDirectly(c *gin.Context) {
	var enterGroupDirectlyReq request.EnterGroupDirectlyRequest
	if err := c.BindJSON(&enterGroupDirectlyReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.GroupInfoService.EnterGroupDirectly(enterGroupDirectlyReq.GroupUUID, enterGroupDirectlyReq.UserUUID)
	JSONBack(c, message, ret, nil)
}

func LeaveGroup(c *gin.Context) {
	var leaveGroupReq request.LeaveGroupRequest
	if err := c.BindJSON(&leaveGroupReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.GroupInfoService.LeaveGroup(leaveGroupReq.GroupUUID, leaveGroupReq.UserUUID)
	JSONBack(c, message, ret, nil)
}

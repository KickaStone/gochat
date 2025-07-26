package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/service/gorm"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

func GetUserList(c *gin.Context) {
	var req request.MyContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, data, ret := gorm.ContactService.GetUserList(req.OwnerID)
	JSONBack(c, message, ret, data)
}

func LoadMyJoinedGroup(c *gin.Context) {
	var req request.MyContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, data, ret := gorm.ContactService.LoadMyJoinedGroup(req.OwnerID)
	JSONBack(c, message, ret, data)
}

func GetContactInfo(c *gin.Context) {
	var req request.GetContactInfoRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, data, ret := gorm.ContactService.GetContactInfo(req.ContactID)
	JSONBack(c, message, ret, data)
}

func ApplyContact(c *gin.Context) {
	var req request.ApplyContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.ContactService.ApplyContact(req)
	JSONBack(c, message, ret, nil)
}

func GetContactApplyList(c *gin.Context) {
	var req request.MyContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, data, ret := gorm.ContactService.GetContactApplyList(req.OwnerID)
	JSONBack(c, message, ret, data)
}

func PassContactApply(c *gin.Context) {
	var req request.PassOrRejectContactApplyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.ContactService.PassContactApply(req.ApplyID)
	JSONBack(c, message, ret, nil)
}

func RejectContactApply(c *gin.Context) {
	var req request.PassOrRejectContactApplyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.ContactService.RejectContactApply(req.ApplyID)
	JSONBack(c, message, ret, nil)
}

func DeleteContact(c *gin.Context) {
	var req request.DeleteContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.ContactService.DeleteContact(req.OwnerID, req.ContactID)
	JSONBack(c, message, ret, nil)
}

func BlackContact(c *gin.Context) {
	var req request.BlackContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.ContactService.BlackContact(req.OwnerID, req.ContactID)
	JSONBack(c, message, ret, nil)
}

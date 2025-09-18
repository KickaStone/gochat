package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/service/gorm"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

func OpenSession(c *gin.Context) {
	var req request.OpenSessionRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, data, ret := gorm.SessionService.OpenSession(req)
	JSONBack(c, message, ret, data)
}

func DeleteSession(c *gin.Context) {
	var req request.DeleteSessionRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := gorm.SessionService.DeleteSession(req.SessionID)
	JSONBack(c, message, ret, nil)
}

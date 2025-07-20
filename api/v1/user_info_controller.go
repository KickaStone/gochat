package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/service/gorm"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

func Login(c *gin.Context) {
	var loginReq request.LoginRequest
	if err := c.BindJSON(&loginReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, userInfo, ret := gorm.UserInfoService.Login(loginReq)
	JSONBack(c, message, ret, userInfo)
}

func Register(c *gin.Context) {
	var registerReq request.RegisterRequest
	if err := c.BindJSON(&registerReq); err != nil {
		zlog.Error(err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, userInfo, ret := gorm.UserInfoService.Register(registerReq)
	JSONBack(c, message, ret, userInfo)
}

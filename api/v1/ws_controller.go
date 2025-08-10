package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/service/chat"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

func WsLogin(c *gin.Context) {
	clientID := c.Query("client_id")
	if clientID == "" {
		zlog.Errorf("WsLogin: client_id is empty")
		JSONBack(c, "clientID获取失败", 0, nil)
		return
	}
	chat.NewClientInit(c, clientID)
}

func WsLogout(c *gin.Context) {
	var req request.WsLogoutRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error("WsLogout: " + err.Error())
		JSONBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	message, ret := chat.ClientLogout(req.OwnerID)
	JSONBack(c, message, ret, nil)
}

package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	v1 "github.com/kickastone/gochat/api/v1"
	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/pkg/ssl"
)

var GE *gin.Engine

func init() {
	GE = gin.Default()
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"*"} // 生产环境中需要配置为具体的域名
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Content-Type", "Authorization"}
	GE.Use(cors.New(corsConfig))
	GE.Use(ssl.TLSHandler(config.GetConfig().MainConfig.Host, config.GetConfig().MainConfig.Port))

	// 健康检查
	GE.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// 注册登录
	GE.POST("/login", v1.Login)
	GE.POST("/register", v1.Register)

	// 用户信息
	GE.POST("/user/getUserInfo", v1.GetUserInfo)
	GE.POST("/user/updateUserInfo", v1.UpdateUserInfo)

	// 群组管理
	GE.POST("/group/createGroup", v1.CreateGroup)
	GE.POST("/group/loadMyGroup", v1.LoadMyGroup)
	GE.POST("/group/checkGroupAddMode", v1.CheckGroupAddMode)
	GE.POST("/group/enterGroupDirectly", v1.EnterGroupDirectly)
	GE.POST("/group/leaveGroup", v1.LeaveGroup)

	// 联系人管理
	GE.POST("/contact/getUserList", v1.GetUserList)
	GE.POST("/contact/loadMyJoinedGroup", v1.LoadMyJoinedGroup)
	GE.POST("/contact/getContactInfo", v1.GetContactInfo)
	GE.POST("/contact/deleteContact", v1.DeleteContact)
	GE.POST("/contact/blackContact", v1.BlackContact)

	// 申请管理
	GE.POST("/contact/applyContact", v1.ApplyContact)
	GE.POST("/contact/getContactApplyList", v1.GetContactApplyList)
	GE.POST("/contact/passContactApply", v1.PassContactApply)
	GE.POST("/contact/rejectContactApply", v1.RejectContactApply)

	// 会话管理
	GE.POST("/session/openSession", v1.OpenSession)
	GE.POST("/session/getUserSessionList", v1.GetUserSessionList)
	GE.POST("/session/deleteSession", v1.DeleteSession)
	GE.POST("/session/checkOpenSessionAllowed", v1.CheckOpenSessionAllowed)

	// ws
	GE.GET("/ws/login", v1.WsLogin)
	GE.POST("/ws/logout", v1.WsLogout)
}

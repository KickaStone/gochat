package server

import (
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

	// 注册登录
	GE.POST("/login", v1.Login)
	GE.POST("/register", v1.Register)

	// 用户信息
	GE.POST("/user/getUserInfo", v1.GetUserInfo)
	GE.POST("/user/updateUserInfo", v1.UpdateUserInfo)
}

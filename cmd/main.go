package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	logger "github.com/kickastone/gochat/pkg/zlog"
	"go.uber.org/zap"
)

func main() {
	// create a server listen on port 8080
	server := gin.Default()
	server.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to gochat backend!",
		})
	})
	err := server.Run(":8080")
	if err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

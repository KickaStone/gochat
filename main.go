package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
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
		log.Fatal(err)
	}
}

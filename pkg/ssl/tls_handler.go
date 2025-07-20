package ssl

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/unrolled/secure"
)

func TLSHandler(host string, port int) gin.HandlerFunc {
	return func(c *gin.Context) {
		secureMiddleware := secure.New(secure.Options{
			SSLRedirect: true,
			SSLHost:     fmt.Sprintf("%s:%d", host, port),
		})
		err := secureMiddleware.Process(c.Writer, c.Request)
		if err != nil {
			zlog.Fatal(err.Error())
			return
		}
		c.Next()
	}
}

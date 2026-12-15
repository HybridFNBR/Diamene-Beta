package loosefiles

// DO NOT EDIT THE PACKAGE NAME OR IT WILL NOT LOAD

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CustomRoutes(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"pong": "pong",
		})
	})
}

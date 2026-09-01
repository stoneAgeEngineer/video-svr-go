package videoprocess

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine){
	videoGroup := router.Group("/videoProcess")
	{
		videoGroup.POST("/upload")
	}
}

package s3

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine){
	s3Group := router.Group("/s3")

	{
		s3Group.POST("/upload")
		s3Group.GET(":s3Key")
		s3Group.DELETE("/")
	}
}

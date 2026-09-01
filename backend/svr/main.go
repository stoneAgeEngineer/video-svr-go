package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main(){
	router := gin.Default();	
	fmt.Println("Starting Server")

	router.GET("/health" , func(c * gin.Context ) {
		c.JSON(200 , gin.H{"message" :"health Ok",})
	})

	router.Run(":4000")
}

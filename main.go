package main

import (
	"user-crud/database"
	"user-crud/routes"

	"github.com/gin-gonic/gin"
)



func main(){

	r := gin.Default()

	database.ConnectDatabase()

	routes.SetupRoutes(r)

	r.GET("/",func (ctx *gin.Context)  {
		ctx.JSON(200,gin.H{
			"message":"Server Running",
		})
	})

	r.Run(":8080")
}
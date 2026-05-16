package routes

import (
	"user-crud/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine){
	userHandler := &handlers.UserHandler{}

	api := r.Group("/api")
	{
		users := api.Group("/users")
		{
			users.POST("/",userHandler.CreateUser) //http://localhost:8080/api/users
			users.GET("/",userHandler.GetAllUsers) //http://localhost:8080/api/users

			users.GET("/:id",userHandler.GetUserByID) //http://localhost:8080/api/users/1

			users.PUT("/:id", userHandler.UpdatedUser) //http://localhost:8080/api/users/2

			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}
}
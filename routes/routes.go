package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/stamatogabriel/api-go-gin/controllers"
)

func HandleRequests() {
	r := gin.Default()

	r.GET("/ping", controllers.HealthCheck)

	r.POST("/users", controllers.CreateUser)
	r.GET("/users", controllers.IndexUsers)
	r.GET("/users/:id", controllers.FindUserById)
	r.PUT("/users/:id", controllers.EditUser)
	r.DELETE("/users/:id", controllers.DeleteUser)

	r.NoRoute(controllers.EndpointNotFound)
	r.NoMethod(controllers.MethodNotAllowed)

	r.Run()
}

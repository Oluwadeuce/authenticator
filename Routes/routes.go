package routes

import (
	middleware "ginbasics/Middleware"
	"ginbasics/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/user/:id", handlers.UserId)
	r.GET("/errors", handlers.Errors)

	auth := r.Group("/", middleware.AuthMiddleware())
	auth.GET("/users", handlers.Users)

}

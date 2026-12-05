package routes

import (
	"FUS/controllers"
	"FUS/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")

	// Public
	auth.POST("/login", controllers.HandleLogin)
	auth.POST("/register", controllers.HandleRegister)

	// Protected
	auth.POST("/logout", middleware.AuthRequired, controllers.HandleLogout)
	auth.GET("/me", middleware.AuthRequired, controllers.GetUser)
}

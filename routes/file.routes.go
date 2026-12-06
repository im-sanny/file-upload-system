package routes

import (
	"FUS/controllers"
	"FUS/middleware"

	"github.com/gin-gonic/gin"
)

func FileRoutes(router *gin.RouterGroup) {
	files := router.Group("/files")
	files.Use(middleware.AuthRequired) // every route below requires auth

	files.POST("/upload", controllers.UploadFile)
	files.GET("", controllers.ListFiles)
	files.GET("/:filename", controllers.GetFiles)
	files.DELETE("/:filename", controllers.DeleteFiles)
}

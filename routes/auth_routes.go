package routes

import (
	"github.com/gin-gonic/gin"
	"realm1-task-api/controllers"
	"realm1-task-api/middleware"
)

func AuthRoutes(router *gin.Engine) {
	router.POST("/auth/register", controllers.Register())
	router.POST("/auth/login", controllers.Login())
	router.POST("/auth/refresh", controllers.Refresh())

	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.RoleMiddleware("admin"))
	admin.GET("", controllers.AdminOnly())
}

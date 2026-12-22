package routes

import (
	"time"

	"github.com/gin-gonic/gin"
	"realm1-task-api/handlers"
	"realm1-task-api/middleware"
)

func TaskRoutes(router *gin.Engine, taskHandler *handlers.TaskHandler) {
	tasks := router.Group("/tasks")
	tasks.Use(middleware.AuthMiddleware())
	tasks.Use(middleware.RateLimitMiddleware(60, time.Minute))
	tasks.GET("", taskHandler.GetAll)
	tasks.GET("/:id", taskHandler.GetByID)
	tasks.POST("", taskHandler.Create)
	tasks.PUT("/:id", taskHandler.Update)
	tasks.PATCH("/:id", taskHandler.Update)
	tasks.DELETE("/:id", taskHandler.Delete)
}

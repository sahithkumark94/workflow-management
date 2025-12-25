package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/sahithkumark94/workflow-management/controllers"
)

func RegisterTaskRoutes(r *gin.Engine, db *gorm.DB) {
	taskController := controllers.NewTaskController(db)
	tasks := r.Group("/tasks")
	{
		tasks.POST("/", taskController.CreateTask)
		tasks.GET("/", taskController.GetTasks)
		tasks.GET(":id", taskController.GetTask)
		tasks.PUT(":id", taskController.UpdateTask)
		tasks.DELETE(":id", taskController.DeleteTask)
	}
}

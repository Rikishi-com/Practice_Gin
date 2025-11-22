package main

import (
	"Practice_Gin/db"
	"Practice_Gin/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()
	r := gin.Default()

	r.POST("/signup", handlers.SignupHandler)

	r.GET("/tasks", handlers.GetTasksHandler)

	r.POST("/tasks", handlers.CreateTaskHandler)

	r.PUT("/tasks/:id", handlers.UpdateTaskHandler)

	r.Run("0.0.0.0:8080")
}

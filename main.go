package main

import (
	"To-Do/handlers"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"name":    "To-Do List API",
			"version": "1.0",
			"docs":    "Доступные запросы ниже",
			"requests": gin.H{
				"GET  /tasks": "Получить все задачи",
				"POST /tasks": "Создать новую задачу",
			},
		})
	})

	r.GET("/tasks", handlers.GetTasks)
	r.POST("/tasks", handlers.CreateTask)
	r.PATCH("/tasks/:id", handlers.UpdateTask)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error":   "Страница не найдена",
			"message": "Проверьте URL или используйте / для получения информации об API",
		})
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Ошибка при запуске сервера:", err)
	}
}

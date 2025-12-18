package handlers

import (
	"To-Do/models"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	tasks   []models.Task
	countID int
	mu      sync.RWMutex
)

func init() {
	countID = 1
	tasks = make([]models.Task, 0)
}

func GetTasks(c *gin.Context) {
	mu.RLock()
	defer mu.RUnlock()
	c.JSON(200, tasks)
}

func CreateTask(c *gin.Context) {
	var input models.TaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{
			"error":   "Неверный формат JSON",
			"message": "Отправьте JSON в формате: {\"title\": \"Ваша задача\"}",
		})
		return
	}

	if input.Title == "" {
		c.JSON(400, gin.H{
			"error":   "Пустой заголовок",
			"message": "Заголовок задачи не может быть пустой строкой",
		})
		return
	}

	mu.Lock()
	task := models.Task{
		ID:        countID,
		Title:     input.Title,
		Completed: false,
		CreatedAt: time.Now(),
	}
	tasks = append(tasks, task)
	countID++
	mu.Unlock()

	c.JSON(201, task)
}

func UpdateTask(c *gin.Context) {
	idTask := c.Param("id")
	id, err := strconv.Atoi(idTask)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "Неверный id",
			"message": "id должен быть числом",
		})
		return
	}

	var update models.TaskUpdate

	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(400, gin.H{
			"error":   "Неверный формат JSON",
			"message": "Отправьте JSON в формате: {\"completed\": true} или {\"title\": \"Новый заголовок\"}",
		})
		return
	}

	if update.Title == nil && update.Completed == nil {
		c.JSON(400, gin.H{
			"error":   "Нет полей для обновления",
			"message": "Укажите хотя бы одно поле: 'title' или 'completed'",
		})
		return
	}

	mu.Lock()

	defer mu.Unlock()

	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			found = true
			if update.Title != nil {
				tasks[i].Title = *update.Title
			}
			if update.Completed != nil {
				tasks[i].Completed = *update.Completed
			}
			c.JSON(200, tasks[i])
			return
		}
	}

	if !found {
		c.JSON(404, gin.H{
			"error":   "Задача не найдена",
			"message": "Задача с ID " + idTask + " не существует",
		})
	}

}

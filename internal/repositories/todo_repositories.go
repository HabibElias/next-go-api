package repositories

import (
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/tools"
)

func CreateTodo(todo *models.Todo) error {
	return tools.DB.Create(todo).Error
}

func GetTodoById(id uint) (*models.Todo, error) {
	var todo models.Todo
	err := tools.DB.Find(&todo, id).Error
	return &todo, err
}

func GetUserTodos(userId uint) ([]models.Todo, error) {
	var todos []models.Todo
	err := tools.DB.
		Model(&models.Todo{}).
		Select("*").
		Where("user_id = ?", userId).
		Find(&todos).Error
	return todos, err
}

func UpdateTodo(todo *models.Todo) error {
	return tools.DB.Save(todo).Error
}

func DeleteTodo(id uint) error {
	return tools.DB.Delete(&models.Todo{}, id).Error
}

package repositories

import (
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/tools"
)

func CreateUser(user *models.User) error {
	return tools.DB.Create(user).Error
}

func GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := tools.DB.First(&user, id).Error
	return &user, err
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := tools.DB.Where(models.User{Email: email}).First(&user).Error
	return &user, err
}

func GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := tools.DB.Find(&users).Error
	return users, err
}

func UpdateUser(user *models.User) error {
	return tools.DB.Save(user).Error
}

func DeleteUser(id uint) error {
	return tools.DB.Delete(&models.User{}, id).Error
}

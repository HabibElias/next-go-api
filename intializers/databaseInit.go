package initializers

import (
	"log"

	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/tools"
)

func InitDatabase() {
	tools.ConnectDatabase()

	err := tools.DB.AutoMigrate(
		&models.User{},
		&models.Todo{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Migrations completed.")
}

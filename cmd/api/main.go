package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/HabibELias/next-go-api/internal/handlers"
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/tools"
	"github.com/go-chi/chi"
)

func main() {
	tools.ConnectDatabase()

	err := tools.DB.AutoMigrate(
		&models.User{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Migrations completed.")

	var r *chi.Mux = chi.NewRouter()
	handlers.Handler(r)

	fmt.Println("Starting Go Api service on port 8000...")

	err = http.ListenAndServe("0.0.0.0:8000", r)
	if err != nil {
		log.Printf("http server exited with error, %s", err)
	}
}

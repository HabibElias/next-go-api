package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/HabibELias/next-go-api/internal/handlers"
	initializers "github.com/HabibELias/next-go-api/intializers"
	"github.com/go-chi/chi"
)

func main() {
	initializers.LoadEnvVariables()
	initializers.InitDatabase()

	var r *chi.Mux = chi.NewRouter()
	handlers.Handler(r)

	fmt.Println("Starting Go Api service on port 8000...")

	err := http.ListenAndServe("0.0.0.0:8000", r)
	if err != nil {
		log.Printf("http server exited with error, %s", err)
	}
}

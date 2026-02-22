package handlers

import (
	"net/http"
	"os"

	"github.com/HabibELias/next-go-api/internal/middleware"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
)

func Handler(r *chi.Mux) {
	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	var origins []string
	if allowedOrigins != "" {
		origins = []string{allowedOrigins}
	} else {
		origins = []string{"*"}
	}

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.StripSlashes)

	r.Post("/auth/login", LoginHandler)
	r.Post("/auth/sign-up", SignUpHandler)

	r.Post("/me", func(w http.ResponseWriter, r *http.Request) {
		middleware.Auth(http.HandlerFunc(Me)).ServeHTTP(w, r)
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Auth)

		r.Get("/todos", GetMyTodos)

		r.Post("/todos", InsertUserTodo)

		r.Delete("/todos/{id}", DeleteUserTodo)

		r.Patch("/todos/{id}", UpdateUserTodo)
	})
}

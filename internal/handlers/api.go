package handlers

import (
	"github.com/HabibELias/next-go-api/internal/middleware"
	"github.com/go-chi/chi"
)

func Handler(r *chi.Mux) {
	r.Use(middleware.StripSlashes)

	r.Route("/auth/login", func(r chi.Router) {
		r.Use(middleware.Auth)
	})
}

package handlers

import (
	"log"
	"net/http"

	"github.com/HabibELias/next-go-api/internal/helpers"
	"github.com/HabibELias/next-go-api/internal/middleware"
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/repositories"
)

type MeResponse struct {
	User models.User `json:"user"`
}

func Me(w http.ResponseWriter, r *http.Request) {
	log.Println("[POST] /me")

	// get the ctx user id
	email := r.Context().Value(middleware.ContextKeyEmail)
	emailStr, ok := email.(string)
	if !ok || emailStr == "" {
		http.Error(w, "email not found in context", http.StatusUnauthorized)
		return
	}

	user, err := repositories.GetUserByEmail(emailStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	helpers.RespondWithJson(w, http.StatusOK, MeResponse{
		User: models.User{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	})
}

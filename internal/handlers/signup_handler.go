package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/HabibELias/next-go-api/internal/helpers"
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/repositories"
	"github.com/HabibELias/next-go-api/internal/tools"
)

type SignUpRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=20"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=12"`
}

type SignUpResponse struct {
	Message string `json:"message"`
}

func SignUpHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("[POST] /auth/sign-up")

	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	// parse the body as request payload
	var signUpRequest SignUpRequest
	err = json.Unmarshal(reqBody, &signUpRequest)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// validate the request
	errs := tools.Validate(signUpRequest)
	if errs != nil {
		b, err := json.Marshal(errs)
		if err != nil {
			helpers.RespondWithError(w, http.StatusInternalServerError, `{"error":"failed to encode validation errors"}`)
			return
		}
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, string(b))
		return
	}

	// insert to database
	// before that make sure no email duplications
	user, err := repositories.GetUserByEmail(signUpRequest.Email)

	if user != nil && err == nil {
		helpers.RespondWithError(w, http.StatusForbidden, `{"email": "Email is already taken"}`)
		return
	}

	hashPwd, err := helpers.HashPassword(signUpRequest.Password)

	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	// email not take then add to the database
	err = repositories.CreateUser(&models.User{
		Name:     signUpRequest.Name,
		Email:    signUpRequest.Email,
		Password: hashPwd,
	})

	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Failed to create user, Try again later")
		return
	}

	helpers.RespondWithJson(w, http.StatusCreated, SignUpResponse{
		Message: "User Created Successfully",
	})
}

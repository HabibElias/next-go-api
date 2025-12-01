package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/HabibELias/next-go-api/internal/helpers"
	"github.com/HabibELias/next-go-api/internal/repositories"
	"github.com/HabibELias/next-go-api/pkg"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  struct {
		Id    uint   `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"user"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("[POST] /auth/login")

	// read request body
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// parse the body as request payload
	var loginRequest LoginRequest
	err = json.Unmarshal(reqBody, &loginRequest)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// get the user
	user, err := repositories.GetUserByEmail(loginRequest.Email)

	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, "invalid credential")
		return
	}

	// check the hash password
	if !(helpers.CheckPasswordHash(loginRequest.Password, user.Password)) {
		helpers.RespondWithError(w, http.StatusBadRequest, "invalid credential")
		return
	}

	// generate token key
	token, err := pkg.GenerateToken(user.ID, user.Email, "user")

	if err != nil {
		http.Error(w, "Something Went wrong", http.StatusInternalServerError)
		return
	}

	// Write the response as JSON
	helpers.RespondWithJson(w, 200, LoginResponse{
		Token: token,
		User: struct {
			Id    uint   "json:\"id\""
			Email string "json:\"email\""
			Name  string "json:\"name\""
		}{
			Id:    user.ID,
			Email: user.Email,
			Name:  user.Name,
		},
	})
}

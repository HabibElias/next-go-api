package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/HabibELias/next-go-api/internal/helpers"
	"github.com/HabibELias/next-go-api/internal/middleware"
	"github.com/HabibELias/next-go-api/internal/models"
	"github.com/HabibELias/next-go-api/internal/repositories"
	"github.com/HabibELias/next-go-api/internal/tools"
	"github.com/go-chi/chi"
)

func GetMyTodos(w http.ResponseWriter, r *http.Request) {
	log.Println("[GET] /api/todos")

	// get the users id
	sub := r.Context().Value(middleware.ContextKeySub)
	var userID uint

	uid, ok := sub.(uint)
	if !ok {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "user details not correct")
		return
	}
	userID = uid

	// get his todos
	user_todos, err := repositories.GetUserTodos(uint(userID))
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Fetching Users Todos Failed, Try again later")
		return
	}

	// give it to him
	helpers.RespondWithJson(w, http.StatusOK, struct {
		Todos []models.Todo `json:"todos"`
	}{
		Todos: user_todos,
	})
}

type InsertUserTodoRequest struct {
	Title string `json:"title" validate:"required,min=5,max=20"`
}
type InsertUserTodoResponse struct {
	Message string `json:"message"`
}

func InsertUserTodo(w http.ResponseWriter, r *http.Request) {
	log.Println("[GET] /api/todos")

	// get the users id
	sub := r.Context().Value(middleware.ContextKeySub)
	var userID uint

	uid, ok := sub.(uint)
	if !ok {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "user details not correct")
		return
	}
	userID = uid

	// validate payload
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	// parse the body as request payload
	var insertUserTodoRequest InsertUserTodoRequest
	err = json.Unmarshal(reqBody, &insertUserTodoRequest)
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	errs := tools.Validate(insertUserTodoRequest)
	if errs != nil {
		b, err := json.Marshal(errs)
		if err != nil {
			helpers.RespondWithError(w, http.StatusInternalServerError, `{"error":"failed to encode validation errors"}`)
			return
		}
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, string(b))
		return
	}

	err = repositories.CreateTodo(&models.Todo{Title: insertUserTodoRequest.Title, UserId: userID})
	if err != nil {
		helpers.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	helpers.RespondWithJson(w, http.StatusCreated, InsertUserTodoResponse{Message: "Todo created successfully"})
}

type DeleteUserTodoRequest struct {
	TodoId uint `json:"todo_id" validate:"required,integer"`
}
type DeleteUserTodoResponse struct {
	Message string `json:"message"`
}

func DeleteUserTodo(w http.ResponseWriter, r *http.Request) {
	log.Println("[DELETE] /api/todos/{id}")

	// get the users id
	sub := r.Context().Value(middleware.ContextKeySub)
	var userID uint

	uid, ok := sub.(uint)
	if !ok {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "user details not correct")
		return
	}
	userID = uid

	todo_id := chi.URLParam(r, "id")

	if todo_id == "" {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "id param is needed")
		return
	}

	todoId, err := strconv.ParseInt(todo_id, 10, 64)
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Can't covert param values")
		return
	}

	// delete the todo
	todo, err := repositories.GetTodoById(uint(todoId))
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Fetching Data from DB Failed")
		return
	}
	log.Print(todo)

	if todo == nil {
		helpers.RespondWithError(w, http.StatusNotFound, "Todo not found")
		return
	}

	if todo.UserId != userID {
		helpers.RespondWithError(w, http.StatusUnauthorized, "User not authorized")
		return
	}

	err = repositories.DeleteTodo(todo.ID)
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Deleting from DB Failed")
		return
	}

	helpers.RespondWithJson(w, http.StatusOK, DeleteUserTodoResponse{
		Message: "Todo Deleted Successfully",
	})
}
func UpdateUserTodo(w http.ResponseWriter, r *http.Request) {
	log.Print("[PATCH] /api/todos/")

	// get the users id
	sub := r.Context().Value(middleware.ContextKeySub)
	var userID uint

	uid, ok := sub.(uint)
	if !ok {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "user details not correct")
		return
	}
	userID = uid

	todo_id := chi.URLParam(r, "id")
	log.Print(todo_id)

	if todo_id == "" {
		helpers.RespondWithError(w, http.StatusUnprocessableEntity, "id param is needed")
		return
	}

	todoId, err := strconv.ParseInt(todo_id, 10, 64)
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Can't covert param values")
		return
	}

	// delete the todo
	todo, err := repositories.GetTodoById(uint(todoId))
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Fetching Data from DB Failed")
		return
	}

	if todo.ID == 0 {
		helpers.RespondWithError(w, http.StatusNotFound, "Todo not found")
		return
	}

	if todo.UserId != userID {
		helpers.RespondWithError(w, http.StatusUnauthorized, "User not authorized")
		return
	}

	err = repositories.UpdateTodo(&models.Todo{ID: todo.ID, Title: todo.Title, Completed: !todo.Completed, UserId: userID})
	if err != nil {
		helpers.RespondWithError(w, http.StatusInternalServerError, "Deleting from DB Failed")
		return
	}

	helpers.RespondWithJson(w, http.StatusOK, DeleteUserTodoResponse{
		Message: "Todo Deleted Successfully",
	})
}

package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/bariscanhasar/bariscanhasar/internal/models"
	"github.com/bariscanhasar/bariscanhasar/pkg/utils"
)

func (h *Handlers) UserHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getUsers(w, r)
	case http.MethodPost:
		createUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	users := []models.User{
		{ID: 1, Name: "John Doe", Email: "john@example.com"},
		{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
	}

	utils.JSONResponse(w, http.StatusOK, users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Here you would typically save to database
	user.ID = 3 // Mock ID assignment

	utils.JSONResponse(w, http.StatusCreated, user)
}

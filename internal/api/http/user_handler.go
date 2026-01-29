package http

import (
	"encoding/json"
	"net/http"

	"github.com/Thuya-Myint/user-auth/internal/service"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing id parameter")
		return
	}

	id, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid id format")
		return
	}

	user, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, user)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	if input.Email == "" || input.Password == "" {
		h.respondWithError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	user, err := h.service.CreateUser(r.Context(), input.Email, input.Password)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *UserHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

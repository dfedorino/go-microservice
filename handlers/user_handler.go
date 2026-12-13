package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"go-microservice/models"
	"go-microservice/services"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(router *mux.Router) {
	router.HandleFunc("/api/users", h.list).Methods(http.MethodGet)
	router.HandleFunc("/api/users/{id}", h.get).Methods(http.MethodGet)
	router.HandleFunc("/api/users", h.create).Methods(http.MethodPost)
	router.HandleFunc("/api/users/{id}", h.update).Methods(http.MethodPut)
	router.HandleFunc("/api/users/{id}", h.delete).Methods(http.MethodDelete)
}

func (h *UserHandler) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.service.List())
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}
	user, ok := h.service.Get(id)
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := decodeUser(w, r)
	if !ok {
		return
	}
	savedUser := h.service.Create(user)
	w.Header().Set("Location", "/api/users/"+strconv.Itoa(savedUser.ID))
	writeJSON(w, http.StatusCreated, savedUser)
}

func (h *UserHandler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}
	user, ok := decodeUser(w, r)
	if !ok {
		return
	}
	savedUser, ok := h.service.Update(id, user)
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, savedUser)
}

func (h *UserHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}
	if !h.service.Delete(id) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func requestID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || id < 1 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func decodeUser(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	var user models.User
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&user); err != nil {
		http.Error(w, "invalid user JSON", http.StatusBadRequest)
		return models.User{}, false
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		http.Error(w, "expected one JSON object", http.StatusBadRequest)
		return models.User{}, false
	}

	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
	address, err := mail.ParseAddress(user.Email)
	if user.Name == "" || err != nil || address.Address != user.Email {
		http.Error(w, "name and valid email are required", http.StatusBadRequest)
		return models.User{}, false
	}
	return user, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON: %v", err)
	}
}

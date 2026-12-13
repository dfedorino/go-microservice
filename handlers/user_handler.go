package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	service *services.UserService
	audit   *utils.AuditLog
}

func NewUserHandler(service *services.UserService, audit *utils.AuditLog) *UserHandler {
	return &UserHandler{service: service, audit: audit}
}

func (h *UserHandler) Register(router *mux.Router) {
	router.HandleFunc("/api/users", h.list).Methods(http.MethodGet)
	router.HandleFunc("/api/users/{id}", h.get).Methods(http.MethodGet)
	router.HandleFunc("/api/users", h.create).Methods(http.MethodPost)
	router.HandleFunc("/api/users/{id}", h.update).Methods(http.MethodPut)
	router.HandleFunc("/api/users/{id}", h.delete).Methods(http.MethodDelete)
}

func (h *UserHandler) list(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, r, http.StatusOK, h.service.List())
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	user, ok := h.service.Get(id)
	if !ok {
		h.reject(w, r, http.StatusNotFound, "user not found")
		return
	}
	h.writeJSON(w, r, http.StatusOK, user)
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := h.decodeUser(w, r)
	if !ok {
		return
	}
	savedUser := h.service.Create(user)
	h.record(r, "CREATE", savedUser.ID, "")
	w.Header().Set("Location", "/api/users/"+strconv.Itoa(savedUser.ID))
	h.writeJSON(w, r, http.StatusCreated, savedUser)
}

func (h *UserHandler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	user, ok := h.decodeUser(w, r)
	if !ok {
		return
	}
	savedUser, ok := h.service.Update(id, user)
	if !ok {
		h.reject(w, r, http.StatusNotFound, "user not found")
		return
	}
	h.record(r, "UPDATE", savedUser.ID, "")
	h.writeJSON(w, r, http.StatusOK, savedUser)
}

func (h *UserHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	if !h.service.Delete(id) {
		h.reject(w, r, http.StatusNotFound, "user not found")
		return
	}
	h.record(r, "DELETE", id, "")
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) requestID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || id < 1 {
		h.reject(w, r, http.StatusBadRequest, "invalid user ID")
		return 0, false
	}
	return id, true
}

func (h *UserHandler) decodeUser(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	var user models.User
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&user); err != nil {
		h.reject(w, r, http.StatusBadRequest, "invalid user JSON")
		return models.User{}, false
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		h.reject(w, r, http.StatusBadRequest, "expected one JSON object")
		return models.User{}, false
	}

	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
	address, err := mail.ParseAddress(user.Email)
	if user.Name == "" || err != nil || address.Address != user.Email {
		h.reject(w, r, http.StatusBadRequest, "name and valid email are required")
		return models.User{}, false
	}
	return user, true
}

func (h *UserHandler) writeJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.record(r, "ERROR", 0, "write JSON: "+err.Error())
	}
}

func (h *UserHandler) reject(w http.ResponseWriter, r *http.Request, status int, message string) {
	h.record(r, "ERROR", 0, message)
	http.Error(w, message, status)
}

func (h *UserHandler) record(r *http.Request, action string, userID int, message string) {
	h.audit.Record(r.Context(), utils.AuditEvent{
		Action: action,
		UserID: userID,
		Method: r.Method,
		Error:  message,
		At:     time.Now().UTC(),
	})
}

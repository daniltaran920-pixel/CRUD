package handler

import (
	"crud/internal/domain"
	"crud/internal/repository"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

type UserHandler struct {
	repo *repository.UserRepo
}

func NewUserHandler(r *repository.UserRepo) *UserHandler {
	return &UserHandler{repo: r}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	user := &domain.User{
		Email:    input.Email,
		Name:     input.Name,
		Password: input.Password,
	}
	if err := h.repo.Create(r.Context(), user); err != nil {
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) Read(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.Read(r.Context())
	if err != nil {
		http.Error(w, "failed to read users", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "No user found with this ID", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to delete user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "uncorrect ID", http.StatusBadRequest)
		return
	}
	var input struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "uncorrect json", http.StatusBadRequest)
		return
	}
	user := &domain.User{
		Id:       id,
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}
	if err := h.repo.Update(r.Context(), user); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "No user found with this ID", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to update user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

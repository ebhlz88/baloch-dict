package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ebhlz88/baloch-dict/models"
	"github.com/ebhlz88/baloch-dict/repository"
	"github.com/ebhlz88/baloch-dict/utils"
)

type Handler struct {
	repo repository.Repository
}

func NewHandler(repo repository.Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	user := models.User{
		ID:       utils.GenerateUUID(),
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	if err := h.repo.CreateUser(ctx, &user); err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	utils.WriteJSONResponse(w, http.StatusCreated, user)
}

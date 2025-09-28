package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ebhlz88/baloch-dict/dto"
	"github.com/ebhlz88/baloch-dict/models"
	"github.com/ebhlz88/baloch-dict/repository"
	"github.com/ebhlz88/baloch-dict/utils"
)

type UserHandler struct {
	repo repository.UserRepository
}

func NewUserHandler(repo repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	id := utils.GenerateUUID()
	user := models.User{
		ID:       id,
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
	}
	if err := h.repo.CreateUser(ctx, &user); err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	sessionToken, err := utils.GenerateSessionToken(id)
	if err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	utils.WriteJSONResponse(w, http.StatusCreated, map[string]string{
		"message": "user created successfully",
		"token":   sessionToken,
		"user":    user.Email,
	})
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	user, err := h.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	if user == nil {
		utils.WriteJSONResponse(w, http.StatusUnauthorized, utils.APIError{
			Message: "invalid email or password",
			Code:    http.StatusUnauthorized,
		})
		return
	}
	if !utils.CheckPasswordHash(req.Password, []byte(user.Password)) {
		utils.WriteJSONResponse(w, http.StatusUnauthorized, utils.APIError{
			Message: "invalid email or password",
			Code:    http.StatusUnauthorized,
		})
		return
	}
	utils.WriteJSONResponse(w, http.StatusOK, user)
}

func (h *UserHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		utils.WriteJSONResponse(w, http.StatusUnauthorized, utils.APIError{
			Message: "missing user ID",
			Code:    http.StatusUnauthorized,
		})
		return
	}
	user, err := h.repo.GetUserByID(ctx, userID)
	if err != nil {
		utils.WriteJSONResponse(w, http.StatusInternalServerError, utils.APIError{
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}
	if user == nil {
		utils.WriteJSONResponse(w, http.StatusNotFound, utils.APIError{
			Message: "user not found",
			Code:    http.StatusNotFound,
		})
		return
	}
	utils.WriteJSONResponse(w, http.StatusOK, user)
}

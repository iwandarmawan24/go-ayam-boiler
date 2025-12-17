package handler

import (
	"net/http"
	"skyhouse-go/internal/delivery/http/middleware"
	"skyhouse-go/internal/domain/entity"
	"skyhouse-go/internal/usecase"
	"skyhouse-go/pkg/response"
	"skyhouse-go/pkg/validator"
	"strconv"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

type UpdateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.userUsecase.GetUserByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "user retrieved successfully", user)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit == 0 {
		limit = 10
	}

	users, err := h.userUsecase.ListUsers(r.Context(), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "users retrieved successfully", users)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	// Check if the authenticated user is updating their own profile
	userID := r.Context().Value(middleware.UserIDKey).(int64)
	if userID != id {
		response.Error(w, http.StatusForbidden, "you can only update your own profile")
		return
	}

	var req UpdateUserRequest
	if err := validator.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if !validator.IsValidEmail(req.Email) {
		response.Error(w, http.StatusBadRequest, "invalid email format")
		return
	}

	user := &entity.User{
		ID:    id,
		Email: req.Email,
		Name:  req.Name,
	}

	err = h.userUsecase.UpdateUser(r.Context(), user)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "user updated successfully", user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	// Check if the authenticated user is deleting their own account
	userID := r.Context().Value(middleware.UserIDKey).(int64)
	if userID != id {
		response.Error(w, http.StatusForbidden, "you can only delete your own account")
		return
	}

	err = h.userUsecase.DeleteUser(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "user deleted successfully", nil)
}

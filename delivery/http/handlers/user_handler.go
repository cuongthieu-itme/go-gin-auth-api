package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-gin-auth-api/domain/dtos"
	"github.com/yourusername/go-gin-auth-api/pkg/response"
	"github.com/yourusername/go-gin-auth-api/pkg/validator"
	"github.com/yourusername/go-gin-auth-api/usecase/interfaces"
)

type UserHandler struct {
	userUsecase interfaces.UserUsecase
}

func NewUserHandler(userUsecase interfaces.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

// @Summary Get user profile
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dtos.UserResponse
// @Failure 401 {string} string "unauthorized"
// @Router /users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	profile, err := h.userUsecase.GetProfile(userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, profile)
}

// @Summary Update user profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dtos.UserUpdateRequest true "Update data"
// @Success 200 {object} dtos.UserResponse
// @Failure 400 {string} string "error"
// @Router /users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dtos.UserUpdateRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.userUsecase.UpdateProfile(userID.(uint), &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusOK, updated)
}

// @Summary Change password
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dtos.ChangePasswordRequest true "Password data"
// @Success 200 {string} string "success"
// @Failure 400 {string} string "error"
// @Router /users/change-password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dtos.ChangePasswordRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.userUsecase.ChangePassword(userID.(uint), &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Password changed successfully")
}

// @Summary Delete user
// @Tags User
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {string} string "success"
// @Failure 403 {string} string "forbidden"
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user ID")
		return
	}
	err = h.userUsecase.DeleteUser(uint(id))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "User deleted successfully")
}

// @Summary List all users (admin only)
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dtos.UserResponse
// @Failure 403 {string} string "forbidden"
// @Router /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.userUsecase.ListUsers()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, users)
}

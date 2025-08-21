// @title Auth API
// @version 1.0
// @description This is a sample auth server.
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-gin-auth-api/domain/dtos"
	"github.com/yourusername/go-gin-auth-api/pkg/response"
	"github.com/yourusername/go-gin-auth-api/pkg/validator"
	"github.com/yourusername/go-gin-auth-api/usecase/interfaces"
)

type AuthHandler struct {
	authUsecase interfaces.AuthUsecase
	userUsecase interfaces.UserUsecase // For register, as it's user-related
}

func NewAuthHandler(authUsecase interfaces.AuthUsecase, userUsecase interfaces.UserUsecase) *AuthHandler {
	return &AuthHandler{authUsecase: authUsecase, userUsecase: userUsecase}
}

// @Summary Register a new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dtos.UserRegisterRequest true "Register data"
// @Success 200 {object} dtos.UserResponse
// @Failure 400 {string} string "error"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dtos.UserRegisterRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.userUsecase.Register(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, user)
}

// @Summary Login user
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dtos.UserLoginRequest true "Login data"
// @Success 200 {object} dtos.AuthResponse
// @Failure 401 {string} string "error"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dtos.UserLoginRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	authRes, err := h.authUsecase.Login(&req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	response.Success(c, http.StatusOK, authRes)
}

// @Summary Refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dtos.RefreshRequest true "Refresh token"
// @Success 200 {object} dtos.AuthResponse
// @Failure 400 {string} string "error"
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dtos.RefreshRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	authRes, err := h.authUsecase.RefreshToken(req.RefreshToken)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	response.Success(c, http.StatusOK, authRes)
}

// @Summary Forgot password
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dtos.ForgotPasswordRequest true "Email"
// @Success 200 {string} string "success"
// @Failure 400 {string} string "error"
// @Router /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dtos.ForgotPasswordRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.authUsecase.ForgotPassword(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Reset token sent to email")
}

// @Summary Reset password
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dtos.ResetPasswordRequest true "Token and new password"
// @Success 200 {string} string "success"
// @Failure 400 {string} string "error"
// @Router /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dtos.ResetPasswordRequest
	if err := c.BindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validator.ValidateStruct(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.authUsecase.ResetPassword(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Password reset successful")
}

// @Summary Logout user
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {string} string "success"
// @Failure 401 {string} string "unauthorized"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	err := h.authUsecase.Logout(userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Logged out successfully")
}

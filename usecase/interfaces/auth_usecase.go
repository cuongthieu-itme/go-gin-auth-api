package interfaces

import "github.com/yourusername/go-gin-auth-api/domain/dtos"

type AuthUsecase interface {
	Login(req *dtos.UserLoginRequest) (*dtos.AuthResponse, error)
	Logout(userID uint) error
	RefreshToken(refreshToken string) (*dtos.AuthResponse, error)
	ForgotPassword(req *dtos.ForgotPasswordRequest) error
	ResetPassword(req *dtos.ResetPasswordRequest) error
}

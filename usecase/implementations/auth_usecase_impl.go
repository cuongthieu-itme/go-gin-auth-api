package implementations

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-gin-auth-api/domain/dtos"
	"github.com/yourusername/go-gin-auth-api/domain/entities"
	"github.com/yourusername/go-gin-auth-api/domain/repositories"
	"github.com/yourusername/go-gin-auth-api/infrastructure/services"
	"github.com/yourusername/go-gin-auth-api/pkg/jwt"
	"github.com/yourusername/go-gin-auth-api/pkg/password"
	"github.com/yourusername/go-gin-auth-api/usecase/interfaces"
	"gorm.io/gorm"
)

type authUsecaseImpl struct {
	userRepo     repositories.UserRepository
	refreshRepo  repositories.RefreshTokenRepository
	resetRepo    repositories.PasswordResetRepository
	emailService services.EmailService
	jwtService   jwt.JWTService
}

func NewAuthUsecase(userRepo repositories.UserRepository, refreshRepo repositories.RefreshTokenRepository, resetRepo repositories.PasswordResetRepository, emailService services.EmailService, jwtService jwt.JWTService) interfaces.AuthUsecase {
	return &authUsecaseImpl{
		userRepo:     userRepo,
		refreshRepo:  refreshRepo,
		resetRepo:    resetRepo,
		emailService: emailService,
		jwtService:   jwtService,
	}
}

func (a *authUsecaseImpl) Login(req *dtos.UserLoginRequest) (*dtos.AuthResponse, error) {
	user, err := a.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !password.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}
	accessToken, err := a.jwtService.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	refreshTokenStr := uuid.New().String()
	refresh := &entities.RefreshToken{
		Token:     refreshTokenStr,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	err = a.refreshRepo.Create(refresh)
	if err != nil {
		return nil, err
	}
	return &dtos.AuthResponse{AccessToken: accessToken, RefreshToken: refreshTokenStr}, nil
}

func (a *authUsecaseImpl) Logout(userID uint) error {
	return a.refreshRepo.DeleteByUserID(userID)
}

func (a *authUsecaseImpl) RefreshToken(refreshToken string) (*dtos.AuthResponse, error) {
	token, err := a.refreshRepo.FindByToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	if token.ExpiresAt.Before(time.Now()) {
		a.refreshRepo.DeleteByToken(refreshToken)
		return nil, errors.New("expired refresh token")
	}
	user, err := a.userRepo.FindByID(token.UserID)
	if err != nil {
		return nil, err
	}
	accessToken, err := a.jwtService.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	newRefreshStr := uuid.New().String()
	newRefresh := &entities.RefreshToken{
		Token:     newRefreshStr,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	err = a.refreshRepo.Create(newRefresh)
	if err != nil {
		return nil, err
	}
	err = a.refreshRepo.DeleteByToken(refreshToken)
	if err != nil {
		return nil, err
	}
	return &dtos.AuthResponse{AccessToken: accessToken, RefreshToken: newRefreshStr}, nil
}

func (a *authUsecaseImpl) ForgotPassword(req *dtos.ForgotPasswordRequest) error {
	user, err := a.userRepo.FindByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil // Silent fail for security
		}
		return err
	}
	tokenStr := uuid.New().String()
	reset := &entities.PasswordReset{
		Token:     tokenStr,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	err = a.resetRepo.Create(reset)
	if err != nil {
		return err
	}
	return a.emailService.SendResetPasswordEmail(user.Email, tokenStr)
}

func (a *authUsecaseImpl) ResetPassword(req *dtos.ResetPasswordRequest) error {
	reset, err := a.resetRepo.FindByToken(req.Token)
	if err != nil {
		return errors.New("invalid token")
	}
	if reset.ExpiresAt.Before(time.Now()) {
		a.resetRepo.DeleteByToken(req.Token)
		return errors.New("expired token")
	}
	user, err := a.userRepo.FindByID(reset.UserID)
	if err != nil {
		return err
	}
	hashed, err := password.HashPassword(req.Password)
	if err != nil {
		return err
	}
	user.Password = hashed
	err = a.userRepo.Update(user)
	if err != nil {
		return err
	}
	return a.resetRepo.DeleteByToken(req.Token)
}

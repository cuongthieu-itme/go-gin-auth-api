package interfaces

import "github.com/yourusername/go-gin-auth-api/domain/dtos"

type UserUsecase interface {
	Register(req *dtos.UserRegisterRequest) (*dtos.UserResponse, error)
	GetProfile(id uint) (*dtos.UserResponse, error)
	UpdateProfile(id uint, req *dtos.UserUpdateRequest) (*dtos.UserResponse, error)
	ChangePassword(id uint, req *dtos.ChangePasswordRequest) error
	DeleteUser(id uint) error
	ListUsers() ([]*dtos.UserResponse, error)
}

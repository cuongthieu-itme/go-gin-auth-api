package implementations

import (
	"errors"

	"github.com/yourusername/go-gin-auth-api/domain/dtos"
	"github.com/yourusername/go-gin-auth-api/domain/entities"
	"github.com/yourusername/go-gin-auth-api/domain/repositories"
	"github.com/yourusername/go-gin-auth-api/pkg/password"
	"github.com/yourusername/go-gin-auth-api/usecase/interfaces"
	"gorm.io/gorm"
)

type userUsecaseImpl struct {
	userRepo repositories.UserRepository
}

func NewUserUsecase(userRepo repositories.UserRepository) interfaces.UserUsecase {
	return &userUsecaseImpl{userRepo: userRepo}
}

func (u *userUsecaseImpl) Register(req *dtos.UserRegisterRequest) (*dtos.UserResponse, error) {
	_, err := u.userRepo.FindByEmail(req.Email)
	if err == nil {
		return nil, errors.New("email already exists")
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	_, err = u.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	hashed, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	user := &entities.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashed,
		Role:     "user",
	}
	err = u.userRepo.Create(user)
	if err != nil {
		return nil, err
	}
	return &dtos.UserResponse{ID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role}, nil
}

func (u *userUsecaseImpl) GetProfile(id uint) (*dtos.UserResponse, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return &dtos.UserResponse{ID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role}, nil
}

func (u *userUsecaseImpl) UpdateProfile(id uint, req *dtos.UserUpdateRequest) (*dtos.UserResponse, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Username != "" {
		_, err := u.userRepo.FindByUsername(req.Username)
		if err == nil {
			return nil, errors.New("username already exists")
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		user.Username = req.Username
	}
	if req.Email != "" {
		_, err := u.userRepo.FindByEmail(req.Email)
		if err == nil {
			return nil, errors.New("email already exists")
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		user.Email = req.Email
	}
	err = u.userRepo.Update(user)
	if err != nil {
		return nil, err
	}
	return &dtos.UserResponse{ID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role}, nil
}

func (u *userUsecaseImpl) ChangePassword(id uint, req *dtos.ChangePasswordRequest) error {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if !password.CheckPasswordHash(req.OldPassword, user.Password) {
		return errors.New("invalid old password")
	}
	hashed, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	user.Password = hashed
	return u.userRepo.Update(user)
}

func (u *userUsecaseImpl) DeleteUser(id uint) error {
	return u.userRepo.Delete(id)
}

func (u *userUsecaseImpl) ListUsers() ([]*dtos.UserResponse, error) {
	users, err := u.userRepo.List()
	if err != nil {
		return nil, err
	}
	var responses []*dtos.UserResponse
	for _, user := range users {
		responses = append(responses, &dtos.UserResponse{ID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role})
	}
	return responses, nil
}

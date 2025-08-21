package repositories

import "github.com/yourusername/go-gin-auth-api/domain/entities"

type UserRepository interface {
	Create(user *entities.User) error
	FindByID(id uint) (*entities.User, error)
	FindByEmail(email string) (*entities.User, error)
	FindByUsername(username string) (*entities.User, error)
	Update(user *entities.User) error
	Delete(id uint) error
	List() ([]*entities.User, error)
}

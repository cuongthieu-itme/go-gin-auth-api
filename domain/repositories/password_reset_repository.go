package repositories

import "github.com/yourusername/go-gin-auth-api/domain/entities"

type PasswordResetRepository interface {
	Create(reset *entities.PasswordReset) error
	FindByToken(token string) (*entities.PasswordReset, error)
	DeleteByToken(token string) error
}

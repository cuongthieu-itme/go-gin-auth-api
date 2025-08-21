package repositories

import (
	"github.com/yourusername/go-gin-auth-api/domain/entities"
)

type RefreshTokenRepository interface {
	Create(token *entities.RefreshToken) error
	FindByToken(token string) (*entities.RefreshToken, error)
	DeleteByUserID(userID uint) error
	DeleteByToken(token string) error
	DeleteExpired() error
}

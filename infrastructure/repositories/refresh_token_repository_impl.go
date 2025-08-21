package repositories

import (
	"time"

	"github.com/yourusername/go-gin-auth-api/domain/entities"
	"github.com/yourusername/go-gin-auth-api/domain/repositories"
	"github.com/yourusername/go-gin-auth-api/infrastructure/database"
	"gorm.io/gorm"
)

type refreshTokenRepositoryImpl struct {
	db *gorm.DB
}

func NewRefreshTokenRepository() repositories.RefreshTokenRepository {
	return &refreshTokenRepositoryImpl{db: database.DB}
}

func (r *refreshTokenRepositoryImpl) Create(token *entities.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *refreshTokenRepositoryImpl) FindByToken(token string) (*entities.RefreshToken, error) {
	var rt entities.RefreshToken
	err := r.db.Where("token = ?", token).First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *refreshTokenRepositoryImpl) DeleteByUserID(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&entities.RefreshToken{}).Error
}

func (r *refreshTokenRepositoryImpl) DeleteByToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&entities.RefreshToken{}).Error
}

func (r *refreshTokenRepositoryImpl) DeleteExpired() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&entities.RefreshToken{}).Error
}

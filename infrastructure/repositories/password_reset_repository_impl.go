package repositories

import (
	"github.com/yourusername/go-gin-auth-api/domain/entities"
	"github.com/yourusername/go-gin-auth-api/domain/repositories"
	"github.com/yourusername/go-gin-auth-api/infrastructure/database"
	"gorm.io/gorm"
)

type passwordResetRepositoryImpl struct {
	db *gorm.DB
}

func NewPasswordResetRepository() repositories.PasswordResetRepository {
	return &passwordResetRepositoryImpl{db: database.DB}
}

func (r *passwordResetRepositoryImpl) Create(reset *entities.PasswordReset) error {
	return r.db.Create(reset).Error
}

func (r *passwordResetRepositoryImpl) FindByToken(token string) (*entities.PasswordReset, error) {
	var pr entities.PasswordReset
	err := r.db.Where("token = ?", token).First(&pr).Error
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

func (r *passwordResetRepositoryImpl) DeleteByToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&entities.PasswordReset{}).Error
}

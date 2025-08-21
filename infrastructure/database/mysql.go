package database

import (
	"github.com/yourusername/go-gin-auth-api/config"
	"github.com/yourusername/go-gin-auth-api/domain/entities"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(config *config.Config) error {
	var err error
	DB, err = gorm.Open(mysql.Open(config.DBURL), &gorm.Config{})
	if err != nil {
		return err
	}
	return AutoMigrate()
}

func AutoMigrate() error {
	return DB.AutoMigrate(&entities.User{}, &entities.RefreshToken{}, &entities.PasswordReset{})
}

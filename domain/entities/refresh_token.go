package entities

import (
	"time"

	"gorm.io/gorm"
)

type RefreshToken struct {
	gorm.Model
	Token     string `gorm:"unique;not null"`
	UserID    uint
	ExpiresAt time.Time
}

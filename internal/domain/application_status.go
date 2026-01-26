package domain

import (
	"time"

	"gorm.io/gorm"
)

type ApplicationStatus struct {
	ID            uint   `gorm:"primaryKey"`
	ApplicationID uint   `gorm:"index;not null"`
	UserID        uint   `gorm:"index"`
	Status        string `gorm:"size:50;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-" swaggertype:"string"`
}

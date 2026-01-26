package domain

import (
	"time"

	"gorm.io/gorm"
)

type ApplicationFileType struct {
	ID            uint   `gorm:"primaryKey"`
	ApplicationID uint   `gorm:"index;not null"` // FK
	FileType      string `gorm:"size:100;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-" swaggertype:"string"`

	Application *Applications `gorm:"foreignKey:ApplicationID;constraint:OnDelete:CASCADE"`
}

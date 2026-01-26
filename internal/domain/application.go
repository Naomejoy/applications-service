package domain

import (
	"time"

	"gorm.io/gorm"
)

type Applications struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"index"`
	Name      string    `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time `gorm:"index"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"  json:"-" swaggertype:"string"`

	Statuses  []ApplicationStatus   `gorm:"foreignKey:ApplicationID;constraint:OnDelete:CASCADE"`
	FileTypes []ApplicationFileType `gorm:"foreignKey:ApplicationID;constraint:OnDelete:CASCADE"`
}

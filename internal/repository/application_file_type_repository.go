package repository

import (
	"github.com/Naomejoy/applications-service/internal/domain"

	"gorm.io/gorm"
)

type ApplicationFileTypeRepository interface {
	Create(fileType *domain.ApplicationFileType) error
	ListByApplication(applicationID uint) ([]domain.ApplicationFileType, error)
	Delete(id uint) error
}

type applicationFileTypeRepo struct {
	db *gorm.DB
}

func NewApplicationFileTypeRepository(db *gorm.DB) ApplicationFileTypeRepository {
	return &applicationFileTypeRepo{db: db}
}
func (r *applicationFileTypeRepo) Create(fileType *domain.ApplicationFileType) error {
	return r.db.Create(fileType).Error
}

func (r *applicationFileTypeRepo) ListByApplication(
	applicationID uint,
) ([]domain.ApplicationFileType, error) {

	var fileTypes []domain.ApplicationFileType
	err := r.db.
		Where("application_id = ?", applicationID).
		Find(&fileTypes).Error

	return fileTypes, err
}

func (r *applicationFileTypeRepo) Delete(id uint) error {
	return r.db.Delete(&domain.ApplicationFileType{}, id).Error
}

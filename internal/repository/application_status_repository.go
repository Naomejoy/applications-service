package repository

import (
	"github.com/Naomejoy/applications-service/internal/domain"
	"gorm.io/gorm"
)

type ApplicationStatusRepository interface {
	Create(status *domain.ApplicationStatus) error
	ListByApplication(
		applicationID uint,
		page int,
		pageSize int,
	) ([]domain.ApplicationStatus, int64, error)
}

type applicationStatusRepo struct {
	db *gorm.DB
}

func NewApplicationStatusRepository(db *gorm.DB) ApplicationStatusRepository {
	return &applicationStatusRepo{db: db}
}
func (r *applicationStatusRepo) Create(status *domain.ApplicationStatus) error {
	return r.db.Create(status).Error
}

func (r *applicationStatusRepo) ListByApplication(
	applicationID uint,
	page int,
	pageSize int,
) ([]domain.ApplicationStatus, int64, error) {

	var statuses []domain.ApplicationStatus
	var total int64

	query := r.db.Model(&domain.ApplicationStatus{}).
		Where("application_id = ?", applicationID)

	query.Count(&total)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	err := query.
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&statuses).Error

	return statuses, total, err
}

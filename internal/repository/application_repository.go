package repository

import (
	"github.com/Naomejoy/applications-service/internal/domain"

	"gorm.io/gorm"
)

type ApplicationFilter struct {
	Page     int
	PageSize int
	UserID   uint
	Name     string
}

type ApplicationRepository interface {
	Create(app *domain.Applications) error
	FindByID(id uint) (*domain.Applications, error)
	Update(app *domain.Applications) error
	Delete(id uint) error
	List(filter ApplicationFilter) ([]domain.Applications, int64, error)
}

type applicationRepo struct {
	db *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepo{db: db}
}
func (r *applicationRepo) Create(app *domain.Applications) error {
	return r.db.Create(app).Error
}

func (r *applicationRepo) FindByID(id uint) (*domain.Applications, error) {
	var app domain.Applications
	err := r.db.
		Preload("Statuses").
		Preload("FileTypes").
		First(&app, id).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *applicationRepo) Update(app *domain.Applications) error {
	return r.db.Save(app).Error
}

func (r *applicationRepo) Delete(id uint) error {
	return r.db.Delete(&domain.Applications{}, id).Error
}
func (r *applicationRepo) List(filter ApplicationFilter) ([]domain.Applications, int64, error) {
	var apps []domain.Applications
	var total int64

	query := r.db.Model(&domain.Applications{})

	// filters
	if filter.UserID != 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}

	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	// count
	query.Count(&total)

	// defaults
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 10
	}

	offset := (filter.Page - 1) * filter.PageSize

	err := query.
		Preload("Statuses").
		Preload("FileTypes").
		Order("created_at DESC").
		Limit(filter.PageSize).
		Offset(offset).
		Find(&apps).Error

	return apps, total, err
}

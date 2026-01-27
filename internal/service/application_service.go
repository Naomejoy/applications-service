package service

import (
	"time"

	"github.com/Naomejoy/applications-service/internal/domain"
	"github.com/Naomejoy/applications-service/internal/dto"
	"github.com/Naomejoy/applications-service/internal/repository"
)

type ApplicationService interface {
	Create(req dto.CreateApplicationRequest) error
	GetByID(id uint) (*domain.Applications, error)
	Update(id uint, req dto.UpdateApplicationRequest) error
	Delete(id uint) error
	List(req dto.ListApplicationRequest) ([]domain.Applications, int64, error)
}

type applicationService struct {
	repo repository.ApplicationRepository
}

func NewApplicationService(repo repository.ApplicationRepository) ApplicationService {
	return &applicationService{repo: repo}
}

func (s *applicationService) Create(req dto.CreateApplicationRequest) error {
	app := &domain.Applications{
		UserID:    req.UserID,
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return s.repo.Create(app)
}

func (s *applicationService) GetByID(id uint) (*domain.Applications, error) {
	return s.repo.FindByID(id) // ✅ fixed
}

func (s *applicationService) Update(id uint, req dto.UpdateApplicationRequest) error {
	app, err := s.repo.FindByID(id) // ✅ fixed
	if err != nil {
		return err
	}

	app.Name = req.Name
	app.UpdatedAt = time.Now()

	return s.repo.Update(app)
}

func (s *applicationService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *applicationService) List(req dto.ListApplicationRequest) ([]domain.Applications, int64, error) {
	filter := repository.ApplicationFilter{
		UserID:   req.UserID,
		Name:     req.Name,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	return s.repo.List(filter)
}

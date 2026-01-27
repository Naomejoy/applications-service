package service

import (
	"time"

	"github.com/Naomejoy/applications-service/internal/domain"
	"github.com/Naomejoy/applications-service/internal/repository"
)

type ApplicationStatusService interface {
	Add(status *domain.ApplicationStatus) error
	List(applicationID uint, page int, pageSize int) ([]domain.ApplicationStatus, int64, error)
}

type applicationStatusService struct {
	repo repository.ApplicationStatusRepository
}

func NewApplicationStatusService(repo repository.ApplicationStatusRepository) ApplicationStatusService {
	return &applicationStatusService{repo: repo}
}
func (s *applicationStatusService) Add(status *domain.ApplicationStatus) error {
	status.CreatedAt = time.Now()
	status.UpdatedAt = time.Now()
	return s.repo.Create(status)
}
func (s *applicationStatusService) List(
	applicationID uint,
	page int,
	pageSize int,
) ([]domain.ApplicationStatus, int64, error) {

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	return s.repo.ListByApplication(applicationID, page, pageSize)
}

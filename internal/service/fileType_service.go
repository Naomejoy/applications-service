package service

import (
	"time"

	"github.com/Naomejoy/applications-service/internal/domain"
	"github.com/Naomejoy/applications-service/internal/repository"
)

type ApplicationFileTypeService interface {
	Add(fileType *domain.ApplicationFileType) error
	Delete(id uint) error
	List(applicationID uint) ([]domain.ApplicationFileType, error)
}

type applicationFileTypeService struct {
	repo repository.ApplicationFileTypeRepository
}

func NewApplicationFileTypeService(repo repository.ApplicationFileTypeRepository) ApplicationFileTypeService {
	return &applicationFileTypeService{repo: repo}
}
func (s *applicationFileTypeService) Add(fileType *domain.ApplicationFileType) error {
	fileType.CreatedAt = time.Now()
	fileType.UpdatedAt = time.Now()
	return s.repo.Create(fileType)
}
func (s *applicationFileTypeService) Delete(id uint) error {
	return s.repo.Delete(id)
}
func (s *applicationFileTypeService) List(applicationID uint) ([]domain.ApplicationFileType, error) {
	return s.repo.ListByApplication(applicationID)
}

package domain

import (
	"time"

	"github.com/Naomejoy/applications-service/internal/domain"
)

type ApplicationFilter struct {
	Page     int
	PageSize int
	Q        string
	Status   string
	UserID   uint
	From     time.Time
	To       time.Time
	Sort     string
	Order    string
}

type ApplicationRepository interface {
	Create(app *domain.Applications) error
	FindByID(id uint) (*domain.Applications, error)
	Update(app *domain.Applications) error
	SoftDelete(id uint)
	List(filter ApplicationFilter) ([]domain.Applications, int64, error)
}

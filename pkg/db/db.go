package db

import (
	"fmt"
	"log"

	"github.com/Naomejoy/applications-service/internal/domain"
	"github.com/Naomejoy/applications-service/pkg/config"
	_ "github.com/Naomejoy/applications-service/pkg/docs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"host=%s user=%s  dbname=%s password=%s port=%s sslmode=disable",
		cfg.DB_HOST,
		cfg.DB_USER,
		cfg.DB_NAME,
		cfg.DB_PASSWORD,
		cfg.DB_PORT,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	err = db.AutoMigrate(

		&domain.Applications{},
		&domain.ApplicationStatus{},
		&domain.ApplicationFileType{},
	)
	if err != nil {
		log.Fatalf("db migrations failed: %v", err)
	}
	log.Println("database connected and migrated ")
	return db, nil
}

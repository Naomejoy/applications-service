package main

import (
	"log"

	"github.com/Naomejoy/applications-service/internal/handlers"
	"github.com/Naomejoy/applications-service/pkg/config"
	"github.com/Naomejoy/applications-service/pkg/db"
	_ "github.com/Naomejoy/applications-service/pkg/docs"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Applications Service API
// @version 1.0
// @description API for managing applications
// @contact.name Your Name
// @contact.email your.email@example.com
// @host localhost:8082
// @BasePath /
// @schemes http
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no env file found")
	}

	cfg := config.LoadConfig()
	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	_ = database

	r := gin.Default()

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	r.GET("/applications", handlers.GetApplications)
	r.POST("/applications", handlers.CreateApplication)
	r.GET("/applications/:id", handlers.GetApplication)
	r.PUT("/applications/:id", handlers.UpdateApplication)
	r.DELETE("/applications/:id", handlers.DeleteApplication)

	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

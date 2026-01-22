package main

import (
	"log"

	"github.com/Naomejoy/applications-service/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no env file found")
	}

	cfg := config.LoadConfig()
	r := gin.Default()
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("server failed: %v", err)
	}
}

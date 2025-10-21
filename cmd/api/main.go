package main

import (
	"log"
	"micrososft_msal/internal/api"
	"micrososft_msal/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	router := gin.Default()
	api.SetUpRoutes(router, *cfg)
	log.Printf("Server starting on port %s", cfg.API.Port)
	if err := router.Run(":" + cfg.API.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

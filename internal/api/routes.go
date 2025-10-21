package api

import (
	"micrososft_msal/internal/config"
	"micrososft_msal/internal/service"

	"github.com/gin-gonic/gin"
)

func SetUpRoutes(router *gin.Engine, cfg config.Config) {
	authService, err := service.NewAuthService(&cfg)
	if err != nil {
		panic(err)
	}
	authHandler := NewAuthHandler(authService)

	router.Group("/api")
	router.GET("/", authHandler.Home)
	router.GET("/login/microsoft", authHandler.Login)
	router.GET("/api/auth/callback", authHandler.Callback)
}

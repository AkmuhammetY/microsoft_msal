package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AzureAD AzureADConfig
	API     APIConfig
	JWT     JWTConfig
}

type APIConfig struct {
	Port string
}

type JWTConfig struct {
	SecretKey string
}

type AzureADConfig struct {
	ClientID     string
	ClientSecret string
	TenantID     string
	RedirectURI  string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load .env")
	}

	config := &Config{
		AzureAD: AzureADConfig{
			ClientID:     os.Getenv("CLIENT_ID"),
			ClientSecret: os.Getenv("CLIENT_SECRET"),
			TenantID:     os.Getenv("TENANT_ID"),
			RedirectURI:  os.Getenv("REDIRECT_URI"),
		},
		API: APIConfig{
			Port: os.Getenv("API_PORT"),
		},
		JWT: JWTConfig{
			SecretKey: os.Getenv("JWT_SECRET"),
		},
	}

	return config, nil
}

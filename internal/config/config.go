package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	HttpAddr      string
	PostgresDSN   string
	SecretKey     string
	TokenDuration time.Duration
}

func LoadConfig() (AppConfig, error) {
	godotenv.Load(".env")
    godotenv.Load("../.env")
    godotenv.Load("../../.env")

	return AppConfig{
		HttpAddr:      os.Getenv("HTTP_ADDR"),
		PostgresDSN:   os.Getenv("DSN"),
		SecretKey:     os.Getenv("SECRET_KEY"),
		TokenDuration: 24 * time.Hour,
	},nil
}
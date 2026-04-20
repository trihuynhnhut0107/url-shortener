package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBDSN   string
	APIKey  string
	BaseURL string
	Port    string
}

func Load() *Config {
	// Try loading .env file, but don't fail if it's missing (e.g. in production)
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, using environment variables directly")
	}

	// DATABASE_URL is standard for Render PostgreSQL
	// DB_DSN is the legacy name used in this project's local setup
	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		dbDSN = os.Getenv("DATABASE_URL")
	}

	return &Config{
		DBDSN:   dbDSN,
		APIKey:  getEnvOrDefault("API_KEY", "fallback-dev-key"),
		BaseURL: getEnvOrDefault("BASE_URL", "http://localhost:8080/"),
		Port:    getEnvOrDefault("PORT", "8080"),
	}
}

func getEnvOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

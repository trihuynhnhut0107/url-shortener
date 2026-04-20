package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string
	DBSSLMode  string
	DBDSN      string // Fallback for raw connection strings

	APIKey         string
	BaseURL        string
	Port           string
	AllowedOrigins string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, using environment variables directly")
	}

	return &Config{
		DBHost:         os.Getenv("DB_HOST"),
		DBUser:         os.Getenv("DB_USER"),
		DBPassword:     os.Getenv("DB_PASSWORD"),
		DBName:         os.Getenv("DB_NAME"),
		DBPort:         getEnvOrDefault("DB_PORT", "5432"),
		DBSSLMode:      getEnvOrDefault("DB_SSLMODE", "disable"),
		DBDSN:          os.Getenv("DATABASE_URL"), // Render fallback

		APIKey:         getEnvOrDefault("API_KEY", "fallback-dev-key"),
		BaseURL:        getEnvOrDefault("BASE_URL", "http://localhost:8080/"),
		Port:           getEnvOrDefault("PORT", "8080"),
		AllowedOrigins: getEnvOrDefault("ALLOWED_ORIGINS", "*"),
	}
}

func (c *Config) GetDBDSN() string {
	// If individual fields are provided, construct the DSN
	if c.DBHost != "" && c.DBUser != "" {
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort, c.DBSSLMode)
	}
	// Otherwise, use the raw fallback (e.g. from Render)
	return c.DBDSN
}


func getEnvOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

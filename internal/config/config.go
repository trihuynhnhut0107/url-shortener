package config

import "os"

type Config struct {
	DBDSN   string
	APIKey  string
	BaseURL string
}

func Load() *Config {
	// Normally we would use a library like godotenv or Viper,
	// but standard os.Getenv scales fine initially in Docker configurations.
	return &Config{
		DBDSN:   getEnvOrDefault("DB_DSN", ""),
		APIKey:  getEnvOrDefault("API_KEY", "fallback-dev-key"),
		BaseURL: getEnvOrDefault("BASE_URL", "http://localhost:8080/"),
	}
}

func getEnvOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

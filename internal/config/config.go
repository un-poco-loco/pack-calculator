package config

import (
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	Environment string
	FrontendDir string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://admin:secret@localhost:5432/packdb?sslmode=disable"),
		Environment: getEnv("ENV", "development"),
		FrontendDir: getEnv("FRONTEND_DIR", "./frontend/dist"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

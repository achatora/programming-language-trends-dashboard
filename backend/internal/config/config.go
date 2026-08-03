package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppEnv      string
	DatabaseURL string
	Port        string
	DataDir     string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        getEnv("BACKEND_PORT", "8080"),
		DataDir:     getEnv("DATA_DIR", "data"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

package config

import (
	"fmt"
	"os"
)

// Config contains all runtime configuration for the API.
type Config struct {
	HTTPAddress string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	config := Config{
		HTTPAddress: valueOrDefault("HTTP_ADDRESS", ":8000"),
		DBHost:      valueOrDefault("DB_HOST", "localhost"),
		DBPort:      valueOrDefault("DB_PORT", "5432"),
		DBUser:      valueOrDefault("DB_USER", "postgres"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DBName:      valueOrDefault("DB_NAME", "postgres"),
		DBSSLMode:   valueOrDefault("DB_SSLMODE", "disable"),
	}

	if config.DBPassword == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD is required")
	}

	return config, nil
}

func valueOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

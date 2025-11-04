package config

import (
	"fmt"
	"os"
)

// Config holds all configuration for the application
type Config struct {
	BankFolder       string
	SQLiteDBLocation string
	HTTPUser         string
	HTTPPassword     string
	ServerPort       string
}

// Loads configuration from .env
func Load() (*Config, error) {
	cfg := &Config{
		BankFolder:       getEnv("BANK_FOLDER", "./bank"),
		SQLiteDBLocation: getEnv("SQLITE_DB_FILE_LOCATION", "./data/payments.db"),
		HTTPUser:         getEnv("HTTP_USER", ""),
		HTTPPassword:     getEnv("HTTP_PASSWORD", ""),
		ServerPort:       getEnv("SERVER_PORT", "8080"),
	}

	err := cfg.validateConfig()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// Checks all required configuration fields are set
func (c *Config) validateConfig() error {
	if c.HTTPUser == "" {
		return fmt.Errorf("HTTP_USER environment variable is required")
	}
	if c.HTTPPassword == "" {
		return fmt.Errorf("HTTP_PASSWORD environment variable is required")
	}
	return nil
}

// Retrieves with default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

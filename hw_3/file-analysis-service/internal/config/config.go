package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Structure for the configuration of the file analysis service
type Config struct {
	ServerPort     string
	DatabasePath   string
	FileStoringURL string
	RequestTimeout time.Duration
}

// Loads the configuration from environment variables
func Load() (Config, error) {
	cfg := Config{
		ServerPort:     envOrDefault("SERVER_PORT", "6768"),
		DatabasePath:   envOrDefault("DATABASE_PATH", "storage/analysis.db"),
		FileStoringURL: envOrDefault("FILE_STORING_URL", "http://localhost:6767"),
	}

	timeoutSeconds := envOrDefault("REQUEST_TIMEOUT_SECONDS", "30")
	seconds, err := strconv.Atoi(timeoutSeconds)
	if err != nil || seconds <= 0 {
		return Config{}, fmt.Errorf("REQUEST_TIMEOUT_SECONDS must be a positive integer")
	}
	cfg.RequestTimeout = time.Duration(seconds) * time.Second

	return cfg, nil
}

// Returns the value of the environment variable with the given name
func envOrDefault(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

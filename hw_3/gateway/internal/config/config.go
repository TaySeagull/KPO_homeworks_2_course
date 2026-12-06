package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Structure for the configuration of the gateway service
type Config struct {
	ServerPort      string
	FileStoringURL  string
	FileAnalysisURL string
	StoreTimeout    time.Duration
	AnalysisTimeout time.Duration
	MaxUploadSize   int64
}

// Loads the configuration from environment variables
func Load() (Config, error) {
	cfg := Config{
		ServerPort:      envOrDefault("SERVER_PORT", "6769"),
		FileStoringURL:  envOrDefault("FILE_STORING_URL", "http://localhost:6767"),
		FileAnalysisURL: envOrDefault("FILE_ANALYSIS_URL", "http://localhost:6768"),
		StoreTimeout:    5 * time.Second,
		AnalysisTimeout: 35 * time.Second,
		MaxUploadSize:   50 * 1024 * 1024,
	}

	if seconds, ok, err := positiveIntEnv("STORE_TIMEOUT_SECONDS"); err != nil {
		return Config{}, err
	} else if ok {
		cfg.StoreTimeout = time.Duration(seconds) * time.Second
	}

	if seconds, ok, err := positiveIntEnv("ANALYSIS_TIMEOUT_SECONDS"); err != nil {
		return Config{}, err
	} else if ok {
		cfg.AnalysisTimeout = time.Duration(seconds) * time.Second
	}

	if size, ok, err := positiveIntEnv("MAX_UPLOAD_SIZE_MB"); err != nil {
		return Config{}, err
	} else if ok {
		cfg.MaxUploadSize = int64(size) * 1024 * 1024
	}

	return cfg, nil
}

// Retrieves the value of an environment variable or returns a fallback value if not set
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Retrieves a positive integer from an environment variable
func positiveIntEnv(key string) (int, bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return 0, false, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return 0, false, fmt.Errorf("%s must be a positive integer", key)
	}

	return number, true, nil
}

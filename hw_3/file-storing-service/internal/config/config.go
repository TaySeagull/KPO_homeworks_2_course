package config

import (
	"fmt"
	"os"
	"strconv"
)

// Struct for the file storing service configuration
type Config struct {
	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket    string
	MinIOUseSSL    bool
	ServerPort     string
}

// Load reads configuration from environment
func Load() (Config, error) {
	cfg := Config{
		MinIOEndpoint: os.Getenv("MINIO_ENDPOINT"),
		MinIOBucket:   os.Getenv("MINIO_BUCKET"),
	}

	if cfg.MinIOEndpoint == "" {
		cfg.MinIOEndpoint = "localhost:9000"
	}

	if cfg.MinIOBucket == "" {
		cfg.MinIOBucket = "vyshbuild-artifacts"
	}

	var err error

	cfg.MinIOAccessKey, err = requiredEnv("MINIO_ACCESS_KEY")
	if err != nil {
		return Config{}, err
	}

	cfg.MinIOSecretKey, err = requiredEnv("MINIO_SECRET_KEY")
	if err != nil {
		return Config{}, err
	}

	useSSL := os.Getenv("MINIO_USE_SSL")
	if useSSL == "" {
		cfg.MinIOUseSSL = false
	} else {
		cfg.MinIOUseSSL, err = strconv.ParseBool(useSSL)
		if err != nil {
			return Config{}, fmt.Errorf("invalid MINIO_USE_SSL value: %w", err)
		}
	}
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "6767"
	}

	cfg.ServerPort = serverPort

	return cfg, nil
}

// Returns an environment variable or an error if it is empty
func requiredEnv(name string) (string, error) {
	value := os.Getenv(name)

	if value == "" {
		return "", fmt.Errorf("environment variable %s is required", name)
	}

	return value, nil
}

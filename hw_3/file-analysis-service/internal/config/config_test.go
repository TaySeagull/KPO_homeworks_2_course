package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_PATH", "")
	t.Setenv("FILE_STORING_URL", "")
	t.Setenv("REQUEST_TIMEOUT_SECONDS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ServerPort != "6768" {
		t.Errorf("expected default port 6768, got %q", cfg.ServerPort)
	}
	if cfg.DatabasePath != "storage/analysis.db" {
		t.Errorf("unexpected database path: %q", cfg.DatabasePath)
	}
	if cfg.FileStoringURL != "http://localhost:6767" {
		t.Errorf("unexpected file storing URL: %q", cfg.FileStoringURL)
	}
}

func TestLoadCustomValues(t *testing.T) {
	t.Setenv("SERVER_PORT", "7000")
	t.Setenv("DATABASE_PATH", "data/test.db")
	t.Setenv("FILE_STORING_URL", "http://store:6767")
	t.Setenv("REQUEST_TIMEOUT_SECONDS", "15")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ServerPort != "7000" || cfg.DatabasePath != "data/test.db" ||
		cfg.FileStoringURL != "http://store:6767" || cfg.RequestTimeout.Seconds() != 15 {
		t.Fatalf("unexpected configuration: %+v", cfg)
	}
}

func TestLoadRejectsInvalidTimeout(t *testing.T) {
	t.Setenv("REQUEST_TIMEOUT_SECONDS", "zero")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid timeout to return an error")
	}
}

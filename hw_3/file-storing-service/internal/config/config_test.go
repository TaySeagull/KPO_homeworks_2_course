package config

import "testing"

func TestLoad(t *testing.T) {
	t.Run("uses default values", func(t *testing.T) {
		t.Setenv("MINIO_ENDPOINT", "")
		t.Setenv("MINIO_BUCKET", "")
		t.Setenv("MINIO_ACCESS_KEY", "test-user")
		t.Setenv("MINIO_SECRET_KEY", "test-password")
		t.Setenv("MINIO_USE_SSL", "")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() returned an error: %v", err)
		}

		if cfg.MinIOEndpoint != "localhost:9000" {
			t.Errorf("unexpected endpoint: %s", cfg.MinIOEndpoint)
		}

		if cfg.MinIOBucket != "vyshbuild-artifacts" {
			t.Errorf("unexpected bucket: %s", cfg.MinIOBucket)
		}

		if cfg.MinIOUseSSL {
			t.Error("expected SSL to be disabled")
		}
	})

	t.Run("reads provided values", func(t *testing.T) {
		t.Setenv("MINIO_ENDPOINT", "minio:9000")
		t.Setenv("MINIO_BUCKET", "custom-bucket")
		t.Setenv("MINIO_ACCESS_KEY", "test-user")
		t.Setenv("MINIO_SECRET_KEY", "test-password")
		t.Setenv("MINIO_USE_SSL", "true")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() returned an error: %v", err)
		}

		if cfg.MinIOEndpoint != "minio:9000" {
			t.Errorf("unexpected endpoint: %s", cfg.MinIOEndpoint)
		}

		if cfg.MinIOBucket != "custom-bucket" {
			t.Errorf("unexpected bucket: %s", cfg.MinIOBucket)
		}

		if !cfg.MinIOUseSSL {
			t.Error("expected SSL to be enabled")
		}
	})

	t.Run("requires access key", func(t *testing.T) {
		t.Setenv("MINIO_ENDPOINT", "localhost:9000")
		t.Setenv("MINIO_BUCKET", "vyshbuild-artifacts")
		t.Setenv("MINIO_ACCESS_KEY", "")
		t.Setenv("MINIO_SECRET_KEY", "test-password")

		_, err := Load()
		if err == nil {
			t.Error("expected an error when access key is missing")
		}
	})

	t.Run("requires secret key", func(t *testing.T) {
		t.Setenv("MINIO_ACCESS_KEY", "test-user")
		t.Setenv("MINIO_SECRET_KEY", "")

		_, err := Load()
		if err == nil {
			t.Error("expected an error when secret key is missing")
		}
	})

	t.Run("rejects invalid SSL value", func(t *testing.T) {
		t.Setenv("MINIO_ACCESS_KEY", "test-user")
		t.Setenv("MINIO_SECRET_KEY", "test-password")
		t.Setenv("MINIO_USE_SSL", "not-a-bool")

		_, err := Load()
		if err == nil {
			t.Error("expected an error for invalid SSL value")
		}
	})
}

func TestLoadDefaultServerPort(t *testing.T) {
	t.Setenv("MINIO_ACCESS_KEY", "test-key")
	t.Setenv("MINIO_SECRET_KEY", "test-secret")
	t.Setenv("SERVER_PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ServerPort != "6767" {
		t.Errorf("expected server port 6767, got %s", cfg.ServerPort)
	}
}

func TestLoadCustomServerPort(t *testing.T) {
	t.Setenv("MINIO_ACCESS_KEY", "test-key")
	t.Setenv("MINIO_SECRET_KEY", "test-secret")
	t.Setenv("SERVER_PORT", "8085")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ServerPort != "8085" {
		t.Errorf("expected server port 8085, got %s", cfg.ServerPort)
	}
}

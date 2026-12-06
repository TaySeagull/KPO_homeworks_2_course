package minio

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"vyshbuild/file-storing-service/internal/config"
)

func TestStorageSaveOpenDelete(t *testing.T) {
	// load config
	cfg, err := config.Load()
	if err != nil {
		t.Skipf("MinIO credentials are not configured: %v", err)
	}

	// timeout
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// new storage, creation and bucket check
	storage, err := NewStorage(
		ctx,
		cfg.MinIOEndpoint,
		cfg.MinIOAccessKey,
		cfg.MinIOSecretKey,
		cfg.MinIOBucket,
		cfg.MinIOUseSSL,
	)
	if err != nil {
		t.Fatalf("failed to connect to MinIO: %v", err)
	}

	// unique artifact ID and content
	artifactID := fmt.Sprintf("test-%d", time.Now().UnixNano())
	content := "Hello, VyshBuild!"

	// this is a test, so we need a cleanup
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cleanupCancel()

		if err := storage.Delete(cleanupCtx, artifactID); err != nil {
			t.Errorf("failed to clean up test artifact: %v", err)
		}
	})

	// Save
	err = storage.Save(
		ctx,
		artifactID,
		strings.NewReader(content),
		int64(len(content)),
	)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	// Open
	reader, err := storage.Open(ctx, artifactID)
	if err != nil {
		t.Fatalf("failed to open artifact: %v", err)
	}
	defer reader.Close()

	actual, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to read artifact: %v", err)
	}

	if string(actual) != content {
		t.Errorf("unexpected content: got %q, want %q", actual, content)
	}

	// Delete
	if err := storage.Delete(ctx, artifactID); err != nil {
		t.Fatalf("failed to delete artifact: %v", err)
	}
}

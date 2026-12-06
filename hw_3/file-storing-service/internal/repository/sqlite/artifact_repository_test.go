package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"vyshbuild/file-storing-service/internal/domain"
)

func setupTestRepository(t *testing.T) *ArtifactRepository {
	t.Helper()

	ctx := context.Background()

	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := OpenDatabase(ctx, dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	return NewArtifactRepository(db)
}

func TestArtifactRepositoryCreateAndGetByID(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	createdAt := time.Date(
		2026, 12, 5, 12, 30, 0, 0, time.UTC,
	)

	expected := domain.Artifact{
		ID:        "artifact-123",
		Filename:  "homework.zip",
		Size:      1024,
		CreatedAt: createdAt,
	}

	if err := repo.Create(ctx, expected); err != nil {
		t.Fatalf("failed to create artifact: %v", err)
	}

	actual, err := repo.GetByID(ctx, expected.ID)
	if err != nil {
		t.Fatalf("failed to get artifact: %v", err)
	}

	if actual.ID != expected.ID {
		t.Errorf("unexpected ID: got %q, want %q", actual.ID, expected.ID)
	}

	if actual.Filename != expected.Filename {
		t.Errorf(
			"unexpected filename: got %q, want %q",
			actual.Filename,
			expected.Filename,
		)
	}

	if actual.Size != expected.Size {
		t.Errorf("unexpected size: got %d, want %d", actual.Size, expected.Size)
	}

	if !actual.CreatedAt.Equal(expected.CreatedAt) {
		t.Errorf(
			"unexpected creation time: got %v, want %v",
			actual.CreatedAt,
			expected.CreatedAt,
		)
	}
}

func TestArtifactRepositoryGetByIDNotFound(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "missing-artifact")

	if !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf(
			"unexpected error: got %v, want %v",
			err,
			domain.ErrArtifactNotFound,
		)
	}
}

func TestArtifactRepositoryCreateDuplicateID(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	artifact := domain.Artifact{
		ID:        "artifact-123",
		Filename:  "homework.zip",
		Size:      1024,
		CreatedAt: time.Now().UTC(),
	}

	if err := repo.Create(ctx, artifact); err != nil {
		t.Fatalf("failed to create first artifact: %v", err)
	}

	err := repo.Create(ctx, artifact)
	if err == nil {
		t.Fatal("expected error when creating artifact with duplicate ID")
	}
}

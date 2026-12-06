package service

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"vyshbuild/file-storing-service/internal/domain"
	"vyshbuild/file-storing-service/internal/repository"
	"vyshbuild/file-storing-service/internal/storage"
)

const MaxArtifactSize int64 = 50 * 1024 * 1024 // 50 MB

// Structs for artifact operations
type ArtifactService struct {
	repository repository.ArtifactRepository
	storage    storage.FileStorage
}

// Creates a new artifact service
func NewArtifactService(
	repo repository.ArtifactRepository,
	fileStorage storage.FileStorage,
) *ArtifactService {
	return &ArtifactService{
		repository: repo,
		storage:    fileStorage,
	}
}

// Uploads artifact contents and metadata
func (s *ArtifactService) Upload(
	ctx context.Context,
	filename string,
	size int64,
	src io.Reader,
) (domain.Artifact, error) {
	filename = strings.TrimSpace(filename)

	if filename == "" || src == nil || size < 0 {
		return domain.Artifact{}, domain.ErrInvalidArtifact
	}

	if size > MaxArtifactSize {
		return domain.Artifact{}, domain.ErrFileTooLarge
	}

	id := uuid.NewString()

	artifact := domain.Artifact{
		ID:        id,
		Filename:  filename,
		Size:      size,
		CreatedAt: time.Now().UTC(),
	}

	// Save file contents to MinIO
	if err := s.storage.Save(ctx, id, src, size); err != nil {
		return domain.Artifact{}, fmt.Errorf("save artifact contents: %w", err)
	}

	// Save artifact metadata to SQLite
	if err := s.repository.Create(ctx, artifact); err != nil {
		// Roll back the uploaded file if metadata saving fails
		if deleteErr := s.storage.Delete(ctx, id); deleteErr != nil {
			return domain.Artifact{}, fmt.Errorf(
				"save artifact metadata: %w; rollback failed: %v",
				err,
				deleteErr,
			)
		}

		return domain.Artifact{}, fmt.Errorf("save artifact metadata: %w", err)
	}

	return artifact, nil
}

// Gets artifact metadata
func (s *ArtifactService) GetByID(
	ctx context.Context,
	id string,
) (domain.Artifact, error) {
	artifact, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return domain.Artifact{}, fmt.Errorf("get artifact: %w", err)
	}

	return artifact, nil
}

// Open retrieves artifact contents from MinIO
func (s *ArtifactService) Open(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	if id == "" {
		return nil, domain.ErrInvalidArtifact
	}

	reader, err := s.storage.Open(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("open artifact: %w", err)
	}

	return reader, nil
}

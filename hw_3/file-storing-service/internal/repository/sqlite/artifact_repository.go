package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"vyshbuild/file-storing-service/internal/domain"
	"vyshbuild/file-storing-service/internal/repository"
)

// Struct for SQLite artifact repository
type ArtifactRepository struct {
	db *sql.DB
}

// Creates a new SQLite artifact repository
func NewArtifactRepository(db *sql.DB) *ArtifactRepository {
	return &ArtifactRepository{
		db: db,
	}
}

// Creates artifact metadata in the database
func (r *ArtifactRepository) Create(
	ctx context.Context,
	artifact domain.Artifact,
) error {
	query := `
		INSERT INTO artifacts (id, filename, size, created_at)
		VALUES (?, ?, ?, ?);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		artifact.ID,
		artifact.Filename,
		artifact.Size,
		artifact.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("create artifact metadata: %w", err)
	}

	return nil
}

// Gets artifact metadata by its ID
func (r *ArtifactRepository) GetByID(
	ctx context.Context,
	id string,
) (domain.Artifact, error) {
	query := `
		SELECT id, filename, size, created_at
		FROM artifacts
		WHERE id = ?;
	`

	var artifact domain.Artifact
	var createdAt string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&artifact.ID,
		&artifact.Filename,
		&artifact.Size,
		&createdAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Artifact{}, domain.ErrArtifactNotFound
	}

	if err != nil {
		return domain.Artifact{}, fmt.Errorf("get artifact metadata: %w", err)
	}

	artifact.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return domain.Artifact{}, fmt.Errorf("parse artifact creation time: %w", err)
	}

	return artifact, nil
}

// Ensure ArtifactRepository implements repository.ArtifactRepository
var _ repository.ArtifactRepository = (*ArtifactRepository)(nil)

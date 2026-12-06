package repository

import (
	"context"
	"vyshbuild/file-storing-service/internal/domain"
)

// Intetrface for artifact repository
type ArtifactRepository interface {
	Create(ctx context.Context, artifact domain.Artifact) error
	GetByID(ctx context.Context, id string) (domain.Artifact, error)
}

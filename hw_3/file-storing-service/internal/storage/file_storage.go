package storage

import (
	"context"
	"io"
)

// Interface for file storage
type FileStorage interface {
	Save(ctx context.Context, id string, src io.Reader, size int64) error
	Open(ctx context.Context, id string) (io.ReadCloser, error)
	Delete(ctx context.Context, id string) error
}

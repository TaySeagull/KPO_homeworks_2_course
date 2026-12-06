package domain

import (
	"errors"
	"time"
)

// Errors which can appear during artifact operations
var (
	ErrArtifactNotFound = errors.New("artifact is not found")
	ErrInvalidArtifact  = errors.New("invalid artifact")
	ErrFileTooLarge     = errors.New("file exceeds maximum size")
)

// Artifact structure
type Artifact struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

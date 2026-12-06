package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"vyshbuild/file-storing-service/internal/domain"
)

// MockArtifactRepository implements repository.ArtifactRepository
type MockArtifactRepository struct {
	artifacts map[string]domain.Artifact
	createErr error
	getErr    error
}

func NewMockArtifactRepository() *MockArtifactRepository {
	return &MockArtifactRepository{
		artifacts: make(map[string]domain.Artifact),
	}
}

func (m *MockArtifactRepository) Create(
	ctx context.Context,
	artifact domain.Artifact,
) error {
	if m.createErr != nil {
		return m.createErr
	}

	m.artifacts[artifact.ID] = artifact
	return nil
}

func (m *MockArtifactRepository) GetByID(
	ctx context.Context,
	id string,
) (domain.Artifact, error) {
	if m.getErr != nil {
		return domain.Artifact{}, m.getErr
	}

	artifact, exists := m.artifacts[id]
	if !exists {
		return domain.Artifact{}, domain.ErrArtifactNotFound
	}

	return artifact, nil
}

// MockFileStorage implements storage.FileStorage
type MockFileStorage struct {
	files       map[string][]byte
	saveErr     error
	openErr     error
	deleteErr   error
	deleteCalls int
}

func NewMockFileStorage() *MockFileStorage {
	return &MockFileStorage{
		files: make(map[string][]byte),
	}
}

func (m *MockFileStorage) Save(
	ctx context.Context,
	id string,
	src io.Reader,
	size int64,
) error {
	if m.saveErr != nil {
		return m.saveErr
	}

	content, err := io.ReadAll(src)
	if err != nil {
		return err
	}

	m.files[id] = content
	return nil
}

func (m *MockFileStorage) Open(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	if m.openErr != nil {
		return nil, m.openErr
	}

	content, exists := m.files[id]
	if !exists {
		return nil, errors.New("file not found")
	}

	return io.NopCloser(bytes.NewReader(content)), nil
}

func (m *MockFileStorage) Delete(
	ctx context.Context,
	id string,
) error {
	m.deleteCalls++

	if m.deleteErr != nil {
		return m.deleteErr
	}

	delete(m.files, id)
	return nil
}
func TestArtifactServiceUpload(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	svc := NewArtifactService(repo, fileStorage)

	content := "Hello, VyshBuild!"

	artifact, err := svc.Upload(
		context.Background(),
		"homework.zip",
		int64(len(content)),
		strings.NewReader(content),
	)
	if err != nil {
		t.Fatalf("failed to upload artifact: %v", err)
	}

	if artifact.ID == "" {
		t.Error("artifact ID should not be empty")
	}

	if artifact.Filename != "homework.zip" {
		t.Errorf(
			"unexpected filename: got %q, want %q",
			artifact.Filename,
			"homework.zip",
		)
	}

	if artifact.Size != int64(len(content)) {
		t.Errorf(
			"unexpected size: got %d, want %d",
			artifact.Size,
			len(content),
		)
	}

	if _, exists := repo.artifacts[artifact.ID]; !exists {
		t.Error("artifact metadata was not saved")
	}

	if string(fileStorage.files[artifact.ID]) != content {
		t.Error("artifact contents were not saved correctly")
	}
}

func TestArtifactServiceUploadInvalidArtifact(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	svc := NewArtifactService(repo, fileStorage)

	tests := []struct {
		name     string
		filename string
		size     int64
		src      io.Reader
	}{
		{
			name:     "empty filename",
			filename: "",
			size:     10,
			src:      strings.NewReader("content"),
		},
		{
			name:     "negative size",
			filename: "homework.zip",
			size:     -1,
			src:      strings.NewReader("content"),
		},
		{
			name:     "nil reader",
			filename: "homework.zip",
			size:     10,
			src:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Upload(
				context.Background(),
				tt.filename,
				tt.size,
				tt.src,
			)

			if !errors.Is(err, domain.ErrInvalidArtifact) {
				t.Errorf(
					"unexpected error: got %v, want %v",
					err,
					domain.ErrInvalidArtifact,
				)
			}
		})
	}

	if len(fileStorage.files) != 0 {
		t.Error("invalid artifacts should not be uploaded")
	}
}
func TestArtifactServiceUploadFileTooLarge(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	svc := NewArtifactService(repo, fileStorage)

	_, err := svc.Upload(
		context.Background(),
		"homework.zip",
		MaxArtifactSize+1,
		strings.NewReader("content"),
	)

	if !errors.Is(err, domain.ErrFileTooLarge) {
		t.Errorf(
			"unexpected error: got %v, want %v",
			err,
			domain.ErrFileTooLarge,
		)
	}

	if len(fileStorage.files) != 0 {
		t.Error("oversized artifact should not be uploaded")
	}
}

func TestArtifactServiceUploadStorageError(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	fileStorage.saveErr = errors.New("MinIO is unavailable")

	svc := NewArtifactService(repo, fileStorage)

	_, err := svc.Upload(
		context.Background(),
		"homework.zip",
		7,
		strings.NewReader("content"),
	)

	if err == nil {
		t.Fatal("expected error when storage fails")
	}

	if len(repo.artifacts) != 0 {
		t.Error("metadata should not be saved when storage fails")
	}
}

// TestArtifactServiceUploadRepositoryError tests rollback after repository failure
func TestArtifactServiceUploadRepositoryError(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	repo.createErr = errors.New("SQLite is unavailable")

	svc := NewArtifactService(repo, fileStorage)

	_, err := svc.Upload(
		context.Background(),
		"homework.zip",
		7,
		strings.NewReader("content"),
	)

	if err == nil {
		t.Fatal("expected error when repository fails")
	}

	if fileStorage.deleteCalls != 1 {
		t.Errorf(
			"unexpected delete calls: got %d, want 1",
			fileStorage.deleteCalls,
		)
	}

	if len(fileStorage.files) != 0 {
		t.Error("uploaded file should be deleted after repository failure")
	}
}
func TestArtifactServiceGetByID(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	expected := domain.Artifact{
		ID:       "artifact-123",
		Filename: "homework.zip",
		Size:     1024,
	}

	repo.artifacts[expected.ID] = expected

	svc := NewArtifactService(repo, fileStorage)

	actual, err := svc.GetByID(context.Background(), expected.ID)
	if err != nil {
		t.Fatalf("failed to get artifact: %v", err)
	}

	if actual.ID != expected.ID {
		t.Errorf("unexpected ID: got %q, want %q", actual.ID, expected.ID)
	}
}

// TestArtifactServiceOpen tests opening artifact contents
func TestArtifactServiceOpen(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	content := "Hello, VyshBuild!"
	fileStorage.files["artifact-123"] = []byte(content)

	svc := NewArtifactService(repo, fileStorage)

	reader, err := svc.Open(context.Background(), "artifact-123")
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
}

func TestArtifactServiceOpenInvalidID(t *testing.T) {
	repo := NewMockArtifactRepository()
	fileStorage := NewMockFileStorage()

	svc := NewArtifactService(repo, fileStorage)

	_, err := svc.Open(context.Background(), "")

	if !errors.Is(err, domain.ErrInvalidArtifact) {
		t.Errorf(
			"unexpected error: got %v, want %v",
			err,
			domain.ErrInvalidArtifact,
		)
	}
}

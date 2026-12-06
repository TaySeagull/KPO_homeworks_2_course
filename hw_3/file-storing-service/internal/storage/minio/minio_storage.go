package minio

import (
	"context"
	"fmt"
	"io"

	minioSDK "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage structure with minio
type Storage struct {
	client *minioSDK.Client // minio client
	bucket string           // bucket with artifacts
}

// Creates a MinIO storage client and checks the bucket
func NewStorage(
	ctx context.Context,
	endpoint string,
	accessKey string,
	secretKey string,
	bucket string,
	useSSL bool,
) (*Storage, error) {
	client, err := minioSDK.New(endpoint, &minioSDK.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""), // credentials for minio
		Secure: useSSL})

	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("check MinIO bucket: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("MinIO bucket %q does not exist", bucket)
	}

	// create and return the storage
	return &Storage{
		client: client,
		bucket: bucket,
	}, nil
}

// Uploads a file to MinIO
func (s *Storage) Save(
	ctx context.Context,
	id string,
	src io.Reader,
	size int64,
) error {
	if id == "" {
		return fmt.Errorf("artifact ID cannot be empty")
	}

	if size < 0 {
		return fmt.Errorf("file size cannot be negative")
	}

	_, err := s.client.PutObject(
		ctx,
		s.bucket,
		id,
		src,
		size,
		minioSDK.PutObjectOptions{
			ContentType: "application/zip",
		},
	)
	if err != nil {
		return fmt.Errorf("upload artifact to MinIO: %w", err)
	}

	return nil
}

// Opens a file from MinIO
func (s *Storage) Open(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucket, id, minioSDK.GetObjectOptions{})

	if err != nil {
		return nil, fmt.Errorf("get artifact from MinIO: %w", err)
	}

	// GetObject does not return an error if the object does not exist, so we need to check it
	_, err = object.Stat()

	if err != nil {
		object.Close()
		return nil, fmt.Errorf("check artifact in MinIO: %w", err)
	}

	return object, nil
}

// Deletes a file from MinIO
func (s *Storage) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("artifact ID cannot be empty")
	}

	err := s.client.RemoveObject(ctx, s.bucket, id, minioSDK.RemoveObjectOptions{})

	if err != nil {
		return fmt.Errorf("delete artifact from MinIO: %w", err)
	}

	return nil
}

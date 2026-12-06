package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Structure for the file storing client
type FileStoringClient struct {
	baseURL    string
	httpClient *http.Client
}

// Creates a new file storing client with the given base URL and timeout
func NewFileStoringClient(baseURL string, timeout time.Duration) *FileStoringClient {
	return &FileStoringClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Uploads an artifact to the file storing service and returns the uploaded artifact
func (c *FileStoringClient) UploadArtifact(
	ctx context.Context,
	filename string,
	content []byte,
) (Artifact, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Create a form file field for the artifact
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return Artifact{}, err
	}
	if _, err := part.Write(content); err != nil {
		return Artifact{}, err
	}
	if err := writer.Close(); err != nil {
		return Artifact{}, err
	}

	// Create a new HTTP POST request to upload the artifact
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/artifacts",
		&body,
	)
	if err != nil {
		return Artifact{}, err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	// Send the request to the file storing service
	response, err := c.httpClient.Do(request)
	if err != nil {
		return Artifact{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return Artifact{}, readHTTPError(response)
	}

	var artifact Artifact
	if err := decodeJSON(response.Body, &artifact); err != nil {
		return Artifact{}, fmt.Errorf("decode artifact response: %w", err)
	}
	return artifact, nil
}

// Reads the HTTP error response and returns an HTTPError
func readHTTPError(response *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4*1024))
	return &HTTPError{StatusCode: response.StatusCode, Body: strings.TrimSpace(string(body))}
}

package client

import (
	"context"
	"fmt"
	"io"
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
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Downloads an artifact from the file storing service and returns the artifact content
func (c *FileStoringClient) DownloadArtifact(ctx context.Context, artifactID string) ([]byte, error) {
	url := c.baseURL + "/artifacts/" + artifactID + "/content"

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create artifact download request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download artifact from file storing service: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, response.Body)
		return nil, fmt.Errorf("file storing service returned HTTP %d", response.StatusCode)
	}

	const maxDownloadSize = 50 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxDownloadSize+1))
	if err != nil {
		return nil, fmt.Errorf("read downloaded artifact: %w", err)
	}

	if len(data) > maxDownloadSize {
		return nil, fmt.Errorf("artifact exceeds maximum download size")
	}

	return data, nil
}

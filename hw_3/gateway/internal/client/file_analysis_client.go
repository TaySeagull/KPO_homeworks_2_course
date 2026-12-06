package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Structure for the file analysis client
type FileAnalysisClient struct {
	baseURL    string
	httpClient *http.Client
}

// Creates a new file analysis client with the given base URL and timeout
func NewFileAnalysisClient(baseURL string, timeout time.Duration) *FileAnalysisClient {
	return &FileAnalysisClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Creates a new submission in the file analysis service and returns the analysis result
func (c *FileAnalysisClient) CreateSubmission(
	ctx context.Context,
	studentID string,
	assignmentID string,
	artifactID string,
) (AnalysisResult, error) {
	payload := struct {
		StudentID    string `json:"student_id"`
		AssignmentID string `json:"assignment_id"`
		ArtifactID   string `json:"artifact_id"`
	}{
		StudentID: studentID, AssignmentID: assignmentID, ArtifactID: artifactID,
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return AnalysisResult{}, err
	}

	// Create a new HTTP POST request to create the submission
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/submissions",
		&body,
	)
	if err != nil {
		return AnalysisResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")

	// Send the request to the file analysis service
	response, err := c.httpClient.Do(request)
	if err != nil {
		return AnalysisResult{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return AnalysisResult{}, readHTTPError(response)
	}

	var result AnalysisResult
	if err := decodeJSON(response.Body, &result); err != nil {
		return AnalysisResult{}, fmt.Errorf("decode analysis response: %w", err)
	}
	return result, nil
}

// Gets the submission details from the file analysis service by submission ID
func (c *FileAnalysisClient) GetSubmission(ctx context.Context, id string) (Submission, error) {
	var submission Submission
	err := c.getJSON(ctx, "/submissions/"+url.PathEscape(id), &submission)
	return submission, err
}

// Gets the build report associated with a submission from the file analysis service by submission ID
func (c *FileAnalysisClient) GetReport(ctx context.Context, submissionID string) (BuildReport, error) {
	var report BuildReport
	err := c.getJSON(ctx, "/submissions/"+url.PathEscape(submissionID)+"/report", &report)
	return report, err
}

// Helper function to perform a GET request and decode the JSON response into the target structure
func (c *FileAnalysisClient) getJSON(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return readHTTPError(response)
	}
	if err := decodeJSON(response.Body, target); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

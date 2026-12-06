package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"vyshbuild/gateway/internal/client"
)

// Error variables for the submission service
var (
	ErrInvalidRequest      = errors.New("invalid submission request")
	ErrStoreUnavailable    = errors.New("file storing service is unavailable")
	ErrAnalysisUnavailable = errors.New("file analysis service is unavailable")
	ErrSubmissionNotFound  = errors.New("submission not found")
	ErrReportNotFound      = errors.New("build report not found")
)

// Structure for the submission service
type SubmissionService struct {
	storeClient    *client.FileStoringClient
	analysisClient *client.FileAnalysisClient
}

// Creates a new submission service with the given file storing client and file analysis client
func NewSubmissionService(
	storeClient *client.FileStoringClient,
	analysisClient *client.FileAnalysisClient,
) *SubmissionService {
	return &SubmissionService{
		storeClient:    storeClient,
		analysisClient: analysisClient,
	}
}

// Submits a new submission
func (s *SubmissionService) Submit(
	ctx context.Context,
	studentID string,
	assignmentID string,
	filename string,
	content []byte,
) (client.AnalysisResult, string, error) {
	studentID = strings.TrimSpace(studentID)
	assignmentID = strings.TrimSpace(assignmentID)
	filename = strings.TrimSpace(filename)

	if studentID == "" || assignmentID == "" || filename == "" || len(content) == 0 {
		return client.AnalysisResult{}, "", ErrInvalidRequest
	}
	if strings.ToLower(filepath.Ext(filename)) != ".zip" {
		return client.AnalysisResult{}, "", ErrInvalidRequest
	}

	artifact, err := s.storeClient.UploadArtifact(ctx, filename, content)
	if err != nil {
		return client.AnalysisResult{}, "", fmt.Errorf("%w: %v", ErrStoreUnavailable, err)
	}

	result, err := s.analysisClient.CreateSubmission(ctx, studentID, assignmentID, artifact.ID)
	if err != nil {
		return client.AnalysisResult{}, artifact.ID, fmt.Errorf("%w: %v", ErrAnalysisUnavailable, err)
	}

	return result, artifact.ID, nil
}

// Gets a submission by its ID
func (s *SubmissionService) GetSubmission(ctx context.Context, id string) (client.Submission, error) {
	submission, err := s.analysisClient.GetSubmission(ctx, id)
	if err != nil {
		var downstream *client.HTTPError
		if errors.As(err, &downstream) && downstream.StatusCode == 404 {
			return client.Submission{}, ErrSubmissionNotFound
		}
		return client.Submission{}, fmt.Errorf("%w: %v", ErrAnalysisUnavailable, err)
	}
	return submission, nil
}

// Gets a build report by submission ID
func (s *SubmissionService) GetReport(ctx context.Context, submissionID string) (client.BuildReport, error) {
	report, err := s.analysisClient.GetReport(ctx, submissionID)
	if err != nil {
		var downstream *client.HTTPError
		if errors.As(err, &downstream) && downstream.StatusCode == 404 {
			return client.BuildReport{}, ErrReportNotFound
		}
		return client.BuildReport{}, fmt.Errorf("%w: %v", ErrAnalysisUnavailable, err)
	}
	return report, nil
}

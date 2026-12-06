package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"vyshbuild/file-analysis-service/internal/analyzer"
	"vyshbuild/file-analysis-service/internal/client"
	"vyshbuild/file-analysis-service/internal/domain"
	"vyshbuild/file-analysis-service/internal/repository"

	"github.com/google/uuid"
)

// Structure for the submission service
type SubmissionService struct {
	repository repository.SubmissionRepository
	fileClient *client.FileStoringClient
	analyzer   *analyzer.ZIPAnalyzer
}

// Creates a new submission service with the given repository, file storing client, and ZIP analyzer
func NewSubmissionService(
	repo repository.SubmissionRepository,
	fileClient *client.FileStoringClient,
	zipAnalyzer *analyzer.ZIPAnalyzer,
) *SubmissionService {
	return &SubmissionService{
		repository: repo,
		fileClient: fileClient,
		analyzer:   zipAnalyzer,
	}
}

// Creates a new submission, downloads the associated artifact, analyzes it, and returns the submission and build report
func (s *SubmissionService) CreateSubmission(
	ctx context.Context,
	studentID string,
	assignmentID string,
	artifactID string,
) (domain.Submission, domain.BuildReport, error) {
	studentID = strings.TrimSpace(studentID)
	assignmentID = strings.TrimSpace(assignmentID)
	artifactID = strings.TrimSpace(artifactID)

	if studentID == "" || assignmentID == "" || artifactID == "" {
		return domain.Submission{}, domain.BuildReport{}, domain.ErrInvalidSubmission
	}

	now := time.Now().UTC()
	submission := domain.Submission{
		ID:           uuid.NewString(),
		StudentID:    studentID,
		AssignmentID: assignmentID,
		ArtifactID:   artifactID,
		Status:       domain.SubmissionPending,
		CreatedAt:    now,
	}

	if err := s.repository.CreateSubmission(ctx, submission); err != nil {
		return domain.Submission{}, domain.BuildReport{}, err
	}

	report := domain.BuildReport{
		ID:           uuid.NewString(),
		SubmissionID: submission.ID,
		CreatedAt:    time.Now().UTC(),
	}

	archive, err := s.fileClient.DownloadArtifact(ctx, artifactID)
	if err != nil {
		submission.Status = domain.SubmissionFailed
		report.Successful = false
		report.Details = "Technical error while retrieving the archive: " + err.Error()
	} else {
		report.Successful, report.Details = s.analyzer.Analyze(archive)
		submission.Status = domain.SubmissionCompleted
	}

	if err := s.repository.UpdateSubmissionStatus(ctx, submission.ID, submission.Status); err != nil {
		return submission, domain.BuildReport{}, fmt.Errorf("save submission status: %w", err)
	}

	if err := s.repository.CreateBuildReport(ctx, report); err != nil {
		return submission, domain.BuildReport{}, fmt.Errorf("save build report: %w", err)
	}

	return submission, report, nil
}

// Gets a submission by its ID and returns the submission
func (s *SubmissionService) GetSubmission(ctx context.Context, id string) (domain.Submission, error) {
	return s.repository.GetSubmission(ctx, id)
}

// Gets a build report by its associated submission ID and returns the build report
func (s *SubmissionService) GetBuildReport(ctx context.Context, submissionID string) (domain.BuildReport, error) {
	return s.repository.GetBuildReportBySubmissionID(ctx, submissionID)
}

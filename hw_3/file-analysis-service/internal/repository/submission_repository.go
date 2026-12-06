package repository

import (
	"context"

	"vyshbuild/file-analysis-service/internal/domain"
)

// Interface for the submission repository
type SubmissionRepository interface {
	CreateSubmission(ctx context.Context, submission domain.Submission) error
	UpdateSubmissionStatus(ctx context.Context, id string, status domain.SubmissionStatus) error
	CreateBuildReport(ctx context.Context, report domain.BuildReport) error
	GetSubmission(ctx context.Context, id string) (domain.Submission, error)
	GetBuildReportBySubmissionID(ctx context.Context, submissionID string) (domain.BuildReport, error)
}

package domain

import (
	"errors"
	"time"
)

type SubmissionStatus string

// Constants for the statuses of a submission.
const (
	SubmissionPending   SubmissionStatus = "PENDING"
	SubmissionCompleted SubmissionStatus = "COMPLETED"
	SubmissionFailed    SubmissionStatus = "FAILED"
)

// Errors of  submissions and build reports.
var (
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrReportNotFound     = errors.New("build report not found")
	ErrInvalidSubmission  = errors.New("invalid submission")
)

// Structure for a submission
type Submission struct {
	ID           string           `json:"id"`
	StudentID    string           `json:"student_id"`
	AssignmentID string           `json:"assignment_id"`
	ArtifactID   string           `json:"artifact_id"`
	Status       SubmissionStatus `json:"status"`
	CreatedAt    time.Time        `json:"created_at"`
}

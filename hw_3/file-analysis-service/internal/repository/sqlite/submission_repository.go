package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"vyshbuild/file-analysis-service/internal/domain"
	"vyshbuild/file-analysis-service/internal/repository"
)

// Structure for the submission repository
type SubmissionRepository struct {
	db *sql.DB
}

// Ensures that SubmissionRepository implements the SubmissionRepository interface
func NewSubmissionRepository(db *sql.DB) *SubmissionRepository {
	return &SubmissionRepository{db: db}
}

// Creates a new submission in the database
func (r *SubmissionRepository) CreateSubmission(ctx context.Context, submission domain.Submission) error {
	const query = `
		INSERT INTO submissions (id, student_id, assignment_id, artifact_id, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(
		ctx, query,
		submission.ID,
		submission.StudentID,
		submission.AssignmentID,
		submission.ArtifactID,
		string(submission.Status),
		submission.CreatedAt.UTC().Format(time.RFC3339Nano),
	)

	if err != nil {
		return fmt.Errorf("create submission: %w", err)
	}
	return nil
}

// Updates the status of an existing submission in the database
func (r *SubmissionRepository) UpdateSubmissionStatus(
	ctx context.Context,
	id string,
	status domain.SubmissionStatus,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE submissions SET status = ? WHERE id = ?",
		string(status),
		id,
	)
	if err != nil {
		return fmt.Errorf("update submission status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated submission count: %w", err)
	}
	if rows == 0 {
		return domain.ErrSubmissionNotFound
	}
	return nil
}

// Creates a new build report in the database
func (r *SubmissionRepository) CreateBuildReport(ctx context.Context, report domain.BuildReport) error {
	const query = `
		INSERT INTO build_reports (id, submission_id, successful, details, created_at)
		VALUES (?, ?, ?, ?, ?)`

	var successful int

	if report.Successful {
		successful = 1
	}

	_, err := r.db.ExecContext(
		ctx, query,
		report.ID,
		report.SubmissionID,
		successful,
		report.Details,
		report.CreatedAt.UTC().Format(time.RFC3339Nano),
	)

	if err != nil {
		return fmt.Errorf("create build report: %w", err)
	}
	return nil
}

// Gets a submission by its ID from the database
func (r *SubmissionRepository) GetSubmission(ctx context.Context, id string) (domain.Submission, error) {
	const query = `
		SELECT id, student_id, assignment_id, artifact_id, status, created_at
		FROM submissions WHERE id = ?`

	var submission domain.Submission
	var status, createdAt string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&submission.ID,
		&submission.StudentID,
		&submission.AssignmentID,
		&submission.ArtifactID,
		&status,
		&createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Submission{}, domain.ErrSubmissionNotFound
	}
	if err != nil {
		return domain.Submission{}, fmt.Errorf("get submission: %w", err)
	}

	submission.Status = domain.SubmissionStatus(status)
	submission.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return domain.Submission{}, fmt.Errorf("parse submission creation time: %w", err)
	}
	return submission, nil
}

// Gets a build report by its associated submission ID from the database
func (r *SubmissionRepository) GetBuildReportBySubmissionID(
	ctx context.Context,
	submissionID string,
) (domain.BuildReport, error) {
	const query = `
		SELECT id, submission_id, successful, details, created_at
		FROM build_reports WHERE submission_id = ?`

	var report domain.BuildReport
	var successful int
	var createdAt string

	err := r.db.QueryRowContext(ctx, query, submissionID).Scan(
		&report.ID,
		&report.SubmissionID,
		&successful,
		&report.Details,
		&createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.BuildReport{}, domain.ErrReportNotFound
	}
	if err != nil {
		return domain.BuildReport{}, fmt.Errorf("get build report: %w", err)
	}

	report.Successful = successful == 1
	report.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return domain.BuildReport{}, fmt.Errorf("parse report creation time: %w", err)
	}
	return report, nil
}

var _ repository.SubmissionRepository = (*SubmissionRepository)(nil)

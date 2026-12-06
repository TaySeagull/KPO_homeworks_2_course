package domain

import "time"

// Structure for a build report
type BuildReport struct {
	ID           string    `json:"id"`
	SubmissionID string    `json:"submission_id"`
	Successful   bool      `json:"successful"`
	Details      string    `json:"details"`
	CreatedAt    time.Time `json:"created_at"`
}

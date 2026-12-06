package client

import "time"

// Structure for the artifact client configuration
type Artifact struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// Structure for the submission client configuration
type Submission struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	ArtifactID   string    `json:"artifact_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Structure for the build report client configuration
type BuildReport struct {
	ID           string    `json:"id"`
	SubmissionID string    `json:"submission_id"`
	Successful   bool      `json:"successful"`
	Details      string    `json:"details"`
	CreatedAt    time.Time `json:"created_at"`
}

// Structure for the analysis result client configuration
type AnalysisResult struct {
	Submission  Submission  `json:"submission"`
	BuildReport BuildReport `json:"build_report"`
}

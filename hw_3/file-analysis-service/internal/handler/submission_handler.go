package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"vyshbuild/file-analysis-service/internal/domain"
	"vyshbuild/file-analysis-service/internal/service"
)

// Structure for the submission handler
type SubmissionHandler struct {
	service *service.SubmissionService
}

// Creates a new submission handler with the given submission service
func NewSubmissionHandler(submissionService *service.SubmissionService) *SubmissionHandler {
	return &SubmissionHandler{service: submissionService}
}

// Structures for the create submission request
type createSubmissionRequest struct {
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	ArtifactID   string `json:"artifact_id"`
}

// Structure for the create submission response
type createSubmissionResponse struct {
	Submission  domain.Submission  `json:"submission"`
	BuildReport domain.BuildReport `json:"build_report"`
}

// Handles the creation of a new submission
func (h *SubmissionHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request createSubmissionRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	submission, report, err := h.service.CreateSubmission(
		r.Context(),
		request.StudentID,
		request.AssignmentID,
		request.ArtifactID,
	)
	if errors.Is(err, domain.ErrInvalidSubmission) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not process submission")
		return
	}

	writeJSON(w, http.StatusCreated, createSubmissionResponse{
		Submission:  submission,
		BuildReport: report,
	})
}

// Handles the retrieval of a submission by its ID
func (h *SubmissionHandler) Get(w http.ResponseWriter, r *http.Request) {
	submission, err := h.service.GetSubmission(r.Context(), r.PathValue("id"))
	if errors.Is(err, domain.ErrSubmissionNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get submission")
		return
	}
	writeJSON(w, http.StatusOK, submission)
}

// Handles the retrieval of a build report by its associated submission ID
func (h *SubmissionHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetBuildReport(r.Context(), r.PathValue("id"))
	if errors.Is(err, domain.ErrReportNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get build report")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// Writes a JSON response with the given status code and value
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// Writes an error response with the given status code and message
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": strings.TrimSpace(message)})
}

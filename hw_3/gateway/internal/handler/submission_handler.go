package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"vyshbuild/gateway/internal/service"
)

// Structure for the submission handler
type SubmissionHandler struct {
	service       *service.SubmissionService
	maxUploadSize int64
}

// Creates a new submission handler with the given submission service and maximum upload size
func NewSubmissionHandler(submissionService *service.SubmissionService, maxUploadSize int64) *SubmissionHandler {
	return &SubmissionHandler{service: submissionService, maxUploadSize: maxUploadSize}
}

// Handles the creation of a new submission
func (h *SubmissionHandler) Submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadSize+(1<<20))
	if err := r.ParseMultipartForm(h.maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid or too large multipart request")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	studentID := strings.TrimSpace(r.FormValue("student_id"))
	assignmentID := strings.TrimSpace(r.FormValue("assignment_id"))
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file field is required")
		return
	}
	defer file.Close()

	if header.Size > h.maxUploadSize {
		writeError(w, http.StatusRequestEntityTooLarge, "archive exceeds the maximum allowed size")
		return
	}

	content, err := io.ReadAll(io.LimitReader(file, h.maxUploadSize+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read uploaded file")
		return
	}
	if int64(len(content)) > h.maxUploadSize {
		writeError(w, http.StatusRequestEntityTooLarge, "archive exceeds the maximum allowed size")
		return
	}

	result, artifactID, err := h.service.Submit(
		r.Context(), studentID, assignmentID, header.Filename, content,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidRequest):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrStoreUnavailable):
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error": err.Error(),
			})
		case errors.Is(err, service.ErrAnalysisUnavailable):
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error":       err.Error(),
				"artifact_id": artifactID,
			})
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// Handles the retrieval of a submission by its ID
func (h *SubmissionHandler) GetSubmission(w http.ResponseWriter, r *http.Request) {
	submission, err := h.service.GetSubmission(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, service.ErrSubmissionNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, submission)
}

// Handles the retrieval of a build report by submission ID
func (h *SubmissionHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, service.ErrReportNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// Writes an error response with the given status code and message
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// Writes a JSON response with the given status code and value
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

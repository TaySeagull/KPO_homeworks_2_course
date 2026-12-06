package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"vyshbuild/file-storing-service/internal/domain"
	"vyshbuild/file-storing-service/internal/service"
)

// Struct for HTTP requests of artifacts
type ArtifactHandler struct {
	service *service.ArtifactService
}

// Creates a new artifact handler
func NewArtifactHandler(artifactService *service.ArtifactService) *ArtifactHandler {
	return &ArtifactHandler{
		service: artifactService,
	}
}

// Uploads artifact requests
func (h *ArtifactHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, service.MaxArtifactSize+(1<<20))

	if err := r.ParseMultipartForm(service.MaxArtifactSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form or file is too large")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".zip") {
		writeError(w, http.StatusBadRequest, "only ZIP files are supported")
		return
	}

	artifact, err := h.service.Upload(
		r.Context(),
		header.Filename,
		header.Size,
		file,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, artifact)
}

// Gets artifact metadata requests
func (h *ArtifactHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "artifact ID is required")
		return
	}

	artifact, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, artifact)
}

// Downloads artifact content requests
func (h *ArtifactHandler) Download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "artifact ID is required")
		return
	}

	artifact, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	reader, err := h.service.Open(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set(
		"Content-Disposition",
		"attachment; filename=\""+strings.ReplaceAll(artifact.Filename, "\"", "")+"\"",
	)

	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, reader); err != nil {
		// The response may already have been partially sent
		return
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// Writes a JSON response
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

// Writes a JSON error response
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{
		Error: message,
	})
}

// Writes a JSON service error response
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrArtifactNotFound):
		writeError(w, http.StatusNotFound, "artifact not found")

	case errors.Is(err, domain.ErrInvalidArtifact):
		writeError(w, http.StatusBadRequest, "invalid artifact")

	case errors.Is(err, domain.ErrFileTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "file is too large")

	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

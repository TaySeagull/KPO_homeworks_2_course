package handler

import "net/http"

// Creates a new router with the given submission handler
func NewRouter(handler *SubmissionHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", handler.Submit)
	mux.HandleFunc("GET /submissions/{id}", handler.GetSubmission)
	mux.HandleFunc("GET /submissions/{id}/report", handler.GetReport)
	return mux
}

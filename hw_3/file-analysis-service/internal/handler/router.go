package handler

import "net/http"

// Creates a new router with the given submission handler
func NewRouter(submissionHandler *SubmissionHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /submissions", submissionHandler.Create)
	mux.HandleFunc("GET /submissions/{id}", submissionHandler.Get)
	mux.HandleFunc("GET /submissions/{id}/report", submissionHandler.GetReport)

	return mux
}

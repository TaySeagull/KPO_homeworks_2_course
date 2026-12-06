package handler

import "net/http"

// Creates an HTTP router for artifact endpoints
func NewRouter(artifactHandler *ArtifactHandler) http.Handler {
	mux := http.NewServeMux() // router for handling HTTP requests

	mux.HandleFunc("POST /artifacts", artifactHandler.Upload)
	mux.HandleFunc("GET /artifacts/{id}", artifactHandler.GetByID)
	mux.HandleFunc("GET /artifacts/{id}/content", artifactHandler.Download)

	return mux
}

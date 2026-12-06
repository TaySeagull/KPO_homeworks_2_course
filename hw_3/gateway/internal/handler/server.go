package handler

import (
	"context"
	"net/http"
	"time"
)

// Constants for the server configuration
const (
	ReadTimeout  = 10 * time.Second
	WriteTimeout = 45 * time.Second
	IdleTimeout  = 60 * time.Second
)

// Creates a new HTTP server with the given port and router
func NewServer(port string, router http.Handler) *http.Server {
	return &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
		IdleTimeout:  IdleTimeout,
	}
}

// Shuts down the server
func ShutdownServer(ctx context.Context, server *http.Server) error {
	return server.Shutdown(ctx)
}

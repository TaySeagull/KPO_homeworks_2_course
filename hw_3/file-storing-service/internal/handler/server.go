package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Constants for server configuration
const (
	DefaultServerPort = "6767"
	ReadTimeout       = 10 * time.Second
	WriteTimeout      = 60 * time.Second
	IdleTimeout       = 60 * time.Second
)

// Creates a configured HTTP server
func NewServer(port string, router http.Handler) *http.Server {
	if port == "" {
		port = DefaultServerPort
	}

	return &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
		IdleTimeout:  IdleTimeout,
	}
}

// Starts the server
func StartServer(server *http.Server) error {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}

// Shuts down the server
func ShutdownServer(ctx context.Context, server *http.Server) error {
	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	return nil
}

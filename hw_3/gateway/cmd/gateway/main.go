package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vyshbuild/gateway/internal/client"
	"vyshbuild/gateway/internal/config"
	"vyshbuild/gateway/internal/handler"
	"vyshbuild/gateway/internal/service"
)

// Main function to start the API Gateway
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	storeClient := client.NewFileStoringClient(cfg.FileStoringURL, cfg.StoreTimeout)
	analysisClient := client.NewFileAnalysisClient(cfg.FileAnalysisURL, cfg.AnalysisTimeout)

	submissionService := service.NewSubmissionService(storeClient, analysisClient)
	submissionHandler := handler.NewSubmissionHandler(submissionService, cfg.MaxUploadSize)
	router := handler.NewRouter(submissionHandler)
	server := handler.NewServer(cfg.ServerPort, router)

	// Set up a context to listen for OS signals for shutdown
	shutdownContext, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API Gateway is listening on port %s", cfg.ServerPort)
		serverErrors <- server.ListenAndServe()
	}()

	// Wait for a server error or a shutdown signal
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	case <-shutdownContext.Done():
		log.Println("Shutting down API Gateway")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := handler.ShutdownServer(ctx, server); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}

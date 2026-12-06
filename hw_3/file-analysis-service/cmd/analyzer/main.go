package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vyshbuild/file-analysis-service/internal/analyzer"
	"vyshbuild/file-analysis-service/internal/client"
	"vyshbuild/file-analysis-service/internal/config"
	"vyshbuild/file-analysis-service/internal/handler"
	"vyshbuild/file-analysis-service/internal/repository/sqlite"
	"vyshbuild/file-analysis-service/internal/service"
)

// Entry point of the file analysis service
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// Runs the file analysis service
func run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Ensure the storage directory exists
	if err := os.MkdirAll("storage", 0755); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}

	initCtx, cancelInit := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelInit()

	// Open the SQLite database
	db, err := sqlite.OpenDatabase(initCtx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// Initialize the repository, client, analyzer, and service
	submissionRepository := sqlite.NewSubmissionRepository(db)
	fileClient := client.NewFileStoringClient(cfg.FileStoringURL, cfg.RequestTimeout)
	zipAnalyzer := analyzer.NewZIPAnalyzer()
	submissionService := service.NewSubmissionService(
		submissionRepository,
		fileClient,
		zipAnalyzer,
	)

	// Initialize the HTTP server and router
	submissionHandler := handler.NewSubmissionHandler(submissionService)
	router := handler.NewRouter(submissionHandler)
	server := handler.NewServer(cfg.ServerPort, router)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- handler.StartServer(server)
	}()

	log.Printf("File Analysis Service is listening on port %s", cfg.ServerPort)

	// Wait for server errors or termination signals
	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		log.Println("Shutting down File Analysis Service")

		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()

		if err := handler.ShutdownServer(shutdownCtx, server); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		if err := <-serverErrors; err != nil {
			return err
		}

		log.Println("File Analysis Service stopped")
		return nil
	}
}

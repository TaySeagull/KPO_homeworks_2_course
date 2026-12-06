package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vyshbuild/file-storing-service/internal/config"
	"vyshbuild/file-storing-service/internal/handler"
	"vyshbuild/file-storing-service/internal/repository/sqlite"
	"vyshbuild/file-storing-service/internal/service"
	minioStorage "vyshbuild/file-storing-service/internal/storage/minio"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load application configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Create directory for SQLite database
	if err := os.MkdirAll("storage", 0755); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}

	// Initialize database and MinIO
	initCtx, cancelInit := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelInit()

	db, err := sqlite.OpenDatabase(initCtx, "storage/artifacts.db")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	fileStorage, err := minioStorage.NewStorage(
		initCtx,
		cfg.MinIOEndpoint,
		cfg.MinIOAccessKey,
		cfg.MinIOSecretKey,
		cfg.MinIOBucket,
		cfg.MinIOUseSSL,
	)
	if err != nil {
		return fmt.Errorf("initialize MinIO storage: %w", err)
	}

	// Initialize application components
	artifactRepository := sqlite.NewArtifactRepository(db)
	artifactService := service.NewArtifactService(artifactRepository, fileStorage)

	// Initialize HTTP handlers and router
	artifactHandler := handler.NewArtifactHandler(artifactService)
	router := handler.NewRouter(artifactHandler)

	// Create HTTP server
	server := handler.NewServer(cfg.ServerPort, router)

	// Handle OS termination signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server
	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- handler.StartServer(server)
	}()

	log.Printf("File Storing Service is listening on port %s", cfg.ServerPort)

	select {
	case err := <-serverErrors:
		return err

	case <-ctx.Done():
		log.Println("Shutting down File Storing Service")

		shutdownCtx, cancelShutdown := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancelShutdown()

		if err := handler.ShutdownServer(shutdownCtx, server); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}

		if err := <-serverErrors; err != nil {
			return err
		}

		log.Println("File Storing Service stopped")
		return nil
	}
}

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	hPkg "vyshmarket/internal/payments/handler"
	worker "vyshmarket/internal/payments/messaging"
	repo "vyshmarket/internal/payments/repository/postgres"
	svcPkg "vyshmarket/internal/payments/service"
	"vyshmarket/internal/platform/event"
	kafka "vyshmarket/internal/platform/kafka"
	pg "vyshmarket/internal/platform/postgres"
)

// Envoke
func env(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	db, err := pg.Open(ctx, env("PAYMENTS_DATABASE_URL", "postgres://payments:payments@localhost:5432/payments?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	repos := repo.New(db)
	pub := kafka.NewPublisher(strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","))

	defer pub.Close()

	service := svcPkg.New(repos)
	handler := hPkg.New(service)
	mux := http.NewServeMux()

	handler.Register(mux)

	go worker.New(repos, pub).Run(ctx)
	consumer := kafka.NewConsumer(strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","), "orders.created", "payments-service")

	defer consumer.Close()

	go func() {
		err := consumer.Run(ctx, func(context context.Context, message event.Message) error {
			return service.ProcessOrder(context, message)
		})
		if err != nil && ctx.Err() == nil {
			log.Printf("order consumer: %v", err)
		}
	}()

	server := &http.Server{Addr: ":" + env("PAYMENTS_PORT", "8082"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(c)
	}()

	log.Printf("payments service listening on %s", server.Addr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

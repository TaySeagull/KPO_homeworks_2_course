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
	"vyshmarket/internal/orders/handler"
	worker "vyshmarket/internal/orders/messaging"
	repo "vyshmarket/internal/orders/repository/postgres"
	"vyshmarket/internal/orders/service"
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

	db, err := pg.Open(ctx, env("ORDERS_DATABASE_URL", "postgres://orders:orders@localhost:5432/orders?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	repos := repo.New(db)
	pub := kafka.NewPublisher(strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","))

	defer pub.Close()

	service := service.New(repos)
	handler := handler.New(service)
	mux := http.NewServeMux()

	handler.Register(mux)

	go worker.New(repos, pub).Run(ctx)
	consumer := kafka.NewConsumer(strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","), "payments.result", "orders-service")

	defer consumer.Close()

	go func() {
		err := consumer.Run(ctx, func(context context.Context, message event.Message) error {
			return service.PaymentResult(context, message)
		})
		if err != nil && ctx.Err() == nil {
			log.Printf("payment consumer: %v", err)
		}
	}()

	server := &http.Server{Addr: ":" + env("ORDERS_PORT", "8081"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(c)
	}()

	log.Printf("orders service listening on %s", server.Addr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

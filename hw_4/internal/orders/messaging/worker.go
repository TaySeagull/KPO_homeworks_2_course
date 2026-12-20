package messaging

import (
	"context"
	"log"
	"time"
	"vyshmarket/internal/orders/ports"
	"vyshmarket/internal/platform/event"
)

// Structure for background process
type Worker struct {
	repo ports.Repository
	pub  ports.Publisher
}

// Create worker
func New(repos ports.Repository, port ports.Publisher) *Worker { return &Worker{repos, port} }

// Run the background process
func (worker *Worker) Run(ctx context.Context) {
	time := time.NewTicker(time.Second)
	defer time.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.C:
			items, err := worker.repo.ClaimOutbox(ctx, 100)
			if err != nil {
				log.Printf("orders outbox: %v", err)
				continue
			}
			for _, val := range items {
				if err = worker.pub.Publish(ctx, "orders.created", val); err == nil {
					err = worker.repo.MarkOutboxPublished(ctx, val.ID)
				}
				if err != nil {
					log.Printf("publish order event: %v", err)
				}
			}
		}
	}
}

var _ event.Message

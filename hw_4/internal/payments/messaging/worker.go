package messaging

import (
	"context"
	"log"
	"time"
	"vyshmarket/internal/payments/ports"
)

type Worker struct {
	repo ports.Repository
	pub  ports.Publisher
}

// Create a new worker
func New(repos ports.Repository, publisher ports.Publisher) *Worker { return &Worker{repos, publisher} }

// Run the backgrounf process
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
				log.Printf("payments outbox: %v", err)
				continue
			}
			for _, v := range items {
				if err = worker.pub.Publish(ctx, "payments.result", v); err == nil {
					err = worker.repo.MarkOutboxPublished(ctx, v.ID)
				}
				if err != nil {
					log.Printf("publish payment result: %v", err)
				}
			}
		}
	}
}

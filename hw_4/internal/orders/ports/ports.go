package ports

import (
	"context"
	"vyshmarket/internal/orders/domain"
	"vyshmarket/internal/platform/event"
)

// Repository defines the interface for order
type Repository interface {
	CreateWithOutbox(context.Context, domain.Order, event.Message) error
	ListByUser(context.Context, string) ([]domain.Order, error)
	Get(context.Context, string, string) (domain.Order, error)
	ApplyPaymentResult(context.Context, event.Message, []byte) error
	ClaimOutbox(context.Context, int) ([]event.Message, error)
	MarkOutboxPublished(context.Context, string) error
}

// Publisher defines the interface for publishing
type Publisher interface {
	Publish(context.Context, string, event.Message) error
}

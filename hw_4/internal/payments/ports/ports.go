package ports

import (
	"context"
	"vyshmarket/internal/payments/domain"
	"vyshmarket/internal/platform/event"
)

// Repository defines the interface for payment
type Repository interface {
	CreateAccount(context.Context, string) (domain.Account, error)
	TopUp(context.Context, string, string, int64) (domain.Account, error)
	GetAccount(context.Context, string, string) (domain.Account, error)
	ProcessOrder(context.Context, event.Message) error
	ClaimOutbox(context.Context, int) ([]event.Message, error)
	MarkOutboxPublished(context.Context, string) error
}

// Publisher defines the interface for publishing
type Publisher interface {
	Publish(context.Context, string, event.Message) error
}

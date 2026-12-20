package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"
	"vyshmarket/internal/orders/domain"
	"vyshmarket/internal/orders/ports"
	"vyshmarket/internal/platform/event"
)

// Structure for the service layer
type Service struct {
	repo ports.Repository
}

// Creates a new service
func New(repo ports.Repository) *Service {
	return &Service{repo: repo}
}

// Generates a unique ID
func id() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }

// Creates a new order
func (service *Service) Create(ctx context.Context, user, account string, amount int64) (domain.Order, error) {
	if err := domain.Validate(user, account, amount); err != nil {
		return domain.Order{}, err
	}

	now := time.Now().UTC()
	order := domain.Order{ID: id(), UserID: user, AccountID: account, Amount: amount, Status: domain.Pending, CreatedAt: now}
	event := event.Message{ID: id(), Type: "order.created", OrderID: order.ID, UserID: user, AccountID: account, Amount: amount, CreatedAt: now}

	if err := service.repo.CreateWithOutbox(ctx, order, event); err != nil {
		return domain.Order{}, err
	}

	return order, nil
}

// Lists orders for a specific user
func (service *Service) List(ctx context.Context, user string) ([]domain.Order, error) {
	return service.repo.ListByUser(ctx, user)
}

// Gets a specific order for a user
func (service *Service) Get(ctx context.Context, id, user string) (domain.Order, error) {
	return service.repo.Get(ctx, id, user)
}

// Applies the payment result to an order and saves the receipt if successful
func (service *Service) PaymentResult(ctx context.Context, event event.Message) error {
	var receipt []byte

	if event.Status == "SUCCEEDED" {
		var err error
		receipt, err = json.Marshal(map[string]any{
			"order_id": event.OrderID,
			"user_id":  event.UserID,
			"amount":   event.Amount,
			"status":   "PAID",
		})
		if err != nil {
			return err
		}
	}

	return service.repo.ApplyPaymentResult(ctx, event, receipt)
}

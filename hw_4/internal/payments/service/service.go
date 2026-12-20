package service

import (
	"context"
	"vyshmarket/internal/payments/domain"
	"vyshmarket/internal/payments/ports"
	"vyshmarket/internal/platform/event"
)

type Service struct{ repos ports.Repository }

// Creates a new service
func New(repos ports.Repository) *Service { return &Service{repos: repos} }

// Creates an account
func (service *Service) CreateAccount(ctx context.Context, user string) (domain.Account, error) {
	if user == "" {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	return service.repos.CreateAccount(ctx, user)
}

// Update the amount of money of the account
func (service *Service) TopUp(ctx context.Context, account, user string, amount int64) (domain.Account, error) {
	if err := domain.ValidateAmount(amount); err != nil {
		return domain.Account{}, err
	}
	return service.repos.TopUp(ctx, account, user, amount)
}

// Gets the balance of the account
func (service *Service) Balance(ctx context.Context, account, user string) (domain.Account, error) {
	return service.repos.GetAccount(ctx, account, user)
}

// Processes the order
func (service *Service) ProcessOrder(ctx context.Context, event event.Message) error {
	return service.repos.ProcessOrder(ctx, event)
}

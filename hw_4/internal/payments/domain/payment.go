package domain

import (
	"errors"
	"time"
)

// Constants for errors
var (
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotFound   = errors.New("account not found")
)

// Structure for user's account
type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

// Constants for payment statuses
type PaymentStatus string

const (
	Succeeded PaymentStatus = "SUCCEEDED"
	Declined  PaymentStatus = "FAILED"
)

// Structure for payment
type Payment struct {
	ID        string        `json:"id"`
	OrderID   string        `json:"order_id"`
	AccountID string        `json:"account_id"`
	Amount    int64         `json:"amount"`
	Status    PaymentStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}

// Validation of money amount
func ValidateAmount(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

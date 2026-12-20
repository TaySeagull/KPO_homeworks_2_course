package domain

import (
	"encoding/json"
	"errors"
	"time"
)

// Constants for order status
type Status string

const (
	Pending Status = "PENDING"
	Paid    Status = "PAID"
	Failed  Status = "FAILED"
)

// Errors for order validation and retrieval
var (
	ErrInvalidOrder = errors.New("invalid order")
	ErrNotFound     = errors.New("order not found")
)

// Structure for order
type Order struct {
	ID        string          `json:"id"`
	UserID    string          `json:"user_id"`
	AccountID string          `json:"account_id"`
	Amount    int64           `json:"amount"`
	Status    Status          `json:"status"`
	Receipt   json.RawMessage `json:"receipt,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// Order validation
func Validate(userID, accountID string, amount int64) error {
	if userID == "" || accountID == "" || amount <= 0 {
		return ErrInvalidOrder
	}
	return nil
}

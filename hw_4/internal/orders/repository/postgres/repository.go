package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"vyshmarket/internal/orders/domain"
	"vyshmarket/internal/platform/event"
)

// Repository provides access to orders stored in PostgreSQL
type Repository struct{ db *sql.DB }

// Creates a new repository
func New(db *sql.DB) *Repository { return &Repository{db: db} }

// Saves an order and its event in a single transaction
func (repos *Repository) CreateWithOutbox(ctx context.Context, order domain.Order, event event.Message) error {
	tx, err := repos.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `INSERT INTO orders(id,user_id,account_id,amount,status,created_at) VALUES($1,$2,$3,$4,$5,$6)`, order.ID, order.UserID, order.AccountID, order.Amount, order.Status, order.CreatedAt)
	if err != nil {
		return err
	}

	b, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO outbox(id,topic,payload,created_at) VALUES($1,'orders.created',$2,$3)`, event.ID, b, event.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Get the customer's list
func (repos *Repository) ListByUser(ctx context.Context, user string) ([]domain.Order, error) {
	rows, err := repos.db.QueryContext(ctx, `SELECT id,user_id,account_id,amount,status,COALESCE(receipt::text,''),created_at FROM orders WHERE user_id=$1 ORDER BY created_at DESC`, user)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	result := []domain.Order{}

	for rows.Next() {
		var order domain.Order
		var receipt string

		if err = rows.Scan(&order.ID, &order.UserID, &order.AccountID, &order.Amount, &order.Status, &receipt, &order.CreatedAt); err != nil {
			return nil, err
		}

		if receipt != "" {
			order.Receipt = json.RawMessage(receipt)
		}

		result = append(result, order)
	}
	return result, rows.Err()
}

// Gets the customer's order
func (repos *Repository) Get(ctx context.Context, id, user string) (domain.Order, error) {
	var order domain.Order
	var receipt string

	err := repos.db.QueryRowContext(ctx, `SELECT id,user_id,account_id,amount,status,COALESCE(receipt::text,''),created_at FROM orders WHERE id=$1 AND user_id=$2`, id, user).Scan(&order.ID, &order.UserID, &order.AccountID, &order.Amount, &order.Status, &receipt, &order.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, domain.ErrNotFound
	}
	if err != nil {
		return order, err
	}

	if receipt != "" {
		order.Receipt = json.RawMessage(receipt)
	}

	return order, nil
}

// Updates the order status based on the payment result
func (repos *Repository) ApplyPaymentResult(ctx context.Context, event event.Message, receipt []byte) error {
	tx, err := repos.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if event.Status == "SUCCEEDED" {
		_, err = tx.ExecContext(ctx, `UPDATE orders SET status='PAID', receipt=$2::jsonb WHERE id=$1 AND status='PENDING'`, event.OrderID, string(receipt))
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE orders SET status='FAILED' WHERE id=$1 AND status='PENDING'`, event.OrderID)
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Gets the unpublished events from the outbox
func (repos *Repository) ClaimOutbox(ctx context.Context, limit int) ([]event.Message, error) {
	tx, err := repos.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,payload FROM outbox WHERE published_at IS NULL ORDER BY created_at LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return nil, err
	}

	type item struct {
		id string
		b  []byte
	}

	items := []item{}

	for rows.Next() {
		var elem item
		if err = rows.Scan(&elem.id, &elem.b); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, elem)
	}

	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	out := make([]event.Message, 0, len(items))

	for _, elem := range items {
		var event event.Message
		if err = json.Unmarshal(elem.b, &event); err != nil {
			return nil, err
		}
		out = append(out, event)
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// Marks an outbox event as published one
func (repos *Repository) MarkOutboxPublished(ctx context.Context, id string) error {
	_, err := repos.db.ExecContext(ctx, `UPDATE outbox SET published_at=NOW() WHERE id=$1`, id)
	return err
}

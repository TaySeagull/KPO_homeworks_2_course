package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"vyshmarket/internal/payments/domain"
	"vyshmarket/internal/platform/event"
)

type Repository struct{ db *sql.DB }

// Creates a new repository
func New(db *sql.DB) *Repository { return &Repository{db: db} }

// Creates an account
func (repos *Repository) CreateAccount(ctx context.Context, user string) (domain.Account, error) {
	var acc domain.Account
	err := repos.db.QueryRowContext(ctx, `INSERT INTO accounts(id,user_id,balance,created_at) VALUES(gen_random_uuid()::text,$1,0,NOW()) ON CONFLICT(user_id) DO UPDATE SET user_id=EXCLUDED.user_id RETURNING id,user_id,balance,created_at`, user).Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.CreatedAt)
	return acc, err
}

// Updates the account's amount
func (repos *Repository) TopUp(ctx context.Context, id, user string, amount int64) (domain.Account, error) {
	var acc domain.Account
	err := repos.db.QueryRowContext(ctx, `UPDATE accounts SET balance=balance+$3 WHERE id=$1 AND user_id=$2 RETURNING id,user_id,balance,created_at`, id, user, amount).Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return acc, domain.ErrAccountNotFound
	}
	return acc, err
}

// Gets the ccount
func (repos *Repository) GetAccount(ctx context.Context, id, user string) (domain.Account, error) {
	var acc domain.Account
	err := repos.db.QueryRowContext(ctx, `SELECT id,user_id,balance,created_at FROM accounts WHERE id=$1 AND user_id=$2`, id, user).Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return acc, domain.ErrAccountNotFound
	}
	return acc, err
}

// Process of the order
func (repos *Repository) ProcessOrder(ctx context.Context, ev event.Message) error {
	tx, err := repos.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO inbox(message_id,processed_at) VALUES($1,NOW()) ON CONFLICT DO NOTHING`, ev.ID)
	if err != nil {
		return err
	}

	num, _ := res.RowsAffected()
	if num == 0 {
		return tx.Commit()
	}

	var existing string
	err = tx.QueryRowContext(ctx, `SELECT id FROM payments WHERE order_id=$1`, ev.OrderID).Scan(&existing)
	if err == nil {
		return tx.Commit()
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	var balance int64
	err = tx.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id=$1 AND user_id=$2 FOR UPDATE`, ev.AccountID, ev.UserID).Scan(&balance)

	status := "SUCCEEDED"
	if err != nil || balance < ev.Amount {
		status = "FAILED"
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance-$2 WHERE id=$1`, ev.AccountID, ev.Amount)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO payments(id,order_id,account_id,amount,status,created_at) VALUES(gen_random_uuid()::text,$1,$2,$3,$4,NOW())`, ev.OrderID, ev.AccountID, ev.Amount, status)
	if err != nil {
		return err
	}

	result := event.Message{ID: ev.ID + "-result", Type: "payment.result", OrderID: ev.OrderID, UserID: ev.UserID, AccountID: ev.AccountID, Amount: ev.Amount, Status: status}
	b, _ := json.Marshal(result)
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox(id,topic,payload,created_at) VALUES($1,'payments.result',$2,NOW())`, result.ID, b)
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

	var out []event.Message
	for rows.Next() {
		var id string
		var b []byte

		if err = rows.Scan(&id, &b); err != nil {
			rows.Close()
			return nil, err
		}

		var event event.Message
		if err = json.Unmarshal(b, &event); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, event)
	}
	rows.Close()

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// Marks an outbox event as published one
func (r *Repository) MarkOutboxPublished(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE outbox SET published_at=NOW() WHERE id=$1`, id)
	return err
}

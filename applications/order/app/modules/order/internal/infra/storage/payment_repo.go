package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/database"
)

type PaymentRepo struct {
	db *database.DB
}

var _ domain.PaymentRepo = (*PaymentRepo)(nil)

func NewPaymentRepo(db *database.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (s *PaymentRepo) Create(ctx context.Context, p domain.Payment) error {
	_, err := s.db.From(ctx).Exec(ctx, `
		INSERT INTO orders.payments (order_id, provider, provider_ref, status, amount_minor, currency,
			checkout_url, created_at, updated_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9)`,
		p.OrderID, p.Provider, p.ProviderRef, p.Status, p.AmountMinor, p.Currency, p.CheckoutURL, p.CreatedAt, p.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}

func (s *PaymentRepo) FindPending(ctx context.Context, orderID int64, now time.Time) (domain.Payment, error) {
	return s.findOne(ctx, `WHERE order_id = $1 AND status = 'pending' AND expires_at > $2 ORDER BY id DESC LIMIT 1`, orderID, now)
}

func (s *PaymentRepo) FindByRef(ctx context.Context, provider, ref string) (domain.Payment, error) {
	return s.findOne(ctx, `WHERE provider = $1 AND provider_ref = $2`, provider, ref)
}

func (s *PaymentRepo) findOne(ctx context.Context, where string, args ...any) (domain.Payment, error) {
	var p domain.Payment
	err := s.db.From(ctx).QueryRow(ctx, `
		SELECT id, order_id, provider, provider_ref, status, amount_minor, currency, checkout_url, created_at, expires_at
		FROM orders.payments `+where, args...,
	).Scan(&p.ID, &p.OrderID, &p.Provider, &p.ProviderRef, &p.Status, &p.AmountMinor, &p.Currency, &p.CheckoutURL, &p.CreatedAt, &p.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Payment{}, domain.ErrPaymentNotFound
	}
	if err != nil {
		return domain.Payment{}, fmt.Errorf("find payment: %w", err)
	}
	return p, nil
}

func (s *PaymentRepo) SetStatus(ctx context.Context, id int64, status domain.PaymentStatus, now time.Time) error {
	_, err := s.db.From(ctx).Exec(ctx, `
		UPDATE orders.payments SET status = $2, updated_at = $3 WHERE id = $1`, id, status, now)
	if err != nil {
		return fmt.Errorf("set payment status: %w", err)
	}
	return nil
}

func (s *PaymentRepo) RecordEvent(ctx context.Context, provider string, e domain.PaymentEvent, now time.Time) (bool, error) {
	tag, err := s.db.From(ctx).Exec(ctx, `
		INSERT INTO orders.provider_events (provider, event_id, event_type, received_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, provider, e.ID, e.Type, now)
	if err != nil {
		return false, fmt.Errorf("record provider event: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

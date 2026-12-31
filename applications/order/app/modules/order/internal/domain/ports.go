package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrOrderNotFound          = errors.New("order not found")
	ErrIdempotencyKeyNotFound = errors.New("idempotency key not found")
	ErrIdempotencyKeyTaken    = errors.New("idempotency key is already taken")
)

type IdempotencyKey struct {
	Key         string
	RequestHash string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

type OrderRepo interface {
	// Create stores the order together with its idempotency key and returns it with
	// ID and Number set. ErrIdempotencyKeyTaken means nothing was stored.
	Create(ctx context.Context, order Order, key IdempotencyKey) (Order, error)
	// FindByIdempotencyKey also returns the hash of the request that created the order.
	// It returns ErrIdempotencyKeyNotFound for unknown and expired keys.
	FindByIdempotencyKey(ctx context.Context, key string, now time.Time) (Order, string, error)
	// FindByPublicToken returns ErrOrderNotFound for unknown tokens.
	FindByPublicToken(ctx context.Context, token string) (Order, error)
	// LockByPublicToken and LockByID hold the order until the end of the transaction.
	LockByPublicToken(ctx context.Context, token string) (Order, error)
	LockByID(ctx context.Context, id int64) (Order, error)
	SetStatus(ctx context.Context, order Order, status Status, reason string, now time.Time) error
	SetExpiresAt(ctx context.Context, id int64, expiresAt, now time.Time) error
	// CancelExpired cancels at most limit unpaid orders past their deadline
	// and returns how many were cancelled. Concurrent calls take different orders.
	// Orders with a pending payment are skipped: the customer may have paid already.
	CancelExpired(ctx context.Context, now time.Time, limit int) (int, error)
}

type Variant struct {
	ID           int64
	ProductID    int64
	ProductTitle string
	Title        string
	SKU          string
	PriceMinor   int64
	Currency     string
}

type VariantSource interface {
	// ListByIDs omits unknown variants.
	ListByIDs(ctx context.Context, ids []int64) ([]Variant, error)
}

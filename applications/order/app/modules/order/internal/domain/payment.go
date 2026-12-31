package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrPaymentNotFound  = errors.New("payment not found")
	ErrInvalidSignature = errors.New("invalid webhook signature")
)

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentExpired   PaymentStatus = "expired"
)

type Payment struct {
	ID          int64
	OrderID     int64
	Provider    string
	ProviderRef string
	Status      PaymentStatus
	AmountMinor int64
	Currency    string
	CheckoutURL string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

type PaymentSession struct {
	Ref string
	URL string
}

type PaymentEventKind int

const (
	PaymentEventIgnored PaymentEventKind = iota
	PaymentEventSucceeded
	PaymentEventExpired
)

type PaymentEvent struct {
	ID          string
	Type        string
	Kind        PaymentEventKind
	PaymentRef  string
	AmountMinor int64
	Currency    string
}

type PaymentProvider interface {
	Name() string
	// CreateSession opens a hosted payment page that stops accepting money at expiresAt.
	CreateSession(ctx context.Context, order Order, expiresAt time.Time) (PaymentSession, error)
	// ParseEvent returns ErrInvalidSignature unless the payload was signed by the provider.
	ParseEvent(payload []byte, signature string) (PaymentEvent, error)
}

type PaymentRepo interface {
	Create(ctx context.Context, payment Payment) error
	// FindPending returns the payment of the order that can still be paid, or ErrPaymentNotFound.
	FindPending(ctx context.Context, orderID int64, now time.Time) (Payment, error)
	FindByRef(ctx context.Context, provider, ref string) (Payment, error)
	SetStatus(ctx context.Context, id int64, status PaymentStatus, now time.Time) error
	// RecordEvent returns false when the event was already recorded.
	RecordEvent(ctx context.Context, provider string, event PaymentEvent, now time.Time) (bool, error)
}

type Transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

package domain

import (
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"context"
)

type OrderSource interface {
	// Create is safe to repeat with the same idempotency key.
	Create(ctx context.Context, idempotencyKey string, cmd contract.PlaceOrder) (contract.OrderView, error)
	// StartPayment returns the address of the payment page. Repeated calls return the
	// same page while it is open.
	StartPayment(ctx context.Context, publicToken string) (contract.PaymentStartView, error)
	Get(ctx context.Context, publicToken string) (contract.OrderView, error)
}

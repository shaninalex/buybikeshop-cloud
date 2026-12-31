package contract

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"context"
)

type OrderLine struct {
	VariantID int64
	Quantity  int
}

type Customer struct {
	Email    string
	FullName string
	Phone    string
}

type Address struct {
	Country  string // ISO 3166-1 alpha-2
	City     string
	Postcode string
	Line1    string
	Line2    string
}

type CreateOrder struct {
	bus.Returns[CreateOrderResult]

	IdempotencyKey  string
	Lines           []OrderLine
	Customer        Customer
	ShippingAddress Address
}

type CreateOrderResult struct {
	Order   OrderView
	Created bool // false - the order was created earlier with the same idempotency key
}

type CancelExpiredOrders struct {
	bus.Returns[int] // number of cancelled orders
}

func ExecCancelExpiredOrders(ctx context.Context, a *appcore.App) (int, error) {
	return bus.Execute(ctx, a.Commands, CancelExpiredOrders{})
}

type ReconcilePayments struct {
	bus.Returns[int] // number of payments whose webhook was missed
}

func ExecReconcilePayments(ctx context.Context, a *appcore.App) (int, error) {
	return bus.Execute(ctx, a.Commands, ReconcilePayments{})
}

func ExecCreateOrder(ctx context.Context, a *appcore.App, cmd CreateOrder) (CreateOrderResult, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type StartPayment struct {
	bus.Returns[PaymentStartView]

	PublicToken string
}

func ExecStartPayment(ctx context.Context, a *appcore.App, cmd StartPayment) (PaymentStartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type HandlePaymentWebhook struct {
	bus.Returns[struct{}]

	Payload   []byte // raw body: the signature covers the exact bytes
	Signature string
}

func ExecHandlePaymentWebhook(ctx context.Context, a *appcore.App, cmd HandlePaymentWebhook) error {
	_, err := bus.Execute(ctx, a.Commands, cmd)
	return err
}

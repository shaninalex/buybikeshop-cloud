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

type PlaceOrder struct {
	bus.Returns[OrderView]

	CartID   string
	Lines    []OrderLine
	Customer Customer
	Address  Address
}

type StartPayment struct {
	bus.Returns[PaymentStartView]

	PublicToken string
}

func ExecStartPayment(ctx context.Context, a *appcore.App, cmd StartPayment) (PaymentStartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

func ExecPlaceOrder(ctx context.Context, a *appcore.App, cmd PlaceOrder) (OrderView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

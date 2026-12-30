package contract

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"context"
)

type AddToCart struct {
	bus.Returns[CartView]

	CartID   string // empty - a new cart is created, its id is in CartView
	ItemID   uint
	Quantity uint
}

func ExecAddToCart(ctx context.Context, a *appcore.App, cmd AddToCart) (CartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

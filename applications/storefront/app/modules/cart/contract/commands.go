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

type UpdateCartItem struct {
	bus.Returns[CartView]

	CartID   string
	ItemID   uint
	Quantity uint // replaces the current quantity; 0 removes the item
}

func ExecUpdateCartItem(ctx context.Context, a *appcore.App, cmd UpdateCartItem) (CartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type RemoveFromCart struct {
	bus.Returns[CartView]

	CartID string
	ItemID uint
}

func ExecRemoveFromCart(ctx context.Context, a *appcore.App, cmd RemoveFromCart) (CartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type ClearCart struct {
	bus.Returns[CartView]

	CartID string
}

func ExecClearCart(ctx context.Context, a *appcore.App, cmd ClearCart) (CartView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

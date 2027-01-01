package contract

import (
	"buybikeshop/pkg/appcore"
	"buybikeshop/pkg/appcore/bus"
	"context"
)

type GetCart struct {
	bus.Returns[CartView]

	CartID string
}

func AskGetCart(ctx context.Context, a *appcore.App, q GetCart) (CartView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

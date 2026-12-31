package contract

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"context"
)

type GetOrder struct {
	bus.Returns[OrderView]

	PublicToken string
}

func AskGetOrder(ctx context.Context, a *appcore.App, q GetOrder) (OrderView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

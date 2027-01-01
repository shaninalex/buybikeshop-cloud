package contract

import (
	"buybikeshop/pkg/appcore"
	"buybikeshop/pkg/appcore/bus"
	"context"
)

type GetOrder struct {
	bus.Returns[OrderView]

	PublicToken string
}

func AskGetOrder(ctx context.Context, a *appcore.App, q GetOrder) (OrderView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

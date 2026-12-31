package order

import (
	"buybikeshop/applications/storefront/app/modules/order/internal/datasource/orderapi"
	"buybikeshop/applications/storefront/app/modules/order/internal/handlers"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/httpclient"
	"errors"
)

type Deps struct {
	OrdersAPI *httpclient.Client
}

type Module struct {
	placeOrder   *handlers.PlaceOrder
	startPayment *handlers.StartPayment
	getOrder     *handlers.GetOrder
}

func New(d Deps) *Module {
	source := orderapi.New(d.OrdersAPI)

	return &Module{
		placeOrder:   handlers.NewPlaceOrder(source),
		startPayment: handlers.NewStartPayment(source),
		getOrder:     handlers.NewGetOrder(source),
	}
}

func (m *Module) Name() string { return "order" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.placeOrder.Handle),
		bus.RegisterCommand(a.Commands, m.startPayment.Handle),
		bus.RegisterQuery(a.Queries, m.getOrder.Handle),
	)
}

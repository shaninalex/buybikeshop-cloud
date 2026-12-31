package order

import (
	"buybikeshop/applications/order/app/modules/order/internal/handlers"
	"buybikeshop/applications/order/app/modules/order/internal/infra/catalogapi"
	"buybikeshop/applications/order/app/modules/order/internal/infra/storage"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/database"
	"buybikeshop/libs/go/httpclient"
	"errors"
	"log/slog"
	"time"
)

type Deps struct {
	DB         *database.DB
	Log        *slog.Logger
	Clock      clock.Clock
	CatalogAPI *httpclient.Client
	ExpiryTTL  time.Duration
}

type Module struct {
	createOrder         *handlers.CreateOrder
	getOrder            *handlers.GetOrder
	cancelExpiredOrders *handlers.CancelExpiredOrders
}

func New(d Deps) *Module {
	orders := storage.NewOrderRepo(d.DB)

	return &Module{
		createOrder: handlers.NewCreateOrder(
			orders,
			catalogapi.New(d.CatalogAPI),
			d.Clock, d.Log, d.ExpiryTTL,
		),
		getOrder:            handlers.NewGetOrder(orders),
		cancelExpiredOrders: handlers.NewCancelExpiredOrders(orders, d.Clock),
	}
}

func (m *Module) Name() string { return "order" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.createOrder.Handle),
		bus.RegisterCommand(a.Commands, m.cancelExpiredOrders.Handle),
		bus.RegisterQuery(a.Queries, m.getOrder.Handle),
	)
}

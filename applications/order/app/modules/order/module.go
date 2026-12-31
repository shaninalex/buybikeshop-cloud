package order

import (
	"buybikeshop/applications/order/app/modules/order/internal/handlers"
	"buybikeshop/applications/order/app/modules/order/internal/infra/catalogapi"
	"buybikeshop/applications/order/app/modules/order/internal/infra/storage"
	"buybikeshop/applications/order/app/modules/order/internal/infra/stripepay"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/database"
	"buybikeshop/libs/go/httpclient"
	"errors"
	"log/slog"
	"time"
)

type StripeConfig = stripepay.Config

type Deps struct {
	DB         *database.DB
	Log        *slog.Logger
	Clock      clock.Clock
	CatalogAPI *httpclient.Client
	ExpiryTTL  time.Duration
	Stripe     StripeConfig
}

type Module struct {
	createOrder         *handlers.CreateOrder
	startPayment        *handlers.StartPayment
	paymentWebhook      *handlers.HandlePaymentWebhook
	reconcilePayments   *handlers.ReconcilePayments
	getOrder            *handlers.GetOrder
	cancelExpiredOrders *handlers.CancelExpiredOrders
}

func New(d Deps) *Module {
	orders := storage.NewOrderRepo(d.DB)
	payments := storage.NewPaymentRepo(d.DB)
	provider := stripepay.New(d.Stripe)
	paymentEvents := handlers.NewPaymentEvents(orders, payments, provider, d.Clock, d.Log)

	return &Module{
		createOrder: handlers.NewCreateOrder(
			orders,
			catalogapi.New(d.CatalogAPI),
			d.Clock, d.Log, d.ExpiryTTL,
		),
		startPayment:        handlers.NewStartPayment(d.DB, orders, payments, provider, d.Clock, d.Log),
		paymentWebhook:      handlers.NewHandlePaymentWebhook(d.DB, payments, provider, paymentEvents, d.Clock, d.Log),
		reconcilePayments:   handlers.NewReconcilePayments(d.DB, payments, provider, paymentEvents, d.Clock, d.Log),
		getOrder:            handlers.NewGetOrder(orders),
		cancelExpiredOrders: handlers.NewCancelExpiredOrders(orders, d.Clock),
	}
}

func (m *Module) Name() string { return "order" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.createOrder.Handle),
		bus.RegisterCommand(a.Commands, m.startPayment.Handle),
		bus.RegisterCommand(a.Commands, m.paymentWebhook.Handle),
		bus.RegisterCommand(a.Commands, m.reconcilePayments.Handle),
		bus.RegisterCommand(a.Commands, m.cancelExpiredOrders.Handle),
		bus.RegisterQuery(a.Queries, m.getOrder.Handle),
	)
}

package handlers

import (
	"context"
	"errors"
	"log/slog"

	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/pkg/clock"
)

// PaymentEvents applies what the provider says about a payment, no matter whether
// it came from a webhook or from reconciliation.
type PaymentEvents struct {
	orders   domain.OrderRepo
	events   domain.OrderEvents
	payments domain.PaymentRepo
	provider domain.PaymentProvider
	clock    clock.Clock
	log      *slog.Logger
}

func NewPaymentEvents(
	orders domain.OrderRepo, events domain.OrderEvents, payments domain.PaymentRepo, provider domain.PaymentProvider,
	clk clock.Clock, log *slog.Logger,
) *PaymentEvents {
	return &PaymentEvents{orders: orders, events: events, payments: payments, provider: provider, clock: clk, log: log}
}

// Apply must run in a transaction. It reports whether the payment has changed.
// Problems a retry cannot fix are logged and are not returned as errors.
func (h *PaymentEvents) Apply(ctx context.Context, event domain.PaymentEvent) (bool, error) {
	log := h.log.With("event", event.ID, "event_type", event.Type, "payment_ref", event.PaymentRef)
	now := h.clock.Now()

	payment, err := h.payments.FindByRef(ctx, h.provider.Name(), event.PaymentRef)
	if errors.Is(err, domain.ErrPaymentNotFound) {
		log.WarnContext(ctx, "payment event for an unknown payment")
		return false, nil
	}
	if err != nil {
		return false, err
	}
	order, err := h.orders.LockByID(ctx, payment.OrderID)
	if err != nil {
		return false, err
	}
	log = log.With("order", order.Number)

	// A webhook and reconciliation may handle the same payment at once: read it
	// again now that the other one has finished.
	if payment, err = h.payments.FindByRef(ctx, h.provider.Name(), event.PaymentRef); err != nil {
		return false, err
	}
	if payment.Status == domain.PaymentSucceeded {
		return false, nil
	}

	if event.Kind == domain.PaymentEventExpired {
		return true, h.payments.SetStatus(ctx, payment.ID, domain.PaymentExpired, now)
	}

	if event.AmountMinor != payment.AmountMinor || event.Currency != payment.Currency {
		log.ErrorContext(ctx, "paid amount does not match the order, manual review needed",
			"paid", event.AmountMinor, "paid_currency", event.Currency, "expected", payment.AmountMinor)
		return true, h.payments.SetStatus(ctx, payment.ID, domain.PaymentMismatch, now)
	}
	if err := h.payments.SetStatus(ctx, payment.ID, domain.PaymentSucceeded, now); err != nil {
		return false, err
	}
	if order.Status != domain.StatusPendingPayment {
		log.ErrorContext(ctx, "payment received for an order that is not awaiting it, manual refund needed", "status", order.Status)
		return true, nil
	}
	if err := h.orders.SetStatus(ctx, order, domain.StatusPaid, domain.ReasonPaymentSucceeded, now); err != nil {
		return false, err
	}
	if err := h.events.Paid(ctx, order, now); err != nil {
		return false, err
	}
	log.InfoContext(ctx, "order paid")
	return true, nil
}

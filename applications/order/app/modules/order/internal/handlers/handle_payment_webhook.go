package handlers

import (
	"context"
	"errors"
	"log/slog"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/errs"
)

type HandlePaymentWebhook struct {
	tx       domain.Transactor
	orders   domain.OrderRepo
	payments domain.PaymentRepo
	provider domain.PaymentProvider
	clock    clock.Clock
	log      *slog.Logger
}

func NewHandlePaymentWebhook(
	tx domain.Transactor, orders domain.OrderRepo, payments domain.PaymentRepo, provider domain.PaymentProvider,
	clk clock.Clock, log *slog.Logger,
) *HandlePaymentWebhook {
	return &HandlePaymentWebhook{tx: tx, orders: orders, payments: payments, provider: provider, clock: clk, log: log}
}

// Handle returns an error only when the provider should deliver the event again.
// Problems a retry cannot fix are logged for manual handling.
func (h *HandlePaymentWebhook) Handle(ctx context.Context, cmd contract.HandlePaymentWebhook) (struct{}, error) {
	event, err := h.provider.ParseEvent(cmd.Payload, cmd.Signature)
	if errors.Is(err, domain.ErrInvalidSignature) {
		h.log.WarnContext(ctx, "payment webhook rejected", "error", err)
		return struct{}{}, errs.Validation("ORD09", "invalid webhook signature")
	}
	if err != nil {
		return struct{}{}, err
	}
	if event.Kind == domain.PaymentEventIgnored {
		return struct{}{}, nil
	}

	return struct{}{}, h.tx.InTx(ctx, func(ctx context.Context) error {
		isNew, err := h.payments.RecordEvent(ctx, h.provider.Name(), event, h.clock.Now())
		if err != nil || !isNew {
			return err
		}
		return h.apply(ctx, event)
	})
}

func (h *HandlePaymentWebhook) apply(ctx context.Context, event domain.PaymentEvent) error {
	log := h.log.With("event", event.ID, "event_type", event.Type, "payment_ref", event.PaymentRef)
	now := h.clock.Now()

	payment, err := h.payments.FindByRef(ctx, h.provider.Name(), event.PaymentRef)
	if errors.Is(err, domain.ErrPaymentNotFound) {
		log.WarnContext(ctx, "payment event for an unknown payment")
		return nil
	}
	if err != nil {
		return err
	}
	order, err := h.orders.LockByID(ctx, payment.OrderID)
	if err != nil {
		return err
	}
	log = log.With("order", order.Number)

	if event.Kind == domain.PaymentEventExpired {
		return h.payments.SetStatus(ctx, payment.ID, domain.PaymentExpired, now)
	}

	if event.AmountMinor != payment.AmountMinor || event.Currency != payment.Currency {
		log.ErrorContext(ctx, "paid amount does not match the order, manual review needed",
			"paid", event.AmountMinor, "paid_currency", event.Currency, "expected", payment.AmountMinor)
		return nil
	}
	if err := h.payments.SetStatus(ctx, payment.ID, domain.PaymentSucceeded, now); err != nil {
		return err
	}
	if order.Status != domain.StatusPendingPayment {
		log.ErrorContext(ctx, "payment received for an order that is not awaiting it, manual refund needed", "status", order.Status)
		return nil
	}
	if err := h.orders.SetStatus(ctx, order, domain.StatusPaid, domain.ReasonPaymentSucceeded, now); err != nil {
		return err
	}
	log.InfoContext(ctx, "order paid")
	return nil
}

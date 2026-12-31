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
	payments domain.PaymentRepo
	provider domain.PaymentProvider
	events   *PaymentEvents
	clock    clock.Clock
	log      *slog.Logger
}

func NewHandlePaymentWebhook(
	tx domain.Transactor, payments domain.PaymentRepo, provider domain.PaymentProvider, events *PaymentEvents,
	clk clock.Clock, log *slog.Logger,
) *HandlePaymentWebhook {
	return &HandlePaymentWebhook{tx: tx, payments: payments, provider: provider, events: events, clock: clk, log: log}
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
		_, err = h.events.Apply(ctx, event)
		return err
	})
}

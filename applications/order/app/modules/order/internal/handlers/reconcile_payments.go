package handlers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/clock"
)

const (
	reconcileBatchSize = 50
	// Webhooks normally arrive within seconds, so younger payments are left to them.
	reconcileMinAge = 10 * time.Minute
)

type ReconcilePayments struct {
	tx       domain.Transactor
	payments domain.PaymentRepo
	provider domain.PaymentProvider
	events   *PaymentEvents
	clock    clock.Clock
	log      *slog.Logger
}

func NewReconcilePayments(
	tx domain.Transactor, payments domain.PaymentRepo, provider domain.PaymentProvider, events *PaymentEvents,
	clk clock.Clock, log *slog.Logger,
) *ReconcilePayments {
	return &ReconcilePayments{tx: tx, payments: payments, provider: provider, events: events, clock: clk, log: log}
}

func (h *ReconcilePayments) Handle(ctx context.Context, _ contract.ReconcilePayments) (int, error) {
	var (
		createdBefore = h.clock.Now().Add(-reconcileMinAge)
		afterID       int64
		corrected     int
	)
	for {
		payments, err := h.payments.ListPending(ctx, h.provider.Name(), createdBefore, afterID, reconcileBatchSize)
		if err != nil {
			return corrected, err
		}
		for _, payment := range payments {
			afterID = payment.ID
			changed, err := h.reconcile(ctx, payment)
			if err != nil {
				return corrected, err
			}
			if changed {
				corrected++
			}
		}
		if len(payments) < reconcileBatchSize {
			return corrected, nil
		}
	}
}

func (h *ReconcilePayments) reconcile(ctx context.Context, payment domain.Payment) (changed bool, err error) {
	event, err := h.provider.GetEvent(ctx, payment.ProviderRef)
	if errors.Is(err, domain.ErrPaymentNotFound) {
		// Most likely the API key belongs to another account. The payment stays
		// pending, so its order is not cancelled by mistake.
		h.log.ErrorContext(ctx, "payment is unknown to the provider", "payment_ref", payment.ProviderRef)
		return false, nil
	}
	if err != nil || event.Kind == domain.PaymentEventIgnored {
		return false, err
	}
	err = h.tx.InTx(ctx, func(ctx context.Context) error {
		changed, err = h.events.Apply(ctx, event)
		return err
	})
	return changed, err
}

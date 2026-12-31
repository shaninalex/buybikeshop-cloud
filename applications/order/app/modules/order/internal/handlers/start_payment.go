package handlers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/errs"
)

// Stripe accepts 30 minutes to 24 hours; the margin covers clock skew and latency.
const (
	minSessionTTL = 31 * time.Minute
	maxSessionTTL = 24*time.Hour - time.Minute
)

type StartPayment struct {
	tx       domain.Transactor
	orders   domain.OrderRepo
	payments domain.PaymentRepo
	provider domain.PaymentProvider
	clock    clock.Clock
	log      *slog.Logger
}

func NewStartPayment(
	tx domain.Transactor, orders domain.OrderRepo, payments domain.PaymentRepo, provider domain.PaymentProvider,
	clk clock.Clock, log *slog.Logger,
) *StartPayment {
	return &StartPayment{tx: tx, orders: orders, payments: payments, provider: provider, clock: clk, log: log}
}

// Handle keeps the order locked while it calls the provider. Two open sessions for
// one order would let the customer pay twice.
func (h *StartPayment) Handle(ctx context.Context, cmd contract.StartPayment) (contract.PaymentStartView, error) {
	if !publicToken.MatchString(cmd.PublicToken) {
		return contract.PaymentStartView{}, errOrderNotFound()
	}

	var redirectURL string
	err := h.tx.InTx(ctx, func(ctx context.Context) error {
		order, err := h.orders.LockByPublicToken(ctx, cmd.PublicToken)
		if errors.Is(err, domain.ErrOrderNotFound) {
			return errOrderNotFound()
		}
		if err != nil {
			return err
		}

		now := h.clock.Now().UTC().Truncate(time.Microsecond)
		if order.Status != domain.StatusPendingPayment || !order.ExpiresAt.After(now) {
			return errs.Conflict("ORD07", "order can no longer be paid")
		}

		payment, err := h.payments.FindPending(ctx, order.ID, now)
		if err == nil {
			redirectURL = payment.CheckoutURL
			return nil
		}
		if !errors.Is(err, domain.ErrPaymentNotFound) {
			return err
		}

		sessionTTL := min(max(order.ExpiresAt.Sub(now), minSessionTTL), maxSessionTTL)
		expiresAt := now.Add(sessionTTL)
		if expiresAt.After(order.ExpiresAt) {
			// The order must not be cancelled while its payment page is still open.
			if err := h.orders.SetExpiresAt(ctx, order.ID, expiresAt, now); err != nil {
				return err
			}
		}

		session, err := h.provider.CreateSession(ctx, order, expiresAt)
		if err != nil {
			h.log.ErrorContext(ctx, "create payment session failed", "order", order.Number, "error", err)
			return errs.Platform("ORD08", "payment provider is unavailable, try again later")
		}
		redirectURL = session.URL
		return h.payments.Create(ctx, domain.Payment{
			OrderID:     order.ID,
			Provider:    h.provider.Name(),
			ProviderRef: session.Ref,
			Status:      domain.PaymentPending,
			AmountMinor: order.TotalMinor,
			Currency:    order.Currency,
			CheckoutURL: session.URL,
			CreatedAt:   now,
			ExpiresAt:   expiresAt,
		})
	})
	if err != nil {
		return contract.PaymentStartView{}, err
	}
	return contract.PaymentStartView{RedirectURL: redirectURL}, nil
}

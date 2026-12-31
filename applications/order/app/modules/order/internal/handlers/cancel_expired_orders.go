package handlers

import (
	"context"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/clock"
)

const (
	cancelBatchSize = 50
	// A payment made at the last moment is reported by the webhook a bit later.
	paymentGrace = 5 * time.Minute
)

type CancelExpiredOrders struct {
	orders domain.OrderRepo
	clock  clock.Clock
}

func NewCancelExpiredOrders(orders domain.OrderRepo, clk clock.Clock) *CancelExpiredOrders {
	return &CancelExpiredOrders{orders: orders, clock: clk}
}

func (h *CancelExpiredOrders) Handle(ctx context.Context, _ contract.CancelExpiredOrders) (int, error) {
	total := 0
	for {
		now := h.clock.Now()
		n, err := h.orders.CancelExpired(ctx, now.Add(-paymentGrace), now, cancelBatchSize)
		total += n
		if err != nil || n < cancelBatchSize {
			return total, err
		}
	}
}

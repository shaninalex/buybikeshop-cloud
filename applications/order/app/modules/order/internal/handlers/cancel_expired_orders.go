package handlers

import (
	"context"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/pkg/clock"
)

const cancelBatchSize = 50

type CancelExpiredOrders struct {
	tx     domain.Transactor
	orders domain.OrderRepo
	events domain.OrderEvents
	clock  clock.Clock
}

func NewCancelExpiredOrders(
	tx domain.Transactor, orders domain.OrderRepo, events domain.OrderEvents, clk clock.Clock,
) *CancelExpiredOrders {
	return &CancelExpiredOrders{tx: tx, orders: orders, events: events, clock: clk}
}

func (h *CancelExpiredOrders) Handle(ctx context.Context, _ contract.CancelExpiredOrders) (int, error) {
	total := 0
	for {
		n, err := h.cancelBatch(ctx)
		if err != nil {
			return total, err
		}
		total += n
		if n < cancelBatchSize {
			return total, nil
		}
	}
}

func (h *CancelExpiredOrders) cancelBatch(ctx context.Context) (n int, err error) {
	now := h.clock.Now()
	err = h.tx.InTx(ctx, func(ctx context.Context) error {
		orders, err := h.orders.CancelExpired(ctx, now, cancelBatchSize)
		if err != nil {
			return err
		}
		for _, order := range orders {
			if err := h.events.Cancelled(ctx, order, domain.ReasonPaymentExpired, now); err != nil {
				return err
			}
		}
		n = len(orders)
		return nil
	})
	return n, err
}

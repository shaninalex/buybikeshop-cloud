package handlers

import (
	"context"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/clock"
)

const cancelBatchSize = 50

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
		n, err := h.orders.CancelExpired(ctx, h.clock.Now(), cancelBatchSize)
		total += n
		if err != nil || n < cancelBatchSize {
			return total, err
		}
	}
}

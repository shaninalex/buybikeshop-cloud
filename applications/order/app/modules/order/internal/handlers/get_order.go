package handlers

import (
	"context"
	"errors"
	"regexp"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/errs"
)

var publicToken = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type GetOrder struct {
	orders domain.OrderRepo
}

func NewGetOrder(orders domain.OrderRepo) *GetOrder {
	return &GetOrder{orders: orders}
}

func (h *GetOrder) Handle(ctx context.Context, q contract.GetOrder) (contract.OrderView, error) {
	if !publicToken.MatchString(q.PublicToken) {
		return contract.OrderView{}, errOrderNotFound()
	}
	order, err := h.orders.FindByPublicToken(ctx, q.PublicToken)
	if errors.Is(err, domain.ErrOrderNotFound) {
		return contract.OrderView{}, errOrderNotFound()
	}
	if err != nil {
		return contract.OrderView{}, err
	}
	return toOrderView(order), nil
}

func errOrderNotFound() error { return errs.NotFound("ORD06", "order not found") }

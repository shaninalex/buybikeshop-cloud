package handlers

import (
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/applications/storefront/app/modules/order/internal/domain"
	"buybikeshop/libs/go/errs"
	"context"
	"regexp"
)

// The token becomes part of the order API path, so anything else (e.g. "../") must not get through.
var publicToken = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type GetOrder struct {
	source domain.OrderSource
}

func NewGetOrder(source domain.OrderSource) *GetOrder {
	return &GetOrder{source}
}

func (h *GetOrder) Handle(ctx context.Context, q contract.GetOrder) (contract.OrderView, error) {
	if !publicToken.MatchString(q.PublicToken) {
		return contract.OrderView{}, errOrderNotFound()
	}
	order, err := h.source.Get(ctx, q.PublicToken)
	if errs.KindOf(err) == errs.KindNotFound {
		return contract.OrderView{}, errOrderNotFound()
	}
	return order, err
}

func errOrderNotFound() error { return errs.NotFound("ORDER03", "Order not found") }

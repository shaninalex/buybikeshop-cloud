package handlers

import (
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/applications/storefront/app/modules/order/internal/domain"
	"buybikeshop/libs/go/errs"
	"context"
)

type StartPayment struct {
	source domain.OrderSource
}

func NewStartPayment(source domain.OrderSource) *StartPayment {
	return &StartPayment{source}
}

func (h *StartPayment) Handle(ctx context.Context, cmd contract.StartPayment) (contract.PaymentStartView, error) {
	if !publicToken.MatchString(cmd.PublicToken) {
		return contract.PaymentStartView{}, errOrderNotFound()
	}
	payment, err := h.source.StartPayment(ctx, cmd.PublicToken)
	switch errs.KindOf(err) {
	case errs.KindNotFound:
		return contract.PaymentStartView{}, errOrderNotFound()
	case errs.KindConflict:
		return contract.PaymentStartView{}, errs.Conflict("ORDER04", "This order can no longer be paid.")
	}
	return payment, err
}

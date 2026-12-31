package handlers

import (
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/applications/storefront/app/modules/order/internal/domain"
	"buybikeshop/libs/go/errs"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
)

type PlaceOrder struct {
	source domain.OrderSource
}

func NewPlaceOrder(source domain.OrderSource) *PlaceOrder {
	return &PlaceOrder{source}
}

func (h *PlaceOrder) Handle(ctx context.Context, cmd contract.PlaceOrder) (contract.OrderView, error) {
	if cmd.CartID == "" || len(cmd.Lines) == 0 {
		return contract.OrderView{}, errs.Validation("ORDER01", "cart is empty")
	}
	order, err := h.source.Create(ctx, idempotencyKey(cmd.CartID, cmd.Lines), cmd)
	if errs.KindOf(err) == errs.KindConflict {
		return contract.OrderView{}, errs.Conflict("ORDER02", "An order for this cart was already submitted with different details.")
	}
	return order, err
}

// idempotencyKey is the same for repeated submits of one cart, so a double click
// or a retry after a timeout cannot create a second order.
func idempotencyKey(cartID string, lines []contract.OrderLine) string {
	lines = slices.Clone(lines)
	slices.SortFunc(lines, func(a, b contract.OrderLine) int { return cmp.Compare(a.VariantID, b.VariantID) })

	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%q", cartID)
	for _, line := range lines {
		_, _ = fmt.Fprintf(h, "|%d:%d", line.VariantID, line.Quantity)
	}
	return hex.EncodeToString(h.Sum(nil))
}

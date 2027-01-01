package events

import (
	"context"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/pkg/messaging"
	"buybikeshop/pkg/outbox"
)

const producer = "buybikeshop/applications/order"

type Events struct {
	outbox *outbox.Outbox
}

var _ domain.OrderEvents = (*Events)(nil)

func New(box *outbox.Outbox) *Events {
	return &Events{outbox: box}
}

func (e *Events) Created(ctx context.Context, o domain.Order) error {
	items := make([]contract.OrderItemEvent, len(o.Items))
	for i, item := range o.Items {
		items[i] = contract.OrderItemEvent{
			VariantID:      item.VariantID,
			ProductID:      item.ProductID,
			ProductTitle:   item.ProductTitle,
			VariantTitle:   item.VariantTitle,
			SKU:            item.SKU,
			Qty:            item.Quantity,
			UnitPriceMinor: item.UnitPriceMinor,
			LineTotalMinor: item.LineTotalMinor(),
		}
	}
	return e.add(ctx, contract.EventOrderCreated, o.CreatedAt, contract.OrderCreatedEvent{
		Number:        o.Number,
		PublicToken:   o.PublicToken,
		Email:         o.Customer.Email,
		FullName:      o.Customer.FullName,
		Items:         items,
		Currency:      o.Currency,
		SubtotalMinor: o.SubtotalMinor,
		ShippingMinor: o.ShippingMinor,
		TotalMinor:    o.TotalMinor,
		ExpiresAt:     o.ExpiresAt,
	})
}

func (e *Events) Paid(ctx context.Context, o domain.Order, at time.Time) error {
	return e.add(ctx, contract.EventOrderPaid, at, contract.OrderPaidEvent{
		Number:        o.Number,
		PublicToken:   o.PublicToken,
		Email:         o.Customer.Email,
		FullName:      o.Customer.FullName,
		Currency:      o.Currency,
		SubtotalMinor: o.SubtotalMinor,
		ShippingMinor: o.ShippingMinor,
		TotalMinor:    o.TotalMinor,
		PaidAt:        at.UTC(),
	})
}

func (e *Events) Cancelled(ctx context.Context, o domain.Order, reason string, at time.Time) error {
	return e.add(ctx, contract.EventOrderCancelled, at, contract.OrderCancelledEvent{
		Number:      o.Number,
		PublicToken: o.PublicToken,
		Email:       o.Customer.Email,
		FullName:    o.Customer.FullName,
		Reason:      reason,
	})
}

func (e *Events) add(ctx context.Context, eventType string, at time.Time, data any) error {
	event, err := messaging.NewEvent(producer, eventType, contract.EventVersion, at, data)
	if err != nil {
		return err
	}
	return e.outbox.Add(ctx, event)
}

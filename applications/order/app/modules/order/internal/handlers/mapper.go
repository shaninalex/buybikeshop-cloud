package handlers

import (
	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
)

func toOrderView(o domain.Order) contract.OrderView {
	items := make([]contract.OrderItemView, len(o.Items))
	for i, item := range o.Items {
		items[i] = contract.OrderItemView{
			VariantID:      item.VariantID,
			ProductID:      item.ProductID,
			ProductTitle:   item.ProductTitle,
			VariantTitle:   item.VariantTitle,
			SKU:            item.SKU,
			Quantity:       item.Quantity,
			UnitPriceMinor: item.UnitPriceMinor,
			LineTotalMinor: item.LineTotalMinor(),
		}
	}
	return contract.OrderView{
		Number:          o.Number,
		PublicToken:     o.PublicToken,
		Status:          string(o.Status),
		Customer:        contract.Customer(o.Customer),
		ShippingAddress: contract.Address(o.Address),
		Items:           items,
		Currency:        o.Currency,
		SubtotalMinor:   o.SubtotalMinor,
		ShippingMinor:   o.ShippingMinor,
		TotalMinor:      o.TotalMinor,
		CreatedAt:       o.CreatedAt,
		ExpiresAt:       o.ExpiresAt,
	}
}

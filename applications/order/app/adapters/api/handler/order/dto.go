package order

import (
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/libs/go/money"
)

type customerDTO struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type addressDTO struct {
	Country  string `json:"country"`
	City     string `json:"city"`
	Postcode string `json:"postcode"`
	Line1    string `json:"line1"`
	Line2    string `json:"line2"`
}

type createOrderRequest struct {
	Items []struct {
		VariantID int64 `json:"variant_id"`
		Qty       int   `json:"qty"`
	} `json:"items"`
	Customer        customerDTO `json:"customer"`
	ShippingAddress addressDTO  `json:"shipping_address"`
}

func (r createOrderRequest) toCommand(idempotencyKey string) contract.CreateOrder {
	lines := make([]contract.OrderLine, len(r.Items))
	for i, item := range r.Items {
		lines[i] = contract.OrderLine{VariantID: item.VariantID, Quantity: item.Qty}
	}
	return contract.CreateOrder{
		IdempotencyKey:  idempotencyKey,
		Lines:           lines,
		Customer:        contract.Customer(r.Customer),
		ShippingAddress: contract.Address(r.ShippingAddress),
	}
}

type priceDTO struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type orderItemDTO struct {
	VariantID    int64    `json:"variant_id"`
	ProductID    int64    `json:"product_id"`
	ProductTitle string   `json:"product_title"`
	VariantTitle string   `json:"variant_title"`
	SKU          string   `json:"sku,omitempty"`
	Qty          int      `json:"qty"`
	UnitPrice    priceDTO `json:"unit_price"`
	LineTotal    priceDTO `json:"line_total"`
}

type orderDTO struct {
	Number          string         `json:"number"`
	PublicToken     string         `json:"public_token"`
	Status          string         `json:"status"`
	Items           []orderItemDTO `json:"items"`
	Subtotal        priceDTO       `json:"subtotal"`
	Shipping        priceDTO       `json:"shipping"`
	Total           priceDTO       `json:"total"`
	Customer        customerDTO    `json:"customer"`
	ShippingAddress addressDTO     `json:"shipping_address"`
	CreatedAt       time.Time      `json:"created_at"`
	ExpiresAt       time.Time      `json:"expires_at"`
}

func toOrderDTO(o contract.OrderView) orderDTO {
	price := func(minor int64) priceDTO {
		return priceDTO{Amount: money.FormatMinor(minor), Currency: o.Currency}
	}

	items := make([]orderItemDTO, len(o.Items))
	for i, item := range o.Items {
		items[i] = orderItemDTO{
			VariantID:    item.VariantID,
			ProductID:    item.ProductID,
			ProductTitle: item.ProductTitle,
			VariantTitle: item.VariantTitle,
			SKU:          item.SKU,
			Qty:          item.Quantity,
			UnitPrice:    price(item.UnitPriceMinor),
			LineTotal:    price(item.LineTotalMinor),
		}
	}
	return orderDTO{
		Number:          o.Number,
		PublicToken:     o.PublicToken,
		Status:          o.Status,
		Items:           items,
		Subtotal:        price(o.SubtotalMinor),
		Shipping:        price(o.ShippingMinor),
		Total:           price(o.TotalMinor),
		Customer:        customerDTO(o.Customer),
		ShippingAddress: addressDTO(o.ShippingAddress),
		CreatedAt:       o.CreatedAt,
		ExpiresAt:       o.ExpiresAt,
	}
}

type paymentDTO struct {
	RedirectURL string `json:"redirect_url"`
}

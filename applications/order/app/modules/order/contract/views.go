package contract

import "time"

type OrderItemView struct {
	VariantID      int64
	ProductID      int64
	ProductTitle   string
	VariantTitle   string
	SKU            string
	Quantity       int
	UnitPriceMinor int64
	LineTotalMinor int64
}

type OrderView struct {
	Number          string
	PublicToken     string
	Status          string
	Customer        Customer
	ShippingAddress Address
	Items           []OrderItemView
	Currency        string
	SubtotalMinor   int64
	ShippingMinor   int64
	TotalMinor      int64
	CreatedAt       time.Time
	ExpiresAt       time.Time
}

type PaymentStartView struct {
	RedirectURL string
}

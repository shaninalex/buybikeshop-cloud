package contract

import "time"

type Customer struct {
	Email    string
	FullName string
	Phone    string
}

type Address struct {
	Country  string
	City     string
	Postcode string
	Line1    string
	Line2    string
}

type PriceView struct {
	Amount   string
	Currency string
}

type OrderItemView struct {
	VariantID    int64
	ProductID    int64
	ProductTitle string
	VariantTitle string
	SKU          string
	Quantity     int
	UnitPrice    PriceView
	LineTotal    PriceView
}

type OrderView struct {
	Number      string
	PublicToken string
	Status      string
	Items       []OrderItemView
	Subtotal    PriceView
	Shipping    PriceView
	Total       PriceView
	Customer    Customer
	Address     Address
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

type PaymentStartView struct {
	RedirectURL string
}

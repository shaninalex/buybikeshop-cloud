package contract

import "time"

// Integration events published to RabbitMQ. Other services depend on the JSON, so
// fields may only be added; anything else needs a new EventVersion.
const (
	EventVersion = 1

	EventOrderCreated   = "order.created"
	EventOrderPaid      = "order.paid"
	EventOrderCancelled = "order.cancelled"
)

type OrderCreatedEvent struct {
	Number        string           `json:"number"`
	PublicToken   string           `json:"public_token"`
	Email         string           `json:"email"`
	FullName      string           `json:"full_name"`
	Items         []OrderItemEvent `json:"items"`
	Currency      string           `json:"currency"`
	SubtotalMinor int64            `json:"subtotal_minor"`
	ShippingMinor int64            `json:"shipping_minor"`
	TotalMinor    int64            `json:"total_minor"`
	ExpiresAt     time.Time        `json:"expires_at"`
}

type OrderItemEvent struct {
	VariantID      int64  `json:"variant_id"`
	ProductID      int64  `json:"product_id"`
	ProductTitle   string `json:"product_title"`
	VariantTitle   string `json:"variant_title"`
	SKU            string `json:"sku,omitempty"`
	Qty            int    `json:"qty"`
	UnitPriceMinor int64  `json:"unit_price_minor"`
	LineTotalMinor int64  `json:"line_total_minor"`
}

type OrderPaidEvent struct {
	Number        string    `json:"number"`
	PublicToken   string    `json:"public_token"`
	Email         string    `json:"email"`
	FullName      string    `json:"full_name"`
	Currency      string    `json:"currency"`
	SubtotalMinor int64     `json:"subtotal_minor"`
	ShippingMinor int64     `json:"shipping_minor"`
	TotalMinor    int64     `json:"total_minor"`
	PaidAt        time.Time `json:"paid_at"`
}

type OrderCancelledEvent struct {
	Number      string `json:"number"`
	PublicToken string `json:"public_token"`
	Email       string `json:"email"`
	FullName    string `json:"full_name"`
	Reason      string `json:"reason"`
}

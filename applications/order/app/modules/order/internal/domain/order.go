package domain

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"
)

const Currency = "EUR"

type Status string

const (
	StatusPendingPayment Status = "pending_payment"
	StatusPaid           Status = "paid"
	StatusCancelled      Status = "cancelled"
)

const (
	ReasonPaymentExpired   = "payment_expired"
	ReasonPaymentSucceeded = "payment_succeeded"
)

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

// Item is a snapshot: later catalog changes must not affect placed orders.
type Item struct {
	VariantID      int64
	ProductID      int64
	ProductTitle   string
	VariantTitle   string
	SKU            string
	Quantity       int
	UnitPriceMinor int64
}

func (i Item) LineTotalMinor() int64 { return i.UnitPriceMinor * int64(i.Quantity) }

type Order struct {
	ID            int64
	Number        string
	PublicToken   string
	Status        Status
	Customer      Customer
	Address       Address
	Items         []Item
	Currency      string
	SubtotalMinor int64
	ShippingMinor int64
	TotalMinor    int64
	CreatedAt     time.Time
	ExpiresAt     time.Time
}

func NewOrder(customer Customer, address Address, items []Item, now time.Time, ttl time.Duration) Order {
	// Postgres keeps microseconds: without truncation a retry would get different timestamps.
	now = now.UTC().Truncate(time.Microsecond)

	o := Order{
		PublicToken: newPublicToken(),
		Status:      StatusPendingPayment,
		Customer:    customer,
		Address:     address,
		Items:       items,
		Currency:    Currency,
		CreatedAt:   now,
		ExpiresAt:   now.Add(ttl),
	}
	for _, item := range items {
		o.SubtotalMinor += item.LineTotalMinor()
	}
	o.TotalMinor = o.SubtotalMinor + o.ShippingMinor
	return o
}

func FormatNumber(year int, seq int64) string {
	return fmt.Sprintf("BBS-%d-%06d", year, seq)
}

// The token is the only thing protecting a guest order page, so it must be unguessable.
func newPublicToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never returns an error
	return base64.RawURLEncoding.EncodeToString(b)
}

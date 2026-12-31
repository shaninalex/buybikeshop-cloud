package orderapi

import (
	"context"
	"time"

	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/applications/storefront/app/modules/order/internal/domain"
	"buybikeshop/libs/go/httpclient"
)

type remoteLine struct {
	VariantID int64 `json:"variant_id"`
	Qty       int   `json:"qty"`
}

type remoteCustomer struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type remoteAddress struct {
	Country  string `json:"country"`
	City     string `json:"city"`
	Postcode string `json:"postcode"`
	Line1    string `json:"line1"`
	Line2    string `json:"line2"`
}

type remoteCreateOrder struct {
	Items           []remoteLine   `json:"items"`
	Customer        remoteCustomer `json:"customer"`
	ShippingAddress remoteAddress  `json:"shipping_address"`
}

type remotePrice struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type remoteItem struct {
	VariantID    int64       `json:"variant_id"`
	ProductID    int64       `json:"product_id"`
	ProductTitle string      `json:"product_title"`
	VariantTitle string      `json:"variant_title"`
	SKU          string      `json:"sku"`
	Qty          int         `json:"qty"`
	UnitPrice    remotePrice `json:"unit_price"`
	LineTotal    remotePrice `json:"line_total"`
}

type remoteOrder struct {
	Number          string         `json:"number"`
	PublicToken     string         `json:"public_token"`
	Status          string         `json:"status"`
	Items           []remoteItem   `json:"items"`
	Subtotal        remotePrice    `json:"subtotal"`
	Shipping        remotePrice    `json:"shipping"`
	Total           remotePrice    `json:"total"`
	Customer        remoteCustomer `json:"customer"`
	ShippingAddress remoteAddress  `json:"shipping_address"`
	CreatedAt       time.Time      `json:"created_at"`
	ExpiresAt       time.Time      `json:"expires_at"`
}

type Source struct {
	client *httpclient.Client
}

var _ domain.OrderSource = (*Source)(nil)

func New(client *httpclient.Client) *Source {
	return &Source{client: client}
}

func (s *Source) Create(ctx context.Context, idempotencyKey string, cmd contract.PlaceOrder) (contract.OrderView, error) {
	lines := make([]remoteLine, len(cmd.Lines))
	for i, line := range cmd.Lines {
		lines[i] = remoteLine{VariantID: line.VariantID, Qty: line.Quantity}
	}
	body := remoteCreateOrder{
		Items:           lines,
		Customer:        remoteCustomer(cmd.Customer),
		ShippingAddress: remoteAddress(cmd.Address),
	}

	var remote remoteOrder
	err := s.client.Post(ctx, "/orders", body, &remote, httpclient.WithHeader("Idempotency-Key", idempotencyKey))
	if err != nil {
		return contract.OrderView{}, err
	}
	return toView(remote), nil
}

func (s *Source) Get(ctx context.Context, publicToken string) (contract.OrderView, error) {
	var remote remoteOrder
	if err := s.client.GetJSON(ctx, "/orders/"+publicToken, nil, &remote); err != nil {
		return contract.OrderView{}, err
	}
	return toView(remote), nil
}

func (s *Source) StartPayment(ctx context.Context, publicToken string) (contract.PaymentStartView, error) {
	var remote struct {
		RedirectURL string `json:"redirect_url"`
	}
	if err := s.client.Post(ctx, "/orders/"+publicToken+"/payment", struct{}{}, &remote); err != nil {
		return contract.PaymentStartView{}, err
	}
	return contract.PaymentStartView{RedirectURL: remote.RedirectURL}, nil
}

func toView(r remoteOrder) contract.OrderView {
	items := make([]contract.OrderItemView, len(r.Items))
	for i, item := range r.Items {
		items[i] = contract.OrderItemView{
			VariantID:    item.VariantID,
			ProductID:    item.ProductID,
			ProductTitle: item.ProductTitle,
			VariantTitle: item.VariantTitle,
			SKU:          item.SKU,
			Quantity:     item.Qty,
			UnitPrice:    contract.PriceView(item.UnitPrice),
			LineTotal:    contract.PriceView(item.LineTotal),
		}
	}
	return contract.OrderView{
		Number:      r.Number,
		PublicToken: r.PublicToken,
		Status:      r.Status,
		Items:       items,
		Subtotal:    contract.PriceView(r.Subtotal),
		Shipping:    contract.PriceView(r.Shipping),
		Total:       contract.PriceView(r.Total),
		Customer:    contract.Customer(r.Customer),
		Address:     contract.Address(r.ShippingAddress),
		CreatedAt:   r.CreatedAt,
		ExpiresAt:   r.ExpiresAt,
	}
}

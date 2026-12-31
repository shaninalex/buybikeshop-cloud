package stripepay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"

	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/secure"
)

type Config struct {
	SecretKey     secure.Secret
	WebhookSecret secure.Secret
	// StorefrontURL is the public address customers return to after paying.
	StorefrontURL string
}

type Provider struct {
	cfg    Config
	client *stripe.Client
}

var _ domain.PaymentProvider = (*Provider)(nil)

func New(cfg Config) *Provider {
	// One retry must fit into the timeout of the storefront, which waits for the answer.
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		HTTPClient:        &http.Client{Timeout: 4 * time.Second},
		MaxNetworkRetries: stripe.Int64(1),
	})
	return &Provider{cfg: cfg, client: stripe.NewClient(cfg.SecretKey.Reveal(), stripe.WithBackends(backends))}
}

func (p *Provider) Name() string { return "stripe" }

func (p *Provider) CreateSession(ctx context.Context, o domain.Order, expiresAt time.Time) (domain.PaymentSession, error) {
	orderURL := strings.TrimRight(p.cfg.StorefrontURL, "/") + "/orders/" + url.PathEscape(o.PublicToken)

	currency := strings.ToLower(o.Currency)
	line := func(name string, unitMinor int64, qty int) *stripe.CheckoutSessionCreateLineItemParams {
		return &stripe.CheckoutSessionCreateLineItemParams{
			Quantity: stripe.Int64(int64(qty)),
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency:    stripe.String(currency),
				UnitAmount:  stripe.Int64(unitMinor),
				ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(name)},
			},
		}
	}
	lines := make([]*stripe.CheckoutSessionCreateLineItemParams, 0, len(o.Items)+1)
	for _, item := range o.Items {
		lines = append(lines, line(item.ProductTitle+", "+item.VariantTitle, item.UnitPriceMinor, item.Quantity))
	}
	if o.ShippingMinor > 0 {
		lines = append(lines, line("Shipping", o.ShippingMinor, 1))
	}

	session, err := p.client.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
		// Cards confirm at once. Delayed methods would need the async_payment_* events.
		AllowedPaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		AdaptivePricing:           &stripe.CheckoutSessionCreateAdaptivePricingParams{Enabled: stripe.Bool(false)},
		LineItems:                 lines,
		CustomerEmail:             stripe.String(o.Customer.Email),
		ClientReferenceID:         stripe.String(o.Number),
		SuccessURL:                stripe.String(orderURL + "?payment=return"),
		CancelURL:                 stripe.String(orderURL),
		ExpiresAt:                 stripe.Int64(expiresAt.Unix()),
	})
	if err != nil {
		return domain.PaymentSession{}, fmt.Errorf("stripe: create checkout session: %w", err)
	}
	return domain.PaymentSession{Ref: session.ID, URL: session.URL}, nil
}

func (p *Provider) ParseEvent(payload []byte, signature string) (domain.PaymentEvent, error) {
	// Events use the API version of the Stripe account, not of this library. The few
	// fields read below are the same in all of them.
	event, err := webhook.ConstructEventWithOptions(payload, signature, p.cfg.WebhookSecret.Reveal(),
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return domain.PaymentEvent{}, fmt.Errorf("%w: %w", domain.ErrInvalidSignature, err)
	}

	res := domain.PaymentEvent{ID: event.ID, Type: string(event.Type)}
	if event.Type != stripe.EventTypeCheckoutSessionCompleted && event.Type != stripe.EventTypeCheckoutSessionExpired {
		return res, nil
	}

	var session checkoutSession
	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		return domain.PaymentEvent{}, fmt.Errorf("stripe: decode checkout session: %w", err)
	}
	session.applyTo(&res)
	return res, nil
}

func (p *Provider) GetEvent(ctx context.Context, ref string) (domain.PaymentEvent, error) {
	session, err := p.client.V1CheckoutSessions.Retrieve(ctx, ref, nil)
	if stripeErr, ok := errors.AsType[*stripe.Error](err); ok && stripeErr.HTTPStatusCode == http.StatusNotFound {
		return domain.PaymentEvent{}, domain.ErrPaymentNotFound
	}
	if err != nil {
		return domain.PaymentEvent{}, fmt.Errorf("stripe: retrieve checkout session: %w", err)
	}
	res := domain.PaymentEvent{Type: "reconciliation"}
	checkoutSession{
		ID:            session.ID,
		Status:        session.Status,
		PaymentStatus: session.PaymentStatus,
		AmountTotal:   session.AmountTotal,
		Currency:      session.Currency,
	}.applyTo(&res)
	return res, nil
}

type checkoutSession struct {
	ID            string                              `json:"id"`
	Status        stripe.CheckoutSessionStatus        `json:"status"`
	PaymentStatus stripe.CheckoutSessionPaymentStatus `json:"payment_status"`
	AmountTotal   int64                               `json:"amount_total"`
	Currency      stripe.Currency                     `json:"currency"`
}

func (session checkoutSession) applyTo(event *domain.PaymentEvent) {
	event.PaymentRef = session.ID
	event.AmountMinor = session.AmountTotal
	event.Currency = strings.ToUpper(string(session.Currency))

	switch {
	case session.PaymentStatus == stripe.CheckoutSessionPaymentStatusPaid:
		event.Kind = domain.PaymentEventSucceeded
	case session.Status == stripe.CheckoutSessionStatusExpired:
		event.Kind = domain.PaymentEventExpired
	}
}

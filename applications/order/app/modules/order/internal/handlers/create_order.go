package handlers

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/pkg/clock"
	"buybikeshop/pkg/errs"
)

const idempotencyKeyTTL = 24 * time.Hour

type CreateOrder struct {
	tx       domain.Transactor
	orders   domain.OrderRepo
	events   domain.OrderEvents
	variants domain.VariantSource
	clock    clock.Clock
	log      *slog.Logger
	ttl      time.Duration
}

func NewCreateOrder(
	tx domain.Transactor, orders domain.OrderRepo, events domain.OrderEvents, variants domain.VariantSource,
	clk clock.Clock, log *slog.Logger, ttl time.Duration,
) *CreateOrder {
	return &CreateOrder{tx: tx, orders: orders, events: events, variants: variants, clock: clk, log: log, ttl: ttl}
}

func (h *CreateOrder) Handle(ctx context.Context, cmd contract.CreateOrder) (contract.CreateOrderResult, error) {
	cmd = normalize(cmd)
	if err := validate(cmd); err != nil {
		return contract.CreateOrderResult{}, err
	}
	hash, err := requestHash(cmd)
	if err != nil {
		return contract.CreateOrderResult{}, err
	}

	res, err := h.replay(ctx, cmd.IdempotencyKey, hash)
	if !errors.Is(err, domain.ErrIdempotencyKeyNotFound) {
		return res, err
	}

	items, err := h.priceItems(ctx, cmd.Lines)
	if err != nil {
		return contract.CreateOrderResult{}, err
	}

	order := domain.NewOrder(domain.Customer(cmd.Customer), domain.Address(cmd.ShippingAddress), items, h.clock.Now(), h.ttl)
	key := domain.IdempotencyKey{
		Key:         cmd.IdempotencyKey,
		RequestHash: hash,
		CreatedAt:   order.CreatedAt,
		ExpiresAt:   order.CreatedAt.Add(idempotencyKeyTTL),
	}
	err = h.tx.InTx(ctx, func(ctx context.Context) error {
		if order, err = h.orders.Create(ctx, order, key); err != nil {
			return err
		}
		return h.events.Created(ctx, order)
	})
	if errors.Is(err, domain.ErrIdempotencyKeyTaken) {
		// A concurrent request with the same key committed first.
		return h.replay(ctx, cmd.IdempotencyKey, hash)
	}
	if err != nil {
		return contract.CreateOrderResult{}, err
	}
	return contract.CreateOrderResult{Order: toOrderView(order), Created: true}, nil
}

func (h *CreateOrder) replay(ctx context.Context, key, hash string) (contract.CreateOrderResult, error) {
	order, storedHash, err := h.orders.FindByIdempotencyKey(ctx, key, h.clock.Now())
	if err != nil {
		return contract.CreateOrderResult{}, err
	}
	if storedHash != hash {
		return contract.CreateOrderResult{}, errs.Conflict("ORD02", "idempotency key was already used for a different order")
	}
	return contract.CreateOrderResult{Order: toOrderView(order)}, nil
}

func (h *CreateOrder) priceItems(ctx context.Context, lines []contract.OrderLine) ([]domain.Item, error) {
	ids := make([]int64, len(lines))
	for i, line := range lines {
		ids[i] = line.VariantID
	}
	variants, err := h.variants.ListByIDs(ctx, ids)
	if err != nil {
		// The original error contains internal URLs and must not reach the client.
		h.log.ErrorContext(ctx, "catalog lookup failed", "error", err)
		return nil, errs.Platform("ORD03", "catalog is unavailable, try again later")
	}

	byID := make(map[int64]domain.Variant, len(variants))
	for _, v := range variants {
		byID[v.ID] = v
	}
	items := make([]domain.Item, len(lines))
	for i, line := range lines {
		v, ok := byID[line.VariantID]
		if !ok {
			return nil, errs.Validation("ORD04", fmt.Sprintf("variant %d does not exist", line.VariantID))
		}
		if v.Currency != domain.Currency {
			return nil, errs.Validation("ORD05", fmt.Sprintf("variant %d is not sold in %s", v.ID, domain.Currency))
		}
		items[i] = domain.Item{
			VariantID:      v.ID,
			ProductID:      v.ProductID,
			ProductTitle:   v.ProductTitle,
			VariantTitle:   v.Title,
			SKU:            v.SKU,
			Quantity:       line.Quantity,
			UnitPriceMinor: v.PriceMinor,
		}
	}
	return items, nil
}

// normalize makes equal orders hash equally: text is trimmed, repeated variants are
// merged and lines are sorted.
func normalize(cmd contract.CreateOrder) contract.CreateOrder {
	for _, s := range []*string{
		&cmd.Customer.Email, &cmd.Customer.FullName, &cmd.Customer.Phone,
		&cmd.ShippingAddress.Country, &cmd.ShippingAddress.City, &cmd.ShippingAddress.Postcode,
		&cmd.ShippingAddress.Line1, &cmd.ShippingAddress.Line2,
	} {
		*s = strings.TrimSpace(*s)
	}

	lines := slices.Clone(cmd.Lines)
	slices.SortStableFunc(lines, func(a, b contract.OrderLine) int { return cmp.Compare(a.VariantID, b.VariantID) })
	merged := lines[:0]
	for _, line := range lines {
		// Invalid quantities stay separate, so merging cannot hide them from validate.
		if n := len(merged); n > 0 && merged[n-1].VariantID == line.VariantID &&
			validQuantity(merged[n-1].Quantity) && validQuantity(line.Quantity) {
			merged[n-1].Quantity += line.Quantity
			continue
		}
		merged = append(merged, line)
	}
	cmd.Lines = merged
	return cmd
}

func requestHash(cmd contract.CreateOrder) (string, error) {
	body, err := json.Marshal(struct {
		Lines    []contract.OrderLine
		Customer contract.Customer
		Address  contract.Address
	}{cmd.Lines, cmd.Customer, cmd.ShippingAddress})
	if err != nil {
		return "", fmt.Errorf("hash request: %w", err)
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

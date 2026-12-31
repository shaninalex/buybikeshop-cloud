package catalogapi

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/libs/go/httpclient"
	"buybikeshop/libs/go/money"
)

type remoteVariant struct {
	ID           int64  `json:"id"`
	ProductID    int64  `json:"product_id"`
	ProductTitle string `json:"product_title"`
	Title        string `json:"title"`
	SKU          string `json:"sku"`
	Price        struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	} `json:"price"`
}

type Source struct {
	client *httpclient.Client
}

var _ domain.VariantSource = (*Source)(nil)

func New(client *httpclient.Client) *Source {
	return &Source{client: client}
}

func (s *Source) ListByIDs(ctx context.Context, ids []int64) ([]domain.Variant, error) {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}

	var remote []remoteVariant
	if err := s.client.GetJSON(ctx, "/variants", url.Values{"ids": {strings.Join(parts, ",")}}, &remote); err != nil {
		return nil, err
	}

	variants := make([]domain.Variant, len(remote))
	for i, r := range remote {
		price, err := money.ParseMinor(r.Price.Amount)
		if err != nil {
			return nil, fmt.Errorf("variant %d: %w", r.ID, err)
		}
		variants[i] = domain.Variant{
			ID:           r.ID,
			ProductID:    r.ProductID,
			ProductTitle: r.ProductTitle,
			Title:        r.Title,
			SKU:          r.SKU,
			PriceMinor:   price,
			Currency:     r.Price.Currency,
		}
	}
	return variants, nil
}

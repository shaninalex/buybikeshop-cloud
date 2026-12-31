package handlers

import (
	"context"

	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
)

type VariantListByIDs struct {
	source domain.VariantSource
}

func NewVariantListByIDs(source domain.VariantSource) *VariantListByIDs {
	return &VariantListByIDs{source: source}
}

func (h *VariantListByIDs) Handle(ctx context.Context, q contract.VariantListByIDs) ([]contract.ProductVariantView, error) {
	if len(q.IDs) == 0 {
		return nil, nil
	}

	variants, err := h.source.ListVariantsByIDs(ctx, q.IDs)
	if err != nil {
		return nil, err
	}

	views := make([]contract.ProductVariantView, len(variants))
	for i, v := range variants {
		views[i] = contract.ProductVariantView{
			ID:           v.ID,
			ProductID:    v.ProductID,
			ProductTitle: v.ProductTitle,
			Title:        v.Title,
			Price:        contract.PriceView{Amount: v.Price.Amount, Currency: v.Price.Currency},
			SKU:          v.SKU,
			Barcode:      v.Barcode,
		}
	}
	return views, nil
}

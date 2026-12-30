package handlers

import (
	"context"

	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
)

type BrandList struct {
	source domain.BrandSource
}

func NewBrandList(source domain.BrandSource) *BrandList {
	return &BrandList{source: source}
}

func (h *BrandList) Handle(ctx context.Context, _ contract.BrandList) ([]contract.BrandView, error) {
	brands, err := h.source.ListBrands(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]contract.BrandView, len(brands))
	for i, b := range brands {
		views[i] = contract.BrandView{ID: b.ID, Title: b.Title}
	}
	return views, nil
}

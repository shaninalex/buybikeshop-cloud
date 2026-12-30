package handlers

import (
	"context"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

type BrandList struct {
	repo domain.BrandRepo
}

func NewBrandList(repo domain.BrandRepo) *BrandList {
	return &BrandList{repo: repo}
}

func (h *BrandList) Handle(ctx context.Context, _ contract.BrandList) ([]contract.BrandView, error) {
	brands, err := h.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return mapSlice(brands, toBrandView), nil
}

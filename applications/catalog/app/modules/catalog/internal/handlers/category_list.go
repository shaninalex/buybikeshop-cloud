package handlers

import (
	"context"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

type CategoryList struct {
	repo domain.CategoryRepo
}

func NewCategoryList(repo domain.CategoryRepo) *CategoryList {
	return &CategoryList{repo: repo}
}

func (h *CategoryList) Handle(ctx context.Context, _ contract.CategoryList) ([]contract.CategoryView, error) {
	categories, err := h.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return mapSlice(categories, toCategoryView), nil
}

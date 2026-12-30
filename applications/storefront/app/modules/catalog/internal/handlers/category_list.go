package handlers

import (
	"context"

	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
)

type CategoryList struct {
	source domain.CategorySource
}

func NewCategoryList(source domain.CategorySource) *CategoryList {
	return &CategoryList{source: source}
}

func (h *CategoryList) Handle(ctx context.Context, _ contract.CategoryList) ([]contract.CategoryView, error) {
	categories, err := h.source.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]contract.CategoryView, len(categories))
	for i, c := range categories {
		views[i] = contract.CategoryView{ID: c.ID, Title: c.Title, ParentID: c.ParentID}
	}
	return views, nil
}

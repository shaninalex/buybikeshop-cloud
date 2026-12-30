package handlers

import (
	"buybikeshop/libs/go/errs"
	"context"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

const (
	maxProductListLimit = 100
	maxSearchLength     = 100
)

type ProductList struct {
	repo domain.ProductRepo
}

func NewProductList(repo domain.ProductRepo) *ProductList {
	return &ProductList{repo: repo}
}

func (h *ProductList) Handle(ctx context.Context, q contract.ProductList) (contract.ProductPageView, error) {
	if q.Limit <= 0 || q.Limit > maxProductListLimit {
		return contract.ProductPageView{}, errs.Validation("CAT_LIMIT", "limit must be between 1 and 100")
	}
	if q.Offset < 0 {
		return contract.ProductPageView{}, errs.Validation("CAT_OFFSET", "offset must not be negative")
	}
	if q.CategoryID < 0 || q.BrandID < 0 {
		return contract.ProductPageView{}, errs.Validation("CAT_FILTER_ID", "filter ids must be positive")
	}
	if len(q.Search) > maxSearchLength {
		return contract.ProductPageView{}, errs.Validation("CAT_SEARCH", "search query is too long")
	}

	page, err := h.repo.List(ctx, domain.ProductFilter{
		CategoryID: q.CategoryID,
		BrandID:    q.BrandID,
		Search:     q.Search,
		Limit:      q.Limit,
		Offset:     q.Offset,
	})
	if err != nil {
		return contract.ProductPageView{}, err
	}

	return contract.ProductPageView{
		Items:  mapSlice(page.Items, toProductView),
		Total:  page.Total,
		Limit:  q.Limit,
		Offset: q.Offset,
	}, nil
}

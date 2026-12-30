package handlers

import (
	"buybikeshop/libs/go/errs"
	"context"

	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
)

const maxProductListLimit = 100

type ProductList struct {
	source domain.ProductSource
}

func NewProductList(source domain.ProductSource) *ProductList {
	return &ProductList{source: source}
}

func (s *ProductList) Handle(ctx context.Context, query contract.ProductList) (contract.ProductPageView, error) {
	if query.Limit <= 0 || query.Limit > maxProductListLimit {
		return contract.ProductPageView{}, errs.Validation("BLG01", "limit must be between 1 and 100")
	}
	if query.Offset < 0 {
		return contract.ProductPageView{}, errs.Validation("BLG02", "offset must not be negative")
	}
	if query.CategoryID < 0 || query.BrandID < 0 {
		return contract.ProductPageView{}, errs.Validation("BLG04", "filter ids must be positive")
	}

	page, err := s.source.List(ctx, domain.ProductFilter{
		CategoryID: query.CategoryID,
		BrandID:    query.BrandID,
		Search:     query.Search,
		Limit:      query.Limit,
		Offset:     query.Offset,
	})
	if err != nil {
		return contract.ProductPageView{}, err
	}

	items := make([]contract.ProductView, len(page.Items))
	for i, p := range page.Items {
		items[i] = toProductView(p)
	}
	return contract.ProductPageView{
		Items:  items,
		Total:  page.Total,
		Limit:  query.Limit,
		Offset: query.Offset,
	}, nil
}

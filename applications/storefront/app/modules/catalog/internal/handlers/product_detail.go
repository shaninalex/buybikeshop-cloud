package handlers

import (
	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
	"buybikeshop/libs/go/errs"
	"context"
)

type ProductDetail struct {
	source domain.ProductSource
}

func NewProductDetail(source domain.ProductSource) *ProductDetail {
	return &ProductDetail{source}
}

func (s *ProductDetail) Handle(ctx context.Context, q contract.ProductDetail) (contract.ProductView, error) {
	if q.ID <= 0 {
		return contract.ProductView{}, errs.Validation("BLG03", "product id must be positive")
	}

	product, err := s.source.Get(ctx, q.ID)
	if err != nil {
		return contract.ProductView{}, err
	}
	return toProductView(product), nil
}

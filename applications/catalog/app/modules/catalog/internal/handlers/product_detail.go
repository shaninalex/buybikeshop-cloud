package handlers

import (
	"buybikeshop/libs/go/errs"
	"context"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

type ProductDetail struct {
	repo domain.ProductRepo
}

func NewProductDetail(repo domain.ProductRepo) *ProductDetail {
	return &ProductDetail{repo: repo}
}

func (h *ProductDetail) Handle(ctx context.Context, q contract.ProductDetail) (contract.ProductView, error) {
	if q.ID <= 0 {
		return contract.ProductView{}, errs.Validation("CAT_PRODUCT_ID", "product id must be positive")
	}

	product, err := h.repo.Get(ctx, q.ID)
	if err != nil {
		return contract.ProductView{}, err
	}
	return toProductView(product), nil
}

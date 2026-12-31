package handlers

import (
	"context"
	"slices"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/libs/go/errs"
)

const maxVariantIDs = 100

type VariantListByIDs struct {
	repo domain.VariantRepo
}

func NewVariantListByIDs(repo domain.VariantRepo) *VariantListByIDs {
	return &VariantListByIDs{repo: repo}
}

func (h *VariantListByIDs) Handle(ctx context.Context, q contract.VariantListByIDs) ([]contract.ProductVariantView, error) {
	ids := slices.Clone(q.IDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	if len(ids) == 0 || len(ids) > maxVariantIDs {
		return nil, errs.Validation("CAT_VARIANT_IDS", "ids must contain between 1 and 100 variant ids")
	}
	if ids[0] <= 0 {
		return nil, errs.Validation("CAT_VARIANT_ID", "variant ids must be positive")
	}

	variants, err := h.repo.ListByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	return mapSlice(variants, toProductVariantView), nil
}

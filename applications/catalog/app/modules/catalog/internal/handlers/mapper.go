package handlers

import (
	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

func toBrandView(b domain.Brand) contract.BrandView {
	return contract.BrandView{ID: b.ID, Title: b.Title}
}

func toCategoryView(c domain.Category) contract.CategoryView {
	return contract.CategoryView{
		ID:          c.ID,
		Title:       c.Title,
		ParentID:    c.ParentID,
		ParentTitle: c.Parent,
	}
}

func toVariantView(v domain.Variant) contract.VariantView {
	return contract.VariantView{
		ID:         v.ID,
		Title:      v.Title,
		PriceMinor: v.Price.Amount,
		Currency:   v.Price.Currency,
		SKU:        v.SKU,
		Barcode:    v.Barcode,
		CreatedAt:  v.CreatedAt,
		UpdatedAt:  v.UpdatedAt,
	}
}

func toProductVariantView(v domain.ProductVariant) contract.ProductVariantView {
	return contract.ProductVariantView{
		VariantView:  toVariantView(v.Variant),
		ProductID:    v.ProductID,
		ProductTitle: v.ProductTitle,
	}
}

func toProductView(p domain.Product) contract.ProductView {
	return contract.ProductView{
		ID:               p.ID,
		Title:            p.Title,
		Description:      p.Description,
		ShortDescription: p.ShortDescription,
		Brand:            toBrandView(p.Brand),
		Category:         toCategoryView(p.Category),
		Variants:         mapSlice(p.Variants, toVariantView),
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}

func mapSlice[S, D any](items []S, fn func(S) D) []D {
	out := make([]D, len(items))
	for i, item := range items {
		out[i] = fn(item)
	}
	return out
}

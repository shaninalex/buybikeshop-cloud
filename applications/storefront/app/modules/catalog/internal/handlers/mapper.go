package handlers

import (
	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
)

func toProductView(p domain.Product) contract.ProductView {
	variants := make([]contract.VariantView, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = contract.VariantView{
			ID:        v.ID,
			Title:     v.Title,
			Price:     contract.PriceView{Amount: v.Price.Amount, Currency: v.Price.Currency},
			SKU:       v.SKU,
			Barcode:   v.Barcode,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
		}
	}

	return contract.ProductView{
		ID:               p.ID,
		Title:            p.Title,
		ShortDescription: p.ShortDescription,
		Description:      p.Description,
		Brand:            contract.BrandView{ID: p.Brand.ID, Title: p.Brand.Title},
		Category: contract.CategoryView{
			ID:       p.Category.ID,
			Title:    p.Category.Title,
			ParentID: p.Category.ParentID,
		},
		Variants:  variants,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

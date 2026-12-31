package variant

import (
	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/libs/go/money"
)

type priceDTO struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type variantDTO struct {
	ID           int64    `json:"id"`
	ProductID    int64    `json:"product_id"`
	ProductTitle string   `json:"product_title"`
	Title        string   `json:"title"`
	SKU          string   `json:"sku,omitempty"`
	Barcode      string   `json:"barcode,omitempty"`
	Price        priceDTO `json:"price"`
}

func toVariantDTO(v contract.ProductVariantView) variantDTO {
	return variantDTO{
		ID:           v.ID,
		ProductID:    v.ProductID,
		ProductTitle: v.ProductTitle,
		Title:        v.Title,
		SKU:          v.SKU,
		Barcode:      v.Barcode,
		Price:        priceDTO{Amount: money.FormatMinor(v.PriceMinor), Currency: v.Currency},
	}
}

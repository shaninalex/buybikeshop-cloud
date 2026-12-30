package product

import (
	"fmt"
	"time"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
)

type brandDTO struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type categoryDTO struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	ParentID int64  `json:"parent_id,omitzero"`
}

type priceDTO struct {
	// Amount is a decimal string ("1299.00") so clients do not lose precision on floats.
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type variantDTO struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Price     priceDTO  `json:"price"`
	SKU       string    `json:"sku,omitempty"`
	Barcode   string    `json:"barcode,omitempty"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

type productDTO struct {
	ID               int64        `json:"id"`
	Title            string       `json:"title"`
	ShortDescription string       `json:"short_description"`
	Description      string       `json:"description"`
	Brand            brandDTO     `json:"brand"`
	Category         categoryDTO  `json:"category"`
	Variants         []variantDTO `json:"variants"`
	CreatedAt        time.Time    `json:"created_at,omitzero"`
	UpdatedAt        time.Time    `json:"updated_at,omitzero"`
}

type productPageDTO struct {
	Items  []productDTO `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

func toProductDTO(p contract.ProductView) productDTO {
	variants := make([]variantDTO, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = variantDTO{
			ID:        v.ID,
			Title:     v.Title,
			Price:     priceDTO{Amount: formatMinor(v.PriceMinor), Currency: v.Currency},
			SKU:       v.SKU,
			Barcode:   v.Barcode,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
		}
	}

	return productDTO{
		ID:               p.ID,
		Title:            p.Title,
		ShortDescription: p.ShortDescription,
		Description:      p.Description,
		Brand:            brandDTO{ID: p.Brand.ID, Title: p.Brand.Title},
		Category: categoryDTO{
			ID:       p.Category.ID,
			Title:    p.Category.Title,
			ParentID: p.Category.ParentID,
		},
		Variants:  variants,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func toProductPageDTO(page contract.ProductPageView) productPageDTO {
	items := make([]productDTO, len(page.Items))
	for i, p := range page.Items {
		items[i] = toProductDTO(p)
	}
	return productPageDTO{
		Items:  items,
		Total:  page.Total,
		Limit:  page.Limit,
		Offset: page.Offset,
	}
}

// formatMinor turns minor units into a decimal string: 129900 -> "1299.00".
func formatMinor(v int64) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

package contract

import "time"

type BrandView struct {
	ID    int64
	Title string
}

type CategoryView struct {
	ID          int64
	Title       string
	ParentID    int64
	ParentTitle string
}

type VariantView struct {
	ID         int64
	Title      string
	PriceMinor int64 // price in minor units (cents)
	Currency   string
	SKU        string
	Barcode    string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ProductView struct {
	ID               int64
	Title            string
	Description      string
	ShortDescription string
	Brand            BrandView
	Category         CategoryView
	Variants         []VariantView
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ProductPageView struct {
	Items  []ProductView
	Total  int
	Limit  int
	Offset int
}

// ProductVariantView is a variant together with the product it belongs to.
type ProductVariantView struct {
	VariantView
	ProductID    int64
	ProductTitle string
}

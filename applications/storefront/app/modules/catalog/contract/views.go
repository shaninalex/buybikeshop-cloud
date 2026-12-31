package contract

import "time"

type BrandView struct {
	ID    int64
	Title string
}

type CategoryView struct {
	ID       int64
	Title    string
	ParentID int64
}

type PriceView struct {
	Amount   string
	Currency string
}

type VariantView struct {
	ID        int64
	Title     string
	Price     PriceView
	SKU       string
	Barcode   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ProductView struct {
	ID               int64
	Title            string
	ShortDescription string
	Description      string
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
	ID           int64
	ProductID    int64
	ProductTitle string
	Title        string
	Price        PriceView
	SKU          string
	Barcode      string
}

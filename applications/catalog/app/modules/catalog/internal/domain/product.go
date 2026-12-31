package domain

import "time"

type Brand struct {
	ID    int64
	Title string
}

type Category struct {
	ID       int64
	Title    string
	ParentID int64 // 0 for a top level category
	Parent   string
}

// Money keeps the amount in minor units (cents) to avoid float rounding.
type Money struct {
	Amount   int64
	Currency string
}

type Variant struct {
	ID        int64
	ProductID int64
	Title     string
	Price     Money
	SKU       string
	Barcode   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Product struct {
	ID               int64
	Title            string
	Description      string
	ShortDescription string
	Brand            Brand
	Category         Category
	Variants         []Variant
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ProductFilter struct {
	CategoryID int64 // includes nested categories
	BrandID    int64
	Search     string // case-insensitive match by title
	Limit      int
	Offset     int
}

type ProductPage struct {
	Items []Product
	Total int
}

type ProductVariant struct {
	Variant
	ProductTitle string
}

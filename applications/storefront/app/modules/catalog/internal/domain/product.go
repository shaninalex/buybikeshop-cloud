package domain

import "time"

type Brand struct {
	ID    int64
	Title string
}

type Category struct {
	ID       int64
	Title    string
	ParentID int64
}

type Price struct {
	Amount   string
	Currency string
}

type Variant struct {
	ID        int64
	Title     string
	Price     Price
	SKU       string
	Barcode   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Product struct {
	ID               int64
	Title            string
	ShortDescription string
	Description      string
	Brand            Brand
	Category         Category
	Variants         []Variant
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ProductFilter struct {
	CategoryID int64 // 0 - any category; includes nested categories
	BrandID    int64 // 0 - any brand
	Search     string
	Limit      int
	Offset     int
}

type ProductPage struct {
	Items []Product
	Total int
}

type ProductVariant struct {
	ID           int64
	ProductID    int64
	ProductTitle string
	Title        string
	Price        Price
	SKU          string
	Barcode      string
}

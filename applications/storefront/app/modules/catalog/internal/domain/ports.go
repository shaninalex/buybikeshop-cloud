package domain

import "context"

type ProductSource interface {
	List(ctx context.Context, f ProductFilter) (ProductPage, error)
	Get(ctx context.Context, id int64) (Product, error)
}

type BrandSource interface {
	ListBrands(ctx context.Context) ([]Brand, error)
}

type CategorySource interface {
	ListCategories(ctx context.Context) ([]Category, error)
}

type VariantSource interface {
	ListVariantsByIDs(ctx context.Context, ids []int64) ([]ProductVariant, error)
}

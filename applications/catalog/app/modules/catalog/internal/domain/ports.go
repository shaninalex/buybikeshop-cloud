package domain

import "context"

type ProductRepo interface {
	List(ctx context.Context, filter ProductFilter) (ProductPage, error)
	Get(ctx context.Context, id int64) (Product, error)
}

type CategoryRepo interface {
	List(ctx context.Context) ([]Category, error)
}

type BrandRepo interface {
	List(ctx context.Context) ([]Brand, error)
}

type VariantRepo interface {
	ListByIDs(ctx context.Context, ids []int64) ([]ProductVariant, error)
}

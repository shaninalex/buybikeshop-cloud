package contract

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"context"
)

type ProductList struct {
	bus.Returns[ProductPageView]
	CategoryID int64 // 0 - any category; includes nested categories
	BrandID    int64 // 0 - any brand
	Search     string
	Limit      int
	Offset     int
}

func AskProductList(ctx context.Context, a *appcore.App, q ProductList) (ProductPageView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type ProductDetail struct {
	bus.Returns[ProductView]
	ID int64
}

func AskProductDetail(ctx context.Context, a *appcore.App, q ProductDetail) (ProductView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type CategoryList struct {
	bus.Returns[[]CategoryView]
}

func AskCategoryList(ctx context.Context, a *appcore.App, q CategoryList) ([]CategoryView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type BrandList struct {
	bus.Returns[[]BrandView]
}

func AskBrandList(ctx context.Context, a *appcore.App, q BrandList) ([]BrandView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

// VariantListByIDs omits unknown ids from the result.
type VariantListByIDs struct {
	bus.Returns[[]ProductVariantView]
	IDs []int64
}

func AskVariantListByIDs(ctx context.Context, a *appcore.App, q VariantListByIDs) ([]ProductVariantView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

package catalog

import (
	"buybikeshop/applications/storefront/app/modules/catalog/internal/datasource/catalogapi"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/handlers"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/httpclient"
	"errors"
	"log/slog"
)

type Deps struct {
	Log         *slog.Logger
	Clock       clock.Clock
	ProductsAPI *httpclient.Client
}

type Module struct {
	deps Deps

	// queries
	productList      *handlers.ProductList
	productDetail    *handlers.ProductDetail
	brandList        *handlers.BrandList
	categoryList     *handlers.CategoryList
	variantListByIDs *handlers.VariantListByIDs
}

func New(d Deps) *Module {
	source := catalogapi.New(d.ProductsAPI)

	return &Module{
		deps: d,

		// queries
		productList:      handlers.NewProductList(source),
		productDetail:    handlers.NewProductDetail(source),
		brandList:        handlers.NewBrandList(source),
		categoryList:     handlers.NewCategoryList(source),
		variantListByIDs: handlers.NewVariantListByIDs(source),
	}
}

func (m *Module) Name() string { return "catalog" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterQuery(a.Queries, m.productList.Handle),
		bus.RegisterQuery(a.Queries, m.productDetail.Handle),
		bus.RegisterQuery(a.Queries, m.brandList.Handle),
		bus.RegisterQuery(a.Queries, m.categoryList.Handle),
		bus.RegisterQuery(a.Queries, m.variantListByIDs.Handle),
	)
}

package catalog

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"errors"
	"log/slog"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/handlers"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/infra/storage"
	"buybikeshop/applications/catalog/app/platform/database"
)

type Deps struct {
	DB    *database.DB
	Log   *slog.Logger
	Clock clock.Clock
}

// Module is read only: it handles queries only. Catalog data is written by the office service.
type Module struct {
	deps Deps

	// queries
	productList      *handlers.ProductList
	productDetail    *handlers.ProductDetail
	variantListByIDs *handlers.VariantListByIDs
	categoryList     *handlers.CategoryList
	brandList        *handlers.BrandList
}

func New(d Deps) *Module {
	productRepo := storage.NewProductRepo(d.DB)
	variantRepo := storage.NewVariantRepo(d.DB)
	categoryRepo := storage.NewCategoryRepo(d.DB)
	brandRepo := storage.NewBrandRepo(d.DB)

	return &Module{
		deps: d,

		productList:      handlers.NewProductList(productRepo),
		productDetail:    handlers.NewProductDetail(productRepo),
		variantListByIDs: handlers.NewVariantListByIDs(variantRepo),
		categoryList:     handlers.NewCategoryList(categoryRepo),
		brandList:        handlers.NewBrandList(brandRepo),
	}
}

func (m *Module) Name() string { return "catalog" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterQuery(a.Queries, m.productList.Handle),
		bus.RegisterQuery(a.Queries, m.productDetail.Handle),
		bus.RegisterQuery(a.Queries, m.variantListByIDs.Handle),
		bus.RegisterQuery(a.Queries, m.categoryList.Handle),
		bus.RegisterQuery(a.Queries, m.brandList.Handle),
	)
}

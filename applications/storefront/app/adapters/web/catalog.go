package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
	"log/slog"
	"net/http"
	"strings"
)

func handleCatalogPage(resolve appcore.Resolve, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := parseCatalogFilter(r)
		if err != nil {
			fail(w, r, err)
			return
		}

		app := resolve()
		products, err := contract.AskProductList(r.Context(), app, contract.ProductList{
			CategoryID: filter.CategoryID,
			BrandID:    filter.BrandID,
			Search:     filter.Search,
			Limit:      pageSize,
			Offset:     (filter.Page - 1) * pageSize,
		})
		if err != nil {
			fail(w, r, err)
			return
		}
		brands, err := contract.AskBrandList(r.Context(), app, contract.BrandList{})
		if err != nil {
			fail(w, r, err)
			return
		}
		categories, err := contract.AskCategoryList(r.Context(), app, contract.CategoryList{})
		if err != nil {
			fail(w, r, err)
			return
		}

		getCart(r, app, log)
		page := dto.ToCatalogPage(filter, pageSize, products, brands, categories)
		render(w, r, http.StatusOK, pages.Home(page))
	}
}

func handleProductPage(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.PathInt64(r, "id")
		if err != nil {
			fail(w, r, err)
			return
		}

		product, err := contract.AskProductDetail(r.Context(), resolve(), contract.ProductDetail{ID: id})
		if err != nil {
			fail(w, r, err)
			return
		}

		page := dto.ToProductDTO(product)
		variant, _ := page.FirstVariant()
		render(w, r, http.StatusOK, pages.Product(page, variant))
	}
}

func handleProductVariantPage(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.PathInt64(r, "id")
		if err != nil {
			fail(w, r, err)
			return
		}
		variantID, err := httpx.PathInt64(r, "variant_id")
		if err != nil {
			fail(w, r, err)
			return
		}

		product, err := contract.AskProductDetail(r.Context(), resolve(), contract.ProductDetail{ID: id})
		if err != nil {
			fail(w, r, err)
			return
		}

		page := dto.ToProductDTO(product)
		variant, ok := page.VariantByID(variantID)
		if !ok {
			fail(w, r, errs.NotFound("WEB04", "product variant not found"))
			return
		}
		render(w, r, http.StatusOK, pages.Product(page, variant))
	}
}

func parseCatalogFilter(r *http.Request) (dto.CatalogFilter, error) {
	var (
		f   = dto.CatalogFilter{Search: strings.TrimSpace(r.URL.Query().Get("q"))}
		err error
	)
	if f.CategoryID, err = httpx.QueryInt64(r, "category_id"); err != nil {
		return f, err
	}
	if f.BrandID, err = httpx.QueryInt64(r, "brand_id"); err != nil {
		return f, err
	}
	if f.Page, err = httpx.QueryInt(r, "page", 1); err != nil {
		return f, err
	}
	if f.Page < 1 {
		return f, errs.Validation("WEB02", "page must be positive")
	}
	return f, nil
}

package product

import (
	"buybikeshop/libs/go/appcore"
	httpx2 "buybikeshop/libs/go/httpx"
	"net/http"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
)

const defaultLimit = 20

func Register(router *httpx2.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("GET "+prefix+"/products", handleList(resolve))
	router.Handle("GET "+prefix+"/products/{id}", handleDetail(resolve))
}

// handleList: GET /products?limit=20&offset=0&category_id=1&brand_id=2&q=trek
func handleList(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := parseListQuery(r)
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		page, err := contract.AskProductList(r.Context(), resolve(), query)
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		httpx2.JSONResponse(w, http.StatusOK, toProductPageDTO(page))
	}
}

func handleDetail(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx2.PathInt64(r, "id")
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		product, err := contract.AskProductDetail(r.Context(), resolve(), contract.ProductDetail{ID: id})
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		httpx2.JSONResponse(w, http.StatusOK, toProductDTO(product))
	}
}

// parseListQuery only converts transport values. Business limits (max limit,
// negative offset, ...) are validated by the query handler.
func parseListQuery(r *http.Request) (contract.ProductList, error) {
	var (
		q   = contract.ProductList{Search: r.URL.Query().Get("q")}
		err error
	)
	if q.Limit, err = httpx2.QueryInt(r, "limit", defaultLimit); err != nil {
		return q, err
	}
	if q.Offset, err = httpx2.QueryInt(r, "offset", 0); err != nil {
		return q, err
	}
	if q.CategoryID, err = httpx2.QueryInt64(r, "category_id"); err != nil {
		return q, err
	}
	if q.BrandID, err = httpx2.QueryInt64(r, "brand_id"); err != nil {
		return q, err
	}
	return q, nil
}

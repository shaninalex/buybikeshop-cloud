package brand

import (
	"buybikeshop/libs/go/appcore"
	httpx2 "buybikeshop/libs/go/httpx"
	"net/http"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
)

func Register(router *httpx2.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("GET "+prefix+"/brands", handleList(resolve))
}

func handleList(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		brands, err := contract.AskBrandList(r.Context(), resolve(), contract.BrandList{})
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		result := make([]brandDTO, len(brands))
		for i, b := range brands {
			result[i] = brandDTO{ID: b.ID, Title: b.Title}
		}
		httpx2.JSONResponse(w, http.StatusOK, result)
	}
}

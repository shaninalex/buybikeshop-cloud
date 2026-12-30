package category

import (
	"buybikeshop/libs/go/appcore"
	httpx2 "buybikeshop/libs/go/httpx"
	"net/http"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
)

func Register(router *httpx2.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("GET "+prefix+"/categories", handleList(resolve))
}

func handleList(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categories, err := contract.AskCategoryList(r.Context(), resolve(), contract.CategoryList{})
		if err != nil {
			httpx2.Fail(w, r, err)
			return
		}

		result := make([]categoryDTO, len(categories))
		for i, c := range categories {
			result[i] = toCategoryDTO(c)
		}
		httpx2.JSONResponse(w, http.StatusOK, result)
	}
}

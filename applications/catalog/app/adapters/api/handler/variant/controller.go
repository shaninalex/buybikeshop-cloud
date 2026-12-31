package variant

import (
	"net/http"
	"strconv"
	"strings"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
)

func Register(router *httpx.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("GET "+prefix+"/variants", handleListByIDs(resolve))
}

// handleListByIDs: GET /variants?ids=1,2,3
func handleListByIDs(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, err := parseIDs(r.URL.Query().Get("ids"))
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}

		variants, err := contract.AskVariantListByIDs(r.Context(), resolve(), contract.VariantListByIDs{IDs: ids})
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}

		items := make([]variantDTO, len(variants))
		for i, v := range variants {
			items[i] = toVariantDTO(v)
		}
		httpx.JSONResponse(w, http.StatusOK, items)
	}
}

func parseIDs(raw string) ([]int64, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, len(parts))
	for i, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, errs.Validation("INVALID_QUERY_PARAM", "ids must be comma-separated integers")
		}
		ids[i] = id
	}
	return ids, nil
}

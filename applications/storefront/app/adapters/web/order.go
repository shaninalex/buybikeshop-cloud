package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/libs/go/appcore"
	"net/http"
)

func handleOrderPage(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		order, err := contract.AskGetOrder(r.Context(), resolve(), contract.GetOrder{PublicToken: r.PathValue("public_token")})
		if err != nil {
			fail(w, r, err)
			return
		}

		// The URL alone gives access to personal data: keep it out of caches and Referer.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		render(w, r, http.StatusOK, pages.Order(dto.ToOrderDTO(order)))
	}
}

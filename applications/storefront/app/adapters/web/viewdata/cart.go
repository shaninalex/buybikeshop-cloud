package viewdata

import (
	"net/http"

	"buybikeshop/applications/storefront/app/adapters/web/dto"
	cart "buybikeshop/applications/storefront/app/modules/cart/contract"
	catalog "buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/libs/go/appcore"
)

const CartCookie = "cart_session_key"

// loadCart joins cart lines (redis) with live titles and prices (catalog API).
func loadCart(r *http.Request, app *appcore.App) (dto.CartDTO, error) {
	cookie, err := r.Cookie(CartCookie)
	if err != nil || cookie.Value == "" {
		return dto.CartDTO{}, nil
	}

	view, err := cart.AskGetCart(r.Context(), app, cart.GetCart{CartID: cookie.Value})
	if err != nil {
		return dto.CartDTO{}, err
	}
	if len(view.CartItems) == 0 {
		return dto.CartDTO{}, nil
	}

	ids := make([]int64, len(view.CartItems))
	for i, item := range view.CartItems {
		ids[i] = int64(item.VariantID)
	}
	variants, err := catalog.AskVariantListByIDs(r.Context(), app, catalog.VariantListByIDs{IDs: ids})
	if err != nil {
		return dto.CartDTO{}, err
	}
	return dto.ToCartDTO(view, variants)
}

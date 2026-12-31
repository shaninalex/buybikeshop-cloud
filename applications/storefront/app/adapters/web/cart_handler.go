package web

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/appcore"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

func getCart(r *http.Request, app *appcore.App, log *slog.Logger) {
	cookie, err := r.Cookie("cart_session_key")
	if errors.Is(err, http.ErrNoCookie) {
		return
	}
	if err != nil {
		log.Error("unable to read 'cart_session_key': %v", err.Error(), "")
		return
	}

	if cookie.Valid() != nil {
		log.Error("cookie 'cart_session_key' is invalid", cookie.Valid().Error(), "")
		return
	}

	cart, err := contract.AskGetCart(r.Context(), app, contract.GetCart{CartID: cookie.Value})
	if err != nil {
		log.Error("unable to read 'cart_session_key'", err.Error(), "")
		return
	}

	b, _ := json.Marshal(cart)
	log.Info(string(b))
}

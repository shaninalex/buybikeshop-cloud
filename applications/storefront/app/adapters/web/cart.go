package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/adapters/web/viewdata"
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"log/slog"
	"net/http"
	"strconv"
)

func handleCartPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cart, err := viewdata.Cart(r.Context())
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, pages.Cart(cart))
	}
}

func handleActionAddToCart(resolve appcore.Resolve, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		variantID, err := postFormUint(r, "variant_id")
		if err != nil {
			fail(w, r, err)
			return
		}
		quantity, err := postFormUint(r, "quantity")
		if err != nil {
			fail(w, r, err)
			return
		}

		var cartID string
		if c, err := r.Cookie(viewdata.CartCookie); err == nil {
			cartID = c.Value
		}

		app := resolve()
		cart, err := contract.ExecAddToCart(r.Context(), app, contract.AddToCart{
			CartID: cartID, ItemID: variantID, Quantity: quantity,
		})
		if err != nil {
			fail(w, r, err)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     viewdata.CartCookie,
			Value:    cart.CartID,
			Path:     "/",
			MaxAge:   7 * 24 * 60 * 60,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
	}
}

func postFormUint(r *http.Request, key string) (uint, error) {
	n, err := strconv.ParseUint(r.PostFormValue(key), 10, strconv.IntSize)
	if err != nil {
		return 0, errs.Validation("WEB03", key+" must be a positive integer")
	}
	return uint(n), nil
}

package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/adapters/web/viewdata"
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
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

		app := resolve()
		cart, err := contract.ExecAddToCart(r.Context(), app, contract.AddToCart{
			CartID: cartID(r), ItemID: variantID, Quantity: quantity,
		})
		if err != nil {
			fail(w, r, err)
			return
		}

		setCartCookie(w, cart.CartID)
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
	}
}

func handleActionUpdateCartItem(resolve appcore.Resolve) http.HandlerFunc {
	return withCart(func(w http.ResponseWriter, r *http.Request, cartID string) error {
		variantID, err := httpx.PathInt64(r, "variant_id")
		if err != nil {
			return err
		}
		quantity, err := postFormUint(r, "quantity")
		if err != nil {
			return err
		}
		if _, err := contract.ExecUpdateCartItem(r.Context(), resolve(), contract.UpdateCartItem{
			CartID: cartID, ItemID: uint(variantID), Quantity: quantity,
		}); err != nil {
			return err
		}
		setCartCookie(w, cartID)
		return nil
	})
}

func handleActionRemoveFromCart(resolve appcore.Resolve) http.HandlerFunc {
	return withCart(func(w http.ResponseWriter, r *http.Request, cartID string) error {
		variantID, err := httpx.PathInt64(r, "variant_id")
		if err != nil {
			return err
		}
		if _, err := contract.ExecRemoveFromCart(r.Context(), resolve(), contract.RemoveFromCart{
			CartID: cartID, ItemID: uint(variantID),
		}); err != nil {
			return err
		}
		setCartCookie(w, cartID)
		return nil
	})
}

func handleActionClearCart(resolve appcore.Resolve) http.HandlerFunc {
	return withCart(func(_ http.ResponseWriter, r *http.Request, cartID string) error {
		_, err := contract.ExecClearCart(r.Context(), resolve(), contract.ClearCart{CartID: cartID})
		return err
	})
}

// withCart runs action and returns to the cart page. Without a cart cookie there
// is nothing to change, so the action is skipped.
func withCart(action func(w http.ResponseWriter, r *http.Request, cartID string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if id := cartID(r); id != "" {
			if err := action(w, r, id); err != nil {
				fail(w, r, err)
				return
			}
		}
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
	}
}

func cartID(r *http.Request) string {
	c, err := r.Cookie(viewdata.CartCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func setCartCookie(w http.ResponseWriter, cartID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     viewdata.CartCookie,
		Value:    cartID,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func expireCartCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: viewdata.CartCookie, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func postFormUint(r *http.Request, key string) (uint, error) {
	n, err := strconv.ParseUint(r.PostFormValue(key), 10, strconv.IntSize)
	if err != nil {
		return 0, errs.Validation("WEB03", key+" must be a positive integer")
	}
	return uint(n), nil
}

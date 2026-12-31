package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/adapters/web/viewdata"
	cartmodule "buybikeshop/applications/storefront/app/modules/cart/contract"
	order "buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

func handleCheckoutPage() http.HandlerFunc {
	return withCheckoutCart(func(w http.ResponseWriter, r *http.Request, cart dto.CartDTO) {
		render(w, r, http.StatusOK, pages.Checkout(dto.CheckoutPage{Cart: cart}))
	})
}

func handleActionCheckout(resolve appcore.Resolve) http.HandlerFunc {
	return withCheckoutCart(func(w http.ResponseWriter, r *http.Request, cart dto.CartDTO) {
		page := dto.CheckoutPage{Cart: cart, Form: parseCheckoutForm(r)}
		if err := page.Form.Validate(); err != nil {
			if !errors.As(err, &page.Errors) {
				fail(w, r, err)
				return
			}
			render(w, r, http.StatusUnprocessableEntity, pages.Checkout(page))
			return
		}

		app := resolve()
		placed, err := order.ExecPlaceOrder(r.Context(), app, toPlaceOrder(cartID(r), cart, page.Form))
		if err != nil {
			status := httpx.StatusFromError(err)
			page.Message = err.Error()
			if status >= http.StatusInternalServerError {
				slog.ErrorContext(r.Context(), "place order failed", "error", err)
				page.Message = "We could not confirm your order. Please submit it again: it will not be placed twice."
			}
			render(w, r, status, pages.Checkout(page))
			return
		}

		if _, err := cartmodule.ExecClearCart(r.Context(), app, cartmodule.ClearCart{CartID: cartID(r)}); err != nil {
			slog.ErrorContext(r.Context(), "clear cart after order failed", "error", err)
		}
		// The next cart needs a new id: the idempotency key depends on it, so buying
		// the same items again would return this order.
		expireCartCookie(w)
		http.Redirect(w, r, "/orders/"+placed.PublicToken, http.StatusSeeOther)
	})
}

func toPlaceOrder(cartID string, cart dto.CartDTO, form dto.CheckoutForm) order.PlaceOrder {
	lines := make([]order.OrderLine, len(cart.Items))
	for i, item := range cart.Items {
		lines[i] = order.OrderLine{VariantID: item.Variant.ID, Quantity: item.Quantity}
	}
	return order.PlaceOrder{
		CartID:   cartID,
		Lines:    lines,
		Customer: order.Customer{Email: form.Email, FullName: form.FullName, Phone: form.Phone},
		Address: order.Address{
			Country:  form.Country,
			City:     form.City,
			Postcode: form.Postcode,
			Line1:    form.Line1,
			Line2:    form.Line2,
		},
	}
}

// withCheckoutCart sends visitors with an empty cart back to the cart page.
func withCheckoutCart(next func(w http.ResponseWriter, r *http.Request, cart dto.CartDTO)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cart, err := viewdata.Cart(r.Context())
		if err != nil {
			fail(w, r, err)
			return
		}
		if len(cart.Items) == 0 {
			http.Redirect(w, r, "/cart", http.StatusSeeOther)
			return
		}
		next(w, r, cart)
	}
}

func parseCheckoutForm(r *http.Request) dto.CheckoutForm {
	value := func(key string) string { return strings.TrimSpace(r.PostFormValue(key)) }
	return dto.CheckoutForm{
		Email:    value("email"),
		FullName: value("full_name"),
		Phone:    value("phone"),
		Country:  value("country"),
		City:     value("city"),
		Postcode: value("postcode"),
		Line1:    value("line1"),
		Line2:    value("line2"),
	}
}

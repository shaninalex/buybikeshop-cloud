package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/adapters/web/viewdata"
	"errors"
	"net/http"
	"strings"
)

func handleCheckoutPage() http.HandlerFunc {
	return withCheckoutCart(func(w http.ResponseWriter, r *http.Request, cart dto.CartDTO) {
		render(w, r, http.StatusOK, pages.Checkout(dto.CheckoutPage{Cart: cart}))
	})
}

func handleActionCheckout() http.HandlerFunc {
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

		// TODO: create the order via the order service, clear the cart, redirect to /orders/{public_token}.
		page.Message = "Online ordering is not available yet. No order was placed and your cart is unchanged."
		render(w, r, http.StatusServiceUnavailable, pages.Checkout(page))
	})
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

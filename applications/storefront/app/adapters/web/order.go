package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	paymentCheckInterval = 2 * time.Second
	maxPaymentChecks     = 15
)

func handleOrderPage(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		check, err := httpx.QueryInt(r, "check", 1)
		if err != nil {
			fail(w, r, err)
			return
		}
		view, err := contract.AskGetOrder(r.Context(), resolve(), contract.GetOrder{PublicToken: r.PathValue("public_token")})
		if err != nil {
			fail(w, r, err)
			return
		}

		// The query only changes the wording: the order becomes paid by the webhook,
		// which may arrive after the customer.
		order := dto.ToOrderDTO(view, time.Now(), r.URL.Query().Get("payment"))
		if order.ConfirmingPayment && check > 0 && check < maxPaymentChecks {
			w.Header().Set("Refresh", fmt.Sprintf("%d; url=%s?payment=return&check=%d",
				int(paymentCheckInterval.Seconds()), r.URL.EscapedPath(), check+1))
		}

		// The URL alone gives access to personal data: keep it out of caches and Referer.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		render(w, r, http.StatusOK, pages.Order(order))
	}
}

func handleActionPayOrder(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redirectToPayment(w, r, resolve(), r.PathValue("public_token"))
	}
}

// redirectToPayment falls back to the order page, where the customer can see the
// current status and try to pay again.
func redirectToPayment(w http.ResponseWriter, r *http.Request, app *appcore.App, publicToken string) {
	payment, err := contract.ExecStartPayment(r.Context(), app, contract.StartPayment{PublicToken: publicToken})
	switch errs.KindOf(err) {
	case errs.KindNotFound:
		fail(w, r, err)
		return
	case errs.KindConflict:
		http.Redirect(w, r, "/orders/"+publicToken, http.StatusSeeOther)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "start payment failed", "error", err)
		http.Redirect(w, r, "/orders/"+publicToken+"?payment=unavailable", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, payment.RedirectURL, http.StatusSeeOther)
}

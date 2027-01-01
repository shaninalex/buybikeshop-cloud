package payment

import (
	"io"
	"net/http"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
)

const maxBodyBytes = 64 << 10

func Register(router *httpx.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("POST "+prefix+"/payments/stripe/webhook", handleStripeWebhook(resolve))
}

func handleStripeWebhook(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: validate this is from stripe request
		payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			httpx.Fail(w, r, errs.Validation("INVALID_BODY", "cannot read request body"))
			return
		}
		err = contract.ExecHandlePaymentWebhook(r.Context(), resolve(), contract.HandlePaymentWebhook{
			Payload:   payload,
			Signature: r.Header.Get("Stripe-Signature"),
		})
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

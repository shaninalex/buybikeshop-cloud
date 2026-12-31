package order

import (
	"encoding/json"
	"net/http"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
)

const maxBodyBytes = 64 << 10

func Register(router *httpx.Mux, resolve appcore.Resolve, prefix string) {
	router.Handle("POST "+prefix+"/orders", handleCreate(resolve))
	router.Handle("GET "+prefix+"/orders/{public_token}", handleGet(resolve))
	router.Handle("POST "+prefix+"/orders/{public_token}/payment", handleStartPayment(resolve))
}

func handleCreate(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createOrderRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			httpx.Fail(w, r, errs.Validation("INVALID_BODY", "request body is not a valid order"))
			return
		}

		res, err := contract.ExecCreateOrder(r.Context(), resolve(), req.toCommand(r.Header.Get("Idempotency-Key")))
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}

		status := http.StatusOK
		if res.Created {
			status = http.StatusCreated
		}
		httpx.JSONResponse(w, status, toOrderDTO(res.Order))
	}
}

func handleGet(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		order, err := contract.AskGetOrder(r.Context(), resolve(), contract.GetOrder{PublicToken: r.PathValue("public_token")})
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		httpx.JSONResponse(w, http.StatusOK, toOrderDTO(order))
	}
}

func handleStartPayment(resolve appcore.Resolve) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payment, err := contract.ExecStartPayment(r.Context(), resolve(), contract.StartPayment{PublicToken: r.PathValue("public_token")})
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		httpx.JSONResponse(w, http.StatusOK, paymentDTO{RedirectURL: payment.RedirectURL})
	}
}

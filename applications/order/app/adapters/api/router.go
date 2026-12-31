package api

import (
	"buybikeshop/applications/order/app/adapters/api/handler/order"
	"buybikeshop/applications/order/app/adapters/api/handler/payment"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
)

const prefix = "/api/v1"

func RegisterAPIControllers(router *httpx.Mux, resolve appcore.Resolve) {
	order.Register(router, resolve, prefix)
	payment.Register(router, resolve, prefix)
}

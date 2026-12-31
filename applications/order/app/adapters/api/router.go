package api

import (
	"buybikeshop/applications/order/app/adapters/api/handler/order"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
)

const prefix = "/api/v1"

func RegisterAPIControllers(router *httpx.Mux, resolve appcore.Resolve) {
	order.Register(router, resolve, prefix)
}

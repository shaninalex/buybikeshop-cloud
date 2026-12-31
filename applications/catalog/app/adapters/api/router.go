package api

import (
	"buybikeshop/applications/catalog/app/adapters/api/handler/brand"
	"buybikeshop/applications/catalog/app/adapters/api/handler/category"
	"buybikeshop/applications/catalog/app/adapters/api/handler/product"
	"buybikeshop/applications/catalog/app/adapters/api/handler/variant"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
)

const prefix = "/api/v1"

func RegisterAPIControllers(router *httpx.Mux, resolve appcore.Resolve) {
	product.Register(router, resolve, prefix)
	variant.Register(router, resolve, prefix)
	category.Register(router, resolve, prefix)
	brand.Register(router, resolve, prefix)
}

package bootstrap

import (
	"buybikeshop/applications/order/app/modules/order"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/database"
	"buybikeshop/libs/go/httpclient"
	"log/slog"
	"time"
)

type buildModulesDeps struct {
	Log        *slog.Logger
	Clock      clock.Clock
	DB         *database.DB
	CatalogAPI *httpclient.Client
	ExpiryTTL  time.Duration
	Stripe     order.StripeConfig
}

func buildModules(d buildModulesDeps) []appcore.Module {
	return []appcore.Module{
		order.New(order.Deps{
			DB:         d.DB,
			Log:        d.Log,
			Clock:      d.Clock,
			CatalogAPI: d.CatalogAPI,
			ExpiryTTL:  d.ExpiryTTL,
			Stripe:     d.Stripe,
		}),
	}
}

package bootstrap

import (
	"buybikeshop/applications/storefront/app/modules/cart"
	"buybikeshop/applications/storefront/app/modules/catalog"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/httpclient"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type buildModulesDeps struct {
	Log         *slog.Logger
	Clock       clock.Clock
	ProductsAPI *httpclient.Client
	Redis       *redis.Client
}

func buildModules(d buildModulesDeps) ([]appcore.Module, error) {
	catalogModule := catalog.New(catalog.Deps{
		Log:         d.Log,
		Clock:       d.Clock,
		ProductsAPI: d.ProductsAPI,
	})

	cartModule := cart.New(cart.Deps{
		Log:   d.Log,
		Clock: d.Clock,
		Redis: d.Redis,
	})

	modules := []appcore.Module{
		catalogModule,
		cartModule,
	}

	return modules, nil
}

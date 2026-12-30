package bootstrap

import (
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/clock"
	"log/slog"

	"buybikeshop/applications/catalog/app/modules/catalog"
	"buybikeshop/applications/catalog/app/platform/database"
)

type buildModulesDeps struct {
	Log   *slog.Logger
	Clock clock.Clock
	DB    *database.DB
}

func buildModules(d buildModulesDeps) ([]appcore.Module, error) {
	catalogModule := catalog.New(catalog.Deps{
		DB:    d.DB,
		Log:   d.Log,
		Clock: d.Clock,
	})

	return []appcore.Module{catalogModule}, nil
}

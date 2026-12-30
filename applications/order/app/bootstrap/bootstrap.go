package bootstrap

import (
	"buybikeshop/applications/catalog/app/platform/database"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/telemetry"
	"log/slog"
)

type Instance struct {
	Config    Config
	Core      *appcore.App
	Log       *slog.Logger
	Clock     clock.Clock
	Telemetry *telemetry.Telemetry
	DB        *database.DB

	modules []appcore.Module
}

func New(cfg Config) (inst *Instance, err error) {
	return inst, err
}

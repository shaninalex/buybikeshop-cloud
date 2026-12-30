package order

import (
	"buybikeshop/applications/catalog/app/platform/database"
	"buybikeshop/libs/go/clock"
	"log/slog"
)

type Deps struct {
	DB    *database.DB
	Log   *slog.Logger
	Clock clock.Clock
}

type Module struct {
	debs Deps
}

func New() (*Module, error) {
	return nil, nil
}

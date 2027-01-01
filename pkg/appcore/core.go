package appcore

import (
	bus2 "buybikeshop/pkg/appcore/bus"
)

type App struct {
	Commands *bus2.CommandBus
	Queries  *bus2.QueryBus
}

type Resolve func() *App

type Module interface {
	Name() string
	Register(a *App) error
}

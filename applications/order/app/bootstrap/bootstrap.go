package bootstrap

import (
	"buybikeshop/applications/order/app/modules/order"
	"buybikeshop/pkg/appcore"
	bus2 "buybikeshop/pkg/appcore/bus"
	"buybikeshop/pkg/clock"
	"buybikeshop/pkg/httpclient"
	"buybikeshop/pkg/messaging"
	"buybikeshop/pkg/outbox"
	telemetry2 "buybikeshop/pkg/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"buybikeshop/pkg/database"
)

// Instance - is the application instance. It links everything together
type Instance struct {
	Config    Config
	Core      *appcore.App
	Log       *slog.Logger
	Clock     clock.Clock
	Telemetry *telemetry2.Telemetry
	DB        *database.DB

	publisher *messaging.Publisher
	relay     *outbox.Relay
	modules   []appcore.Module
}

func New(cfg Config) (inst *Instance, err error) {
	log := slog.New(telemetry2.WrapLogHandler(slog.NewTextHandler(os.Stderr, nil)))
	slog.SetDefault(log)
	clk := clock.System()

	tel, err := telemetry2.New(context.Background(), cfg.Telemetry)
	if err != nil {
		return nil, fmt.Errorf("telemetry: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tel.Shutdown(context.Background()))
		}
	}()

	mp := tel.MeterProvider()
	tp := tel.TracerProvider()
	commandMetrics, err := telemetry2.BusMetrics(mp, telemetry2.BusCommand)
	if err != nil {
		return nil, err
	}
	queryMetrics, err := telemetry2.BusMetrics(mp, telemetry2.BusQuery)
	if err != nil {
		return nil, err
	}

	app := &appcore.App{
		Commands: bus2.NewCommandBus(telemetry2.BusTracing(tp, telemetry2.BusCommand), commandMetrics),
		Queries:  bus2.NewQueryBus(telemetry2.BusTracing(tp, telemetry2.BusQuery), queryMetrics),
	}

	dbCfg := cfg.Database
	if dbCfg.TracerProvider == nil {
		dbCfg.TracerProvider = tp
	}
	db, err := database.New(context.Background(), dbCfg)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			db.Close()
		}
	}()

	catalogAPI, err := httpclient.New(httpclient.Config{
		BaseURL:        cfg.CatalogAPI.BaseURL,
		Timeout:        cfg.CatalogAPI.Timeout,
		Retries:        cfg.CatalogAPI.Retries,
		UserAgent:      serviceName,
		MeterProvider:  mp,
		TracerProvider: tp,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog api client: %w", err)
	}

	// It connects on first use, so the service works while RabbitMQ is down.
	publisher, err := messaging.NewPublisher(messaging.Config{
		URL:            cfg.RabbitMQURL,
		Name:           serviceName,
		MeterProvider:  mp,
		TracerProvider: tp,
	})
	if err != nil {
		return nil, err
	}
	relay, err := outbox.NewRelay(outbox.RelayConfig{
		DB:            db,
		Schema:        order.Schema,
		Publisher:     publisher,
		Log:           log,
		MeterProvider: mp,
	})
	if err != nil {
		return nil, err
	}

	modules := buildModules(buildModulesDeps{log, clk, db, catalogAPI, cfg.OrderExpiryTTL, cfg.Stripe})

	for _, m := range modules {
		if err := m.Register(app); err != nil {
			return nil, fmt.Errorf("register module %s: %w", m.Name(), err)
		}
	}

	app.Commands.Seal()
	app.Queries.Seal()

	return &Instance{
		Config:    cfg,
		Core:      app,
		Log:       log,
		Clock:     clk,
		Telemetry: tel,
		DB:        db,

		publisher: publisher,
		relay:     relay,
		modules:   modules,
	}, nil
}

func (i *Instance) Shutdown(ctx context.Context) error {
	i.publisher.Close()
	i.DB.Close()
	return i.Telemetry.Shutdown(ctx)
}

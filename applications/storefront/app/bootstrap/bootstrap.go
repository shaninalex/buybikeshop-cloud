package bootstrap

import (
	"buybikeshop/libs/go/appcore"
	bus2 "buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"buybikeshop/libs/go/httpclient"
	"buybikeshop/libs/go/redisx"
	telemetry2 "buybikeshop/libs/go/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
)

// Instance - is the application instance. It links everything together
type Instance struct {
	Config    Config
	Core      *appcore.App
	Log       *slog.Logger
	Clock     clock.Clock
	Telemetry *telemetry2.Telemetry
	Redis     *redis.Client

	modules []appcore.Module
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

	productsAPI, err := httpclient.New(httpclient.Config{
		BaseURL:        cfg.ProductAPI.BaseURL,
		Timeout:        cfg.ProductAPI.Timeout,
		Retries:        cfg.ProductAPI.Retries,
		UserAgent:      "buybikeshop/applications/storefront",
		MeterProvider:  mp,
		TracerProvider: tp,
	})
	if err != nil {
		return nil, fmt.Errorf("products api client: %w", err)
	}

	ordersAPI, err := httpclient.New(httpclient.Config{
		BaseURL:        cfg.OrderAPI.BaseURL,
		Timeout:        cfg.OrderAPI.Timeout,
		Retries:        cfg.OrderAPI.Retries,
		UserAgent:      "buybikeshop/applications/storefront",
		MeterProvider:  mp,
		TracerProvider: tp,
	})
	if err != nil {
		return nil, fmt.Errorf("orders api client: %w", err)
	}

	redisCfg := cfg.Redis
	redisCfg.MeterProvider = mp
	redisCfg.TracerProvider = tp
	redisClient, err := redisx.New(redisCfg)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, redisClient.Close())
		}
	}()

	modules, err := buildModules(buildModulesDeps{log, clk, productsAPI, ordersAPI, redisClient})
	if err != nil {
		panic(err)
	}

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
		Redis:     redisClient,

		modules: modules,
	}, nil
}

func (i *Instance) Shutdown(ctx context.Context) error {
	return errors.Join(i.Redis.Close(), i.Telemetry.Shutdown(ctx))
}

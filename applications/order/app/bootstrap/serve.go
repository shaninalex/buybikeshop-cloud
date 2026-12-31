package bootstrap

import (
	"buybikeshop/applications/order/app/adapters/api"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
	middlewares2 "buybikeshop/libs/go/httpx/middlewares"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

const httpShutdownTimeout = 15 * time.Second

func serveCmd(instance func() *Instance) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run http server",
		RunE: func(cmd *cobra.Command, args []string) error {
			app := instance()

			// fail fast: the pool connects lazily, check the database before accepting requests
			if err := app.DB.Ping(cmd.Context()); err != nil {
				return fmt.Errorf("database: %w", err)
			}

			resolve := appcore.Resolve(func() *appcore.App { return app.Core })

			metrics, err := middlewares2.Metrics(app.Telemetry.MeterProvider())
			if err != nil {
				return err
			}

			router := httpx.NewServeMux()
			router.Use(middlewares2.Tracing(app.Telemetry.TracerProvider()))
			router.Use(metrics)
			router.Use(middlewares2.Logging(app.Log))
			router.Use(middlewares2.Recovery(app.Log))
			api.RegisterAPIControllers(router, resolve)

			main, err := httpx.Listen("main", app.Config.HTTP.Addr, router)
			if err != nil {
				return err
			}
			admin, err := httpx.Listen("admin", app.Config.HTTP.AdminAddr, app.Telemetry.AdminHandler())
			if err != nil {
				_ = main.Close()
				return err
			}

			// The job must stop before the caller closes the database.
			jobsCtx, stopJobs := context.WithCancel(cmd.Context())
			var jobs sync.WaitGroup
			jobs.Go(func() { app.cancelExpiredOrders(jobsCtx) })
			defer jobs.Wait()
			defer stopJobs()

			return httpx.Serve(cmd.Context(), app.Log, httpShutdownTimeout, main, admin)
		},
	}
}

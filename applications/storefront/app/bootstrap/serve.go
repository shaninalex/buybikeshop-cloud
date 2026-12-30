package bootstrap

import (
	"buybikeshop/applications/storefront/app/adapters/web"
	"buybikeshop/libs/go/appcore"
	httpx2 "buybikeshop/libs/go/httpx"
	middlewares2 "buybikeshop/libs/go/httpx/middlewares"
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
			resolve := appcore.Resolve(func() *appcore.App { return app.Core })

			metrics, err := middlewares2.Metrics(app.Telemetry.MeterProvider())
			if err != nil {
				return err
			}

			router := httpx2.NewServeMux()
			router.Use(middlewares2.Tracing(app.Telemetry.TracerProvider()))
			router.Use(metrics)
			router.Use(middlewares2.Logging(app.Log))
			router.Use(middlewares2.Recovery(app.Log))
			web.RegisterWebRoutes(router, resolve, app.Log)

			main, err := httpx2.Listen("main", app.Config.HTTP.Addr, router)
			if err != nil {
				return err
			}
			admin, err := httpx2.Listen("admin", app.Config.HTTP.AdminAddr, app.Telemetry.AdminHandler())
			if err != nil {
				_ = main.Close()
				return err
			}

			return httpx2.Serve(cmd.Context(), app.Log, httpShutdownTimeout, main, admin)
		},
	}
}

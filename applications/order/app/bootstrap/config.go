package bootstrap

import (
	"buybikeshop/applications/catalog/app/platform/database"
	"buybikeshop/libs/go/httpx"
	"buybikeshop/libs/go/telemetry"
)

const serviceName = "buybikeshop/applications/catalog"

// Version is set at build time:
//
//	go build -ldflags "-X buybikeshop/applications/catalog/app/bootstrap.Version=1.2.3"
var Version = "dev"

type Config struct {
	HTTP      httpx.HTTPConfig
	Database  database.Config
	Telemetry telemetry.Config
}

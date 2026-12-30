package bootstrap

import (
	"buybikeshop/applications/catalog/app/platform/database"
	"buybikeshop/libs/go/httpx"
	"buybikeshop/libs/go/secure"
	"buybikeshop/libs/go/telemetry"
	"fmt"
	"os"
	"strconv"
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

const (
	// Non-secret runtime configuration (environment variables).
	envHTTPAddr         = "HTTP_ADDR"
	envAdminAddr        = "ADMIN_ADDR"
	envDatabaseMaxConns = "DATABASE_MAX_CONNS"
	// Standard OpenTelemetry variables.
	envMetricsExporter   = "OTEL_METRICS_EXPORTER"   // prometheus | otlp | none
	envTracesExporter    = "OTEL_TRACES_EXPORTER"    // otlp | none
	envTracesSampleRatio = "OTEL_TRACES_SAMPLER_ARG" // optional float in [0, 1]

	// Secret configuration (resolved via secure.Source: DATABASE_URL_FILE,
	// DATABASE_URL, or a secret manager such as Vault).
	// Example: postgres://user_catalog:<password>@localhost:5432/bbs_main_db?sslmode=disable
	secretDatabaseURL = "DATABASE_URL"
)

// LoadConfig loads non-secret settings from the process environment and secrets
// from the default secret source (mounted *_FILE or environment variable).
func LoadConfig() (Config, error) {
	return LoadConfigWith(os.Getenv, secure.EnvSource())
}

// LoadConfigWith loads configuration using explicit environment and secret
// lookups, keeping secret delivery (env, mounted files, Vault) decoupled from
// the application's config schema.
func LoadConfigWith(lookupEnv func(string) string, secrets secure.Source) (Config, error) {
	if lookupEnv == nil {
		lookupEnv = os.Getenv
	}
	if secrets == nil {
		secrets = secure.EnvSourceWith(lookupEnv)
	}

	dbURL, err := secure.Required(secrets, secretDatabaseURL)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTP: httpx.HTTPConfig{
			Addr:      envOr(lookupEnv, envHTTPAddr, ":8080"),
			AdminAddr: envOr(lookupEnv, envAdminAddr, ":9090"),
		},
		Database: database.Config{
			URL:      dbURL,
			ReadOnly: true,
		},
		Telemetry: telemetry.Config{
			ServiceName:    serviceName,
			ServiceVersion: Version,
			Exporter:       telemetry.ExporterPrometheus,
			TraceExporter:  telemetry.TraceExporterNone,
		},
	}

	if v := lookupEnv(envMetricsExporter); v != "" {
		cfg.Telemetry.Exporter = telemetry.Exporter(v)
	}
	if v := lookupEnv(envTracesExporter); v != "" {
		cfg.Telemetry.TraceExporter = telemetry.TraceExporter(v)
	}
	if v := lookupEnv(envTracesSampleRatio); v != "" {
		r, err := strconv.ParseFloat(v, 64)
		if err != nil || r < 0 || r > 1 {
			return Config{}, fmt.Errorf("%s: must be a float between 0 and 1", envTracesSampleRatio)
		}
		cfg.Telemetry.TraceSampleRatio = r
	}

	if v := lookupEnv(envDatabaseMaxConns); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("%s: must be a positive integer", envDatabaseMaxConns)
		}
		cfg.Database.MaxConns = int32(n)
	}

	return cfg, nil
}

func envOr(lookup func(string) string, key, fallback string) string {
	if v := lookup(key); v != "" {
		return v
	}
	return fallback
}

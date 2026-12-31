package bootstrap

import (
	"buybikeshop/libs/go/httpx"
	"buybikeshop/libs/go/redisx"
	"buybikeshop/libs/go/secure"
	"buybikeshop/libs/go/telemetry"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

const serviceName = "buybikeshop/applications/storefront"

// Version is set at build time:
//
//	go build -ldflags "-X buybikeshop/applications/storefront/app/bootstrap.Version=1.2.3"
var Version = "dev"

type Config struct {
	HTTP       httpx.HTTPConfig
	ProductAPI RemoteAPIConfig
	OrderAPI   RemoteAPIConfig
	Redis      redisx.Config
	Telemetry  telemetry.Config
}

type RemoteAPIConfig struct {
	BaseURL string
	Timeout time.Duration
	Retries int
}

const (
	// Non-secret runtime configuration (environment variables).
	envHTTPAddr           = "HTTP_ADDR"
	envAdminAddr          = "ADMIN_ADDR"
	envProductsAPIURL     = "PRODUCTS_API_URL"
	envProductsAPITimeout = "PRODUCTS_API_TIMEOUT"
	envOrdersAPIURL       = "ORDERS_API_URL"
	envOrdersAPITimeout   = "ORDERS_API_TIMEOUT"
	// Standard OpenTelemetry variables.
	envMetricsExporter   = "OTEL_METRICS_EXPORTER"   // prometheus | otlp | none
	envTracesExporter    = "OTEL_TRACES_EXPORTER"    // otlp | none
	envTracesSampleRatio = "OTEL_TRACES_SAMPLER_ARG" // optional float in [0, 1]

	// Secret configuration (resolved via secure.Source: REDIS_URL_FILE,
	// REDIS_URL, or a secret manager such as Vault).
	// Example: redis://:<password>@localhost:6379/0
	secretRedisURL = "REDIS_URL"
)

// LoadConfig loads non-secret settings from the process environment and secrets
// from the default secret source.
func LoadConfig() (Config, error) {
	return LoadConfigWith(os.Getenv, secure.EnvSource())
}

// LoadConfigWith loads configuration using explicit environment and secret
// lookups, keeping secret delivery decoupled from the service's config schema.
func LoadConfigWith(lookupEnv func(string) string, secrets secure.Source) (Config, error) {
	if lookupEnv == nil {
		lookupEnv = os.Getenv
	}
	if secrets == nil {
		secrets = secure.EnvSourceWith(lookupEnv)
	}

	redisURL, err := secure.Required(secrets, secretRedisURL)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTP: httpx.HTTPConfig{
			Addr:      envOr(lookupEnv, envHTTPAddr, ":8080"),
			AdminAddr: envOr(lookupEnv, envAdminAddr, ":9090"),
		},
		ProductAPI: RemoteAPIConfig{
			BaseURL: lookupEnv(envProductsAPIURL),
			Timeout: 5 * time.Second,
			Retries: 2,
		},
		OrderAPI: RemoteAPIConfig{
			BaseURL: lookupEnv(envOrdersAPIURL),
			// The order service calls the catalog itself, so it needs more time.
			Timeout: 10 * time.Second,
			Retries: 2,
		},
		Redis: redisx.Config{URL: redisURL},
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

	if cfg.ProductAPI.BaseURL == "" {
		return Config{}, errors.New(envProductsAPIURL + " is not set")
	}
	if cfg.OrderAPI.BaseURL == "" {
		return Config{}, errors.New(envOrdersAPIURL + " is not set")
	}

	for key, target := range map[string]*time.Duration{
		envProductsAPITimeout: &cfg.ProductAPI.Timeout,
		envOrdersAPITimeout:   &cfg.OrderAPI.Timeout,
	} {
		if v := lookupEnv(key); v != "" {
			d, err := time.ParseDuration(v)
			if err != nil || d <= 0 {
				return Config{}, fmt.Errorf("%s: must be a positive duration", key)
			}
			*target = d
		}
	}

	return cfg, nil
}

func envOr(lookup func(string) string, key, fallback string) string {
	if v := lookup(key); v != "" {
		return v
	}
	return fallback
}

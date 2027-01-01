package bootstrap

import (
	"buybikeshop/applications/order/app/modules/order"
	"buybikeshop/pkg/database"
	"buybikeshop/pkg/httpx"
	"buybikeshop/pkg/secure"
	"buybikeshop/pkg/telemetry"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

const serviceName = "buybikeshop/applications/order"

// Version is set at build time:
//
//	go build -ldflags "-X buybikeshop/applications/order/app/bootstrap.Version=1.2.3"
var Version = "dev"

type Config struct {
	HTTP      httpx.HTTPConfig
	Database  database.Config
	Telemetry telemetry.Config

	CatalogAPI     RemoteAPIConfig
	OrderExpiryTTL time.Duration
	Stripe         order.StripeConfig
	RabbitMQURL    secure.Secret
}

type RemoteAPIConfig struct {
	BaseURL string
	Timeout time.Duration
	Retries int
}

const (
	// Non-secret runtime configuration (environment variables).
	envHTTPAddr          = "HTTP_ADDR"
	envAdminAddr         = "ADMIN_ADDR"
	envDatabaseMaxConns  = "DATABASE_MAX_CONNS"
	envCatalogAPIURL     = "CATALOG_API_URL"
	envCatalogAPITimeout = "CATALOG_API_TIMEOUT"
	envStorefrontURL     = "STOREFRONT_URL"
	envOrderExpiryTTL    = "ORDER_EXPIRY_TTL"
	// Standard OpenTelemetry variables.
	envMetricsExporter   = "OTEL_METRICS_EXPORTER"   // prometheus | otlp | none
	envTracesExporter    = "OTEL_TRACES_EXPORTER"    // otlp | none
	envTracesSampleRatio = "OTEL_TRACES_SAMPLER_ARG" // optional float in [0, 1]

	// Secret configuration (resolved via secure.Source: DATABASE_URL_FILE,
	// DATABASE_URL, or a secret manager such as Vault).
	// Example: postgres://user_orders:<password>@localhost:5432/bbs_main_db?sslmode=disable
	secretDatabaseURL   = "DATABASE_URL"
	secretRabbitMQURL   = "RABBITMQ_URL"
	secretStripeKey     = "STRIPE_SECRET_KEY"
	secretStripeWebhook = "STRIPE_WEBHOOK_SECRET"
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

	rabbitURL, err := secure.Required(secrets, secretRabbitMQURL)
	if err != nil {
		return Config{}, err
	}
	stripeKey, err := secure.Required(secrets, secretStripeKey)
	if err != nil {
		return Config{}, err
	}
	stripeWebhook, err := secure.Required(secrets, secretStripeWebhook)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTP: httpx.HTTPConfig{
			Addr:      envOr(lookupEnv, envHTTPAddr, ":8080"),
			AdminAddr: envOr(lookupEnv, envAdminAddr, ":9090"),
		},
		Database: database.Config{URL: dbURL},
		CatalogAPI: RemoteAPIConfig{
			BaseURL: lookupEnv(envCatalogAPIURL),
			Timeout: 5 * time.Second,
			Retries: 2,
		},
		OrderExpiryTTL: 2 * time.Hour,
		RabbitMQURL:    rabbitURL,
		Stripe: order.StripeConfig{
			SecretKey:     stripeKey,
			WebhookSecret: stripeWebhook,
			StorefrontURL: lookupEnv(envStorefrontURL),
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

	if cfg.CatalogAPI.BaseURL == "" {
		return Config{}, errors.New(envCatalogAPIURL + " is not set")
	}
	if cfg.Stripe.StorefrontURL == "" {
		return Config{}, errors.New(envStorefrontURL + " is not set")
	}
	for key, target := range map[string]*time.Duration{
		envCatalogAPITimeout: &cfg.CatalogAPI.Timeout,
		envOrderExpiryTTL:    &cfg.OrderExpiryTTL,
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

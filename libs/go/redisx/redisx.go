package redisx

import (
	"buybikeshop/libs/go/secure"
	"errors"
	"fmt"
	"net/url"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	// URL is a redis connection string, e.g. redis://user:password@localhost:6379/0.
	// Pool size and timeouts can be set in its query: ?pool_size=20&read_timeout=1s
	URL secure.Secret

	MeterProvider  metric.MeterProvider
	TracerProvider trace.TracerProvider
}

// New creates a client with a connection pool. Connections are opened lazily, so
// New does not fail when redis is down - call Ping to check it.
func New(cfg Config) (*redis.Client, error) {
	if cfg.URL.IsEmpty() {
		return nil, errors.New("redisx: url is empty")
	}

	opts, err := redis.ParseURL(cfg.URL.Reveal())
	if err != nil {
		// url.Error contains the whole URL, including the password.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("redisx: parse url: %w", err)
	}

	// Redis Enterprise feature. When enabled, NewClient blocks on a DNS lookup.
	opts.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}

	client := redis.NewClient(opts)
	if err := instrument(client, cfg); err != nil {
		return nil, errors.Join(fmt.Errorf("redisx: %w", err), client.Close())
	}
	return client, nil
}

func instrument(client *redis.Client, cfg Config) error {
	if cfg.TracerProvider != nil {
		err := redisotel.InstrumentTracing(client,
			redisotel.WithTracerProvider(cfg.TracerProvider),
			// Keys may contain session ids, so commands must not get into spans.
			redisotel.WithDBStatement(false),
		)
		if err != nil {
			return fmt.Errorf("tracing: %w", err)
		}
	}
	if cfg.MeterProvider != nil {
		err := redisotel.InstrumentMetrics(client,
			redisotel.WithMeterProvider(cfg.MeterProvider),
			redisotel.WithSemConvCompliantMetrics(true),
		)
		if err != nil {
			return fmt.Errorf("metrics: %w", err)
		}
	}
	return nil
}

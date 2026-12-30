package redisx_test

import (
	"buybikeshop/libs/go/redisx"
	"buybikeshop/libs/go/secure"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestNew(t *testing.T) {
	t.Run("applies the url without connecting", func(t *testing.T) {
		client, err := redisx.New(redisx.Config{URL: "redis://user:pass@redis.local:6380/2?pool_size=7"})
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })

		opts := client.Options()
		require.Equal(t, "redis.local:6380", opts.Addr)
		require.Equal(t, "user", opts.Username)
		require.Equal(t, "pass", opts.Password)
		require.Equal(t, 2, opts.DB)
		require.Equal(t, 7, opts.PoolSize)
	})

	t.Run("rejects an empty url", func(t *testing.T) {
		_, err := redisx.New(redisx.Config{})
		require.ErrorContains(t, err, "url is empty")
	})

	t.Run("does not leak the password of an invalid url", func(t *testing.T) {
		for _, u := range []string{"redis://:hunter2@host:bad-port", "http://:hunter2@host", "redis://:hunter2@host/%zz"} {
			_, err := redisx.New(redisx.Config{URL: secure.Secret(u)})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "hunter2")
		}
	})
}

func TestTracingOmitsKeys(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })

	client, err := redisx.New(redisx.Config{
		URL:            "redis://127.0.0.1:1?max_retries=-1&dial_timeout=100ms",
		TracerProvider: tp,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	require.Error(t, client.HGetAll(context.Background(), "cart:session-id").Err())

	names := make([]string, 0)
	for _, s := range exporter.GetSpans() {
		names = append(names, s.Name)
		for _, a := range s.Attributes {
			require.NotContains(t, a.Value.Emit(), "session-id")
		}
	}
	require.Contains(t, names, "hgetall")
}

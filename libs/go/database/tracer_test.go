package database

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestQueryTracer(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })

	connCfg, err := pgx.ParseConfig("postgres://user:pass@db.local:5432/bbs_main_db")
	require.NoError(t, err)
	qt := newQueryTracer(tp, connCfg)

	t.Run("records SELECT span without leaking bind args", func(t *testing.T) {
		exporter.Reset()
		ctx := qt.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{
			SQL:  "select id, title from catalog.store_products where id = $1",
			Args: []any{"secret-arg"},
		})
		qt.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{})

		spans := exporter.GetSpans()
		require.Len(t, spans, 1)
		s := spans[0]
		require.Equal(t, "SELECT", s.Name)
		require.Equal(t, trace.SpanKindClient, s.SpanKind)
		require.Equal(t, codes.Unset, s.Status.Code)

		attrs := make(map[string]attribute.Value)
		for _, a := range s.Attributes {
			attrs[string(a.Key)] = a.Value
			require.NotContains(t, a.Value.Emit(), "secret-arg")
		}
		require.Equal(t, "postgresql", attrs["db.system.name"].AsString())
		require.Equal(t, "bbs_main_db", attrs["db.namespace"].AsString())
		require.Equal(t, "db.local", attrs["server.address"].AsString())
		require.Equal(t, int64(5432), attrs["server.port"].AsInt64())
		require.Equal(t, "SELECT", attrs["db.operation.name"].AsString())
	})

	t.Run("does not mark pgx.ErrNoRows as span error", func(t *testing.T) {
		exporter.Reset()
		ctx := qt.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{
			SQL: "SELECT 1",
		})
		qt.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: pgx.ErrNoRows})

		spans := exporter.GetSpans()
		require.Len(t, spans, 1)
		require.Equal(t, codes.Unset, spans[0].Status.Code)
	})

	t.Run("marks database errors on the span", func(t *testing.T) {
		exporter.Reset()
		ctx := qt.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{
			SQL: "SELECT 1",
		})
		qt.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: errors.New("connection lost")})

		spans := exporter.GetSpans()
		require.Len(t, spans, 1)
		require.Equal(t, codes.Error, spans[0].Status.Code)
	})
}

package database

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "buybikeshop/applications/catalog/app/platform/database"

type queryTracer struct {
	tracer   trace.Tracer
	database string
	host     string
	port     uint16
}

func newQueryTracer(tp trace.TracerProvider, connCfg *pgx.ConnConfig) *queryTracer {
	t := &queryTracer{
		tracer: tp.Tracer(tracerName),
	}
	if connCfg != nil {
		t.database = connCfg.Database
		t.host = connCfg.Host
		t.port = connCfg.Port
	}
	return t
}

func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	op := sqlOperation(data.SQL)
	attrs := []attribute.KeyValue{
		semconv.DBSystemNamePostgreSQL,
		semconv.DBOperationName(op),
		semconv.DBQueryText(data.SQL),
	}
	if t.database != "" {
		attrs = append(attrs, semconv.DBNamespace(t.database))
	}
	if t.host != "" {
		attrs = append(attrs, semconv.ServerAddress(t.host))
	}
	if t.port > 0 {
		attrs = append(attrs, semconv.ServerPort(int(t.port)))
	}

	ctx, _ = t.tracer.Start(ctx, op,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attrs...),
	)
	return ctx
}

func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	span := trace.SpanFromContext(ctx)
	if data.Err != nil && !errors.Is(data.Err, pgx.ErrNoRows) {
		span.RecordError(data.Err)
		span.SetStatus(codes.Error, data.Err.Error())
	}
	span.End()
}

func sqlOperation(sql string) string {
	fields := strings.Fields(sql)
	if len(fields) == 0 {
		return "SQL"
	}
	return strings.ToUpper(fields[0])
}

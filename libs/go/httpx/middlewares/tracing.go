package middlewares

import (
	"fmt"
	"net/http"
	"strconv"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/semconv/v1.43.0/httpconv"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const tracerName = "buybikeshop/libs/go/httpx"

var defaultPropagator = propagation.NewCompositeTextMapPropagator(
	propagation.TraceContext{},
	propagation.Baggage{},
)

// Tracing extracts incoming W3C trace context from request headers, starts a
// server span named after the matched route pattern (never the raw URL path),
// and records HTTP semantic attributes and 5xx/panic errors.
func Tracing(tp trace.TracerProvider) func(http.Handler) http.Handler {
	if tp == nil {
		tp = noop.NewTracerProvider()
	}
	tracer := tp.Tracer(tracerName)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := defaultPropagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))

			method := requestMethod(r.Method)
			route := routeOf(r.Pattern)
			spanName := string(method)
			if route != "" {
				spanName = string(method) + " " + route
			}

			attrs := []attribute.KeyValue{
				semconv.HTTPRequestMethodKey.String(string(method)),
				semconv.URLScheme(requestScheme(r)),
				semconv.URLPath(r.URL.Path),
			}
			if method == httpconv.RequestMethodOther {
				attrs = append(attrs, semconv.HTTPRequestMethodOriginal(r.Method))
			}
			if route != "" {
				attrs = append(attrs, semconv.HTTPRoute(route))
			}

			ctx, span := tracer.Start(ctx, spanName,
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(attrs...),
			)

			rec := newStatusRecorder(w)
			defer func() {
				if p := recover(); p != nil {
					span.SetAttributes(
						semconv.HTTPResponseStatusCode(http.StatusInternalServerError),
						semconv.ErrorTypeKey.String("panic"),
					)
					span.RecordError(fmt.Errorf("panic: %v", p))
					span.SetStatus(codes.Error, "panic")
					span.End()
					panic(p)
				}

				span.SetAttributes(semconv.HTTPResponseStatusCode(rec.status))
				if rec.status >= http.StatusInternalServerError {
					span.SetAttributes(semconv.ErrorTypeKey.String(strconv.Itoa(rec.status)))
					span.SetStatus(codes.Error, http.StatusText(rec.status))
				}
				span.End()
			}()

			next.ServeHTTP(rec, r.WithContext(ctx))
		})
	}
}

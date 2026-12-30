package middlewares_test

import (
	"buybikeshop/libs/go/httpx"
	middlewares2 "buybikeshop/libs/go/httpx/middlewares"
	"buybikeshop/libs/go/telemetry"
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func spanAttr(s tracetest.SpanStub, key string) (attribute.Value, bool) {
	for _, a := range s.Attributes {
		if string(a.Key) == key {
			return a.Value, true
		}
	}
	return attribute.Value{}, false
}

var _ = Describe("Tracing", func() {
	var (
		exporter *tracetest.InMemoryExporter
		provider *sdktrace.TracerProvider
		logBuf   bytes.Buffer
		logger   *slog.Logger
		mux      *httpx.Mux
	)

	BeforeEach(func() {
		exporter = tracetest.NewInMemoryExporter()
		provider = sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
		DeferCleanup(provider.Shutdown, context.Background())

		logBuf.Reset()
		logger = slog.New(telemetry.WrapLogHandler(slog.NewTextHandler(&logBuf, nil)))

		mux = httpx.NewServeMux()
		mux.Use(middlewares2.Tracing(provider))
		mux.Use(middlewares2.Logging(logger))
		mux.Use(middlewares2.Recovery(logger))
	})

	It("creates a server span named after the route pattern and correlates logs", func() {
		mux.HandleFunc("GET /api/products/{id}", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products/123", nil))
		Expect(rec.Code).To(Equal(http.StatusOK))

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(1))
		s := spans[0]
		Expect(s.Name).To(Equal("GET /api/products/{id}"))
		Expect(s.SpanKind).To(Equal(trace.SpanKindServer))
		Expect(s.Status.Code).To(Equal(codes.Unset))

		route, _ := spanAttr(s, "http.route")
		Expect(route.AsString()).To(Equal("/api/products/{id}"))
		status, _ := spanAttr(s, "http.response.status_code")
		Expect(status.AsInt64()).To(BeEquivalentTo(200))

		Expect(logBuf.String()).To(ContainSubstring("trace_id=" + s.SpanContext.TraceID().String()))
		Expect(logBuf.String()).To(ContainSubstring("span_id=" + s.SpanContext.SpanID().String()))
	})

	It("extracts incoming traceparent and continues the parent trace", func() {
		mux.HandleFunc("GET /api/products/{id}", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		parentCtx, parentSpan := provider.Tracer("caller").Start(context.Background(), "outbound")
		req := httptest.NewRequest(http.MethodGet, "/api/products/42", nil)
		propagation.TraceContext{}.Inject(parentCtx, propagation.HeaderCarrier(req.Header))
		parentSpan.End()

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		Expect(rec.Code).To(Equal(http.StatusOK))

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(2))
		serverSpan := spans[1]
		Expect(serverSpan.SpanContext.TraceID()).To(Equal(parentSpan.SpanContext().TraceID()))
		Expect(serverSpan.Parent.SpanID()).To(Equal(parentSpan.SpanContext().SpanID()))
	})

	It("does not mark 4xx responses as errors", func() {
		mux.HandleFunc("GET /missing", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))

		s := exporter.GetSpans()[0]
		Expect(s.Status.Code).To(Equal(codes.Unset))
		status, _ := spanAttr(s, "http.response.status_code")
		Expect(status.AsInt64()).To(BeEquivalentTo(404))
	})

	It("marks 5xx responses as errors", func() {
		mux.HandleFunc("GET /fail", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/fail", nil))

		s := exporter.GetSpans()[0]
		Expect(s.Status.Code).To(Equal(codes.Error))
		errType, _ := spanAttr(s, "error.type")
		Expect(errType.AsString()).To(Equal("502"))
	})

	It("correlates panic recovery logs and marks the span as error", func() {
		mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
			panic("boom")
		})

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))
		Expect(rec.Code).To(Equal(http.StatusInternalServerError))

		s := exporter.GetSpans()[0]
		Expect(s.Status.Code).To(Equal(codes.Error))
		status, _ := spanAttr(s, "http.response.status_code")
		Expect(status.AsInt64()).To(BeEquivalentTo(500))
		Expect(logBuf.String()).To(ContainSubstring("panic recovered"))
		Expect(logBuf.String()).To(ContainSubstring("trace_id=" + s.SpanContext.TraceID().String()))
	})
})

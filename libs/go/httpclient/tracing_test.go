package httpclient_test

import (
	"buybikeshop/libs/go/httpclient"
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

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

var _ = Describe("Client tracing", func() {
	var (
		exporter *tracetest.InMemoryExporter
		provider *sdktrace.TracerProvider
	)

	client := func(baseURL string, retries int) *httpclient.Client {
		c, err := httpclient.New(httpclient.Config{
			BaseURL:        baseURL,
			Timeout:        time.Second,
			Retries:        retries,
			RetryBackoff:   time.Millisecond,
			TracerProvider: provider,
		})
		Expect(err).NotTo(HaveOccurred())
		return c
	}

	BeforeEach(func() {
		exporter = tracetest.NewInMemoryExporter()
		provider = sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
		DeferCleanup(provider.Shutdown, context.Background())
	})

	It("injects traceparent into outbound requests", func() {
		var received trace.SpanContext
		srv := serve(func(w http.ResponseWriter, r *http.Request) {
			ctx := propagation.TraceContext{}.Extract(context.Background(), propagation.HeaderCarrier(r.Header))
			received = trace.SpanContextFromContext(ctx)
			_ = json.NewEncoder(w).Encode(payload{Name: "ok"})
		})

		parentCtx, parentSpan := provider.Tracer("test").Start(context.Background(), "parent")
		Expect(client(srv.URL, 0).GetJSON(parentCtx, "/products/1", nil, &payload{})).To(Succeed())
		parentSpan.End()

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(2))
		clientSpan := spans[0]
		Expect(clientSpan.Name).To(Equal("GET"))
		Expect(clientSpan.SpanKind).To(Equal(trace.SpanKindClient))
		Expect(clientSpan.Parent.SpanID()).To(Equal(parentSpan.SpanContext().SpanID()))
		Expect(clientSpan.Status.Code).To(Equal(codes.Unset))

		Expect(received.IsValid()).To(BeTrue())
		Expect(received.TraceID()).To(Equal(parentSpan.SpanContext().TraceID()))
		Expect(received.SpanID()).To(Equal(clientSpan.SpanContext.SpanID()))
	})

	It("creates a separate child span per retry attempt", func() {
		var calls atomic.Int32
		srv := serve(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(payload{Name: "ok"})
		})

		parentCtx, parentSpan := provider.Tracer("test").Start(context.Background(), "parent")
		Expect(client(srv.URL, 2).GetJSON(parentCtx, "/products", nil, &payload{})).To(Succeed())
		parentSpan.End()

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(4)) // 3 attempts + parent

		Expect(spans[0].Status.Code).To(Equal(codes.Error))
		_, hasResend := spanAttr(spans[0], "http.request.resend_count")
		Expect(hasResend).To(BeFalse())

		Expect(spans[1].Status.Code).To(Equal(codes.Error))
		resend1, _ := spanAttr(spans[1], "http.request.resend_count")
		Expect(resend1.AsInt64()).To(BeEquivalentTo(1))

		Expect(spans[2].Status.Code).To(Equal(codes.Unset))
		resend2, _ := spanAttr(spans[2], "http.request.resend_count")
		Expect(resend2.AsInt64()).To(BeEquivalentTo(2))

		for i := range 3 {
			Expect(spans[i].Parent.SpanID()).To(Equal(parentSpan.SpanContext().SpanID()))
		}
	})
})

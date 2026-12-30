package telemetry_test

import (
	"buybikeshop/libs/go/telemetry"
	"bytes"
	"context"
	"log/slog"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var _ = Describe("WrapLogHandler", func() {
	var (
		buf    bytes.Buffer
		logger *slog.Logger
		tp     *sdktrace.TracerProvider
	)

	BeforeEach(func() {
		buf.Reset()
		handler := telemetry.WrapLogHandler(slog.NewTextHandler(&buf, nil))
		logger = slog.New(handler)
		tp = sdktrace.NewTracerProvider()
		DeferCleanup(tp.Shutdown, context.Background())
	})

	It("injects trace_id and span_id when a span is active", func() {
		ctx, span := tp.Tracer("test").Start(context.Background(), "op")
		defer span.End()

		logger.InfoContext(ctx, "hello")

		sc := span.SpanContext()
		Expect(buf.String()).To(ContainSubstring("trace_id=" + sc.TraceID().String()))
		Expect(buf.String()).To(ContainSubstring("span_id=" + sc.SpanID().String()))
	})

	It("omits trace fields when no span is in context", func() {
		logger.InfoContext(context.Background(), "plain")

		Expect(buf.String()).NotTo(ContainSubstring("trace_id="))
		Expect(buf.String()).NotTo(ContainSubstring("span_id="))
	})

	It("preserves trace injection across With and WithGroup", func() {
		ctx, span := tp.Tracer("test").Start(context.Background(), "op")
		defer span.End()

		child := logger.With("component", "orders").WithGroup("req")
		child.InfoContext(ctx, "grouped", "id", 42)

		sc := span.SpanContext()
		Expect(buf.String()).To(ContainSubstring("component=orders"))
		Expect(buf.String()).To(ContainSubstring("trace_id=" + sc.TraceID().String()))
		Expect(buf.String()).To(ContainSubstring("span_id=" + sc.SpanID().String()))
	})

	It("returns nil for a nil handler", func() {
		Expect(telemetry.WrapLogHandler(nil)).To(BeNil())
	})
})

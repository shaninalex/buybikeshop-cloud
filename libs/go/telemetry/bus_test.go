package telemetry_test

import (
	bus2 "buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/telemetry"
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

type createThing struct {
	bus2.Returns[string]
	Name string
}

type getThing struct {
	bus2.Returns[int]
	ID int
}

type busPoint = metricdata.HistogramDataPoint[float64]

func busPoints(reader *sdkmetric.ManualReader) []busPoint {
	var rm metricdata.ResourceMetrics
	Expect(reader.Collect(context.Background(), &rm)).To(Succeed())
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name == "bus.handler.duration" {
				return m.Data.(metricdata.Histogram[float64]).DataPoints
			}
		}
	}
	return nil
}

func busAttr(p busPoint, key string) string {
	v, ok := p.Attributes.Value(attribute.Key(key))
	if !ok {
		return ""
	}
	return v.AsString()
}

var _ = Describe("BusMetrics", func() {
	var (
		reader   *sdkmetric.ManualReader
		provider *sdkmetric.MeterProvider
	)

	middleware := func(kind telemetry.BusKind) bus2.Middleware {
		mw, err := telemetry.BusMetrics(provider, kind)
		Expect(err).NotTo(HaveOccurred())
		return mw
	}

	BeforeEach(func() {
		reader = sdkmetric.NewManualReader()
		provider = sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
		DeferCleanup(provider.Shutdown, context.Background())
	})

	Describe("commands", func() {
		var commands *bus2.CommandBus

		register := func(h func(context.Context, createThing) (string, error)) {
			commands = bus2.NewCommandBus(middleware(telemetry.BusCommand))
			Expect(bus2.RegisterCommand(commands, h)).To(Succeed())
		}

		It("records a successful command", func() {
			register(func(context.Context, createThing) (string, error) { return "ok", nil })

			res, err := bus2.Execute(context.Background(), commands, createThing{})
			Expect(err).NotTo(HaveOccurred())
			Expect(res).To(Equal("ok"))

			points := busPoints(reader)
			Expect(points).To(HaveLen(1))
			Expect(points[0].Count).To(BeEquivalentTo(1))
			Expect(busAttr(points[0], "bus.kind")).To(Equal("command"))
			Expect(busAttr(points[0], "bus.message")).To(Equal("telemetry_test.createThing"))
			Expect(busAttr(points[0], "error.type")).To(BeEmpty())
		})

		It("labels classified errors with their kind", func() {
			register(func(context.Context, createThing) (string, error) {
				return "", errs.NotFound("T1", "missing")
			})

			_, err := bus2.Execute(context.Background(), commands, createThing{})
			Expect(errs.KindOf(err)).To(Equal(errs.KindNotFound))

			Expect(busAttr(busPoints(reader)[0], "error.type")).To(Equal("not_found"))
		})

		It("labels plain errors as internal", func() {
			register(func(context.Context, createThing) (string, error) {
				return "", errors.New("boom")
			})

			_, err := bus2.Execute(context.Background(), commands, createThing{})
			Expect(err).To(MatchError("boom"))

			Expect(busAttr(busPoints(reader)[0], "error.type")).To(Equal("internal"))
		})

		It("records a panic and lets it propagate", func() {
			register(func(context.Context, createThing) (string, error) { panic("boom") })

			Expect(func() {
				_, _ = bus2.Execute(context.Background(), commands, createThing{})
			}).To(PanicWith("boom"))

			Expect(busAttr(busPoints(reader)[0], "error.type")).To(Equal("panic"))
		})

		It("keeps one series per message type", func() {
			register(func(context.Context, createThing) (string, error) { return "", nil })

			for _, name := range []string{"a", "b", "c"} {
				_, err := bus2.Execute(context.Background(), commands, createThing{Name: name})
				Expect(err).NotTo(HaveOccurred())
			}

			points := busPoints(reader)
			Expect(points).To(HaveLen(1))
			Expect(points[0].Count).To(BeEquivalentTo(3))
		})
	})

	It("labels queries", func() {
		queries := bus2.NewQueryBus(middleware(telemetry.BusQuery))
		Expect(bus2.RegisterQuery(queries, func(context.Context, getThing) (int, error) { return 1, nil })).To(Succeed())

		_, err := bus2.Ask(context.Background(), queries, getThing{})
		Expect(err).NotTo(HaveOccurred())

		p := busPoints(reader)[0]
		Expect(busAttr(p, "bus.kind")).To(Equal("query"))
		Expect(busAttr(p, "bus.message")).To(Equal("telemetry_test.getThing"))
	})

	It("names pointer messages by their element type", func() {
		commands := bus2.NewCommandBus(middleware(telemetry.BusCommand))
		Expect(bus2.RegisterCommand(commands, func(context.Context, *createThing) (string, error) { return "", nil })).To(Succeed())

		_, err := bus2.Execute(context.Background(), commands, &createThing{})
		Expect(err).NotTo(HaveOccurred())

		Expect(busAttr(busPoints(reader)[0], "bus.message")).To(Equal("telemetry_test.createThing"))
	})
})

var _ = Describe("BusTracing", func() {
	var (
		exporter *tracetest.InMemoryExporter
		provider *sdktrace.TracerProvider
	)

	BeforeEach(func() {
		exporter = tracetest.NewInMemoryExporter()
		provider = sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
		DeferCleanup(provider.Shutdown, context.Background())
	})

	It("creates an internal span for a query and propagates context to the handler", func() {
		var inHandler trace.SpanContext
		queries := bus2.NewQueryBus(telemetry.BusTracing(provider, telemetry.BusQuery))
		Expect(bus2.RegisterQuery(queries, func(ctx context.Context, _ getThing) (int, error) {
			inHandler = trace.SpanContextFromContext(ctx)
			return 7, nil
		})).To(Succeed())

		res, err := bus2.Ask(context.Background(), queries, getThing{})
		Expect(err).NotTo(HaveOccurred())
		Expect(res).To(Equal(7))

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(1))
		Expect(spans[0].Name).To(Equal("query telemetry_test.getThing"))
		Expect(spans[0].SpanKind).To(Equal(trace.SpanKindInternal))
		Expect(spans[0].Status.Code).To(Equal(codes.Unset))
		Expect(inHandler.SpanID()).To(Equal(spans[0].SpanContext.SpanID()))
	})

	It("marks errors on the span", func() {
		commands := bus2.NewCommandBus(telemetry.BusTracing(provider, telemetry.BusCommand))
		Expect(bus2.RegisterCommand(commands, func(context.Context, createThing) (string, error) {
			return "", errs.NotFound("T1", "missing")
		})).To(Succeed())

		_, err := bus2.Execute(context.Background(), commands, createThing{})
		Expect(err).To(HaveOccurred())

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(1))
		Expect(spans[0].Status.Code).To(Equal(codes.Error))
	})

	It("records panics and re-panics", func() {
		commands := bus2.NewCommandBus(telemetry.BusTracing(provider, telemetry.BusCommand))
		Expect(bus2.RegisterCommand(commands, func(context.Context, createThing) (string, error) {
			panic("boom")
		})).To(Succeed())

		Expect(func() {
			_, _ = bus2.Execute(context.Background(), commands, createThing{})
		}).To(PanicWith("boom"))

		spans := exporter.GetSpans()
		Expect(spans).To(HaveLen(1))
		Expect(spans[0].Status.Code).To(Equal(codes.Error))
	})
})

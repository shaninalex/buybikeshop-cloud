package bootstrap_test

import (
	"buybikeshop/applications/storefront/app/bootstrap"
	"buybikeshop/libs/go/redisx"
	"buybikeshop/libs/go/telemetry"
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestBootstrap(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Bootstrap Suite")
}

var _ = Describe("Bootstrap", func() {
	Describe("New", func() {
		const remoteURL = "http://catalog.local/api/v1"
		redisCfg := redisx.Config{URL: "redis://redis.local:6379/0"}

		It("creates an instance without errors", func() {
			app, err := bootstrap.New(bootstrap.Config{
				ProductAPI: bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				OrderAPI:   bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				Redis:      redisCfg,
			})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(app.Shutdown, context.Background())

			Expect(app).NotTo(BeNil())
			Expect(app.Core).NotTo(BeNil())
			Expect(app.Telemetry).NotTo(BeNil())
		})

		It("fails without products API URL", func() {
			_, err := bootstrap.New(bootstrap.Config{Redis: redisCfg})
			Expect(err).To(HaveOccurred())
		})

		It("fails without redis URL", func() {
			_, err := bootstrap.New(bootstrap.Config{
				ProductAPI: bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				OrderAPI:   bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
			})
			Expect(err).To(MatchError(ContainSubstring("redisx")))
		})

		It("fails with an unknown metrics exporter", func() {
			_, err := bootstrap.New(bootstrap.Config{
				ProductAPI: bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				OrderAPI:   bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				Redis:      redisCfg,
				Telemetry:  telemetry.Config{Exporter: "statsd"},
			})
			Expect(err).To(MatchError(ContainSubstring("telemetry")))
		})

		It("shuts down cleanly", func() {
			app, err := bootstrap.New(bootstrap.Config{
				ProductAPI: bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				OrderAPI:   bootstrap.RemoteAPIConfig{BaseURL: remoteURL},
				Redis:      redisCfg,
				Telemetry:  telemetry.Config{Exporter: telemetry.ExporterPrometheus},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(app.Shutdown(context.Background())).To(Succeed())
		})
	})

	Describe("LoadConfig", func() {
		BeforeEach(func() {
			GinkgoT().Setenv("PRODUCTS_API_URL", "http://products.local")
			GinkgoT().Setenv("ORDERS_API_URL", "http://orders.local")
			GinkgoT().Setenv("REDIS_URL", "redis://redis.local:6379/0")
		})

		It("requires REDIS_URL", func() {
			GinkgoT().Setenv("REDIS_URL", "")
			_, err := bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("REDIS_URL")))
		})

		It("requires PRODUCTS_API_URL", func() {
			GinkgoT().Setenv("PRODUCTS_API_URL", "")
			_, err := bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("PRODUCTS_API_URL")))
		})

		It("exports metrics to prometheus by default", func() {
			GinkgoT().Setenv("OTEL_METRICS_EXPORTER", "")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Telemetry.Exporter).To(Equal(telemetry.ExporterPrometheus))
			Expect(cfg.Telemetry.ServiceName).NotTo(BeEmpty())
			Expect(cfg.Telemetry.ServiceVersion).To(Equal(bootstrap.Version))
		})

		It("listens on :8080 and :9090 by default", func() {
			GinkgoT().Setenv("HTTP_ADDR", "")
			GinkgoT().Setenv("ADMIN_ADDR", "")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.HTTP.Addr).To(Equal(":8080"))
			Expect(cfg.HTTP.AdminAddr).To(Equal(":9090"))
		})

		It("takes addresses from HTTP_ADDR and ADMIN_ADDR", func() {
			GinkgoT().Setenv("HTTP_ADDR", ":8000")
			GinkgoT().Setenv("ADMIN_ADDR", "127.0.0.1:9000")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.HTTP.Addr).To(Equal(":8000"))
			Expect(cfg.HTTP.AdminAddr).To(Equal("127.0.0.1:9000"))
		})

		It("takes the exporter from OTEL_METRICS_EXPORTER", func() {
			GinkgoT().Setenv("OTEL_METRICS_EXPORTER", "otlp")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Telemetry.Exporter).To(Equal(telemetry.ExporterOTLP))
		})

		It("configures tracing from OTEL_TRACES_EXPORTER and OTEL_TRACES_SAMPLER_ARG", func() {
			GinkgoT().Setenv("OTEL_TRACES_EXPORTER", "otlp")
			GinkgoT().Setenv("OTEL_TRACES_SAMPLER_ARG", "0.5")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Telemetry.TraceExporter).To(Equal(telemetry.TraceExporterOTLP))
			Expect(cfg.Telemetry.TraceSampleRatio).To(Equal(0.5))

			GinkgoT().Setenv("OTEL_TRACES_SAMPLER_ARG", "-0.1")
			_, err = bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("OTEL_TRACES_SAMPLER_ARG")))
		})

		It("parses PRODUCTS_API_TIMEOUT and rejects invalid or non-positive values", func() {
			GinkgoT().Setenv("PRODUCTS_API_TIMEOUT", "2s")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.ProductAPI.Timeout).To(Equal(2 * time.Second))

			GinkgoT().Setenv("PRODUCTS_API_TIMEOUT", "0s")
			_, err = bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("PRODUCTS_API_TIMEOUT")))

			GinkgoT().Setenv("PRODUCTS_API_TIMEOUT", "-1s")
			_, err = bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("PRODUCTS_API_TIMEOUT")))

			GinkgoT().Setenv("PRODUCTS_API_TIMEOUT", "not-a-duration")
			_, err = bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("PRODUCTS_API_TIMEOUT")))
		})

		It("loads configuration from an injected lookup via LoadConfigWith", func() {
			env := map[string]string{
				"PRODUCTS_API_URL":     "http://catalog:8080/api/v1",
				"PRODUCTS_API_TIMEOUT": "3s",
				"ORDERS_API_URL":       "http://order:8080/api/v1",
				"HTTP_ADDR":            ":8081",
				"REDIS_URL":            "redis://redis:6379/0",
			}

			cfg, err := bootstrap.LoadConfigWith(func(k string) string { return env[k] }, nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.HTTP.Addr).To(Equal(":8081"))
			Expect(cfg.ProductAPI.BaseURL).To(Equal("http://catalog:8080/api/v1"))
			Expect(cfg.ProductAPI.Timeout).To(Equal(3 * time.Second))
			Expect(cfg.Redis.URL.Reveal()).To(Equal("redis://redis:6379/0"))
		})
	})
})

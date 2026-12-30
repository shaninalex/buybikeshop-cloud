package bootstrap_test

import (
	"buybikeshop/applications/catalog/app/bootstrap"
	"buybikeshop/applications/catalog/app/platform/database"
	"buybikeshop/libs/go/secure"
	"buybikeshop/libs/go/telemetry"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestBootstrap(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Bootstrap Suite")
}

var _ = Describe("Bootstrap", func() {
	Describe("New", func() {
		// the pool connects lazily, so New does not need a running database
		dbConfig := database.Config{URL: secure.Secret("postgres://user:password@localhost:5432/test?sslmode=disable")}

		It("creates an instance without errors", func() {
			app, err := bootstrap.New(bootstrap.Config{
				Database: dbConfig,
			})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(app.Shutdown, context.Background())

			Expect(app).NotTo(BeNil())
			Expect(app.Core).NotTo(BeNil())
			Expect(app.Telemetry).NotTo(BeNil())
		})

		It("fails without database URL", func() {
			_, err := bootstrap.New(bootstrap.Config{})
			Expect(err).To(HaveOccurred())
		})

		It("fails with an unknown metrics exporter", func() {
			_, err := bootstrap.New(bootstrap.Config{
				Database:  dbConfig,
				Telemetry: telemetry.Config{Exporter: "statsd"},
			})
			Expect(err).To(MatchError(ContainSubstring("telemetry")))
		})

		It("shuts down cleanly", func() {
			app, err := bootstrap.New(bootstrap.Config{
				Database:  dbConfig,
				Telemetry: telemetry.Config{Exporter: telemetry.ExporterPrometheus},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(app.Shutdown(context.Background())).To(Succeed())
		})
	})

	Describe("LoadConfig", func() {
		BeforeEach(func() {
			GinkgoT().Setenv("DATABASE_URL", "postgres://localhost/catalog")
		})

		It("requires DATABASE_URL", func() {
			GinkgoT().Setenv("DATABASE_URL", "")
			_, err := bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("DATABASE_URL")))
		})

		It("opens the database read only", func() {
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Database.ReadOnly).To(BeTrue())
		})

		It("rejects an invalid DATABASE_MAX_CONNS", func() {
			GinkgoT().Setenv("DATABASE_MAX_CONNS", "many")
			_, err := bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("DATABASE_MAX_CONNS")))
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
			GinkgoT().Setenv("OTEL_TRACES_SAMPLER_ARG", "0.25")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Telemetry.TraceExporter).To(Equal(telemetry.TraceExporterOTLP))
			Expect(cfg.Telemetry.TraceSampleRatio).To(Equal(0.25))

			GinkgoT().Setenv("OTEL_TRACES_SAMPLER_ARG", "2.0")
			_, err = bootstrap.LoadConfig()
			Expect(err).To(MatchError(ContainSubstring("OTEL_TRACES_SAMPLER_ARG")))
		})

		It("redacts DATABASE_URL when formatted", func() {
			GinkgoT().Setenv("DATABASE_URL", "postgres://user:topsecret@localhost/catalog")
			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Database.URL.Reveal()).To(Equal("postgres://user:topsecret@localhost/catalog"))
			Expect(fmt.Sprint(cfg.Database.URL)).To(Equal("[REDACTED]"))
			Expect(fmt.Sprintf("%#v", cfg)).NotTo(ContainSubstring("topsecret"))
		})

		It("reads DATABASE_URL from DATABASE_URL_FILE when set", func() {
			secretFile := filepath.Join(GinkgoT().TempDir(), "database_url")
			Expect(os.WriteFile(secretFile, []byte("postgres://user:fromfile@localhost/catalog\n"), 0o600)).To(Succeed())
			GinkgoT().Setenv("DATABASE_URL", "")
			GinkgoT().Setenv("DATABASE_URL_FILE", secretFile)

			cfg, err := bootstrap.LoadConfig()
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Database.URL.Reveal()).To(Equal("postgres://user:fromfile@localhost/catalog"))
		})

		It("reads secrets from an injected secure.Source via LoadConfigWith", func() {
			env := map[string]string{
				"HTTP_ADDR":          ":8088",
				"DATABASE_MAX_CONNS": "12",
			}
			secrets := secure.MapSource(map[string]string{
				"DATABASE_URL": "postgres://user:fromvault@localhost/catalog",
			})

			cfg, err := bootstrap.LoadConfigWith(func(k string) string { return env[k] }, secrets)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.HTTP.Addr).To(Equal(":8088"))
			Expect(cfg.Database.MaxConns).To(Equal(int32(12)))
			Expect(cfg.Database.URL.Reveal()).To(Equal("postgres://user:fromvault@localhost/catalog"))
		})
	})
})

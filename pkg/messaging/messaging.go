// Package messaging publishes and consumes events through RabbitMQ with
// at-least-once delivery: consumers must tolerate duplicates.
package messaging

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"buybikeshop/pkg/secure"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/metric"
	noopmetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	nooptrace "go.opentelemetry.io/otel/trace/noop"
)

// Exchange is the durable topic exchange all events go through.
const Exchange = "bbs.events"

const (
	instrumentationName = "buybikeshop/pkg/messaging"

	dialTimeout = 5 * time.Second
	heartbeat   = 10 * time.Second
)

var propagator = propagation.NewCompositeTextMapPropagator(
	propagation.TraceContext{},
	propagation.Baggage{},
)

type Config struct {
	// URL is an AMQP connection string, e.g. amqp://user:password@localhost:5672/
	URL secure.Secret
	// Name identifies the connection in the RabbitMQ management UI.
	Name string

	MeterProvider  metric.MeterProvider
	TracerProvider trace.TracerProvider
}

func (c Config) validate() error {
	if c.URL.IsEmpty() {
		return errors.New("messaging: url is empty")
	}
	if _, err := amqp.ParseURI(c.URL.Reveal()); err != nil {
		return fmt.Errorf("messaging: parse url: %w", redactURL(err))
	}
	return nil
}

func (c Config) meter() metric.Meter {
	if c.MeterProvider == nil {
		return noopmetric.NewMeterProvider().Meter(instrumentationName)
	}
	return c.MeterProvider.Meter(instrumentationName)
}

func (c Config) tracer() trace.Tracer {
	if c.TracerProvider == nil {
		return nooptrace.NewTracerProvider().Tracer(instrumentationName)
	}
	return c.TracerProvider.Tracer(instrumentationName)
}

func (c Config) dial(ctx context.Context) (*amqp.Connection, error) {
	props := amqp.NewConnectionProperties()
	props.SetClientConnectionName(c.Name)

	conn, err := amqp.DialConfig(c.URL.Reveal(), amqp.Config{
		Heartbeat:  heartbeat,
		Properties: props,
		Dial: func(network, addr string) (net.Conn, error) {
			d := net.Dialer{Timeout: dialTimeout}
			nc, err := d.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			// Covers the handshake; the library clears it afterwards.
			if err := nc.SetDeadline(time.Now().Add(dialTimeout)); err != nil {
				return nil, errors.Join(err, nc.Close())
			}
			return nc, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("messaging: connect: %w", redactURL(err))
	}
	return conn, nil
}

// redactURL drops the URL from url.Error, because it includes the password.
func redactURL(err error) error {
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		return urlErr.Err
	}
	return err
}

func declareExchange(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(Exchange, amqp.ExchangeTopic, true, false, false, false, nil); err != nil {
		return fmt.Errorf("messaging: declare exchange %s: %w", Exchange, err)
	}
	return nil
}

// headerCarrier adapts AMQP headers to OpenTelemetry propagation.
type headerCarrier amqp.Table

func (c headerCarrier) Get(key string) string {
	v, _ := c[key].(string)
	return v
}

func (c headerCarrier) Set(key, value string) { c[key] = value }

func (c headerCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

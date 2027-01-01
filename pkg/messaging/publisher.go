package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

var errPublisherClosed = errors.New("messaging: publisher is closed")

// Publisher is safe for concurrent use, but sends events one by one.
type Publisher struct {
	cfg       Config
	tracer    trace.Tracer
	published metric.Int64Counter

	// lock guards the fields below. It is a channel so waiting respects ctx.
	lock   chan struct{}
	conn   *amqp.Connection
	ch     *confirmChannel
	closed bool
}

// NewPublisher does not connect: the connection is opened by the first Publish and
// reopened by the next one after a failure.
func NewPublisher(cfg Config) (*Publisher, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	published, err := cfg.meter().Int64Counter("messaging.published",
		metric.WithDescription("Events sent to the broker by result."),
	)
	if err != nil {
		return nil, fmt.Errorf("messaging: metrics: %w", err)
	}
	return &Publisher{
		cfg:       cfg,
		tracer:    cfg.tracer(),
		published: published,
		lock:      make(chan struct{}, 1),
	}, nil
}

// Publish returns nil only after the broker has confirmed the event. After an error
// the event may still have been delivered, so a retry can produce a duplicate.
// The trace context of ctx travels with the event.
func (p *Publisher) Publish(ctx context.Context, e Event) (err error) {
	if err := e.validate(); err != nil {
		return err
	}
	body, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("messaging: marshal event: %w", err)
	}

	ctx, span := p.tracer.Start(ctx, "publish "+e.Type,
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			semconv.MessagingSystemRabbitMQ,
			semconv.MessagingOperationTypeSend,
			semconv.MessagingOperationName("publish"),
			semconv.MessagingDestinationName(Exchange),
			semconv.MessagingRabbitMQDestinationRoutingKey(e.Type),
			semconv.MessagingMessageID(e.ID.String()),
		),
	)
	defer func() {
		result := "ok"
		if err != nil {
			result = "error"
			if errors.Is(err, ErrUnroutable) {
				result = "unroutable"
			}
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		p.published.Add(ctx, 1, metric.WithAttributes(
			attribute.String("type", e.Type),
			attribute.String("result", result),
		))
		span.End()
	}()

	headers := amqp.Table{}
	propagator.Inject(ctx, headerCarrier(headers))

	select {
	case p.lock <- struct{}{}:
		defer func() { <-p.lock }()
	case <-ctx.Done():
		return ctx.Err()
	}

	if err := p.connect(ctx); err != nil {
		return err
	}
	err = p.ch.publish(ctx, Exchange, e.Type, amqp.Publishing{
		Headers:      headers,
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    e.ID.String(),
		Type:         e.Type,
		AppId:        e.Producer,
		Timestamp:    e.OccurredAt,
		Body:         body,
	})
	if err != nil && !errors.Is(err, ErrUnroutable) {
		p.disconnect()
	}
	return err
}

func (p *Publisher) connect(ctx context.Context) error {
	if p.closed {
		return errPublisherClosed
	}
	if p.ch != nil && !p.ch.ch.IsClosed() {
		return nil
	}
	p.disconnect()

	conn, err := p.cfg.dial(ctx)
	if err != nil {
		return err
	}
	ch, err := openConfirmChannel(conn)
	if err == nil {
		err = declareExchange(ch.ch)
	}
	if err != nil {
		_ = conn.Close()
		return err
	}
	p.conn, p.ch = conn, ch
	return nil
}

func (p *Publisher) disconnect() {
	if p.conn != nil {
		_ = p.conn.Close()
	}
	p.conn, p.ch = nil, nil
}

// Close waits for the event being published.
func (p *Publisher) Close() {
	p.lock <- struct{}{}
	defer func() { <-p.lock }()
	p.closed = true
	p.disconnect()
}

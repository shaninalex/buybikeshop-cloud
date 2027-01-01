package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	minReconnectDelay = time.Second
	maxReconnectDelay = 30 * time.Second

	headerError    = "x-error"
	headerAttempts = "x-attempts"
	maxErrorLength = 1000
)

var durationBuckets = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30,
}

// ErrPermanent wrapped by a handler error sends the event to the dead letter queue
// without retries.
var ErrPermanent = errors.New("permanent failure")

// Handler processes an event. It can be called more than once for the same Event.ID
// and concurrently for different events.
type Handler func(ctx context.Context, e Event) error

type ConsumerConfig struct {
	Config
	Log *slog.Logger

	// Queue belongs to this consumer alone, e.g. notifications.orders. Failed events
	// wait in <queue>.retry and end up in <queue>.dlq.
	Queue string
	// RoutingKeys are topic patterns of event types, e.g. order.*
	RoutingKeys []string
	Handler     Handler

	// Concurrency limits events processed at the same time. Default 10.
	Concurrency int
	// MaxAttempts includes the first one. Default 5.
	MaxAttempts int
	// RetryDelay is the pause between attempts. Default 30s. The broker refuses to
	// change it for an existing queue: delete <queue>.retry first.
	RetryDelay time.Duration
	// HandleTimeout limits one attempt. Default 30s.
	HandleTimeout time.Duration
}

type Consumer struct {
	cfg    ConsumerConfig
	log    *slog.Logger
	tracer trace.Tracer

	consumed    metric.Int64Counter
	redelivered metric.Int64Counter
	duration    metric.Float64Histogram
}

func NewConsumer(cfg ConsumerConfig) (*Consumer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	switch {
	case cfg.Queue == "":
		return nil, errors.New("messaging: queue is empty")
	case len(cfg.RoutingKeys) == 0:
		return nil, errors.New("messaging: routing keys are empty")
	case cfg.Handler == nil:
		return nil, errors.New("messaging: handler is nil")
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 10
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.RetryDelay <= 0 {
		cfg.RetryDelay = 30 * time.Second
	}
	if cfg.HandleTimeout <= 0 {
		cfg.HandleTimeout = 30 * time.Second
	}

	meter := cfg.meter()
	consumed, err1 := meter.Int64Counter("messaging.consumed",
		metric.WithDescription("Processed deliveries by result: ok, retry, dead or error."),
	)
	redelivered, err2 := meter.Int64Counter("messaging.redelivered",
		metric.WithDescription("Deliveries the broker has already sent before."),
	)
	duration, err3 := meter.Float64Histogram("messaging.handle.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of event handlers."),
		metric.WithExplicitBucketBoundaries(durationBuckets...),
	)
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, fmt.Errorf("messaging: metrics: %w", err)
	}

	return &Consumer{
		cfg:         cfg,
		log:         cfg.Log.With("queue", cfg.Queue),
		tracer:      cfg.tracer(),
		consumed:    consumed,
		redelivered: redelivered,
		duration:    duration,
	}, nil
}

// Run consumes until ctx is cancelled, then waits for running handlers and returns
// nil. It reconnects on its own and fails only when the queues already exist with
// different arguments.
func (c *Consumer) Run(ctx context.Context) error {
	delay := minReconnectDelay
	for {
		started, err := c.consume(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if amqpErr, ok := errors.AsType[*amqp.Error](err); ok && !started && amqpErr.Code == amqp.PreconditionFailed {
			return err
		}
		if started {
			delay = minReconnectDelay
		}
		c.log.ErrorContext(ctx, "consumer disconnected", "error", err, "retry_in", delay)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, maxReconnectDelay)
	}
}

// session is the consumer's state within one connection.
type session struct {
	conn *amqp.Connection

	dlqMu sync.Mutex
	dlq   *confirmChannel
}

func (c *Consumer) consume(ctx context.Context) (started bool, err error) {
	conn, err := c.cfg.dial(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return false, fmt.Errorf("messaging: open channel: %w", err)
	}
	if err := c.declare(ch); err != nil {
		return false, err
	}
	if err := ch.Qos(c.cfg.Concurrency, 0, false); err != nil {
		return false, fmt.Errorf("messaging: set prefetch: %w", err)
	}
	dlq, err := openConfirmChannel(conn)
	if err != nil {
		return false, err
	}

	closed := conn.NotifyClose(make(chan *amqp.Error, 1))
	chClosed := ch.NotifyClose(make(chan *amqp.Error, 1))
	deliveries, err := ch.Consume(c.cfg.Queue, c.cfg.Name, false, false, false, false, nil)
	if err != nil {
		return false, fmt.Errorf("messaging: consume: %w", err)
	}
	c.log.InfoContext(ctx, "consumer started")

	s := &session{conn: conn, dlq: dlq}
	var wg sync.WaitGroup
	// Runs before conn.Close, so handlers can still ack.
	defer wg.Wait()

	for {
		select {
		case <-ctx.Done():
			// Events that are not started yet return to the queue when conn closes.
			return true, nil
		case d, ok := <-deliveries:
			if !ok {
				return true, closeReason(closed, chClosed)
			}
			if ctx.Err() != nil {
				return true, nil
			}
			// Prefetch bounds the number of goroutines.
			wg.Go(func() { c.process(context.WithoutCancel(ctx), s, d) })
		}
	}
}

func closeReason(reasons ...<-chan *amqp.Error) error {
	for _, r := range reasons {
		select {
		case err := <-r:
			if err != nil {
				return fmt.Errorf("messaging: connection closed: %w", err)
			}
		default:
		}
	}
	return errors.New("messaging: consumer was cancelled by the broker")
}

// declare builds the retry loop out of dead lettering: a rejected event goes to
// <queue>.retry, and after RetryDelay the broker returns it to <queue>.
func (c *Consumer) declare(ch *amqp.Channel) error {
	if err := declareExchange(ch); err != nil {
		return err
	}

	queue, retry, dlq := c.cfg.Queue, c.cfg.Queue+".retry", c.cfg.Queue+".dlq"
	queues := []struct {
		name string
		args amqp.Table
	}{
		{dlq, amqp.Table{}},
		{retry, deadLetterTo(queue, amqp.Table{"x-message-ttl": c.cfg.RetryDelay.Milliseconds()})},
		{queue, deadLetterTo(retry, amqp.Table{})},
	}
	for _, q := range queues {
		q.args["x-queue-type"] = "quorum"
		if _, err := ch.QueueDeclare(q.name, true, false, false, false, q.args); err != nil {
			return fmt.Errorf("messaging: declare queue %s: %w", q.name, err)
		}
	}
	for _, key := range c.cfg.RoutingKeys {
		if err := ch.QueueBind(queue, key, Exchange, false, nil); err != nil {
			return fmt.Errorf("messaging: bind %s to %s: %w", queue, key, err)
		}
	}
	return nil
}

func deadLetterTo(queue string, args amqp.Table) amqp.Table {
	// The default exchange routes to the queue named by the routing key.
	args["x-dead-letter-exchange"] = ""
	args["x-dead-letter-routing-key"] = queue
	// Without these two the broker may lose events while moving them between queues.
	args["x-dead-letter-strategy"] = "at-least-once"
	args["x-overflow"] = "reject-publish"
	return args
}

func (c *Consumer) process(ctx context.Context, s *session, d amqp.Delivery) {
	queueAttr := attribute.String("queue", c.cfg.Queue)
	if d.Redelivered {
		c.redelivered.Add(ctx, 1, metric.WithAttributes(queueAttr))
	}

	attempt := attempts(d, c.cfg.Queue)
	event, decodeErr := decodeEvent(d.Body)
	eventType := event.Type
	if decodeErr != nil {
		eventType = "invalid"
	}

	ctx = propagator.Extract(ctx, headerCarrier(d.Headers))
	ctx, span := c.tracer.Start(ctx, "process "+eventType,
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			semconv.MessagingSystemRabbitMQ,
			semconv.MessagingOperationTypeProcess,
			semconv.MessagingOperationName("process"),
			semconv.MessagingDestinationName(c.cfg.Queue),
			semconv.MessagingMessageID(d.MessageId),
			attribute.Int("messaging.attempt", attempt),
		),
	)
	defer span.End()

	err := decodeErr
	if err == nil {
		start := time.Now()
		err = c.handle(ctx, event)
		c.duration.Record(ctx, time.Since(start).Seconds(),
			metric.WithAttributes(queueAttr, attribute.String("type", eventType)))
	}
	log := c.log.With("event_id", d.MessageId, "event_type", eventType, "attempt", attempt)

	var result string
	var settleErr error
	switch {
	case err == nil:
		result, settleErr = "ok", d.Ack(false)
	case decodeErr != nil || errors.Is(err, ErrPermanent) || attempt >= c.cfg.MaxAttempts:
		log.ErrorContext(ctx, "event moved to the dead letter queue", "error", err)
		result, settleErr = "dead", c.bury(ctx, s, d, attempt, err)
	default:
		log.WarnContext(ctx, "event will be retried", "error", err, "retry_in", c.cfg.RetryDelay)
		result, settleErr = "retry", d.Nack(false, false)
	}
	if settleErr != nil {
		result = "error"
		log.ErrorContext(ctx, "event was not settled and will be redelivered", "error", settleErr)
	}

	if err := errors.Join(err, settleErr); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	c.consumed.Add(ctx, 1, metric.WithAttributes(
		queueAttr,
		attribute.String("type", eventType),
		attribute.String("result", result),
	))
}

func (c *Consumer) handle(ctx context.Context, e Event) (err error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.HandleTimeout)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
			c.log.ErrorContext(ctx, "event handler panicked", "panic", p, "stack", string(debug.Stack()))
		}
	}()
	return c.cfg.Handler(ctx, e)
}

// bury acks the delivery only after the broker has stored its copy in the dead
// letter queue.
func (c *Consumer) bury(ctx context.Context, s *session, d amqp.Delivery, attempt int, reason error) error {
	headers := maps.Clone(d.Headers)
	if headers == nil {
		headers = amqp.Table{}
	}
	// An event moved back to the queue by hand must get all its attempts again.
	maps.DeleteFunc(headers, func(k string, _ any) bool {
		return k == "x-death" || k == "x-delivery-count" || k == "x-acquired-count" ||
			strings.HasPrefix(k, "x-first-death-") || strings.HasPrefix(k, "x-last-death-")
	})
	headers[headerAttempts] = int64(attempt)
	headers[headerError] = truncate(reason.Error())

	s.dlqMu.Lock()
	err := s.dlq.publish(ctx, "", c.cfg.Queue+".dlq", amqp.Publishing{
		Headers:      headers,
		ContentType:  d.ContentType,
		DeliveryMode: amqp.Persistent,
		MessageId:    d.MessageId,
		Type:         d.Type,
		AppId:        d.AppId,
		Timestamp:    d.Timestamp,
		Body:         d.Body,
	})
	s.dlqMu.Unlock()
	if err != nil {
		// Start over with a new connection; the broker will redeliver the event.
		_ = s.conn.Close()
		return err
	}
	return d.Ack(false)
}

// attempts counts how many times the event has left the queue for a retry, plus the
// current delivery.
func attempts(d amqp.Delivery, queue string) int {
	n := 1
	deaths, _ := d.Headers["x-death"].([]any)
	for _, v := range deaths {
		if death, ok := v.(amqp.Table); ok && death["queue"] == queue {
			count, _ := death["count"].(int64)
			n += int(count)
		}
	}
	return n
}

func truncate(s string) string {
	if len(s) > maxErrorLength {
		s = s[:maxErrorLength]
	}
	return strings.ToValidUTF8(s, "")
}

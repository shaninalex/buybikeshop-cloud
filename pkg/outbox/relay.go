package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"buybikeshop/pkg/database"
	"buybikeshop/pkg/messaging"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	noopmetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
)

const (
	instrumentationName = "buybikeshop/pkg/outbox"

	batchSize = 100
	// A batch stops early when publishing is slow, so its transaction does not hit
	// batchTimeout and get repeated as a whole.
	publishTime     = 10 * time.Second
	batchTimeout    = 30 * time.Second
	pollInterval    = time.Second
	maxErrorDelay   = 15 * time.Second
	statsInterval   = 15 * time.Second
	cleanupInterval = time.Hour
	retention       = 7 * 24 * time.Hour
)

type Publisher interface {
	Publish(ctx context.Context, e messaging.Event) error
}

type RelayConfig struct {
	DB        *database.DB
	Schema    string
	Publisher Publisher
	// Log defaults to slog.Default.
	Log           *slog.Logger
	MeterProvider metric.MeterProvider
}

// Relay publishes stored events at least once. Several relays can share a table.
// Order is not guaranteed: a failed event does not hold back the next ones.
type Relay struct {
	db        *database.DB
	table     string
	publisher Publisher
	log       *slog.Logger

	pending   metric.Int64Gauge
	oldestAge metric.Float64Gauge
	errors    metric.Int64Counter
}

func NewRelay(cfg RelayConfig) (*Relay, error) {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.MeterProvider == nil {
		cfg.MeterProvider = noopmetric.NewMeterProvider()
	}
	meter := cfg.MeterProvider.Meter(instrumentationName)
	pending, err1 := meter.Int64Gauge("outbox.pending",
		metric.WithDescription("Events that are not published yet."),
	)
	oldestAge, err2 := meter.Float64Gauge("outbox.oldest.age",
		metric.WithUnit("s"),
		metric.WithDescription("Age of the oldest event that is not published yet."),
	)
	publishErrors, err3 := meter.Int64Counter("outbox.publish.errors",
		metric.WithDescription("Failed attempts to publish an event."),
	)
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, fmt.Errorf("outbox: metrics: %w", err)
	}
	return &Relay{
		db:        cfg.DB,
		table:     tableName(cfg.Schema),
		publisher: cfg.Publisher,
		log:       cfg.Log,
		pending:   pending,
		oldestAge: oldestAge,
		errors:    publishErrors,
	}, nil
}

// Run works until ctx is cancelled and finishes the event being published.
func (r *Relay) Run(ctx context.Context) {
	var nextStats, nextCleanup time.Time
	errorDelay := pollInterval

	for ctx.Err() == nil {
		delay := pollInterval
		n, err := r.publishBatch(ctx)
		switch {
		case err != nil:
			r.log.ErrorContext(ctx, "outbox relay failed", "error", err, "retry_in", errorDelay)
			delay = errorDelay
			errorDelay = min(errorDelay*2, maxErrorDelay)
		case n == batchSize:
			delay, errorDelay = 0, pollInterval
		default:
			errorDelay = pollInterval
		}

		if now := time.Now(); now.After(nextStats) {
			nextStats = now.Add(statsInterval)
			r.logError(ctx, "outbox stats failed", r.recordStats(ctx))
		}
		if now := time.Now(); now.After(nextCleanup) {
			nextCleanup = now.Add(cleanupInterval)
			r.logError(ctx, "outbox cleanup failed", r.cleanup(ctx))
		}

		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
}

func (r *Relay) logError(ctx context.Context, msg string, err error) {
	if err != nil && ctx.Err() == nil {
		r.log.ErrorContext(ctx, msg, "error", err)
	}
}

type record struct {
	ID       string
	Type     string
	Payload  []byte
	Headers  propagation.MapCarrier
	Attempts int
}

// publishBatch returns how many events it took. An error means that the broker or
// the database is unavailable and there is no point in going on right away.
func (r *Relay) publishBatch(ctx context.Context) (taken int, err error) {
	// Cancelling the transaction would forget what is already published.
	txCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batchTimeout)
	defer cancel()

	var publishErr error
	err = r.db.InTx(txCtx, func(txCtx context.Context) error {
		records, err := r.take(txCtx)
		if err != nil {
			return err
		}
		taken = len(records)

		deadline := time.Now().Add(publishTime)
		published := make([]string, 0, len(records))
		for _, rec := range records {
			if ctx.Err() != nil || time.Now().After(deadline) {
				break
			}
			err := r.publish(txCtx, rec)
			if err == nil {
				published = append(published, rec.ID)
				continue
			}
			r.errors.Add(txCtx, 1, metric.WithAttributes(attribute.String("type", rec.Type)))
			r.log.WarnContext(txCtx, "event was not published",
				"event_id", rec.ID, "event_type", rec.Type, "attempt", rec.Attempts+1, "error", err)
			// The event is postponed even if the broker is to blame: otherwise one
			// that the broker never accepts would block the rest.
			if err := r.postpone(txCtx, rec, err); err != nil {
				return err
			}
			if !errors.Is(err, messaging.ErrUnroutable) {
				publishErr = err
				break
			}
		}
		return r.markPublished(txCtx, published)
	})
	return taken, errors.Join(err, publishErr)
}

func (r *Relay) publish(ctx context.Context, rec record) error {
	var e messaging.Event
	if err := json.Unmarshal(rec.Payload, &e); err != nil {
		return fmt.Errorf("outbox: decode event: %w", err)
	}
	return r.publisher.Publish(propagator.Extract(ctx, rec.Headers), e)
}

func (r *Relay) take(ctx context.Context) ([]record, error) {
	rows, err := r.db.From(ctx).Query(ctx, `
		SELECT id::text, event_type, payload, headers, attempts
		FROM `+r.table+`
		WHERE published_at IS NULL AND next_attempt_at <= now()
		ORDER BY next_attempt_at, id
		LIMIT $1
		FOR UPDATE SKIP LOCKED`, batchSize)
	if err != nil {
		return nil, fmt.Errorf("outbox: take events: %w", err)
	}
	records, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if err != nil {
		return nil, fmt.Errorf("outbox: take events: %w", err)
	}
	return records, nil
}

func (r *Relay) markPublished(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.From(ctx).Exec(ctx, `
		UPDATE `+r.table+` SET published_at = clock_timestamp(), last_error = ''
		WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return fmt.Errorf("outbox: mark published: %w", err)
	}
	return nil
}

// postpone doubles the pause after every failure, from 1 second to about a minute.
func (r *Relay) postpone(ctx context.Context, rec record, reason error) error {
	delay := time.Second << min(rec.Attempts, 6)
	_, err := r.db.From(ctx).Exec(ctx, `
		UPDATE `+r.table+`
		SET attempts = attempts + 1, last_error = $2, next_attempt_at = clock_timestamp() + $3
		WHERE id = $1`, rec.ID, reason.Error(), delay)
	if err != nil {
		return fmt.Errorf("outbox: postpone event: %w", err)
	}
	return nil
}

func (r *Relay) recordStats(ctx context.Context) error {
	var (
		pending int64
		age     float64
	)
	err := r.db.From(ctx).QueryRow(ctx, `
		SELECT count(*), coalesce(extract(epoch FROM now() - min(created_at)), 0)::float8
		FROM `+r.table+`
		WHERE published_at IS NULL`).Scan(&pending, &age)
	if err != nil {
		return err
	}
	r.pending.Record(ctx, pending)
	r.oldestAge.Record(ctx, age)
	return nil
}

func (r *Relay) cleanup(ctx context.Context) error {
	_, err := r.db.From(ctx).Exec(ctx, `
		DELETE FROM `+r.table+` WHERE published_at < now() - $1::interval`, retention)
	return err
}

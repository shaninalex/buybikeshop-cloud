package database

import (
	"buybikeshop/libs/go/secure"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	// URL is a postgres connection string, e.g.
	// postgres://user_catalog:password@localhost:5432/bbs_main_db?sslmode=disable
	URL secure.Secret
	// MaxConns limits the pool size. Zero keeps the pgxpool default.
	MaxConns int32
	// ReadOnly makes every transaction of every connection read only.
	// Catalog only reads data: writes belong to the office service.
	ReadOnly bool
	// TracerProvider enables OpenTelemetry SQL query spans when set.
	TracerProvider trace.TracerProvider
}

// Querier is what repositories need from the database. Both *pgxpool.Pool and pgx.Tx
// implement it, so a transaction can be added later without touching repositories.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type DB struct {
	pool *pgxpool.Pool
}

// New creates a connection pool. Connections are opened lazily, so New does not
// fail when the database is down - call Ping to check it.
func New(ctx context.Context, cfg Config) (*DB, error) {
	if cfg.URL.IsEmpty() {
		return nil, errors.New("database: url is empty")
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.URL.Reveal())
	if err != nil {
		return nil, fmt.Errorf("database: parse url: %w", err)
	}
	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.ReadOnly {
		// Second line of defence after database grants: postgres rejects
		// INSERT/UPDATE/DELETE in a read only transaction.
		poolCfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	}
	if cfg.TracerProvider != nil {
		poolCfg.ConnConfig.Tracer = newQueryTracer(cfg.TracerProvider, poolCfg.ConnConfig)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}
	return &DB{pool: pool}, nil
}

// From returns the querier for the current context.
func (d *DB) From(_ context.Context) Querier {
	return d.pool
}

func (d *DB) Ping(ctx context.Context) error {
	return d.pool.Ping(ctx)
}

func (d *DB) Close() {
	d.pool.Close()
}

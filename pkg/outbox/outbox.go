// Package outbox stores events in the same transaction as the change they describe
// and publishes them later, so neither can happen without the other.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"buybikeshop/pkg/database"
	"buybikeshop/pkg/messaging"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/propagation"
)

var ErrNoTransaction = errors.New("outbox: events must be added in a transaction")

var propagator = propagation.NewCompositeTextMapPropagator(
	propagation.TraceContext{},
	propagation.Baggage{},
)

type Outbox struct {
	db    *database.DB
	table string
}

// New uses the table <schema>.outbox.
func New(db *database.DB, schema string) *Outbox {
	return &Outbox{db: db, table: tableName(schema)}
}

func tableName(schema string) string {
	return pgx.Identifier{schema, "outbox"}.Sanitize()
}

// Add stores events in the transaction started by database.DB.InTx. The trace of ctx
// continues in their consumers.
func (o *Outbox) Add(ctx context.Context, events ...messaging.Event) error {
	tx, ok := o.db.From(ctx).(pgx.Tx)
	if !ok {
		return ErrNoTransaction
	}

	headers := propagation.MapCarrier{}
	propagator.Inject(ctx, headers)

	for _, e := range events {
		payload, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("outbox: marshal event: %w", err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO `+o.table+` (id, event_type, payload, headers)
			VALUES ($1, $2, $3, $4)`, e.ID.String(), e.Type, payload, headers)
		if err != nil {
			return fmt.Errorf("outbox: insert event: %w", err)
		}
	}
	return nil
}

package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/order/app/modules/order/internal/domain"
	"buybikeshop/pkg/database"
)

type OrderRepo struct {
	db *database.DB
}

var _ domain.OrderRepo = (*OrderRepo)(nil)

func NewOrderRepo(db *database.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (s *OrderRepo) Create(ctx context.Context, o domain.Order, key domain.IdempotencyKey) (domain.Order, error) {
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.insertOrder(ctx, &o); err != nil {
			return err
		}
		if err := s.insertItems(ctx, o); err != nil {
			return err
		}
		if err := s.insertHistory(ctx, o); err != nil {
			return err
		}
		return s.insertKey(ctx, o.ID, key)
	})
	if err != nil {
		return domain.Order{}, fmt.Errorf("create order: %w", err)
	}
	return o, nil
}

func (s *OrderRepo) insertOrder(ctx context.Context, o *domain.Order) error {
	q := s.db.From(ctx)

	var seq int64
	if err := q.QueryRow(ctx, `SELECT nextval('orders.order_number_seq')`).Scan(&seq); err != nil {
		return fmt.Errorf("next order number: %w", err)
	}
	o.Number = domain.FormatNumber(o.CreatedAt.Year(), seq)

	err := q.QueryRow(ctx, `
		INSERT INTO orders.orders (number, public_token, status, email, full_name, phone,
			ship_country, ship_city, ship_postcode, ship_line1, ship_line2,
			currency, subtotal_minor, shipping_minor, total_minor, created_at, updated_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $16, $17)
		RETURNING id`,
		o.Number, o.PublicToken, o.Status, o.Customer.Email, o.Customer.FullName, o.Customer.Phone,
		o.Address.Country, o.Address.City, o.Address.Postcode, o.Address.Line1, o.Address.Line2,
		o.Currency, o.SubtotalMinor, o.ShippingMinor, o.TotalMinor, o.CreatedAt, o.ExpiresAt,
	).Scan(&o.ID)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}
	return nil
}

func (s *OrderRepo) insertItems(ctx context.Context, o domain.Order) error {
	for _, item := range o.Items {
		_, err := s.db.From(ctx).Exec(ctx, `
			INSERT INTO orders.order_items (order_id, variant_id, product_id, product_title,
				variant_title, sku, unit_price_minor, qty, line_total_minor)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			o.ID, item.VariantID, item.ProductID, item.ProductTitle,
			item.VariantTitle, item.SKU, item.UnitPriceMinor, item.Quantity, item.LineTotalMinor())
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}
	return nil
}

func (s *OrderRepo) insertHistory(ctx context.Context, o domain.Order) error {
	_, err := s.db.From(ctx).Exec(ctx, `
		INSERT INTO orders.order_status_history (order_id, from_status, to_status, created_at)
		VALUES ($1, NULL, $2, $3)`, o.ID, o.Status, o.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert status history: %w", err)
	}
	return nil
}

// insertKey waits for a concurrent transaction holding the same key, so only one
// of two simultaneous requests can commit. An expired key is taken over.
func (s *OrderRepo) insertKey(ctx context.Context, orderID int64, key domain.IdempotencyKey) error {
	tag, err := s.db.From(ctx).Exec(ctx, `
		INSERT INTO orders.idempotency_keys AS k (key, request_hash, order_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (key) DO UPDATE
			SET request_hash = EXCLUDED.request_hash, order_id = EXCLUDED.order_id,
				created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at
			WHERE k.expires_at <= EXCLUDED.created_at`,
		key.Key, key.RequestHash, orderID, key.CreatedAt, key.ExpiresAt)
	if err != nil {
		return fmt.Errorf("insert idempotency key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrIdempotencyKeyTaken
	}
	return nil
}

const orderColumns = `o.id, o.number, o.public_token, o.status, o.email, o.full_name, o.phone,
	o.ship_country, o.ship_city, o.ship_postcode, o.ship_line1, o.ship_line2,
	o.currency, o.subtotal_minor, o.shipping_minor, o.total_minor, o.created_at, o.expires_at`

// orderFields lists scan targets in the order of orderColumns.
func orderFields(o *domain.Order) []any {
	return []any{
		&o.ID, &o.Number, &o.PublicToken, &o.Status, &o.Customer.Email, &o.Customer.FullName, &o.Customer.Phone,
		&o.Address.Country, &o.Address.City, &o.Address.Postcode, &o.Address.Line1, &o.Address.Line2,
		&o.Currency, &o.SubtotalMinor, &o.ShippingMinor, &o.TotalMinor, &o.CreatedAt, &o.ExpiresAt,
	}
}

func (s *OrderRepo) FindByIdempotencyKey(ctx context.Context, key string, now time.Time) (domain.Order, string, error) {
	var (
		o    domain.Order
		hash string
	)
	err := s.db.From(ctx).QueryRow(ctx, `
		SELECT k.request_hash, `+orderColumns+`
		FROM orders.idempotency_keys k
		JOIN orders.orders o ON o.id = k.order_id
		WHERE k.key = $1 AND k.expires_at > $2`, key, now,
	).Scan(append([]any{&hash}, orderFields(&o)...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, "", domain.ErrIdempotencyKeyNotFound
	}
	if err != nil {
		return domain.Order{}, "", fmt.Errorf("find order by idempotency key: %w", err)
	}
	o, err = s.complete(ctx, o)
	return o, hash, err
}

func (s *OrderRepo) FindByPublicToken(ctx context.Context, token string) (domain.Order, error) {
	return s.findOne(ctx, `WHERE o.public_token = $1`, token)
}

func (s *OrderRepo) LockByPublicToken(ctx context.Context, token string) (domain.Order, error) {
	return s.findOne(ctx, `WHERE o.public_token = $1 FOR UPDATE`, token)
}

func (s *OrderRepo) LockByID(ctx context.Context, id int64) (domain.Order, error) {
	return s.findOne(ctx, `WHERE o.id = $1 FOR UPDATE`, id)
}

func (s *OrderRepo) findOne(ctx context.Context, where string, arg any) (domain.Order, error) {
	var o domain.Order
	err := s.db.From(ctx).QueryRow(ctx, `SELECT `+orderColumns+` FROM orders.orders o `+where, arg).Scan(orderFields(&o)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("find order: %w", err)
	}
	return s.complete(ctx, o)
}

func (s *OrderRepo) SetStatus(ctx context.Context, o domain.Order, status domain.Status, reason string, now time.Time) error {
	tag, err := s.db.From(ctx).Exec(ctx, `
		WITH updated AS (
			UPDATE orders.orders
			SET status = $3, version = version + 1, updated_at = $5
			WHERE id = $1 AND status = $2
			RETURNING id
		)
		INSERT INTO orders.order_status_history (order_id, from_status, to_status, reason, created_at)
		SELECT id, $2, $3, $4, $5 FROM updated`, o.ID, o.Status, status, reason, now)
	if err != nil {
		return fmt.Errorf("set order status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("set order status: order %s is no longer %s", o.Number, o.Status)
	}
	return nil
}

func (s *OrderRepo) SetExpiresAt(ctx context.Context, id int64, expiresAt, now time.Time) error {
	_, err := s.db.From(ctx).Exec(ctx, `
		UPDATE orders.orders SET expires_at = $2, version = version + 1, updated_at = $3 WHERE id = $1`, id, expiresAt, now)
	if err != nil {
		return fmt.Errorf("set order deadline: %w", err)
	}
	return nil
}

func (s *OrderRepo) complete(ctx context.Context, o domain.Order) (domain.Order, error) {
	items, err := s.listItems(ctx, o.ID)
	if err != nil {
		return domain.Order{}, err
	}
	o.Items = items
	o.CreatedAt, o.ExpiresAt = o.CreatedAt.UTC(), o.ExpiresAt.UTC()
	return o, nil
}

func (s *OrderRepo) listItems(ctx context.Context, orderID int64) ([]domain.Item, error) {
	rows, err := s.db.From(ctx).Query(ctx, `
		SELECT variant_id, product_id, product_title, variant_title, sku, qty, unit_price_minor
		FROM orders.order_items
		WHERE order_id = $1
		ORDER BY id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Item])
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	return items, nil
}

// CancelExpired also frees the idempotency keys: a customer who retries the same
// checkout later must get a new order, not the cancelled one.
func (s *OrderRepo) CancelExpired(ctx context.Context, now time.Time, limit int) ([]domain.Order, error) {
	rows, err := s.db.From(ctx).Query(ctx, `
		WITH expired AS (
			SELECT id FROM orders.orders o
			WHERE status = 'pending_payment' AND expires_at <= $1
				AND NOT EXISTS (SELECT 1 FROM orders.payments p WHERE p.order_id = o.id AND p.status = 'pending')
			ORDER BY expires_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		), cancelled AS (
			UPDATE orders.orders o
			SET status = $4, version = o.version + 1, updated_at = $1
			FROM expired
			WHERE o.id = expired.id
			RETURNING o.*
		), freed_keys AS (
			DELETE FROM orders.idempotency_keys k
			USING cancelled
			WHERE k.order_id = cancelled.id
		), history AS (
			INSERT INTO orders.order_status_history (order_id, from_status, to_status, reason, created_at)
			SELECT id, $3, $4, $5, $1 FROM cancelled
		)
		SELECT `+orderColumns+` FROM cancelled o`,
		now, limit, domain.StatusPendingPayment, domain.StatusCancelled, domain.ReasonPaymentExpired)
	if err != nil {
		return nil, fmt.Errorf("cancel expired orders: %w", err)
	}
	orders, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Order, error) {
		var o domain.Order
		err := row.Scan(orderFields(&o)...)
		return o, err
	})
	if err != nil {
		return nil, fmt.Errorf("cancel expired orders: %w", err)
	}
	return orders, nil
}

package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/applications/catalog/app/platform/database"
)

type VariantRepo struct {
	db *database.DB
}

var _ domain.VariantRepo = (*VariantRepo)(nil)

func NewVariantRepo(db *database.DB) *VariantRepo {
	return &VariantRepo{db: db}
}

func (s *VariantRepo) ListByIDs(ctx context.Context, ids []int64) ([]domain.ProductVariant, error) {
	rows, err := s.db.From(ctx).Query(ctx, `
		SELECT v.id, v.product_id, v.title, (v.price * 100)::bigint, v.currency, v.sku, v.barcode,
			v.created_at, v.updated_at, p.title
		FROM catalog.store_product_variants v
		JOIN catalog.store_products p ON p.id = v.product_id
		WHERE v.id = ANY($1)
		ORDER BY v.id`, ids)
	if err != nil {
		return nil, fmt.Errorf("list variants by ids: %w", err)
	}
	variants, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ProductVariant, error) {
		var (
			r            variantRecord
			productTitle string
		)
		err := row.Scan(&r.ID, &r.ProductID, &r.Title, &r.PriceMinor, &r.Currency,
			&r.SKU, &r.Barcode, &r.CreatedAt, &r.UpdatedAt, &productTitle)
		return domain.ProductVariant{Variant: r.toDomain(), ProductTitle: productTitle}, err
	})
	if err != nil {
		return nil, fmt.Errorf("list variants by ids: %w", err)
	}
	return variants, nil
}

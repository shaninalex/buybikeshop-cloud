package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/applications/catalog/app/platform/database"
)

type BrandRepo struct {
	db *database.DB
}

var _ domain.BrandRepo = (*BrandRepo)(nil)

func NewBrandRepo(db *database.DB) *BrandRepo {
	return &BrandRepo{db: db}
}

func (s *BrandRepo) List(ctx context.Context) ([]domain.Brand, error) {
	rows, err := s.db.From(ctx).Query(ctx, `SELECT id, title FROM catalog.store_brands ORDER BY title`)
	if err != nil {
		return nil, fmt.Errorf("list brands: %w", err)
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (brandRecord, error) {
		var r brandRecord
		err := row.Scan(&r.ID, &r.Title)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list brands: %w", err)
	}

	brands := make([]domain.Brand, len(records))
	for i, r := range records {
		brands[i] = r.toDomain()
	}
	return brands, nil
}

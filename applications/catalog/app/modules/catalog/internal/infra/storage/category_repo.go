package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/applications/catalog/app/platform/database"
)

type CategoryRepo struct {
	db *database.DB
}

var _ domain.CategoryRepo = (*CategoryRepo)(nil)

func NewCategoryRepo(db *database.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (s *CategoryRepo) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.db.From(ctx).Query(ctx,
		`SELECT id, title, parent_id, parent_title FROM catalog.store_v_categories_tree`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (categoryRecord, error) {
		var r categoryRecord
		err := row.Scan(&r.ID, &r.Title, &r.ParentID, &r.ParentTitle)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	categories := make([]domain.Category, len(records))
	for i, r := range records {
		categories[i] = r.toDomain()
	}
	return categories, nil
}

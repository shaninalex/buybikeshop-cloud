package storage

import (
	"buybikeshop/libs/go/errs"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/applications/catalog/app/platform/database"
)

type ProductRepo struct {
	db *database.DB
}

var _ domain.ProductRepo = (*ProductRepo)(nil)

func NewProductRepo(db *database.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

const productColumns = `
	p.id, p.title, p.description, p.short_description, p.created_at, p.updated_at,
	b.id, b.title,
	c.id, c.title, c.parent_id, parent.title`

const productJoins = `
	FROM catalog.store_products p
	JOIN catalog.store_brands b ON b.id = p.brand_id
	JOIN catalog.store_categories c ON c.id = p.category_id
	LEFT JOIN catalog.store_categories parent ON parent.id = c.parent_id`

func scanProduct(row pgx.Row) (productRecord, error) {
	var r productRecord
	err := row.Scan(
		&r.ID, &r.Title, &r.Description, &r.ShortDescription, &r.CreatedAt, &r.UpdatedAt,
		&r.Brand.ID, &r.Brand.Title,
		&r.Category.ID, &r.Category.Title, &r.Category.ParentID, &r.Category.ParentTitle,
	)
	return r, err
}

func (s *ProductRepo) List(ctx context.Context, f domain.ProductFilter) (domain.ProductPage, error) {
	where, args := productWhere(f)
	q := s.db.From(ctx)

	var total int
	if err := q.QueryRow(ctx, "SELECT count(*)"+productJoins+where, args...).Scan(&total); err != nil {
		return domain.ProductPage{}, fmt.Errorf("count products: %w", err)
	}
	if total == 0 {
		return domain.ProductPage{Items: []domain.Product{}}, nil
	}

	args = append(args, f.Limit, f.Offset)
	sql := "SELECT" + productColumns + productJoins + where +
		" ORDER BY p.id LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))

	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return domain.ProductPage{}, fmt.Errorf("list products: %w", err)
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (productRecord, error) {
		return scanProduct(row)
	})
	if err != nil {
		return domain.ProductPage{}, fmt.Errorf("list products: %w", err)
	}

	ids := make([]int64, len(records))
	for i, r := range records {
		ids[i] = r.ID
	}
	variants, err := s.variantsByProduct(ctx, ids)
	if err != nil {
		return domain.ProductPage{}, err
	}

	products := make([]domain.Product, len(records))
	for i, r := range records {
		products[i] = r.toDomain()
		products[i].Variants = variants[r.ID]
	}
	return domain.ProductPage{Items: products, Total: total}, nil
}

func (s *ProductRepo) Get(ctx context.Context, id int64) (domain.Product, error) {
	row := s.db.From(ctx).QueryRow(ctx, "SELECT"+productColumns+productJoins+" WHERE p.id = $1", id)
	record, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, errs.NotFound("CAT_PRODUCT_NOT_FOUND", "product not found")
	}
	if err != nil {
		return domain.Product{}, fmt.Errorf("get product: %w", err)
	}

	variants, err := s.variantsByProduct(ctx, []int64{id})
	if err != nil {
		return domain.Product{}, err
	}
	product := record.toDomain()
	product.Variants = variants[id]
	return product, nil
}

// variantsByProduct loads variants for all products with one query (no N+1).
// Every requested product gets a non-nil slice.
func (s *ProductRepo) variantsByProduct(ctx context.Context, productIDs []int64) (map[int64][]domain.Variant, error) {
	rows, err := s.db.From(ctx).Query(ctx, `
		SELECT id, product_id, title, (price * 100)::bigint, currency, sku, barcode, created_at, updated_at
		FROM catalog.store_product_variants
		WHERE product_id = ANY($1)
		ORDER BY product_id, id`, productIDs)
	if err != nil {
		return nil, fmt.Errorf("list variants: %w", err)
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (variantRecord, error) {
		var r variantRecord
		err := row.Scan(&r.ID, &r.ProductID, &r.Title, &r.PriceMinor, &r.Currency,
			&r.SKU, &r.Barcode, &r.CreatedAt, &r.UpdatedAt)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list variants: %w", err)
	}

	result := make(map[int64][]domain.Variant, len(productIDs))
	for _, id := range productIDs {
		result[id] = []domain.Variant{}
	}
	for _, r := range records {
		result[r.ProductID] = append(result[r.ProductID], r.toDomain())
	}
	return result, nil
}

// productWhere builds a WHERE clause with positional arguments.
// Values always go through args, never into the SQL string.
func productWhere(f domain.ProductFilter) (string, []any) {
	var conds []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	if f.CategoryID > 0 {
		// the category itself and all nested categories
		conds = append(conds, `p.category_id IN (
			WITH RECURSIVE tree AS (
				SELECT id FROM catalog.store_categories WHERE id = `+arg(f.CategoryID)+`
				UNION ALL
				SELECT child.id FROM catalog.store_categories child JOIN tree ON child.parent_id = tree.id
			)
			SELECT id FROM tree)`)
	}
	if f.BrandID > 0 {
		conds = append(conds, "p.brand_id = "+arg(f.BrandID))
	}
	if f.Search != "" {
		conds = append(conds, "p.title ILIKE "+arg("%"+escapeLike(f.Search)+"%"))
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(s string) string {
	return likeEscaper.Replace(s)
}

package storage

import (
	"time"

	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
)

// Records mirror table rows. Nullable columns are pointers, so the
// "NULL vs empty value" decision is made in one place - the mapping to domain.

type brandRecord struct {
	ID    int64
	Title *string
}

func (r brandRecord) toDomain() domain.Brand {
	return domain.Brand{ID: r.ID, Title: deref(r.Title)}
}

type categoryRecord struct {
	ID          int64
	Title       *string
	ParentID    *int64
	ParentTitle *string
}

func (r categoryRecord) toDomain() domain.Category {
	return domain.Category{
		ID:       r.ID,
		Title:    deref(r.Title),
		ParentID: deref(r.ParentID),
		Parent:   deref(r.ParentTitle),
	}
}

type productRecord struct {
	ID               int64
	Title            string
	Description      string
	ShortDescription string
	CreatedAt        *time.Time
	UpdatedAt        *time.Time
	Brand            brandRecord
	Category         categoryRecord
}

func (r productRecord) toDomain() domain.Product {
	return domain.Product{
		ID:               r.ID,
		Title:            r.Title,
		Description:      r.Description,
		ShortDescription: r.ShortDescription,
		Brand:            r.Brand.toDomain(),
		Category:         r.Category.toDomain(),
		CreatedAt:        deref(r.CreatedAt),
		UpdatedAt:        deref(r.UpdatedAt),
	}
}

type variantRecord struct {
	ID         int64
	ProductID  int64
	Title      string
	PriceMinor int64
	Currency   string
	SKU        *string
	Barcode    *string
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

func (r variantRecord) toDomain() domain.Variant {
	return domain.Variant{
		ID:        r.ID,
		ProductID: r.ProductID,
		Title:     r.Title,
		Price:     domain.Money{Amount: r.PriceMinor, Currency: r.Currency},
		SKU:       deref(r.SKU),
		Barcode:   deref(r.Barcode),
		CreatedAt: deref(r.CreatedAt),
		UpdatedAt: deref(r.UpdatedAt),
	}
}

func deref[T any](v *T) T {
	if v == nil {
		var zero T
		return zero
	}
	return *v
}

package catalogapi

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
	"buybikeshop/libs/go/httpclient"
)

type remoteBrand struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type remoteCategory struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	ParentID int64  `json:"parent_id"`
}

type remotePrice struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type remoteVariant struct {
	ID        int64       `json:"id"`
	Title     string      `json:"title"`
	Price     remotePrice `json:"price"`
	SKU       string      `json:"sku"`
	Barcode   string      `json:"barcode"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type remoteProductVariant struct {
	ID           int64       `json:"id"`
	ProductID    int64       `json:"product_id"`
	ProductTitle string      `json:"product_title"`
	Title        string      `json:"title"`
	Price        remotePrice `json:"price"`
	SKU          string      `json:"sku"`
	Barcode      string      `json:"barcode"`
}

type remoteProduct struct {
	ID               int64           `json:"id"`
	Title            string          `json:"title"`
	ShortDescription string          `json:"short_description"`
	Description      string          `json:"description"`
	Brand            remoteBrand     `json:"brand"`
	Category         remoteCategory  `json:"category"`
	Variants         []remoteVariant `json:"variants"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type remoteProductPage struct {
	Items []remoteProduct `json:"items"`
	Total int             `json:"total"`
}

type Source struct {
	client *httpclient.Client
}

var (
	_ domain.ProductSource  = (*Source)(nil)
	_ domain.BrandSource    = (*Source)(nil)
	_ domain.CategorySource = (*Source)(nil)
	_ domain.VariantSource  = (*Source)(nil)
)

func New(client *httpclient.Client) *Source {
	return &Source{client: client}
}

func (s *Source) List(ctx context.Context, f domain.ProductFilter) (domain.ProductPage, error) {
	q := url.Values{}
	q.Set("limit", strconv.Itoa(f.Limit))
	q.Set("offset", strconv.Itoa(f.Offset))
	if f.CategoryID > 0 {
		q.Set("category_id", strconv.FormatInt(f.CategoryID, 10))
	}
	if f.BrandID > 0 {
		q.Set("brand_id", strconv.FormatInt(f.BrandID, 10))
	}
	if f.Search != "" {
		q.Set("q", f.Search)
	}

	var remote remoteProductPage
	if err := s.client.GetJSON(ctx, "/products", q, &remote); err != nil {
		return domain.ProductPage{}, err
	}

	items := make([]domain.Product, len(remote.Items))
	for i, r := range remote.Items {
		items[i] = toDomain(r)
	}
	return domain.ProductPage{Items: items, Total: remote.Total}, nil
}

func (s *Source) Get(ctx context.Context, id int64) (domain.Product, error) {
	var remote remoteProduct
	if err := s.client.GetJSON(ctx, "/products/"+strconv.FormatInt(id, 10), nil, &remote); err != nil {
		return domain.Product{}, err
	}
	return toDomain(remote), nil
}

func toDomain(r remoteProduct) domain.Product {
	variants := make([]domain.Variant, len(r.Variants))
	for i, v := range r.Variants {
		variants[i] = domain.Variant{
			ID:        v.ID,
			Title:     v.Title,
			Price:     domain.Price{Amount: v.Price.Amount, Currency: v.Price.Currency},
			SKU:       v.SKU,
			Barcode:   v.Barcode,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
		}
	}

	return domain.Product{
		ID:               r.ID,
		Title:            r.Title,
		ShortDescription: r.ShortDescription,
		Description:      r.Description,
		Brand:            domain.Brand{ID: r.Brand.ID, Title: r.Brand.Title},
		Category: domain.Category{
			ID:       r.Category.ID,
			Title:    r.Category.Title,
			ParentID: r.Category.ParentID,
		},
		Variants:  variants,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func (s *Source) ListBrands(ctx context.Context) ([]domain.Brand, error) {
	var remote []remoteBrand
	if err := s.client.GetJSON(ctx, "/brands", nil, &remote); err != nil {
		return nil, err
	}

	brands := make([]domain.Brand, len(remote))
	for i, r := range remote {
		brands[i] = domain.Brand{ID: r.ID, Title: r.Title}
	}
	return brands, nil
}

func (s *Source) ListCategories(ctx context.Context) ([]domain.Category, error) {
	var remote []remoteCategory
	if err := s.client.GetJSON(ctx, "/categories", nil, &remote); err != nil {
		return nil, err
	}

	categories := make([]domain.Category, len(remote))
	for i, r := range remote {
		categories[i] = domain.Category{ID: r.ID, Title: r.Title, ParentID: r.ParentID}
	}
	return categories, nil
}

func (s *Source) ListVariantsByIDs(ctx context.Context, ids []int64) ([]domain.ProductVariant, error) {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}

	var remote []remoteProductVariant
	if err := s.client.GetJSON(ctx, "/variants", url.Values{"ids": {strings.Join(parts, ",")}}, &remote); err != nil {
		return nil, err
	}

	variants := make([]domain.ProductVariant, len(remote))
	for i, r := range remote {
		variants[i] = domain.ProductVariant{
			ID:           r.ID,
			ProductID:    r.ProductID,
			ProductTitle: r.ProductTitle,
			Title:        r.Title,
			Price:        domain.Price{Amount: r.Price.Amount, Currency: r.Price.Currency},
			SKU:          r.SKU,
			Barcode:      r.Barcode,
		}
	}
	return variants, nil
}

package dto

import (
	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"net/url"
	"strconv"
)

const paginationWindow = 2

type CatalogFilter struct {
	Search     string
	CategoryID int64
	BrandID    int64
	Page       int
}

func (f CatalogFilter) IsEmpty() bool {
	return f.Search == "" && f.CategoryID == 0 && f.BrandID == 0
}

func (f CatalogFilter) URL() string {
	q := url.Values{}
	if f.Search != "" {
		q.Set("q", f.Search)
	}
	if f.CategoryID > 0 {
		q.Set("category_id", strconv.FormatInt(f.CategoryID, 10))
	}
	if f.BrandID > 0 {
		q.Set("brand_id", strconv.FormatInt(f.BrandID, 10))
	}
	if f.Page > 1 {
		q.Set("page", strconv.Itoa(f.Page))
	}
	if len(q) == 0 {
		return "/"
	}
	return "/?" + q.Encode()
}

func (f CatalogFilter) WithCategory(id int64) CatalogFilter {
	f.CategoryID, f.Page = id, 1
	return f
}

func (f CatalogFilter) WithBrand(id int64) CatalogFilter {
	f.BrandID, f.Page = id, 1
	return f
}

func (f CatalogFilter) WithPage(page int) CatalogFilter {
	f.Page = page
	return f
}

type CategoryItem struct {
	ID    int64
	Title string
	Depth int
}

type PageLink struct {
	Number int
	URL    string
	Active bool
}

type Pagination struct {
	PrevURL string
	NextURL string
	Pages   []PageLink
}

type CatalogPage struct {
	Filter     CatalogFilter
	Products   []ProductDTO
	Total      int
	Brands     []BrandDTO
	Categories []CategoryItem
	Pagination Pagination
}

func ToCatalogPage(
	filter CatalogFilter,
	pageSize int,
	products contract.ProductPageView,
	brands []contract.BrandView,
	categories []contract.CategoryView,
) CatalogPage {
	brandDTOs := make([]BrandDTO, len(brands))
	for i, b := range brands {
		brandDTOs[i] = BrandDTO{ID: b.ID, Title: b.Title}
	}

	return CatalogPage{
		Filter:     filter,
		Products:   ToProductDTOList(products.Items),
		Total:      products.Total,
		Brands:     brandDTOs,
		Categories: flattenCategories(categories),
		Pagination: paginate(filter, pageSize, products.Total),
	}
}

// flattenCategories orders categories depth-first so children follow their parent.
func flattenCategories(categories []contract.CategoryView) []CategoryItem {
	children := make(map[int64][]contract.CategoryView)
	for _, c := range categories {
		children[c.ParentID] = append(children[c.ParentID], c)
	}

	items := make([]CategoryItem, 0, len(categories))
	visited := make(map[int64]bool, len(categories))
	var walk func(parentID int64, depth int)
	walk = func(parentID int64, depth int) {
		for _, c := range children[parentID] {
			if visited[c.ID] {
				continue
			}
			visited[c.ID] = true
			items = append(items, CategoryItem{ID: c.ID, Title: c.Title, Depth: depth})
			walk(c.ID, depth+1)
		}
	}
	walk(0, 0)
	return items
}

func paginate(filter CatalogFilter, pageSize, total int) Pagination {
	pages := (total + pageSize - 1) / pageSize
	if pages <= 1 {
		return Pagination{}
	}

	var p Pagination
	if filter.Page > 1 {
		p.PrevURL = filter.WithPage(filter.Page - 1).URL()
	}
	if filter.Page < pages {
		p.NextURL = filter.WithPage(filter.Page + 1).URL()
	}
	for n := max(1, filter.Page-paginationWindow); n <= min(pages, filter.Page+paginationWindow); n++ {
		p.Pages = append(p.Pages, PageLink{Number: n, URL: filter.WithPage(n).URL(), Active: n == filter.Page})
	}
	return p
}

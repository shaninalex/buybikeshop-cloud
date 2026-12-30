package dto_test

import (
	"testing"

	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/applications/storefront/app/modules/catalog/contract"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDTO(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Web DTO Suite")
}

func pageNumbers(p dto.Pagination) []int {
	numbers := make([]int, len(p.Pages))
	for i, l := range p.Pages {
		numbers[i] = l.Number
	}
	return numbers
}

func catalogPage(filter dto.CatalogFilter, total int, categories []contract.CategoryView) dto.CatalogPage {
	return dto.ToCatalogPage(filter, 10, contract.ProductPageView{Total: total}, nil, categories)
}

var _ = Describe("CatalogFilter.URL", func() {
	It("returns the root for an empty filter", func() {
		Expect(dto.CatalogFilter{Page: 1}.URL()).To(Equal("/"))
	})

	It("keeps filters and resets the page when a filter changes", func() {
		f := dto.CatalogFilter{Search: "trek bike", BrandID: 2, Page: 3}
		Expect(f.URL()).To(Equal("/?brand_id=2&page=3&q=trek+bike"))
		Expect(f.WithCategory(5).URL()).To(Equal("/?brand_id=2&category_id=5&q=trek+bike"))
	})
})

var _ = Describe("Pagination", func() {
	It("is empty for a single page", func() {
		Expect(catalogPage(dto.CatalogFilter{Page: 1}, 10, nil).Pagination).To(BeZero())
	})

	It("shows a window around the current page", func() {
		p := catalogPage(dto.CatalogFilter{Page: 5}, 100, nil).Pagination
		Expect(pageNumbers(p)).To(Equal([]int{3, 4, 5, 6, 7}))
		Expect(p.PrevURL).To(Equal("/?page=4"))
		Expect(p.NextURL).To(Equal("/?page=6"))
	})

	It("has no previous link on the first page and no next link on the last", func() {
		first := catalogPage(dto.CatalogFilter{Page: 1}, 25, nil).Pagination
		Expect(first.PrevURL).To(BeEmpty())
		Expect(pageNumbers(first)).To(Equal([]int{1, 2, 3}))

		last := catalogPage(dto.CatalogFilter{Page: 3}, 25, nil).Pagination
		Expect(last.NextURL).To(BeEmpty())
	})
})

var _ = Describe("Categories", func() {
	It("puts children right after their parent", func() {
		page := catalogPage(dto.CatalogFilter{Page: 1}, 0, []contract.CategoryView{
			{ID: 1, Title: "Bikes"},
			{ID: 2, Title: "Components"},
			{ID: 3, Title: "Road", ParentID: 1},
			{ID: 4, Title: "Drivetrain", ParentID: 2},
		})
		Expect(page.Categories).To(Equal([]dto.CategoryItem{
			{ID: 1, Title: "Bikes", Depth: 0},
			{ID: 3, Title: "Road", Depth: 1},
			{ID: 2, Title: "Components", Depth: 0},
			{ID: 4, Title: "Drivetrain", Depth: 1},
		}))
	})
})

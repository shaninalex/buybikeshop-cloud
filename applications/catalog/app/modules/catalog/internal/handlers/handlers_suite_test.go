package handlers_test

import (
	"buybikeshop/libs/go/errs"
	"context"
	"testing"

	"buybikeshop/applications/catalog/app/modules/catalog/contract"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/domain"
	"buybikeshop/applications/catalog/app/modules/catalog/internal/handlers"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHandlers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Catalog Handlers Suite")
}

// fakeProductRepo records what the handler sends and returns a canned result.
type fakeProductRepo struct {
	filter    domain.ProductFilter
	requested int64
	page      domain.ProductPage
	product   domain.Product
	err       error
}

func (f *fakeProductRepo) List(_ context.Context, filter domain.ProductFilter) (domain.ProductPage, error) {
	f.filter = filter
	return f.page, f.err
}

func (f *fakeProductRepo) Get(_ context.Context, id int64) (domain.Product, error) {
	f.requested = id
	return f.product, f.err
}

var bike = domain.Product{
	ID:       7,
	Title:    "Trek Domane SL 5",
	Brand:    domain.Brand{ID: 2, Title: "Trek"},
	Category: domain.Category{ID: 5, Title: "Road", ParentID: 1, Parent: "Bikes"},
	Variants: []domain.Variant{{
		ID: 11, ProductID: 7, Title: "56cm",
		Price: domain.Money{Amount: 349900, Currency: "EUR"},
		SKU:   "TREK-DOM-56",
	}},
}

var _ = Describe("ProductList", func() {
	var (
		repo    *fakeProductRepo
		handler *handlers.ProductList
	)

	BeforeEach(func() {
		repo = &fakeProductRepo{}
		handler = handlers.NewProductList(repo)
	})

	It("passes filters and pagination to the repository", func() {
		_, err := handler.Handle(context.Background(), contract.ProductList{
			CategoryID: 1, BrandID: 2, Search: "dom", Limit: 10, Offset: 20,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(repo.filter).To(Equal(domain.ProductFilter{
			CategoryID: 1, BrandID: 2, Search: "dom", Limit: 10, Offset: 20,
		}))
	})

	It("maps the page to views", func() {
		repo.page = domain.ProductPage{Items: []domain.Product{bike}, Total: 42}

		page, err := handler.Handle(context.Background(), contract.ProductList{Limit: 1, Offset: 3})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Total).To(Equal(42))
		Expect(page.Limit).To(Equal(1))
		Expect(page.Offset).To(Equal(3))
		Expect(page.Items).To(HaveLen(1))
		Expect(page.Items[0].Brand.Title).To(Equal("Trek"))
		Expect(page.Items[0].Category.ParentTitle).To(Equal("Bikes"))
		Expect(page.Items[0].Variants[0].PriceMinor).To(Equal(int64(349900)))
		Expect(page.Items[0].Variants[0].Currency).To(Equal("EUR"))
	})

	DescribeTable("rejects invalid queries without calling the repository",
		func(q contract.ProductList) {
			_, err := handler.Handle(context.Background(), q)
			Expect(errs.KindOf(err)).To(Equal(errs.KindValidation))
			Expect(repo.filter).To(BeZero())
		},
		Entry("zero limit", contract.ProductList{Limit: 0}),
		Entry("too big limit", contract.ProductList{Limit: 101}),
		Entry("negative offset", contract.ProductList{Limit: 10, Offset: -1}),
		Entry("negative category", contract.ProductList{Limit: 10, CategoryID: -1}),
		Entry("negative brand", contract.ProductList{Limit: 10, BrandID: -1}),
	)
})

var _ = Describe("ProductDetail", func() {
	var (
		repo    *fakeProductRepo
		handler *handlers.ProductDetail
	)

	BeforeEach(func() {
		repo = &fakeProductRepo{}
		handler = handlers.NewProductDetail(repo)
	})

	It("asks the repository for the requested id and maps the product", func() {
		repo.product = bike

		view, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 7})
		Expect(err).NotTo(HaveOccurred())
		Expect(repo.requested).To(Equal(int64(7)))
		Expect(view.Title).To(Equal("Trek Domane SL 5"))
		Expect(view.Variants).To(HaveLen(1))
	})

	It("returns the repository error", func() {
		repo.err = errs.NotFound("CAT_PRODUCT_NOT_FOUND", "product not found")

		view, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 7})
		Expect(errs.KindOf(err)).To(Equal(errs.KindNotFound))
		Expect(view).To(BeZero())
	})

	It("rejects a non positive id", func() {
		_, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 0})
		Expect(errs.KindOf(err)).To(Equal(errs.KindValidation))
	})
})

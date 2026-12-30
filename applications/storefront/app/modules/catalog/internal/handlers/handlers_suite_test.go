package handlers_test

import (
	"buybikeshop/libs/go/errs"
	"context"
	"testing"
	"time"

	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/domain"
	"buybikeshop/applications/storefront/app/modules/catalog/internal/handlers"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHandlers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Catalog Handlers Suite")
}

// fakeSource records what the handler sends and returns a canned result.
type fakeSource struct {
	requestedID     int64
	requestedFilter domain.ProductFilter
	listCalled      bool

	product domain.Product
	page    domain.ProductPage
	err     error
}

func (f *fakeSource) List(_ context.Context, filter domain.ProductFilter) (domain.ProductPage, error) {
	f.listCalled = true
	f.requestedFilter = filter
	return f.page, f.err
}

func (f *fakeSource) Get(_ context.Context, id int64) (domain.Product, error) {
	f.requestedID = id
	return f.product, f.err
}

var created = time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

func sampleProduct() domain.Product {
	return domain.Product{
		ID:               1,
		Title:            "Trek Domane SL 6",
		ShortDescription: "Endurance road bike",
		Description:      "Endurance carbon road bike",
		Brand:            domain.Brand{ID: 2, Title: "Trek"},
		Category:         domain.Category{ID: 5, Title: "Road", ParentID: 1},
		Variants: []domain.Variant{{
			ID:        10,
			Title:     "Size 56",
			Price:     domain.Price{Amount: "4299.00", Currency: "EUR"},
			SKU:       "TREK-DOM-56",
			CreatedAt: created,
		}},
		CreatedAt: created,
	}
}

func sampleView() contract.ProductView {
	return contract.ProductView{
		ID:               1,
		Title:            "Trek Domane SL 6",
		ShortDescription: "Endurance road bike",
		Description:      "Endurance carbon road bike",
		Brand:            contract.BrandView{ID: 2, Title: "Trek"},
		Category:         contract.CategoryView{ID: 5, Title: "Road", ParentID: 1},
		Variants: []contract.VariantView{{
			ID:        10,
			Title:     "Size 56",
			Price:     contract.PriceView{Amount: "4299.00", Currency: "EUR"},
			SKU:       "TREK-DOM-56",
			CreatedAt: created,
		}},
		CreatedAt: created,
	}
}

var _ = Describe("ProductDetail", func() {
	var (
		source  *fakeSource
		handler *handlers.ProductDetail
	)

	BeforeEach(func() {
		source = &fakeSource{}
		handler = handlers.NewProductDetail(source)
	})

	It("asks the source for the requested id", func() {
		_, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 42})
		Expect(err).NotTo(HaveOccurred())
		Expect(source.requestedID).To(BeEquivalentTo(42))
	})

	It("maps the product to a view", func() {
		source.product = sampleProduct()

		view, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 1})
		Expect(err).NotTo(HaveOccurred())
		Expect(view).To(Equal(sampleView()))
	})

	It("rejects a non-positive id without calling the source", func() {
		_, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 0})
		Expect(errs.KindOf(err)).To(Equal(errs.KindValidation))
		Expect(source.requestedID).To(BeZero())
	})

	It("returns the source error", func() {
		source.err = errs.NotFound("T1", "missing")

		view, err := handler.Handle(context.Background(), contract.ProductDetail{ID: 1})
		Expect(errs.KindOf(err)).To(Equal(errs.KindNotFound))
		Expect(view).To(BeZero())
	})
})

var _ = Describe("ProductList", func() {
	var (
		source  *fakeSource
		handler *handlers.ProductList
	)

	BeforeEach(func() {
		source = &fakeSource{}
		handler = handlers.NewProductList(source)
	})

	It("passes filters to the source and maps the page", func() {
		source.page = domain.ProductPage{Items: []domain.Product{sampleProduct()}, Total: 7}

		page, err := handler.Handle(context.Background(), contract.ProductList{
			CategoryID: 5, BrandID: 2, Search: "trek", Limit: 1, Offset: 3,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(source.requestedFilter).To(Equal(domain.ProductFilter{
			CategoryID: 5, BrandID: 2, Search: "trek", Limit: 1, Offset: 3,
		}))
		Expect(page).To(Equal(contract.ProductPageView{
			Items:  []contract.ProductView{sampleView()},
			Total:  7,
			Limit:  1,
			Offset: 3,
		}))
	})

	DescribeTable("rejects invalid queries without calling the source",
		func(q contract.ProductList) {
			_, err := handler.Handle(context.Background(), q)
			Expect(errs.KindOf(err)).To(Equal(errs.KindValidation))
			Expect(source.listCalled).To(BeFalse())
		},
		Entry("zero limit", contract.ProductList{Limit: 0}),
		Entry("limit above 100", contract.ProductList{Limit: 101}),
		Entry("negative offset", contract.ProductList{Limit: 10, Offset: -1}),
		Entry("negative category", contract.ProductList{Limit: 10, CategoryID: -1}),
		Entry("negative brand", contract.ProductList{Limit: 10, BrandID: -1}),
	)

	It("returns the source error", func() {
		source.err = errs.Platform("T2", "catalog is down")

		_, err := handler.Handle(context.Background(), contract.ProductList{Limit: 10})
		Expect(errs.KindOf(err)).To(Equal(errs.KindPlatform))
	})
})

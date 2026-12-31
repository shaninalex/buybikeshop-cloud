package dto

import (
	"buybikeshop/applications/storefront/app/modules/catalog/contract"
	"strconv"
)

const PlaceholderImage = "/assets/images/placeholder.svg"

type BrandDTO struct {
	ID    int64
	Title string
}

type CategoryDTO struct {
	ID       int64
	Title    string
	ParentID int64
}

type PriceDTO struct {
	Amount   string
	Currency string
}

func (p PriceDTO) String() string {
	return p.Amount + " " + p.Currency
}

type VariantDTO struct {
	ID      int64
	Title   string
	Price   PriceDTO
	SKU     string
	Barcode string
}

type ProductDTO struct {
	ID               int64
	Title            string
	ShortDescription string
	Description      string
	Brand            BrandDTO
	Category         CategoryDTO
	Variants         []VariantDTO
	Image            string
}

func (p ProductDTO) URL() string {
	return "/products/" + strconv.FormatInt(p.ID, 10)
}

func (p ProductDTO) VariantURL(v VariantDTO) string {
	return p.URL() + "/" + strconv.FormatInt(v.ID, 10)
}

func (p ProductDTO) FirstVariant() (VariantDTO, bool) {
	if len(p.Variants) == 0 {
		return VariantDTO{}, false
	}
	return p.Variants[0], true
}

func (p ProductDTO) VariantByID(id int64) (VariantDTO, bool) {
	for _, v := range p.Variants {
		if v.ID == id {
			return v, true
		}
	}
	return VariantDTO{}, false
}

func ToProductDTO(p contract.ProductView) ProductDTO {
	variants := make([]VariantDTO, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = VariantDTO{
			ID:      v.ID,
			Title:   v.Title,
			Price:   PriceDTO{Amount: v.Price.Amount, Currency: v.Price.Currency},
			SKU:     v.SKU,
			Barcode: v.Barcode,
		}
	}

	return ProductDTO{
		ID:               p.ID,
		Title:            p.Title,
		ShortDescription: p.ShortDescription,
		Description:      p.Description,
		Brand:            BrandDTO{ID: p.Brand.ID, Title: p.Brand.Title},
		Category: CategoryDTO{
			ID:       p.Category.ID,
			Title:    p.Category.Title,
			ParentID: p.Category.ParentID,
		},
		Variants: variants,
		Image:    PlaceholderImage,
	}
}

func ToProductDTOList(products []contract.ProductView) []ProductDTO {
	dtos := make([]ProductDTO, len(products))
	for i, p := range products {
		dtos[i] = ToProductDTO(p)
	}
	return dtos
}

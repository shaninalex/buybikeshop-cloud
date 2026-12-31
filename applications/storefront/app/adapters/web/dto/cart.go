package dto

import (
	"fmt"
	"strconv"

	cart "buybikeshop/applications/storefront/app/modules/cart/contract"
	catalog "buybikeshop/applications/storefront/app/modules/catalog/contract"
	"buybikeshop/libs/go/money"
)

type CartItemDTO struct {
	Product   ProductDTO
	Variant   VariantDTO
	Quantity  int
	LineTotal PriceDTO
}

func (i CartItemDTO) UpdateURL() string {
	return "/cart/items/" + strconv.FormatInt(i.Variant.ID, 10)
}

func (i CartItemDTO) RemoveURL() string {
	return i.UpdateURL() + "/remove"
}

type CartDTO struct {
	Items    []CartItemDTO
	Subtotal PriceDTO
}

func (c CartDTO) Count() int {
	count := 0
	for _, item := range c.Items {
		count += item.Quantity
	}
	return count
}

// ToCartDTO skips lines whose variant is no longer in the catalog.
func ToCartDTO(view cart.CartView, variants []catalog.ProductVariantView) (CartDTO, error) {
	byID := make(map[int64]catalog.ProductVariantView, len(variants))
	for _, v := range variants {
		byID[v.ID] = v
	}

	var (
		dto      CartDTO
		subtotal int64
		currency string
	)
	for _, item := range view.CartItems {
		v, ok := byID[int64(item.VariantID)]
		if !ok {
			continue
		}
		price, err := money.ParseMinor(v.Price.Amount)
		if err != nil {
			return CartDTO{}, fmt.Errorf("variant %d: %w", v.ID, err)
		}
		if currency == "" {
			currency = v.Price.Currency
		} else if currency != v.Price.Currency {
			return CartDTO{}, fmt.Errorf("cart mixes currencies %s and %s", currency, v.Price.Currency)
		}

		lineTotal := price * int64(item.Quantity)
		subtotal += lineTotal
		dto.Items = append(dto.Items, CartItemDTO{
			Product: ProductDTO{ID: v.ProductID, Title: v.ProductTitle, Image: PlaceholderImage},
			Variant: VariantDTO{
				ID:      v.ID,
				Title:   v.Title,
				Price:   PriceDTO{Amount: v.Price.Amount, Currency: v.Price.Currency},
				SKU:     v.SKU,
				Barcode: v.Barcode,
			},
			Quantity:  item.Quantity,
			LineTotal: PriceDTO{Amount: money.FormatMinor(lineTotal), Currency: currency},
		})
	}
	dto.Subtotal = PriceDTO{Amount: money.FormatMinor(subtotal), Currency: currency}
	return dto, nil
}

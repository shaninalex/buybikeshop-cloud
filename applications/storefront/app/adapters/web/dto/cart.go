package dto

type CartItemDTO struct {
	Product   ProductDTO
	Variant   VariantDTO
	Quantity  int
	LineTotal PriceDTO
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

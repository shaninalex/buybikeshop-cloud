package templates

import "buybikeshop/applications/storefront/app/adapters/web/dto"

// TODO: replace with the visitor's cart once the cart module is implemented.
var demoCart = dto.CartDTO{
	Items: []dto.CartItemDTO{
		{
			Product:   dto.ProductDTO{ID: 1, Title: "Cube Reaction C:62 Pro", Image: dto.PlaceholderImage},
			Variant:   dto.VariantDTO{ID: 2, Title: "Size M", SKU: "CUBE-RC62P-M", Price: dto.PriceDTO{Amount: "2199.00", Currency: "EUR"}},
			Quantity:  1,
			LineTotal: dto.PriceDTO{Amount: "2199.00", Currency: "EUR"},
		},
		{
			Product:   dto.ProductDTO{ID: 10, Title: "Giro Aether Spherical MIPS", Image: dto.PlaceholderImage},
			Variant:   dto.VariantDTO{ID: 28, Title: "Size M, White", SKU: "GIRO-AETH-M-WH", Price: dto.PriceDTO{Amount: "299.95", Currency: "EUR"}},
			Quantity:  2,
			LineTotal: dto.PriceDTO{Amount: "599.90", Currency: "EUR"},
		},
	},
	Subtotal: dto.PriceDTO{Amount: "2798.90", Currency: "EUR"},
}

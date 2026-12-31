package dto

// TODO: replace with the visitor's cart once the cart module is implemented.
var DemoCart = CartDTO{
	Items: []CartItemDTO{
		{
			Product:   ProductDTO{ID: 1, Title: "Cube Reaction C:62 Pro", Image: PlaceholderImage},
			Variant:   VariantDTO{ID: 2, Title: "Size M", SKU: "CUBE-RC62P-M", Price: PriceDTO{Amount: "2199.00", Currency: "EUR"}},
			Quantity:  1,
			LineTotal: PriceDTO{Amount: "2199.00", Currency: "EUR"},
		},
		{
			Product:   ProductDTO{ID: 10, Title: "Giro Aether Spherical MIPS", Image: PlaceholderImage},
			Variant:   VariantDTO{ID: 28, Title: "Size M, White", SKU: "GIRO-AETH-M-WH", Price: PriceDTO{Amount: "299.95", Currency: "EUR"}},
			Quantity:  2,
			LineTotal: PriceDTO{Amount: "599.90", Currency: "EUR"},
		},
	},
	Subtotal: PriceDTO{Amount: "2798.90", Currency: "EUR"},
}

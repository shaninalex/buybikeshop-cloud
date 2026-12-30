package contract

type CartItemView struct {
	VariantID int
	Quantity  int
}

type CartView struct {
	CartID    string
	CartItems []CartItemView
}

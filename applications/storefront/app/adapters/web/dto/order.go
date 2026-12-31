package dto

import (
	"buybikeshop/applications/storefront/app/modules/order/contract"
	"strings"
)

type OrderItemDTO struct {
	Title        string
	VariantTitle string
	SKU          string
	Quantity     int
	UnitPrice    PriceDTO
	LineTotal    PriceDTO
}

type OrderDTO struct {
	Number       string
	Status       string
	StatusTheme  string
	Items        []OrderItemDTO
	Subtotal     PriceDTO
	Shipping     PriceDTO
	Total        PriceDTO
	Email        string
	Phone        string
	AddressLines []string
	PlacedAt     string
}

func ToOrderDTO(o contract.OrderView) OrderDTO {
	items := make([]OrderItemDTO, len(o.Items))
	for i, item := range o.Items {
		items[i] = OrderItemDTO{
			Title:        item.ProductTitle,
			VariantTitle: item.VariantTitle,
			SKU:          item.SKU,
			Quantity:     item.Quantity,
			UnitPrice:    PriceDTO(item.UnitPrice),
			LineTotal:    PriceDTO(item.LineTotal),
		}
	}

	status, theme := orderStatus(o.Status)
	lines := []string{o.Customer.FullName, o.Address.Line1}
	if o.Address.Line2 != "" {
		lines = append(lines, o.Address.Line2)
	}
	lines = append(lines, o.Address.Postcode+" "+o.Address.City, countryName(o.Address.Country))

	return OrderDTO{
		Number:       o.Number,
		Status:       status,
		StatusTheme:  theme,
		Items:        items,
		Subtotal:     PriceDTO(o.Subtotal),
		Shipping:     PriceDTO(o.Shipping),
		Total:        PriceDTO(o.Total),
		Email:        o.Customer.Email,
		Phone:        o.Customer.Phone,
		AddressLines: lines,
		PlacedAt:     o.CreatedAt.UTC().Format("2 January 2006, 15:04 UTC"),
	}
}

func orderStatus(status string) (label, theme string) {
	switch status {
	case "pending_payment":
		return "Awaiting payment", "theme-warning"
	case "paid", "shipped", "completed":
		return strings.ToUpper(status[:1]) + status[1:], "theme-success"
	case "cancelled", "refunded":
		return strings.ToUpper(status[:1]) + status[1:], "theme-secondary"
	default:
		return status, "theme-secondary"
	}
}

func countryName(code string) string {
	for _, c := range ShippingCountries {
		if c.Code == code {
			return c.Name
		}
	}
	return code
}

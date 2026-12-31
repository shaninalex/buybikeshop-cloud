package handlers

import (
	"errors"
	"fmt"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/libs/go/errs"
)

const (
	maxLines    = 50
	maxQuantity = 99
)

var (
	// JSON decoding turns invalid UTF-8 into U+FFFD.
	plainText = validation.Match(regexp.MustCompile(`^[^\p{Cc}\x{FFFD}]*$`)).Error("contains invalid characters")
	phone     = validation.Match(regexp.MustCompile(`^\+?([ ()-]*[0-9]){7,15}[ ()-]*$`)).Error("must be a valid phone number")
)

func validate(cmd contract.CreateOrder) error {
	customer, address := cmd.Customer, cmd.ShippingAddress

	err := validation.Errors{
		"idempotency_key": validation.Validate(cmd.IdempotencyKey, validation.Required, validation.Length(8, 128), is.PrintableASCII),
		"items":           validation.Validate(cmd.Lines, validation.Required, validation.Length(1, maxLines), validation.Each(validation.By(validateLine))),
		"email":           validation.Validate(customer.Email, validation.Required, validation.RuneLength(0, 254), is.EmailFormat),
		"full_name":       validation.Validate(customer.FullName, validation.Required, validation.RuneLength(0, 200), plainText),
		"phone":           validation.Validate(customer.Phone, validation.RuneLength(0, 32), phone),
		"country":         validation.Validate(address.Country, validation.Required, is.CountryCode2),
		"city":            validation.Validate(address.City, validation.Required, validation.RuneLength(0, 100), plainText),
		"postcode":        validation.Validate(address.Postcode, validation.Required, validation.RuneLength(0, 16), plainText),
		"line1":           validation.Validate(address.Line1, validation.Required, validation.RuneLength(0, 200), plainText),
		"line2":           validation.Validate(address.Line2, validation.RuneLength(0, 200), plainText),
	}.Filter()
	if err != nil {
		return errs.Validation("ORD01", err.Error())
	}
	return nil
}

func validateLine(value any) error {
	line, ok := value.(contract.OrderLine)
	switch {
	case !ok:
		return fmt.Errorf("unexpected type %T", value)
	case line.VariantID <= 0:
		return errors.New("variant_id must be positive")
	case !validQuantity(line.Quantity):
		return fmt.Errorf("qty must be between 1 and %d", maxQuantity)
	}
	return nil
}

func validQuantity(q int) bool { return q >= 1 && q <= maxQuantity }

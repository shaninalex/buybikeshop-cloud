package dto

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type CountryDTO struct {
	Code string // ISO 3166-1 alpha-2
	Name string
}

var ShippingCountries = []CountryDTO{
	{"AT", "Austria"},
	{"CZ", "Czechia"},
	{"FR", "France"},
	{"DE", "Germany"},
	{"IT", "Italy"},
	{"NL", "Netherlands"},
	{"PL", "Poland"},
	{"SK", "Slovakia"},
	{"ES", "Spain"},
	{"UA", "Ukraine"},
}

const (
	MaxEmailLength    = 254
	MaxNameLength     = 200
	MaxPhoneLength    = 32
	MaxCityLength     = 100
	MaxPostcodeLength = 16
	MaxLineLength     = 200
)

type CheckoutForm struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
	Country  string `json:"country"`
	City     string `json:"city"`
	Postcode string `json:"postcode"`
	Line1    string `json:"line1"`
	Line2    string `json:"line2"`
}

var (
	// U+FFFD also matches invalid UTF-8, which Postgres rejects.
	plainText = validation.Match(regexp.MustCompile(`^[^\p{Cc}\x{FFFD}]*$`)).Error("contains invalid characters")
	phone     = validation.Match(regexp.MustCompile(`^\+?([ ()-]*[0-9]){7,15}[ ()-]*$`)).Error("must be a valid phone number")
)

// Validate returns validation.Errors keyed by the json tags, which match the form field names.
func (f CheckoutForm) Validate() error {
	return validation.ValidateStruct(&f,
		// is.Email would also look up the domain in DNS.
		validation.Field(&f.Email, validation.Required, validation.RuneLength(0, MaxEmailLength), is.EmailFormat),
		validation.Field(&f.FullName, validation.Required, validation.RuneLength(0, MaxNameLength), plainText),
		validation.Field(&f.Phone, validation.RuneLength(0, MaxPhoneLength), phone),
		validation.Field(&f.Country, validation.Required, validation.In(countryCodes()...)),
		validation.Field(&f.City, validation.Required, validation.RuneLength(0, MaxCityLength), plainText),
		validation.Field(&f.Postcode, validation.Required, validation.RuneLength(0, MaxPostcodeLength), plainText),
		validation.Field(&f.Line1, validation.Required, validation.RuneLength(0, MaxLineLength), plainText),
		validation.Field(&f.Line2, validation.RuneLength(0, MaxLineLength), plainText),
	)
}

func countryCodes() []any {
	codes := make([]any, len(ShippingCountries))
	for i, c := range ShippingCountries {
		codes[i] = c.Code
	}
	return codes
}

type CheckoutPage struct {
	Cart    CartDTO
	Form    CheckoutForm
	Errors  validation.Errors
	Message string
}

package money

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseMinor turns a non-negative decimal amount into minor units: "1299.00" -> 129900.
func ParseMinor(amount string) (int64, error) {
	units, cents, ok := strings.Cut(amount, ".")
	if !ok || units == "" || len(cents) != 2 {
		return 0, fmt.Errorf("invalid amount %q", amount)
	}
	n, err := strconv.ParseUint(units+cents, 10, 63)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", amount)
	}
	return int64(n), nil
}

func FormatMinor(v int64) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

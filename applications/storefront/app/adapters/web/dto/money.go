package dto

import (
	"fmt"
	"strconv"
	"strings"
)

// parseMinor turns a catalog price into minor units: "1299.00" -> 129900.
func parseMinor(amount string) (int64, error) {
	units, cents, ok := strings.Cut(amount, ".")
	if !ok || len(cents) != 2 {
		return 0, fmt.Errorf("invalid price amount %q", amount)
	}
	n, err := strconv.ParseUint(units+cents, 10, 63)
	if err != nil {
		return 0, fmt.Errorf("invalid price amount %q", amount)
	}
	return int64(n), nil
}

func formatMinor(v int64) string {
	return fmt.Sprintf("%d.%02d", v/100, v%100)
}

package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/errs"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	cartTTL         = 7 * 24 * time.Hour
	maxCartItems    = 50
	maxItemQuantity = 99
)

func cartKey(cartID string) string { return "cart:" + cartID }

// The id is the only thing protecting a guest cart, so it must be unguessable.
func newCartID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never returns an error
	return base64.RawURLEncoding.EncodeToString(b)
}

func validateCartID(cartID string) error {
	if cartID == "" {
		return errs.Validation("CART01", "cart id is required")
	}
	return nil
}

func validateItemID(itemID uint) error {
	if itemID == 0 || itemID > math.MaxInt {
		return errs.Validation("CART02", "item id is invalid")
	}
	return nil
}

func errQuantity() error {
	return errs.Validation("CART03", fmt.Sprintf("item quantity must be between 1 and %d", maxItemQuantity))
}

func loadCart(ctx context.Context, client *redis.Client, cartID string) (contract.CartView, error) {
	fields, err := client.HGetAll(ctx, cartKey(cartID)).Result()
	if err != nil {
		return contract.CartView{}, fmt.Errorf("load cart: %w", err)
	}

	items := make([]contract.CartItemView, 0, len(fields))
	for field, value := range fields {
		variantID, err := strconv.Atoi(field)
		if err != nil {
			return contract.CartView{}, fmt.Errorf("load cart: parse variant id: %w", err)
		}
		quantity, err := strconv.Atoi(value)
		if err != nil {
			return contract.CartView{}, fmt.Errorf("load cart: parse quantity: %w", err)
		}
		items = append(items, contract.CartItemView{VariantID: variantID, Quantity: quantity})
	}

	// Redis hashes are unordered.
	slices.SortFunc(items, func(a, b contract.CartItemView) int {
		return cmp.Compare(a.VariantID, b.VariantID)
	})
	return contract.CartView{CartID: cartID, CartItems: items}, nil
}

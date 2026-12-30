package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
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

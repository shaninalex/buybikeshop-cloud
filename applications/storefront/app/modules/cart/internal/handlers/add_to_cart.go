package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/errs"
	"context"
	"fmt"
	"math"

	"github.com/redis/go-redis/v9"
)

const (
	addedToCart = iota
	cartItemsLimitReached
	itemQuantityLimitReached
)

// A script keeps the limit checks and the write atomic under concurrent requests.
var addToCartScript = redis.NewScript(`
local current = tonumber(redis.call('HGET', KEYS[1], ARGV[1]) or 0)

if current == 0 and redis.call('HLEN', KEYS[1]) >= tonumber(ARGV[3]) then
	return 1
end

if current + tonumber(ARGV[2]) > tonumber(ARGV[4]) then
	return 2
end

redis.call('HINCRBY', KEYS[1], ARGV[1], ARGV[2])
redis.call('EXPIRE', KEYS[1], ARGV[5])

return 0
`)

type AddToCart struct {
	redis *redis.Client
}

func NewAddToCart(redis *redis.Client) *AddToCart {
	return &AddToCart{redis}
}

func (s *AddToCart) Handle(ctx context.Context, cmd contract.AddToCart) (contract.CartView, error) {
	if cmd.ItemID == 0 || cmd.ItemID > math.MaxInt {
		return contract.CartView{}, errs.Validation("CART02", "item id is invalid")
	}
	if cmd.Quantity == 0 || cmd.Quantity > maxItemQuantity {
		return contract.CartView{}, errQuantity()
	}

	cartID := cmd.CartID
	if cartID == "" {
		cartID = newCartID()
	}

	result, err := addToCartScript.Run(ctx, s.redis, []string{cartKey(cartID)},
		cmd.ItemID, cmd.Quantity, maxCartItems, maxItemQuantity, int(cartTTL.Seconds()),
	).Int()
	if err != nil {
		return contract.CartView{}, fmt.Errorf("add to cart: %w", err)
	}

	switch result {
	case addedToCart:
		return loadCart(ctx, s.redis, cartID)
	case cartItemsLimitReached:
		return contract.CartView{}, errs.Validation("CART04", fmt.Sprintf("cart cannot have more than %d different items", maxCartItems))
	case itemQuantityLimitReached:
		return contract.CartView{}, errQuantity()
	default:
		return contract.CartView{}, fmt.Errorf("add to cart: unexpected script result %d", result)
	}
}

func errQuantity() error {
	return errs.Validation("CART03", fmt.Sprintf("item quantity must be between 1 and %d", maxItemQuantity))
}

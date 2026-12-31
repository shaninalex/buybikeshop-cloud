package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/errs"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// The existence check and the write are atomic, so a stale page cannot bring back
// an item removed in another tab.
var updateCartItemScript = redis.NewScript(`
if redis.call('HEXISTS', KEYS[1], ARGV[1]) == 0 then
	return 0
end

if tonumber(ARGV[2]) == 0 then
	redis.call('HDEL', KEYS[1], ARGV[1])
else
	redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
end
redis.call('EXPIRE', KEYS[1], ARGV[3])

return 1
`)

type UpdateCartItem struct {
	redis *redis.Client
}

func NewUpdateCartItem(redis *redis.Client) *UpdateCartItem {
	return &UpdateCartItem{redis}
}

func (s *UpdateCartItem) Handle(ctx context.Context, cmd contract.UpdateCartItem) (contract.CartView, error) {
	if err := validateCartID(cmd.CartID); err != nil {
		return contract.CartView{}, err
	}
	if err := validateItemID(cmd.ItemID); err != nil {
		return contract.CartView{}, err
	}
	if cmd.Quantity > maxItemQuantity {
		return contract.CartView{}, errQuantity()
	}

	updated, err := updateCartItemScript.Run(ctx, s.redis, []string{cartKey(cmd.CartID)},
		cmd.ItemID, cmd.Quantity, int(cartTTL.Seconds()),
	).Bool()
	if err != nil {
		return contract.CartView{}, fmt.Errorf("update cart item: %w", err)
	}
	if !updated {
		return contract.CartView{}, errs.NotFound("CART05", "item is no longer in the cart")
	}
	return loadCart(ctx, s.redis, cmd.CartID)
}

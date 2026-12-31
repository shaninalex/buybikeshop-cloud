package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type RemoveFromCart struct {
	redis *redis.Client
}

func NewRemoveFromCart(redis *redis.Client) *RemoveFromCart {
	return &RemoveFromCart{redis}
}

func (s *RemoveFromCart) Handle(ctx context.Context, cmd contract.RemoveFromCart) (contract.CartView, error) {
	if err := validateCartID(cmd.CartID); err != nil {
		return contract.CartView{}, err
	}
	if err := validateItemID(cmd.ItemID); err != nil {
		return contract.CartView{}, err
	}

	key := cartKey(cmd.CartID)
	_, err := s.redis.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HDel(ctx, key, strconv.FormatUint(uint64(cmd.ItemID), 10))
		p.Expire(ctx, key, cartTTL)
		return nil
	})
	if err != nil {
		return contract.CartView{}, fmt.Errorf("remove from cart: %w", err)
	}
	return loadCart(ctx, s.redis, cmd.CartID)
}

package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type ClearCart struct {
	redis *redis.Client
}

func NewClearCart(redis *redis.Client) *ClearCart {
	return &ClearCart{redis}
}

func (s *ClearCart) Handle(ctx context.Context, cmd contract.ClearCart) (contract.CartView, error) {
	if err := validateCartID(cmd.CartID); err != nil {
		return contract.CartView{}, err
	}
	if err := s.redis.Del(ctx, cartKey(cmd.CartID)).Err(); err != nil {
		return contract.CartView{}, fmt.Errorf("clear cart: %w", err)
	}
	return contract.CartView{CartID: cmd.CartID}, nil
}

package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"context"

	"github.com/redis/go-redis/v9"
)

type GetCart struct {
	redis *redis.Client
}

func NewGetCart(redis *redis.Client) *GetCart {
	return &GetCart{redis}
}

func (s *GetCart) Handle(ctx context.Context, q contract.GetCart) (contract.CartView, error) {
	if err := validateCartID(q.CartID); err != nil {
		return contract.CartView{}, err
	}
	return loadCart(ctx, s.redis, q.CartID)
}

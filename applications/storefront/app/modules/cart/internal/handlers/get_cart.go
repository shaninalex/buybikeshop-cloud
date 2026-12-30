package handlers

import (
	"buybikeshop/applications/storefront/app/modules/cart/contract"
	"buybikeshop/libs/go/errs"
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
	if q.CartID == "" {
		return contract.CartView{}, errs.Validation("CART01", "cart id is required")
	}
	return loadCart(ctx, s.redis, q.CartID)
}

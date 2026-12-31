// Package viewdata gives widgets access to data every page needs, so handlers
// do not have to load it and pass it through the layout.
//
// Data is loaded on first use and at most once per request.
package viewdata

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"buybikeshop/applications/storefront/app/adapters/web/dto"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/httpx"
)

var (
	ViewDataMiddlewareNotInstalledError = errors.New("viewdata: middleware is not installed")
)

type contextKey struct{}

type loaders struct {
	cart func() (dto.CartDTO, error)
}

func Middleware(resolve appcore.Resolve) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			l := &loaders{
				cart: sync.OnceValues(loadCartFunc(r, resolve)),
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, l)))
		})
	}
}

// Cart returns the visitor's cart.
func Cart(ctx context.Context) (dto.CartDTO, error) {
	l, ok := ctx.Value(contextKey{}).(*loaders)
	if !ok {
		return dto.CartDTO{}, ViewDataMiddlewareNotInstalledError
	}
	return l.cart()
}

func loadCartFunc(r *http.Request, resolve appcore.Resolve) func() (dto.CartDTO, error) {
	return func() (dto.CartDTO, error) {
		cart, err := loadCart(r, resolve())
		if err != nil {
			slog.ErrorContext(r.Context(), "load cart failed", "error", err)
		}
		return cart, err
	}
}

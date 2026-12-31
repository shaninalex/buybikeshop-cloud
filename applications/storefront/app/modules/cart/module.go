package cart

import (
	"buybikeshop/applications/storefront/app/modules/cart/internal/handlers"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/appcore/bus"
	"buybikeshop/libs/go/clock"
	"errors"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type Deps struct {
	Log   *slog.Logger
	Clock clock.Clock
	Redis *redis.Client
}
type Module struct {
	deps Deps

	addToCart      *handlers.AddToCart
	updateCartItem *handlers.UpdateCartItem
	removeFromCart *handlers.RemoveFromCart
	clearCart      *handlers.ClearCart
	getCart        *handlers.GetCart
}

func New(d Deps) *Module {

	return &Module{
		deps: d,

		// commands
		addToCart:      handlers.NewAddToCart(d.Redis),
		updateCartItem: handlers.NewUpdateCartItem(d.Redis),
		removeFromCart: handlers.NewRemoveFromCart(d.Redis),
		clearCart:      handlers.NewClearCart(d.Redis),

		// queries
		getCart: handlers.NewGetCart(d.Redis),
	}
}

func (m *Module) Name() string { return "cart" }

func (m *Module) Register(a *appcore.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.addToCart.Handle),
		bus.RegisterCommand(a.Commands, m.updateCartItem.Handle),
		bus.RegisterCommand(a.Commands, m.removeFromCart.Handle),
		bus.RegisterCommand(a.Commands, m.clearCart.Handle),
		bus.RegisterQuery(a.Queries, m.getCart.Handle),
	)
}

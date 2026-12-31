package web

import (
	"buybikeshop/applications/storefront/app/adapters/web/templates/pages"
	"buybikeshop/applications/storefront/app/adapters/web/viewdata"
	"buybikeshop/applications/storefront/assets"
	"buybikeshop/libs/go/appcore"
	"buybikeshop/libs/go/errs"
	"buybikeshop/libs/go/httpx"
	"log/slog"
	"net/http"
	"strings"

	"github.com/a-h/templ"
)

const (
	assetsPrefix = "/assets/"
	pageSize     = 12
)

func RegisterWebRoutes(router *httpx.Mux, resolve appcore.Resolve, log *slog.Logger) {
	router.Use(viewdata.Middleware(resolve))

	router.Handle("GET "+assetsPrefix, http.StripPrefix(assetsPrefix, staticFiles()))

	router.Handle("GET /{$}", handleCatalogPage(resolve))
	router.Handle("GET /products/{id}", handleProductPage(resolve))
	router.Handle("GET /products/{id}/{variant_id}", handleProductVariantPage(resolve))
	router.Handle("GET /cart", handleCartPage())
	router.Handle("POST /cart/items", handleActionAddToCart(resolve, log))
	router.Handle("POST /cart/items/{variant_id}", handleActionUpdateCartItem(resolve))
	router.Handle("POST /cart/items/{variant_id}/remove", handleActionRemoveFromCart(resolve))
	router.Handle("POST /cart/clear", handleActionClearCart(resolve))
	router.Handle("GET /checkout", handleCheckoutPage())
	router.Handle("POST /checkout", handleActionCheckout(resolve))
	router.Handle("GET /orders/{public_token}", handleOrderPage(resolve))
	router.Handle("POST /orders/{public_token}/pay", handleActionPayOrder(resolve))

	router.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail(w, r, errs.NotFound("WEB01", "page not found"))
	}))
}

func staticFiles() http.Handler {
	files := http.FileServerFS(assets.FS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})
}

// fail shows client errors as is; anything else may contain internal details,
// so it is logged and replaced with a generic message.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	status := httpx.StatusFromError(err)
	message := err.Error()
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		message = "Something went wrong. Please try again later."
	}
	render(w, r, status, pages.Error(status, message))
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		slog.ErrorContext(r.Context(), "render failed", "path", r.URL.Path, "error", err)
	}
}

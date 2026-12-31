# Storefront

## Configuration

| Variable                | Default      | Description                        |
|-------------------------|--------------|------------------------------------|
| `PRODUCTS_API_URL`      | **required** | catalog API base URL               |
| `PRODUCTS_API_TIMEOUT`  | `5s`         | upstream HTTP client timeout       |
| `REDIS_URL`             | **required** | redis URL, also `REDIS_URL_FILE`   |
| `HTTP_ADDR`             | `:8080`      | web server                         |
| `ADMIN_ADDR`            | `:9090`      | `GET /metrics`, `GET /healthz`     |
| `OTEL_METRICS_EXPORTER` | `prometheus` | `prometheus`, `otlp` or `none`     |

## Templates

`app/adapters/web/templates`, one `templ` per file:

| Package      | Purpose                                                         |
|--------------|-----------------------------------------------------------------|
| `layouts`    | page skeleton: `<head>`, navbar, scripts                        |
| `pages`      | full pages, the only package handlers render                    |
| `widgets`    | self-contained page blocks: filters, search, cart menu, summary |
| `components` | small building blocks: cards, list items, pagination, icons     |

Imports go one way: `pages` → `layouts` → `widgets` → `components` (levels may be skipped).

Widgets shown on every page load their own data through `app/adapters/web/viewdata`
(e.g. `viewdata.Cart(ctx)` in `widgets/cart_menu.templ`), so handlers and layouts do not pass it.
Data is loaded on first use, once per request.

After editing `*.templ` run `make templ_generate`.

## Tests

```shell
go test ./applications/storefront/...
```

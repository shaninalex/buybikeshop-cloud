# Catalog

API reference: open [`docs/index.html`](docs/index.html) in a browser (source: [`docs/openapi.yaml`](docs/openapi.yaml);
after editing it run `make catalog_docs` to refresh the page).

## Docker

The build context is the repository root, because `go.mod` lives there:

```shell
make catalog_image VERSION=0.1.0
# or directly:
services build -f applications/catalog/Dockerfile --build-arg VERSION=0.1.0 -t buybikeshop/catalog:0.1.0 .

services run --rm --network host \
  -e DATABASE_URL="postgres://user_catalog:catalog-user-password@localhost:5432/bbs_main_db?sslmode=disable" \
  buybikeshop/catalog
```

## Configuration

| Variable                | Default      | Description                                                        |
|-------------------------|--------------|--------------------------------------------------------------------|
| `DATABASE_URL`          | **required** | postgres connection string (secret; `DATABASE_URL_FILE` supported) |
| `DATABASE_MAX_CONNS`    | pgx default  | connection pool size                                               |
| `HTTP_ADDR`             | `:8080`      | REST API                                                           |
| `ADMIN_ADDR`            | `:9090`      | `GET /metrics`, `GET /healthz`                                     |
| `OTEL_METRICS_EXPORTER` | `prometheus` | `prometheus`, `otlp` or `none`                                     |

## Tests

```shell
go test ./applications/catalog/...
```

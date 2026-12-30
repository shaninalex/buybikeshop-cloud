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

## Tests

```shell
go test ./applications/storefront/...
```

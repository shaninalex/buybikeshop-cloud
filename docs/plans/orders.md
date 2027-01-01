# Implementation Plan: Orders (Cart, Orders, Payments, Notifications)

**Status:** active plan (updated 2026-12-07)
**Context:** [Project Overview](../../README.md) · [Roadmap](../roadmap.md) · [TODO Checklist](../todo.md)

---

## 1. Stage Goal & Business Context

Right now **BuyBikeShop** is a public storefront with a product catalog: visitors can browse bicycles and parts, filter by category/brand, and inspect variants, **but cannot place an order yet**.

This plan delivers the first complete purchase loop—**guest checkout from variant selection to payment and confirmation email**:

1. A visitor picks a product variant on the product page and adds it to their cart.
2. On the cart page they see live prices from `catalog`, update quantities, or remove items.
3. They proceed to checkout, enter contact details and a shipping address (no account required), and submit an order.
4. They pay via Stripe (test mode), and upon payment confirmation the order transitions to `paid`.
5. They can view live order status via a private unguessable URL `/orders/{public_token}` and receive email notifications (captured locally in Mailpit).
6. The entire flow is observable in Grafana: a single distributed trace spans `storefront → orders → catalog → Postgres` and continues asynchronously through `outbox → RabbitMQ → notifications`.

---

## 2. Current Repository State (as of 2026-12-07)

This plan reflects what is **already implemented** in the codebase so we avoid duplicating finished work:

### Already Done
- **Base infrastructure (`services/docker-compose.base.yaml`):** Postgres 19, Redis 7.4.0, RabbitMQ 4.3.5, Mailpit.
- **Core observability stack (`services/docker-compose.observability.yaml`):** already extracted into a separate compose file; Prometheus 3.5, Grafana Tempo 2.8 (OTLP 4317/4318), Grafana 12.1 with provisioned datasources (`Prometheus`, `Tempo`), and an initial dashboard (`resources/grafana/provisioning/dashboards/json/buybikeshop-services.json`).
- **Application metrics:** `pkg/telemetry` exports Prometheus/OTLP metrics and Go runtime metrics; `catalog` and `storefront` expose `/metrics` and `/healthz` on admin port `:9090`, HTTP RED metrics (`pkg/httpx/middlewares/metrics.go`), bus metrics (`pkg/telemetry/bus.go`), and HTTP client metrics (`applications/storefront/app/platform/httpclient`).
- **Money representation:** `catalog`'s domain `Money` already stores amounts in minor units (`int64`), while OpenAPI serializes them as decimal strings (`"1299.00"`, `currency: "EUR"`).

### Remaining Work Covered by This Plan
- **DB & migrations:** all migrations still live in a flat `resources/migrations/` directory, and `resources/create_db.sql` only initializes schema `catalog` and `user_catalog`. Needs per-service split.
- **Tracing & logs:** `pkg/telemetry` has no `TracerProvider`, HTTP/pgx/bus spans, or `trace_id`/`span_id` log injection yet. Observability still needs Loki, Grafana Alloy, and Postgres/Redis/RabbitMQ exporters (plus fixing the Prometheus job currently misnamed `"node-exporter"` in `services/prometheus/prometheus.yml`).
- **Catalog:** add batch variant lookup `GET /api/v1/variants?ids=...`.
- **Cart, Orders, Payments, Messaging/Outbox, Notifications:** implement from scratch across the phases below.

---

## 3. Architectural Decisions & Stage Scope

| Topic | Decision | Rationale |
|---|---|---|
| **Cart storage** | Redis, owned by `storefront` | Cart is ephemeral session state; losing Redis is acceptable. |
| **Customers** | Not yet — guest checkout | Contact details and shipping address snapshot live on the order. `customer_id` comes in the Customers stage. |
| **Inventory** | Not yet — everything is "in stock" | Stock reservation and saga compensation come in the Inventory stage. |
| **Payments** | Module inside `applications/orders` behind a `PaymentProvider` port | Avoids unnecessary distributed transactions early while keeping a clean seam to extract later. |
| **Stripe flow** | **Recommended: Stripe Hosted Checkout** (open for confirmation before Phase 4) | `PaymentProvider` supports both Hosted Checkout and Payment Element without blocking earlier phases. |
| **Identifiers** | `int64` internally; `public_token` in guest URLs; `BBS-YYYY-NNNNNN` for humans | Internal IDs never leak order volume or allow URL enumeration. |
| **Money & currency** | Always minor units (`bigint` / `int64`) + `char(3)`; single currency `EUR` | Eliminates floating-point bugs; mixed currencies are rejected with `400`. |
| **Shipping & taxes** | `shipping_minor`, `subtotal_minor`, `total_minor` stored; `shipping_minor = 0` for now | Schema is ready for shipping rates and taxes without redesigning totals. |
| **Events** | **Transactional Outbox + RabbitMQ** across services | At-least-once delivery without losing events on broker or process crashes. |
| **Observability** | Grafana stack: Prometheus + Tempo + Loki + Alloy | Dedicated `services/docker-compose.observability.yaml`, fully provisioned as code. |

### Target Architecture After This Plan

```text
                    ┌─────── Grafana (Prometheus · Tempo · Loki · Alerting) ───────┐
                    │                                                              │
 browser ──► storefront ──► catalog API ──► Postgres (schema: catalog)             │
               │   │                                                               │
               │   └──► Redis (cart:{session_id}, TTL 7d)                          │
               │                                                                   │
               └──► orders API ──► Postgres (schema: orders: orders, payments,     │
                       │  ▲                  idempotency_keys, outbox)             │
                       │  │                     │                                  │
                       │  └── Stripe webhook    └── outbox relay ──► RabbitMQ      │
                       └──► Stripe API (test)                           │          │
                                                                        ▼          │
                                                                 notifications ──► Mailpit
                                                                   (Postgres: schema notifications)
```

---

## 4. Detailed Phase-by-Phase Plan

### Phase 0. Foundations for Multi-Service Operation & Tracing

Prepares shared foundations so `orders` starts with isolated DB ownership, independent migrations, and end-to-end tracing from day one rather than retrofitting multiple services later.

#### 0.1 DB Schemas, Roles & Migrations (Single DB)

Since all services currently share one Postgres database (`bbs_main_db`) in a single monorepo, we keep a single flat `resources/migrations/` directory and existing `make migrate_create` / `make migrate_up` targets, while enforcing strict schema and role isolation per service. Splitting migrations into separate lifecycles can be done later if services move to independent databases.

**Tasks:**
1. **Per-service bootstrap scripts** — replace monolithic `resources/create_db.sql` with idempotent scripts under `resources/db/bootstrap/`:
   - `catalog.sql` — schema `catalog`, role `user_catalog` (`USAGE` + `SELECT` + `ALTER DEFAULT PRIVILEGES ... GRANT SELECT` only);
   - `orders.sql` — schema `orders`, role `user_orders` (`USAGE` + `SELECT, INSERT, UPDATE, DELETE` on tables and `USAGE, SELECT` on sequences in schema `orders` only);
   - `notifications.sql` — added later in Phase 5 when `notifications` is introduced.
   - Guard role creation with `DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = ...) THEN CREATE ROLE ...; END IF; END $$;` so scripts are safely repeatable (and mounted into `/docker-entrypoint-initdb.d` in Compose and Kubernetes).
2. **Orders schema migration:**
   - Add `resources/migrations/<ts>_orders_init.{up,down}.sql` creating `orders` tables and `orders.order_number_seq`.
   - Update `k8s/kustomization.yaml` with `resources/db/bootstrap/*.sql` and the new migration files.

**Definition of Done:** `resources/db/bootstrap/*.sql` are idempotent; `make migrate_up` applies cleanly; `user_catalog` cannot access schema `orders`, and `user_orders` cannot access schema `catalog`.

---

#### 0.2 Distributed Tracing & Log Correlation

**Tasks:**
1. **`pkg/telemetry`:**
   - Add `TracerProvider` alongside `MeterProvider`:
     - OTLP exporter (`go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` or `grpc`, configured via standard `OTEL_TRACES_EXPORTER=otlp|none`, `OTEL_EXPORTER_OTLP_ENDPOINT`);
     - global propagator: `propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})`;
     - configurable sampler (`AlwaysSample` locally, `ParentBased(TraceIDRatioBased)` in production);
     - shut down both providers in `Shutdown(ctx)` joining any errors via `errors.Join`.
   - Add a `slog.Handler` wrapper (`telemetry.WrapLogHandler`) that extracts `trace_id` and `span_id` from `trace.SpanContextFromContext(ctx)` and attaches them to every log record.
2. **`pkg/httpx/middlewares`:**
   - Add `Tracing(tp trace.TracerProvider)` middleware:
     - extracts incoming trace context (`traceparent`);
     - creates a server span named after the matched route pattern (`r.Pattern`, e.g., `GET /products/{id}`, never the raw URL path to avoid cardinality explosion);
     - records standard OTel HTTP semantic attributes and marks the span `codes.Error` on `status >= 500`.
   - Standardize middleware order in `serve.go`: `Recovery → Tracing → Metrics → Logging` (so `Logging` and `Recovery` include the active `trace_id`).
3. **Extract & instrument shared HTTP client (`pkg/httpclient`):**
   - Because `orders` will also call `catalog` over HTTP, move `applications/storefront/app/platform/httpclient` to `pkg/httpclient`.
   - Wrap the `http.RoundTripper` to inject `traceparent` into outbound requests and create a separate child span per retry attempt so retries are visible in Tempo.
4. **Database tracing (pgx):**
   - Attach a `pgx.QueryTracer` (e.g., `github.com/exaring/otelpgx` or a thin OTel wrapper) in Postgres pool setup so SQL statements appear as child spans.
   - *Optional:* when adding `orders`, extract shared `pgxpool` setup into `pkg/database` (with `ReadOnly` and tracer options).
5. **Bus tracing (`pkg/telemetry/bus.go`):**
   - Add tracing middleware next to existing bus metrics so every command and query gets a span.
6. **Wire into `catalog` and `storefront`** and pass `OTEL_TRACES_EXPORTER=otlp` + `OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo:4318` (or `alloy`) in `services/docker-compose.services.yaml`.

**Definition of Done:** a single `GET /products/1` request to `storefront` produces one connected trace in Tempo (`storefront HTTP → query → httpclient → catalog HTTP → query → SQL`), and both services' logs share the exact same `trace_id`.

---

#### 0.3 Completing the Local Observability Stack

**Already in place:** Prometheus, Tempo, and Grafana in `services/docker-compose.observability.yaml`.

**Remaining work:**
1. **Fix `services/prometheus/prometheus.yml`:**
   - Rename the current `"node-exporter"` job to `buybikeshop-services` (or per-service jobs) and prepare scrape targets for `orders:9090` and `notifications:9090`.
2. **Logs (Loki + Grafana Alloy):**
   - Add `loki` and `alloy` to `services/docker-compose.observability.yaml` (configs under `services/loki/loki.yaml` and `services/alloy/config.alloy`).
   - Alloy ships container logs to Loki and can also act as the single OTLP collector forwarding traces to Tempo (setting up tail sampling in Phase 6).
   - Provision `Loki` in `resources/grafana/provisioning/datasources/datasources.yaml` with `derivedFields` linking `trace_id` to Tempo, and enable `tracesToLogsV2` on `Tempo` linking back to Loki.
3. **Infrastructure exporters:**
   - `postgres_exporter` for Postgres;
   - `redis_exporter` for Redis;
   - RabbitMQ: enable `rabbitmq_prometheus` (port `15692`) via `rabbitmq:4.3.5-management` or an `enabled_plugins` config file (`[rabbitmq_management,rabbitmq_prometheus].`), and add its scrape target in `prometheus.yml`.
4. **Developer-friendly `Makefile` targets:**
   - `make deps_start` — starts `base` + `observability` only (without containerized Go services so local `go run` works without port 8080/8081 conflicts).
   - `make observability_start` — starts only the observability stack.

**Definition of Done:** all three datasources (`Prometheus`, `Tempo`, `Loki`) are green in Grafana, Postgres/Redis/RabbitMQ metrics appear in Prometheus, and jumping from a trace in Tempo opens the matching log lines in Loki.

---

### Phase 1. Cart (Catalog `/variants` + Storefront + Redis)

After this phase, visitors can select variants on product pages and manage a shopping cart with live catalog prices.

#### 1.1 Catalog Addition: Batch Variant Lookup

Both the storefront cart and the `orders` service need live prices, SKUs, and product titles for a list of variant IDs.

- **Endpoint:** `GET /api/v1/variants?ids=1,2,3`
- **Validation:**
  - `ids` is required, comma-separated positive `int64` values;
  - deduplicate IDs on input;
  - cap batch size (e.g., max `100` IDs) — otherwise `400 Bad Request`.
- **Behavior:**
  - single SQL query joining `catalog.products` with `WHERE v.id = ANY($1)`;
  - unknown IDs are omitted from the response; callers decide how to react (cart warns and drops stale items; `orders` rejects order creation with `400`).
- **Response payload (JSON):**
  ```json
  [
    {
      "id": 1,
      "product_id": 10,
      "product_title": "Cube Hyde Race",
      "title": "Size M, Grey",
      "sku": "CUBE-HYDR-M-GR",
      "price": { "amount": "1299.00", "currency": "EUR" }
    }
  ]
  ```
- **Implementation in `applications/catalog`:** add `VariantListByIDs` query in `modules/catalog/contract`, handler + SQL in `internal/`, HTTP handler in `adapters/api/handler/variant/`, update `docs/openapi.yaml`, add tests.

#### 1.2 Storefront `cart` Module + Redis

- **Guest session cookie:**
  - cookie `bbs_cart_sid` with 32 cryptographically random bytes (`crypto/rand`, hex/base64url);
  - attributes: `HttpOnly: true`, `SameSite: Lax`, `Path: /`, `MaxAge: 7 days`, `Secure: true` outside dev (`COOKIE_SECURE` env var);
  - created lazily on the first cart write so read-only crawlers/bots do not pollute Redis.
- **Redis model:**
  - key `cart:{session_id}` as a **Hash**: `field = variant_id (int64)`, `value = qty (int)`;
  - 7-day TTL refreshed (`EXPIRE`) on every write;
  - defensive limits: max 50 distinct line items per cart, `qty` within `1..99`;
  - client: `github.com/redis/go-redis/v9` with OpenTelemetry instrumentation (`redisotel`) for Redis spans in Tempo.
- **CSRF protection:**
  - enable Go 1.27 standard library `http.CrossOriginProtection` across state-changing (`POST`) routes.
- **Module layout (`applications/storefront/app/modules/cart`):**
  - mirrors `modules/catalog`: `contract/` (`AddItem`, `UpdateItemQty`, `RemoveItem`, `ClearCart`, `GetCart`, `GetCartCount`), `internal/domain`, `internal/handlers`, `internal/infra/redis`.
- **Web routes (`adapters/web/router.go`):**
  - `GET /cart` — hydrates cart lines via `catalog /api/v1/variants`; removes any vanished variants and notifies the user;
  - `POST /cart/items` — add `variant_id`, `qty` (PRG pattern: `303 See Other` back to product or `/cart`);
  - `POST /cart/items/{variant_id}` — update quantity (`qty=0` removes item);
  - `POST /cart/items/{variant_id}/remove` — remove item.
- **Templates (`adapters/web/templates/`):**
  - `widgets/cart_menu.templ`: navbar "Cart" link with item count badge;
  - `pages/product.templ`: "Add to cart" form/button per variant (with quantity input or variant selector);
  - `pages/cart.templ`: cart table (product, variant, SKU, unit price, quantity controls, line total), subtotal, and "Proceed to Checkout" button.
- **Metrics:** `storefront_cart_items_added_total`, `storefront_cart_items_removed_total`, plus Redis latency spans and `redis_exporter`.

**Definition of Done:** a user adds two variants from product pages, sees the updated navbar badge, opens `/cart`, changes quantities, removes an item, reloads the page with state intact in Redis, and Tempo shows Redis spans alongside the `catalog /api/v1/variants` call.

---

### Phase 2. Orders Service (`applications/orders`) & Storefront Checkout

The core of this stage: after Phase 2, visitors can **submit a real order end-to-end** (prior to Stripe integration, orders land in `pending_payment` and redirect directly to the order status page).

#### 2.1 Shared `pkg/money` & `applications/orders` Skeleton

- **Extract `pkg/money`:** shared `Money` type (`int64` minor units + `Currency`), float-free decimal string parsing/formatting (`"1299.00"` ↔ `129900`), and currency-checked arithmetic. Adopt across `catalog`, `storefront`, and `orders`.
- **Scaffold `applications/orders`** matching `applications/catalog`:
  - `app/main.go`
  - `app/bootstrap/` (`cli.go`, `config.go`, `bootstrap.go`, `modules.go`, `serve.go`)
  - `app/adapters/api/` (`router.go`, `handler/...`)
  - `app/modules/orders/` (`module.go`, `contract/`, `internal/domain/`, `internal/handlers/`, `internal/infra/`)
  - `app/platform/database/` (or shared `pkg/database`)
  - `docs/openapi.yaml` + `docs/index.html`
  - `Dockerfile`
- **Configuration (`orders`):** `HTTP_ADDR` (`:8080`, local `:8082`), `ADMIN_ADDR` (`:9090`, local `:9092`), `DATABASE_URL` (`user_orders`), `CATALOG_API_URL`, `OTEL_METRICS_EXPORTER`, `OTEL_TRACES_EXPORTER`, `ORDER_EXPIRY_TTL` (default `30m`).
- **Makefile & Compose:** add `orders_run`, `orders_test`, `orders_docs`, `orders_image` to `Makefile`; add `orders` to `services/docker-compose.services.yaml` and `orders:9090` to `services/prometheus/prometheus.yml`.

#### 2.2 Data Model (Schema `orders`)

Migration `resources/migrations/orders/<ts>_init.up.sql`:

```sql
CREATE SEQUENCE orders.order_number_seq START 1;

CREATE TABLE orders.orders (
    id              BIGSERIAL PRIMARY KEY,
    number          TEXT        NOT NULL UNIQUE, -- e.g. BBS-2026-000123
    public_token    TEXT        NOT NULL UNIQUE, -- 32 bytes crypto/rand (base64url)
    status          TEXT        NOT NULL,
    email           TEXT        NOT NULL,
    full_name       TEXT        NOT NULL,
    phone           TEXT        NOT NULL DEFAULT '',
    ship_country    CHAR(2)     NOT NULL,        -- ISO 3166-1 alpha-2
    ship_city       TEXT        NOT NULL,
    ship_postcode   TEXT        NOT NULL,
    ship_line1      TEXT        NOT NULL,
    ship_line2      TEXT        NOT NULL DEFAULT '',
    currency        CHAR(3)     NOT NULL,        -- EUR
    subtotal_minor  BIGINT      NOT NULL CHECK (subtotal_minor >= 0),
    shipping_minor  BIGINT      NOT NULL DEFAULT 0 CHECK (shipping_minor >= 0),
    total_minor     BIGINT      NOT NULL CHECK (total_minor >= 0),
    version         INT         NOT NULL DEFAULT 1, -- optimistic locking
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL            -- created_at + 30m for auto-cancel
);

CREATE INDEX idx_orders_status_expires_at
    ON orders.orders (expires_at)
    WHERE status = 'pending_payment';

CREATE TABLE orders.order_items (
    id               BIGSERIAL PRIMARY KEY,
    order_id         BIGINT NOT NULL REFERENCES orders.orders(id) ON DELETE CASCADE,
    variant_id       BIGINT NOT NULL, -- logical ref into catalog, no cross-schema FK
    product_id       BIGINT NOT NULL,
    product_title    TEXT   NOT NULL, -- snapshot at purchase time
    variant_title    TEXT   NOT NULL,
    sku              TEXT   NOT NULL DEFAULT '',
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor >= 0),
    qty              INT    NOT NULL CHECK (qty > 0),
    line_total_minor BIGINT NOT NULL CHECK (line_total_minor >= 0)
);

CREATE INDEX idx_order_items_order_id ON orders.order_items (order_id);

CREATE TABLE orders.order_status_history (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT      NOT NULL REFERENCES orders.orders(id) ON DELETE CASCADE,
    from_status TEXT        NULL,
    to_status   TEXT        NOT NULL,
    reason      TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_order_status_history_order_id ON orders.order_status_history (order_id);

CREATE TABLE orders.idempotency_keys (
    key          TEXT        PRIMARY KEY,
    request_hash TEXT        NOT NULL, -- SHA-256 of canonical request body
    order_id     BIGINT      NOT NULL REFERENCES orders.orders(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL  -- TTL, e.g. 24h
);

CREATE INDEX idx_idempotency_keys_expires_at ON orders.idempotency_keys (expires_at);
```

- **Order number:** generated inside the insert transaction as `fmt.Sprintf("BBS-%d-%06d", now.Year(), nextval)` using `orders.order_number_seq`. Gaps from rolled-back transactions are acceptable. The internal `id` never appears in customer-facing UI or emails.
- **Optimistic locking:** status updates run `UPDATE orders.orders SET status = $1, version = version + 1, updated_at = now() WHERE id = $2 AND version = $3`; `0 rows affected` returns a domain conflict error (`409`).

#### 2.3 Domain Model & State Machine

```text
pending_payment ──► paid ──► shipped ──► completed
       │              │
       ▼              ▼
   cancelled       refunded
```

- **Transition rules (enforced in `internal/domain`):**
  - `pending_payment → paid`: confirmed payment (via webhook or reconciliation in Phase 4).
  - `pending_payment → cancelled`: expiry job after 30 minutes unpaid (`reason: "payment_expired"`), or manual/customer cancellation (`"customer_cancelled"` / `"admin_cancelled"`).
  - `paid → shipped` and `shipped → completed`: set manually through the internal/admin endpoint until `backoffice` exists.
  - `paid → refunded`: supported in the state machine for future refund flows.
  - Any disallowed transition (e.g., `cancelled → paid` or `completed → cancelled`) returns `errs.Conflict` (`409`).
- **Atomicity:** every state change writes a row to `order_status_history` (and from Phase 3 onward, an event to `orders.outbox`) in a **single** database transaction.

#### 2.4 Orders HTTP API

1. **`POST /api/v1/orders`** — create an order:
   - **Headers:** `Idempotency-Key` (required, 8..128 chars; missing → `400`).
   - **Body:**
     ```json
     {
       "items": [{ "variant_id": 1, "qty": 2 }],
       "customer": { "email": "rider@example.com", "full_name": "Alex Rider", "phone": "+380..." },
       "shipping_address": {
         "country": "UA", "city": "Kyiv", "postcode": "01001", "line1": "Main St 1", "line2": ""
       }
     }
     ```
   - **Validation & behavior:**
     - Validate non-empty items (max 50 lines, merge duplicate `variant_id`s, `qty` 1..99), valid email, required shipping fields.
     - Check `Idempotency-Key`: same key + matching `request_hash` → return existing order (`200 OK`); same key + different `request_hash` → `409 Conflict`. Guard concurrent races using the `PRIMARY KEY` constraint on `idempotency_keys.key` inside the transaction.
     - Fetch authoritative prices from `catalog GET /api/v1/variants?ids=...`; **never** accept prices from the caller.
     - Reject with `400 Bad Request` if any variant is unknown or currency is not `EUR` / mixed.
     - Persist `orders`, `order_items` (with title/SKU/price snapshots), initial `order_status_history` (`NULL → pending_payment`), and `idempotency_keys` in one transaction.
   - **Response (`201 Created`):** order representation with `number`, `public_token`, `status`, totals, items, and `expires_at`.
2. **`GET /api/v1/orders/{public_token}`** — guest order view (omits internal `id`; returns `number`, status, items, totals, shipping summary). Unknown token → `404`.
3. **`POST /api/v1/orders/{id}/status`** — internal/admin-only endpoint for manual transitions (`shipped`, `completed`, `cancelled`). **Never exposed through `storefront`** (mount under `/internal/v1/...` or on the admin server to prevent accidental public exposure).

#### 2.5 Background Jobs in `orders`

Managed goroutines in `serve.go` with graceful shutdown tied to `cmd.Context()`:
- **Expiry job (every 1m):** selects `pending_payment` orders with `expires_at < now()` in batches of 50 (`FOR UPDATE SKIP LOCKED`), transitions each to `cancelled` (`reason: "payment_expired"`), records history (and outbox event from Phase 3).
- **Idempotency cleanup job (every 1h):** deletes rows from `orders.idempotency_keys WHERE expires_at < now()`.

#### 2.6 Storefront Checkout & Order Page

- Add `applications/storefront/app/modules/orders` (HTTP client built on `pkg/httpclient`, env `ORDERS_API_URL`).
- **Routes:**
  - `GET /checkout`: redirects to `/cart` if cart is empty; renders contact/shipping form alongside live cart summary from `catalog`.
  - `POST /checkout`:
    - validates form (re-renders with user input and error messages on invalid fields);
    - derives a deterministic `Idempotency-Key` from `session_id` + hash of current cart contents (prevents double-click duplicate orders);
    - calls `orders POST /api/v1/orders`;
    - clears the Redis cart on success;
    - redirects to payment (Phase 4) or directly to `/orders/{public_token}` until Phase 4 is built.
  - `GET /orders/{public_token}`: order status page showing `BBS-...` number, status badge, item snapshot, totals, shipping address, and timestamp.
- **Business metrics in `orders`:**
  - `orders_created_total`
  - `orders_paid_total`
  - `orders_cancelled_total{reason}`
  - `orders_value_minor` (histogram in EUR cents)

**Definition of Done:** full browser flow works end-to-end (catalog → product → cart → checkout → order created → cart cleared → `/orders/{public_token}`); retrying `POST /api/v1/orders` with the same `Idempotency-Key` never creates duplicates; expiry job cancels unpaid orders after TTL.

---

### Phase 3. Async Messaging (RabbitMQ + Transactional Outbox)

Decouples `orders` from downstream consumers (`notifications`, and later `inventory` and `customers`) with guaranteed at-least-once delivery.

#### 3.1 Shared `pkg/messaging` (`github.com/rabbitmq/amqp091-go`)

- **Event Envelope (JSON):**
  ```json
  {
    "id": "01945f2a-...",
    "type": "order.paid",
    "version": 1,
    "occurred_at": "2026-12-07T15:04:05Z",
    "producer": "buybikeshop/applications/orders",
    "data": { ... }
  }
  ```
- **Code-declared topology:**
  - Durable topic exchange `bbs.events`.
  - Per consumer:
    - main queue `<service>.<consumer_name>` bound to routing keys (e.g., `order.*`);
    - retry queue `<queue>.retry` with `x-message-ttl` and `x-dead-letter-exchange` routing back to the consumer;
    - dead-letter queue `<queue>.dlq` after N failed handling attempts (counted via AMQP `x-death` header);
    - all three are quorum queues with at-least-once dead lettering.
- **Publisher:**
  - publisher confirms (`Confirm(false)`) and `DeliveryMode: Persistent`;
  - injects W3C `traceparent` into AMQP `Headers`;
  - publishes with `mandatory`: an event without a bound queue returns `ErrUnroutable` instead of being lost silently.
- **Consumer:**
  - `Qos` prefetch limit (e.g., `10`);
  - manual `Ack` on success, `Nack(requeue=false)` on failure (routes to retry); the last attempt, `ErrPermanent` and malformed events are published to the DLQ and then acked;
  - extracts `traceparent` from AMQP `Headers` (continues or links parent trace);
  - graceful shutdown stopping new deliveries and draining in-flight handlers.
- **Metrics:** `messaging_published_total{type,result}`, `messaging_consumed_total{queue,type,result}`, `messaging_redelivered_total{queue}`, `messaging_handle_duration_seconds{queue,type}`.

#### 3.2 Shared `pkg/outbox`

- **`outbox` table in each publishing service's schema (starting with `orders.outbox`):**
  ```sql
  CREATE TABLE orders.outbox (
      id              UUID        PRIMARY KEY,
      event_type      TEXT        NOT NULL, -- also the routing key
      payload         JSONB       NOT NULL, -- the whole event envelope
      headers         JSONB       NOT NULL, -- trace context
      created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
      next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      attempts        INT         NOT NULL DEFAULT 0,
      last_error      TEXT        NOT NULL DEFAULT '',
      published_at    TIMESTAMPTZ NULL
  );

  CREATE INDEX idx_outbox_unpublished
      ON orders.outbox (next_attempt_at, id)
      WHERE published_at IS NULL;
  ```
- **Write API:** `outbox.Add(ctx, events...)` joins the transaction started by `database.DB.InTx` (and fails outside of one), serializes the `Envelope`, and captures the current W3C `traceparent` from `ctx`.
- **Relay worker:**
  - polls batches via `FOR UPDATE SKIP LOCKED` (every second);
  - publishes via `pkg/messaging` Publisher preserving trace headers;
  - sets `published_at`, or increments `attempts`, records `last_error` and postpones the event (1s doubling to about a minute), so a failing event does not block the rest;
  - periodic cleanup deletes published rows older than 7 days.
- **Metrics:** `outbox_pending` (gauge), `outbox_oldest_age_seconds` (gauge), `outbox_publish_errors_total` (counter).

#### 3.3 Integration in `applications/orders`

- Add `orders.outbox` migration and start the Outbox Relay in `orders/app/bootstrap/serve.go`.
- Publish self-contained integration events (so `notifications` does not need to call back into `orders`):
  - `order.created` (number, `public_token`, email, full name, totals, items, `expires_at`);
  - `order.paid` (number, `public_token`, email, full name, totals, paid timestamp);
  - `order.cancelled` (number, `public_token`, email, full name, reason);
  - `order.shipped` (number, `public_token`, email).

**Definition of Done:** integration tests prove that: (1) a transactional event reaches a consumer carrying the same `trace_id`; (2) stopping RabbitMQ does not block order creation and queued outbox rows drain automatically once RabbitMQ restarts; (3) poison messages land in `.dlq` after N retries.

---

### Phase 4. Payments Module (`payments` inside `orders` + Stripe Test Mode)

#### 4.1 `PaymentProvider` Port & Stripe Flow Choice

New module `applications/orders/app/modules/payments`, registered in `applications/orders` via `appcore`:

```go
type PaymentProvider interface {
    StartPayment(ctx context.Context, req StartPaymentRequest) (PaymentStart, error)
    ParseWebhook(payload []byte, signature string) (PaymentEvent, error)
    GetPaymentStatus(ctx context.Context, providerRef string) (ProviderPaymentStatus, error)
}
```

- **Stripe flow options:**
  - **Hosted Checkout (recommended for MVP):** `StartPayment` creates a Stripe Checkout Session and returns `RedirectURL`; `storefront` issues `303 See Other` to Stripe, and Stripe redirects back to `/orders/{public_token}?payment=return`. Zero custom payment JS and minimal security surface.
  - **Payment Element:** `StartPayment` creates a `PaymentIntent` and returns `ClientSecret`; `storefront` mounts Stripe.js.
  - Because both sit behind `PaymentProvider`, only `StartPayment` and a single storefront view differ.

#### 4.2 Data Model (Schema `orders`)

Migration `resources/migrations/orders/<ts>_payments.up.sql`:

```sql
CREATE TABLE orders.payments (
    id            BIGSERIAL PRIMARY KEY,
    order_id      BIGINT      NOT NULL REFERENCES orders.orders(id),
    provider      TEXT        NOT NULL,        -- 'stripe'
    provider_ref  TEXT        NOT NULL UNIQUE, -- cs_test_... or pi_...
    status        TEXT        NOT NULL,        -- pending, succeeded, failed, expired, refunded
    amount_minor  BIGINT      NOT NULL CHECK (amount_minor > 0),
    currency      CHAR(3)     NOT NULL,
    checkout_url  TEXT        NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_order_id ON orders.payments (order_id);
CREATE INDEX idx_payments_pending
    ON orders.payments (created_at)
    WHERE status = 'pending';

CREATE TABLE orders.provider_events (
    provider_event_id TEXT        PRIMARY KEY, -- Stripe evt_...
    provider          TEXT        NOT NULL,
    event_type        TEXT        NOT NULL,
    received_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at      TIMESTAMPTZ NULL
);
```

#### 4.3 Payment Flow & Edge Cases

1. **Start payment (`POST /api/v1/orders/{public_token}/payment`):**
   - Verifies the order is `pending_payment` and not expired.
   - If an active `pending` payment already exists, returns its `checkout_url` (idempotent on retries).
   - Calls Stripe with a Stripe `Idempotency-Key` (e.g., `order:{order_id}:attempt:{n}`).
   - Persists a `pending` row in `orders.payments` and returns `redirect_url` (or `client_secret`).
2. **Storefront wiring:**
   - `POST /checkout` creates the order, calls `POST /api/v1/orders/{public_token}/payment`, and redirects the customer to Stripe.
   - `/orders/{public_token}` **always** renders status from the database—never trusts redirect query parameters. While `pending_payment` (webhook in flight or payment abandoned), displays a "Pay now / Retry payment" button (optionally with a short auto-refresh right after returning from Stripe).
3. **Stripe webhook (`POST /api/v1/payments/stripe/webhook`):**
   - Reads raw body (capped at e.g. `64 KiB`) and verifies `Stripe-Signature` using `STRIPE_WEBHOOK_SECRET`. Invalid signature → `400` + increment `payments_webhook_signature_failures_total`.
   - Inserts `provider_event_id` into `orders.provider_events ON CONFLICT DO NOTHING`; duplicate → immediately return `200 OK`.
   - `checkout.session.completed` / `payment_intent.succeeded`:
     - verifies amount and currency match the order;
     - in one transaction: `payment → succeeded`, `order → paid` (with `order_status_history`), outbox `order.paid`.
     - *Late-payment edge case:* if the order was already auto-cancelled by the expiry job before the webhook arrived, do not violate state-machine invariants—log at error level, increment alert metric `payments_late_payment_after_cancel_total`, and record for manual review / future auto-refund.
   - `payment_intent.payment_failed` / `checkout.session.expired`:
     - marks payment `failed` / `expired`, keeps order `pending_payment` so the customer can retry or let expiry cancel it.

#### 4.4 Reliability, Security & Local Testing

- **Reconciliation job (every 5m):** queries Stripe via `GetPaymentStatus` for payments stuck in `pending` for > 10 minutes and reconciles state (covers dropped webhooks). Increments `payments_reconciliation_corrections_total` whenever a mismatch is fixed (should normally be `0`).
- **Secrets:** `STRIPE_SECRET_KEY` and `STRIPE_WEBHOOK_SECRET` wrapped in `secure.Secret` (`pkg/secure`), test keys only (`sk_test_...`, `whsec_...`).
- **Local webhook forwarding:**
  ```bash
  stripe listen --forward-to http://localhost:8082/api/v1/payments/stripe/webhook
  ```
- **Metrics:** `payments_started_total{provider}`, `payments_webhooks_total{provider,type,result}`, `payments_webhook_signature_failures_total`, `payments_reconciliation_corrections_total`, `payments_provider_duration_seconds`.

**Definition of Done:** paying with a Stripe test card (`4242...`) moves the order to `paid`; replaying the webhook (`stripe events resend`) is a safe no-op; bad signatures are rejected; stopping `stripe listen` is recovered by the reconciliation job.

---

### Phase 5. Notifications Service (`applications/notifications`)

The first purely **event-driven** service in the platform—no public HTTP API, consumes RabbitMQ only, exposes admin `:9090` (`/metrics`, `/healthz`).

#### 5.1 Extract Shared `pkg/mail`

`platform/mail/sender.go` is currently duplicated in `applications/catalog` and `applications/storefront`.
- Move it to `pkg/mail` (remove both copies, add `context.Context` support, multipart text + HTML bodies, SMTP timeouts, and OTel spans).

#### 5.2 Service Skeleton & Schema

- **Layout:** `bootstrap`, `adapters/consumer`, `modules/notifications`, `Dockerfile`, `Makefile` (`notifications_run`, `notifications_test`, `notifications_image`), `services/docker-compose.services.yaml`, `notifications:9090` in `prometheus.yml`.
- **Schema `notifications` (`resources/migrations/notifications/<ts>_init.up.sql`):**
  ```sql
  CREATE TABLE notifications.processed_events (
      event_id     UUID        PRIMARY KEY,
      event_type   TEXT        NOT NULL,
      processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
  );
  ```
- **Idempotency:** check `processed_events` before sending and record `event_id` so redeliveries do not spam duplicate emails.

#### 5.3 Templates & Event Handling

- Subscribe to `order.created`, `order.paid`, and `order.cancelled` (queue `notifications.orders` + retry queue + `notifications.orders.dlq`).
- Clean `text/template` + `html/template` emails:
  - **`order.created`:** order number `BBS-...`, item list, total, link to `{STOREFRONT_PUBLIC_URL}/orders/{public_token}`, payment window reminder.
  - **`order.paid`:** payment confirmation, order number, amount paid, tracking link.
  - **`order.cancelled`:** cancellation notice with human-readable reason.
- Deliver to local Mailpit (`mailpit:1025`, web UI at `http://localhost:8025`).
- **Metrics:** `notifications_sent_total{event_type,result}`, `notifications_send_duration_seconds`, plus `pkg/messaging` metrics (lag, retries, DLQ).

**Definition of Done:** placing and paying for an order produces `order.created` and `order.paid` emails in Mailpit; redelivering an event does not send a duplicate; stopping Mailpit retries N times and routes the message to DLQ; one Tempo trace stretches from `storefront` checkout all the way into `notifications` SMTP send.

---

### Phase 6. Observability Round-Up: Dashboards, Alerts & SLOs

All dashboards and alert rules live as versioned files in the repo—no manual clicking in Grafana.

1. **Dashboards as code (`resources/grafana/provisioning/dashboards/json/`):**
   - **Services Overview (extend `buybikeshop-services.json`):** RED metrics (Rate, Errors, Duration p50/p95/p99), Go runtime (goroutines, heap, GC), DB pool (`pgxpool`) across `storefront`, `catalog`, `orders`, and `notifications`.
   - **Infrastructure:** Postgres (connections, transactions, locks), Redis (ops/sec, memory, keys), RabbitMQ (queue depth, publish/deliver rates, unacked, DLQ depth).
   - **Orders & Payments Business:** funnel (`cart adds → checkout → orders created → orders paid → orders cancelled{reason}`), test revenue, outbox backlog/age, Stripe webhook rates and latency.
2. **Alerting (Grafana Alerting provisioned in `resources/grafana/provisioning/alerting/`, routed to Mailpit locally):**
   - 5xx error rate > 2% for 5 minutes on any service;
   - oldest unpublished `outbox` row > 60 seconds;
   - any `.dlq` queue depth > 0;
   - `payments_webhook_signature_failures_total` > 0;
   - `payments_reconciliation_corrections_total` > 0;
   - `payments_late_payment_after_cancel_total` > 0.
3. **Initial SLOs:**
   - `storefront` availability (non-5xx responses) >= 99.5%;
   - checkout-to-paid processing latency (p95) within target budget.
4. **Trace sampling strategy:**
   - configure tail sampling in Grafana Alloy: keep 100% of error traces and slow traces (> 500ms), plus a configurable baseline sample of healthy traffic.

**Definition of Done:** fault injection (e.g., stopping Mailpit until a message hits DLQ, or sending an invalid webhook signature) reliably triggers a Grafana alert email in Mailpit.

---

## 5. Testing Strategy

Follows the repository's existing toolchain (`ginkgo/v2`, `gomega`, `testify`, `go test -race ./...` in `.github/workflows/test.yml`):

- **Unit tests (fast, no external dependencies):**
  - `pkg/money`: decimal parsing/formatting, overflow, currency mismatches;
  - `orders` domain: every allowed and forbidden state-machine transition, totals, `request_hash`;
  - `payments`: webhook deduplication and late-payment handling with a mock `PaymentProvider`;
  - `storefront/cart`: quantity and line-item limits.
- **Integration tests (local Postgres / Redis / RabbitMQ):**
  - `catalog`: `GET /api/v1/variants?ids=...` (valid, partially unknown, duplicates, limit exceeded);
  - `orders`: order creation, idempotency (`201` / `200` / `409`), optimistic locking, expiry job, transactional outbox writes;
  - `pkg/messaging` + `pkg/outbox`: delivery, RabbitMQ restart survival, retry → DLQ;
  - `notifications`: `processed_events` deduplication, Mailpit delivery.
- **End-to-end verification:** walkthrough of the complete buyer journey (catalog → cart → checkout → Stripe test card → order status page → Mailpit emails → single Tempo trace).

---

## 6. Recommended Execution Order (Vertical Slices)

Ordered to unlock real purchasing early and avoid long unintegrated stretches:

1. **Step 1 — DB & migrations split (0.1):** unblocks `orders` with clean schema/role boundaries.
2. **Step 2 — Distributed tracing in shared libs (0.2):** `pkg/telemetry`, `httpx`, `pkg/httpclient`, `pgx`, `bus` validated on `catalog` and `storefront`.
3. **Step 3 — Cart (Phase 1):** `catalog /api/v1/variants` + `storefront` Redis cart. Visitors can now build a cart.
4. **Step 4 — Orders service MVP + Checkout (Phase 2):** full guest order creation (before outbox & Stripe). Visitors can now **place orders**.
5. **Step 5 — Messaging & Transactional Outbox (Phase 3):** `pkg/messaging` + `pkg/outbox` wired into `orders` so payments immediately emit `order.paid` without rework.
6. **Step 6 — Payments (Phase 4):** `payments` module, Stripe Hosted Checkout, webhooks, reconciliation.
7. **Step 7 — Notifications (Phase 5):** `pkg/mail` + `applications/notifications` → Mailpit.
8. **Step 8 — Observability wrap-up (0.3 + Phase 6):** Loki + Alloy, infra exporters, dashboards as code, alerts, SLOs. *(Step 0.3 can also be pulled forward into Step 2 if you want Loki logs in Grafana while building `orders`.)*

---

## 7. Decisions Taken & Open Questions

### Resolved
- **Order number format:** `BBS-2026-000123` (Postgres sequence + year).
- **Observability compose file:** separate `services/docker-compose.observability.yaml` (already in repo).
- **Guest order access:** unguessable `public_token` URL is sufficient until the `customers` stage.
- **Shipping & taxes:** fixed at `0` for now; fields are stored so pricing rules can be added later.
- **Currency:** single currency (`EUR`) across the store, enforced at order creation.

### Open
1. **Stripe flow (before Phase 4):** **Hosted Checkout** *(recommended for MVP speed and minimal JS)* or **Payment Element** (embedded form on `storefront`)?
2. **Timing of Loki + infra exporters (0.3):** set up right after tracing (Step 2) or defer to the observability wrap-up (Step 8)?

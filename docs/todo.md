# TODO — Orders Stage

Actionable task checklist for the current implementation stage.
Detailed technical design: **[plans/orders.md](./plans/orders.md)** · Full roadmap: **[roadmap.md](./roadmap.md)** · Overview: **[README.md](../README.md)**.

---

## Open Decisions (Confirm Before Starting the Relevant Phase)

- [ ] **Stripe flow (before Phase 4):** confirm choice between **Hosted Checkout** *(recommended for MVP)* and **Payment Element**.
- [ ] **Loki + infrastructure exporters (0.3):** decide whether to enable right after tracing or at the end of the stage.

---

## Phase 0. Foundations (DB, Tracing, Observability)

### 0.1 DB Schemas, Roles & Orders Migration
- [x] Replace `resources/create_db.sql` with idempotent bootstrap scripts in `resources/db/bootstrap/{catalog,orders}.sql` (`notifications.sql` deferred to Phase 5)
- [x] Keep single-DB flat `resources/migrations/` directory and add initial `orders` migration (`20261223095728_orders_init`)
- [x] Update `k8s/kustomization.yaml` and `services/docker-compose.base.yaml` for `resources/db/bootstrap/` and new migration
- [x] Verify migration (`make migrate_up`) and least-privilege isolation (`user_catalog` has `SELECT` only on `catalog`; `user_orders` has RW only on `orders`)

### 0.2 Distributed Tracing & Log Correlation
- [x] Core `libs/go/telemetry` with Prometheus/OTLP metrics, Go runtime metrics, and `/metrics`, `/healthz`
- [x] Add `TracerProvider` (OTLP exporter, W3C `TraceContext` + `Baggage`, configurable sampler, graceful shutdown) to `libs/go/telemetry`
- [x] Add `slog.Handler` wrapper injecting `trace_id` and `span_id` into log records
- [x] Add HTTP server tracing middleware in `libs/go/httpx/middlewares` (span name = `r.Pattern`)
- [x] Move `applications/storefront/app/platform/httpclient` to `libs/go/httpclient` and add `traceparent` propagation + child spans per retry
- [x] Add pgx `QueryTracer` for SQL spans (optionally extract a shared pool helper into `libs/go/database`)
- [x] Add tracing middleware for commands and queries in `libs/go/telemetry/bus.go`
- [x] Wire tracing into `catalog` and `storefront` (verify end-to-end trace in Tempo on next `make infra_start`)

### 0.3 Completing the Local Observability Stack
- [x] Base services running: Postgres 19, Redis 7.4, RabbitMQ 4.3, Mailpit (`services/docker-compose.base.yaml`)
- [x] Prometheus, Tempo, and Grafana running with provisioned datasources (`services/docker-compose.observability.yaml`)
- [x] Fix job name in `services/prometheus/prometheus.yml` (replace `"node-exporter"` with proper service scrape jobs)
- [ ] Add Loki + Grafana Alloy to `docker-compose.observability.yaml` and provision `Loki` datasource in Grafana (with `Loki ↔ Tempo` correlation via `trace_id`)
- [ ] Add `postgres_exporter`, `redis_exporter`, and enable `rabbitmq_prometheus` (port `15692`) + Prometheus scrape targets
- [ ] Add `Makefile` targets `deps_start` (base + observability only, for local `go run` dev) and `observability_start`

---

## Phase 1. Cart (`catalog` + `storefront` + Redis)

### 1.1 Catalog API
- [ ] Add `VariantListByIDs` query and SQL query joining products in `applications/catalog`
- [ ] Implement `GET /api/v1/variants?ids=1,2,3` (deduplication, validation, max 100 IDs, omit unknown IDs)
- [ ] Update `applications/catalog/docs/openapi.yaml` and regenerate `docs/index.html` (`make catalog_docs`)
- [ ] Add tests for the new endpoint

### 1.2 Storefront Cart
- [ ] Implement guest cookie session (`bbs_cart_sid`, `HttpOnly`, `SameSite=Lax`, `Secure` outside dev, lazy creation on first write)
- [ ] Add `applications/storefront/app/modules/cart` with a Redis repository (`cart:{session_id}`, Hash `variant_id → qty`, 7-day TTL, item/qty limits) and OTel Redis instrumentation
- [ ] Enable CSRF protection using `http.CrossOriginProtection`
- [ ] Add routes `GET /cart`, `POST /cart/items`, `POST /cart/items/{variant_id}`, `POST /cart/items/{variant_id}/remove`
- [ ] Update `templ` views: "Add to cart" controls on `product.templ`, cart count badge in `layout.templ`, `cart.templ` displaying live prices from `catalog`
- [ ] Add cart add/remove metrics and unit/integration tests for `cart`

---

## Phase 2. Orders Service (`applications/orders`) & Storefront Checkout

### 2.1 Shared Code & Service Skeleton
- [ ] Extract shared `libs/go/money` (minor units `int64`, float-free decimal parsing/formatting) and adopt it in `catalog`, `storefront`, and `orders`
- [ ] Scaffold `applications/orders` matching `catalog` layout (`bootstrap`, `adapters/api`, `modules/orders`, `docs/openapi.yaml`, `Dockerfile`)
- [ ] Add `orders_run`, `orders_test`, `orders_docs`, `orders_image` to `Makefile`, container to `docker-compose.services.yaml`, and target to `prometheus.yml`

### 2.2 Orders DB, Domain & API
- [x] Write `orders` schema migration: `order_number_seq`, `orders`, `order_items`, `order_status_history`, `idempotency_keys`
- [ ] Implement domain state machine (`pending_payment → paid → shipped → completed`, `cancelled`, `refunded`) and optimistic locking (`version`)
- [ ] Implement `POST /api/v1/orders` (`Idempotency-Key` + `request_hash`, price lookup via `catalog /variants`, `EUR` currency validation, `BBS-YYYY-NNNNNN` and `public_token` generation)
- [ ] Implement `GET /api/v1/orders/{public_token}` (guest order view without exposing internal `id`)
- [ ] Implement internal `POST /api/v1/orders/{id}/status` (never exposed through `storefront`)
- [ ] Add background jobs: unpaid order expiry (> 30 min) and expired `idempotency_keys` cleanup
- [ ] Add business metrics (`orders_created_total`, `orders_paid_total`, `orders_cancelled_total{reason}`, `orders_value_minor`)
- [ ] Write unit and integration tests (`ginkgo/gomega`)

### 2.3 Storefront Checkout
- [ ] Add `applications/storefront/app/modules/orders` (HTTP client via `libs/go/httpclient`, `ORDERS_API_URL`)
- [ ] Implement `GET /checkout`, `POST /checkout` (deterministic `Idempotency-Key` from session + cart hash, clear cart on success), and `GET /orders/{public_token}`
- [ ] Create `checkout.templ` and `order.templ` (`make templ_generate`)

---

## Phase 3. Messaging (RabbitMQ) + Transactional Outbox

- [ ] Build `libs/go/messaging` (`amqp091-go`): publisher confirms, consumer with manual ack / prefetch / graceful shutdown, code-declared topology (`bbs.events`, retry queue + TTL, DLQ), trace context in AMQP headers, JSON Event Envelope, metrics
- [ ] Build `libs/go/outbox`: `Add(ctx, tx, event)`, relay using `FOR UPDATE SKIP LOCKED`, published row cleanup, metrics (`backlog`, `oldest_age`, `publish_errors`)
- [ ] Add `orders.outbox` migration and wire Outbox Relay in `applications/orders`
- [ ] Emit `order.created`, `order.paid`, `order.cancelled`, and `order.shipped` in the same DB transaction as order state changes
- [ ] Write integration tests: delivery, RabbitMQ restart survival, and poison message routing to DLQ

---

## Phase 4. Payments Module (`payments` in `orders` + Stripe)

- [ ] Design `applications/orders/app/modules/payments` and the `PaymentProvider` port
- [ ] Add migration for `orders.payments` and `orders.provider_events`
- [ ] Implement Stripe adapter (test mode, secrets via `libs/go/secure`, Stripe idempotency keys)
- [ ] Implement `POST /api/v1/orders/{public_token}/payment` and wire payment redirect into `storefront POST /checkout`
- [ ] Implement `POST /api/v1/payments/stripe/webhook` (signature verification, deduplication via `provider_events`, atomic `payment → succeeded` + `order → paid` + outbox `order.paid`, handling `failed`/`expired` and late-payment edge case)
- [ ] Update `/orders/{public_token}` (always read status from DB + show retry payment button while `pending_payment`)
- [ ] Add reconciliation job for stale `pending` payments
- [ ] Add payment metrics and test end-to-end locally with `stripe listen`

---

## Phase 5. Notifications Service (`applications/notifications`)

- [ ] Move duplicated `platform/mail` into shared `libs/go/mail` (remove copies from `catalog` and `storefront`, add `context`, text + HTML support, spans)
- [ ] Scaffold `applications/notifications` (event-only service, admin `:9090`, `Dockerfile`, `Makefile`, `docker-compose.services.yaml`, `prometheus.yml`)
- [ ] Add migration for `notifications.processed_events` for idempotent consumption
- [ ] Implement consumer for `order.created`, `order.paid`, and `order.cancelled` (retry + DLQ)
- [ ] Build text/HTML email templates and verify delivery in Mailpit (`http://localhost:8025`)
- [ ] Verify end-to-end trace in Tempo: `storefront → orders → outbox → RabbitMQ → notifications → Mailpit`

---

## Phase 6. Observability: Dashboards, Alerts & SLOs

- [ ] Update/add dashboards as code in `resources/grafana/provisioning/dashboards/json/` (service RED/Go/DB, infra Postgres/Redis/RabbitMQ, business order/payment funnel)
- [ ] Provision Grafana Alerting as code routed to Mailpit (5xx rate, outbox age > 1m, DLQ > 0, webhook signature failures, reconciliation corrections, late payments)
- [ ] Define initial SLOs (`storefront` availability, checkout → paid latency)
- [ ] Configure tail sampling in Grafana Alloy (100% of error and slow traces)
- [ ] Validate alerting via fault injection (e.g., stop Mailpit → confirm DLQ alert arrives)

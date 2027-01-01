# TODO — Orders Stage

Actionable task checklist for the current implementation stage.
Detailed technical design: **[plans/orders.md](./plans/orders.md)** · Full roadmap: **[roadmap.md](./roadmap.md)** · Overview: **[README.md](../README.md)**.

---

## Open Decisions (Confirm Before Starting the Relevant Phase)

- [x] **Stripe flow (before Phase 4):** **Hosted Checkout** (Stripe Checkout) chosen over Payment Element.
- [ ] **Loki + infrastructure exporters (0.3):** decide whether to enable right after tracing or at the end of the stage.

---

## Phase 0. Foundations (DB, Tracing, Observability)

### 0.1 DB Schemas, Roles & Orders Migration
- [x] Replace `resources/create_db.sql` with idempotent bootstrap scripts in `resources/db/bootstrap/{catalog,orders}.sql` (`notifications.sql` deferred to Phase 5)
- [x] Keep single-DB flat `resources/migrations/` directory and add initial `orders` migration (`20261223095728_orders_init`)
- [x] Update `k8s/kustomization.yaml` and `docker/docker-compose.base.yaml` for `resources/db/bootstrap/` and new migration
- [x] Verify migration (`make migrate_up`) and least-privilege isolation (`user_catalog` has `SELECT` only on `catalog`; `user_orders` has RW only on `orders`)

### 0.2 Distributed Tracing & Log Correlation
- [x] Core `pkg/telemetry` with Prometheus/OTLP metrics, Go runtime metrics, and `/metrics`, `/healthz`
- [x] Add `TracerProvider` (OTLP exporter, W3C `TraceContext` + `Baggage`, configurable sampler, graceful shutdown) to `pkg/telemetry`
- [x] Add `slog.Handler` wrapper injecting `trace_id` and `span_id` into log records
- [x] Add HTTP server tracing middleware in `pkg/httpx/middlewares` (span name = `r.Pattern`)
- [x] Move `applications/storefront/app/platform/httpclient` to `pkg/httpclient` and add `traceparent` propagation + child spans per retry
- [x] Add pgx `QueryTracer` for SQL spans (optionally extract a shared pool helper into `pkg/database`)
- [x] Add tracing middleware for commands and queries in `pkg/telemetry/bus.go`
- [x] Wire tracing into `catalog` and `storefront` (verify end-to-end trace in Tempo on next `make infra_start`)

### 0.3 Completing the Local Observability Stack
- [x] Base services running: Postgres 19, Redis 7.4, RabbitMQ 4.3, Mailpit (`docker/docker-compose.base.yaml`)
- [x] Prometheus, Tempo, and Grafana running with provisioned datasources (`docker/docker-compose.observability.yaml`)
- [x] Fix job name in `docker/prometheus/prometheus.yml` (replace `"node-exporter"` with proper service scrape jobs)
- [ ] Add Loki + Grafana Alloy to `docker-compose.observability.yaml` and provision `Loki` datasource in Grafana (with `Loki ↔ Tempo` correlation via `trace_id`)
- [ ] Add `postgres_exporter`, `redis_exporter`, and enable `rabbitmq_prometheus` (port `15692`) + Prometheus scrape targets
- [ ] Add `Makefile` targets `deps_start` (base + observability only, for local `go run` dev) and `observability_start`

---

## Phase 1. Cart (`catalog` + `storefront` + Redis)

### 1.1 Catalog API
- [x] Add `VariantListByIDs` query and SQL query joining products in `applications/catalog`
- [x] Implement `GET /api/v1/variants?ids=1,2,3` (deduplication, validation, max 100 IDs, omit unknown IDs)
- [x] Update `applications/catalog/docs/openapi.yaml`
- [ ] Add tests for the new endpoint

### 1.2 Storefront Cart
- [x] Implement guest cookie session (`cart_session_key`, `HttpOnly`, `SameSite=Lax`, lazy creation on first write)
- [ ] Set `Secure` on the cart cookie outside dev
- [x] Add `applications/storefront/app/modules/cart` with a Redis repository (`cart:{session_id}`, Hash `variant_id → qty`, 7-day TTL, item/qty limits) and OTel Redis instrumentation (`pkg/redisx`)
- [ ] Enable CSRF protection using `http.CrossOriginProtection`
- [x] Add routes `GET /cart`, `POST /cart/items`, `POST /cart/items/{variant_id}`, `POST /cart/items/{variant_id}/remove`, `POST /cart/clear`
- [x] Update `templ` views: "Add to cart" controls on `pages/product.templ`, cart count badge in `widgets/cart_menu.templ`, `pages/cart.templ` displaying live prices from `catalog`
- [ ] Add cart add/remove metrics and unit/integration tests for `cart`

---

## Phase 2. Orders Service (`applications/order`) & Storefront Checkout

### 2.1 Shared Code & Service Skeleton
- [x] Extract shared `pkg/money` (minor units `int64`, float-free decimal parsing/formatting) and adopt it in `catalog`, `storefront`, and `order`
- [x] Scaffold `applications/order` matching `catalog` layout (`bootstrap`, `adapters/api`, `modules/order`, `docs/openapi.yaml`, `Dockerfile`)
- [x] Add `order_run`, `order_test`, `order_docs`, `order_image` to `Makefile`, container to `docker-compose.services.yaml`, and target to `prometheus.yml`

### 2.2 Orders DB, Domain & API
- [x] Write `orders` schema migration: `order_number_seq`, `orders`, `order_items`, `order_status_history`, `idempotency_keys`
- [x] Implement domain statuses `pending_payment`, `paid`, `cancelled` with optimistic locking (`version`)
- [ ] Extend the state machine with `shipped → completed` and `refunded`
- [x] Implement `POST /api/v1/orders` (`Idempotency-Key` + `request_hash`, price lookup via `catalog /variants`, `EUR` currency validation, `BBS-YYYY-NNNNNN` and `public_token` generation)
- [x] Implement `GET /api/v1/orders/{public_token}` (guest order view without exposing internal `id`)
- [ ] Implement internal `POST /api/v1/orders/{id}/status` (never exposed through `storefront`)
- [x] Add background jobs: unpaid order expiry (payment deadline, now 2 hours) and expired `idempotency_keys` cleanup
- [ ] Add business metrics (`orders_created_total`, `orders_paid_total`, `orders_cancelled_total{reason}`, `orders_value_minor`)
- [ ] Write unit and integration tests (`ginkgo/gomega`)

### 2.3 Storefront Checkout
- [x] Add `applications/storefront/app/modules/order` (HTTP client via `pkg/httpclient`, `ORDERS_API_URL`)
- [x] Implement `GET /checkout`, `POST /checkout` (deterministic `Idempotency-Key` from session + cart hash, clear cart on success), and `GET /orders/{public_token}`
- [x] Create `pages/checkout.templ` and `pages/order.templ` (`make templ_generate`)

---

## Phase 3. Messaging (RabbitMQ) + Transactional Outbox

- [x] Build `pkg/messaging` (`amqp091-go`): publisher confirms, consumer with manual ack / prefetch / graceful shutdown, code-declared topology (`bbs.events`, retry queue + TTL, DLQ), trace context in AMQP headers, JSON Event Envelope, metrics
- [x] Build `pkg/outbox`: `Add(ctx, events...)`, relay using `FOR UPDATE SKIP LOCKED`, published row cleanup, metrics (`pending`, `oldest_age`, `publish_errors`)
- [x] Add `orders.outbox` migration
- [ ] Wire Outbox Relay in `applications/order` (together with the first consumer: events without a queue are unroutable)
- [ ] Emit `order.created`, `order.paid`, `order.cancelled`, and `order.shipped` in the same DB transaction as order state changes
- [ ] Write integration tests: delivery, RabbitMQ restart survival, and poison message routing to DLQ

---

## Stage 4.0. Primitive Admin Panel (`admin`)

> Next stage, after Orders and before Customers. Not the real admin panel: just enough to stop checking order statuses via SQL. See [roadmap.md](./roadmap.md).

- [ ] Scaffold `applications/admin` (`templ` + Bootstrap, `Dockerfile`, `Makefile` targets, `docker-compose.services.yaml`, `prometheus.yml`)
- [ ] Add internal list/detail endpoints to `orders` (`GET /api/v1/admin/orders` with status filter, search by order number / email, pagination; `GET /api/v1/admin/orders/{id}` with items, address, status history, payments)
- [ ] Orders list page and order detail page
- [ ] Status actions (`ship`, `complete`, `cancel`) via the internal `POST /api/v1/orders/{id}/status`
- [ ] Protect with HTTP Basic Auth (credential from config) and keep the service off the public network

---

## Phase 4. Payments (inside `order` + Stripe)

- [x] Add the `PaymentProvider` port (payments live inside `applications/order/app/modules/order`, not a separate `payments` module)
- [x] Add migration for `orders.payments` and `orders.provider_events`
- [x] Implement Stripe Checkout adapter (test mode, secrets via `pkg/secure`)
- [ ] Send Stripe idempotency keys when creating Checkout sessions
- [x] Implement `POST /api/v1/orders/{public_token}/payment` and the pay action in `storefront` (`POST /orders/{public_token}/pay`)
- [x] Implement `POST /api/v1/payments/stripe/webhook` (signature verification, deduplication via `provider_events`, atomic `payment → succeeded` + `order → paid`, handling `failed`/`expired` and late payments — logged for manual refund)
- [ ] Emit outbox `order.paid` from the webhook transaction (blocked by Phase 3)
- [x] Update `/orders/{public_token}` (always read status from DB + show retry payment button while `pending_payment`)
- [x] Add reconciliation job for stale `pending` payments
- [x] Test end-to-end locally with `stripe listen` (`make stripe_listen`)
- [ ] Add payment metrics

---

## Phase 5. Notifications Service (`applications/notifications`)

- [x] Move duplicated `platform/mail` into shared `pkg/mail` (remove copies from `catalog` and `storefront`, add `context`, text + HTML support)
- [ ] Add tracing spans to `pkg/mail`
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

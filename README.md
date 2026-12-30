# BuyBikeShop

## What This Project Is

**BuyBikeShop** is a hands-on engineering project—an online store for bicycles and spare parts—built to practice **realistic design, implementation, and gradual evolution of a microservices platform**.

The core idea is to follow the same path real product teams take, rather than building "microservices for the sake of microservices" in a vacuum.

### Philosophy & Engineering Principles

1. **Nobody writes everything from scratch.**
   In real-world systems, engineers rely on battle-tested standards and proven tools instead of reinventing wheels that add no value. We do not build a custom transport protocol instead of HTTP/gRPC, nor do we spin up Kafka or Elasticsearch clusters on day one "just in case."
2. **Evolution over premature complexity.**
   Every new service, message broker, database schema, or pattern is introduced only when there is a concrete business or operational reason for it. Inside each application we use a modular layout (`appcore` with command and query buses), and between services we add only the integrations genuinely needed at the current stage.
3. **Real engineering over polished UI.**
   Domain UI and visual design intentionally stay simple and functional (Bootstrap + server-side `templ`), while the focus is on what keeps systems alive in production:
   - service boundaries and data isolation;
   - reliability (idempotency, transactional outbox, retries, DLQ, payment reconciliation);
   - observability (metrics, distributed tracing, log correlation, alerting, SLOs);
   - security and access control (least privilege, secret handling, employee authorization);
   - load performance, automation, Kubernetes, backups, and cloud deployment.
4. **Extract shared code when a second consumer needs it.**
   Shared libraries under `libs/go/` are introduced or extracted once a capability is actually needed by more than one service (such as the HTTP client, mail sender, messaging, or outbox).

---

## Business Scenario & Where We Are Now

Imagine **BuyBikeShop** as a bicycle and parts retailer that has just grown into the idea of opening an online store.

How would a real business start?
1. **Step 1 (done):** Launch a public storefront (`storefront`) backed by a product catalog (`catalog`) so visitors can browse bikes and parts, filter by category and brand, search models, and inspect available variants and prices.
2. **Step 2 (current stage — orders):** Right now visitors can browse the catalog, **but cannot buy anything yet**. Before investing in complex customer accounts, warehouse inventory, or backoffice tools, the business needs a **working purchase loop** (cart → guest checkout → payment → confirmation email) to validate the online channel as quickly as possible.
3. **Next steps:** Once purchasing is live, the platform evolves organically into dedicated customer accounts, warehouse inventory with stock reservations, an employee backoffice with strict role-based permissions, security hardening, load testing, and cloud deployment.

---

## Current Platform State

As of **December 2026**, the repository includes the following foundation:

| Component | Status | Description |
|---|---|---|
| `applications/catalog` | Done (read-only MVP) | Read-only catalog REST API (`/api/v1/products`, `/products/{id}`, `/categories`, `/brands`), OpenAPI 3.1 spec, dedicated Postgres schema `catalog` with read-only user `user_catalog`, admin port `:9090` (`/metrics`, `/healthz`). |
| `applications/storefront` | Done (catalog browsing) | Server-rendered web app in Go + `templ` + Bootstrap (`GET /`, `GET /products/{id}`), HTTP client to `catalog` with retries and OTel metrics, admin port `:9090`. |
| `libs/go/*` | Done (core) | `appcore` (Command/Query bus), `httpx` + middlewares (`Logging`, `Metrics`, `Recovery`), `telemetry` (Prometheus/OTLP metrics + Go runtime), `errs`, `secure`, `clock`, `hub`. |
| `services/docker-compose.*.yaml` | Done (base + partial observability) | Postgres 19, Redis 7.4, RabbitMQ 4.3, Mailpit; Prometheus, Grafana Tempo, Grafana 12 with provisioned datasources and an initial dashboard; `catalog` and `storefront` containers. |
| `k8s/` | Done (local, minikube) | Kustomize manifests for a minimal stack in namespace `buybikeshop`: Postgres 19 StatefulSet (initdb from `resources/db/bootstrap/`), `catalog-migrate` Job (`golang-migrate`), `catalog` and `storefront` Deployments with `/healthz` probes. Make targets `k8s_apply`, `k8s_delete`, `k8s_storefront`. |
| `.gitlab-ci.yml` | Done | Automated build, `go vet`, and `go test -race ./...` on Go 1.27. |

---

## Tech Stack

- **Language & Backend:** Go 1.27 (monorepo `module buybikeshop`), `pgx/v5`, `cobra`, `templ` (SSR HTML), Bootstrap 5.
- **Testing:** `ginkgo/v2`, `gomega`, `testify`.
- **Data & Messaging:** PostgreSQL 19 (isolated schemas and DB users per service), Redis 7.4 (carts/sessions), RabbitMQ 4.3 (integration events), Mailpit (local SMTP & email UI).
- **Observability:** OpenTelemetry SDK, Prometheus, Grafana Tempo, Grafana Loki + Alloy (planned in current stage), Grafana provisioned as code.
- **Migrations & Packaging:** `golang-migrate`, Docker / Docker Compose, transitioning to Kubernetes later.

---

## Repository Layout

```text
.
├── applications/          # Individual microservices and web applications
│   ├── catalog/           # Read-only product catalog API
│   └── storefront/        # Public storefront (SSR)
├── libs/go/               # Shared Go packages (appcore, httpx, telemetry, secure, ...)
├── resources/             # DB migrations, SQL scripts, Grafana provisioning
├── services/              # Docker Compose stacks and infrastructure configs
├── docs/                  # Roadmap, implementation plans, and TODO tracker
├── Makefile               # Local dev, tests, migrations, image builds
├── README.md              # Project overview (this file)
└── .gitlab-ci.yml         # CI pipeline
```

---

## Documentation

- **[Roadmap](./docs/roadmap.md)** — full evolution path of BuyBikeShop from catalog and orders to employee permissions, security, load testing, and cloud deployment.
- **[Orders Implementation Plan](./docs/plans/orders.md)** — detailed technical plan for the current stage (cart, orders service, payments, outbox/RabbitMQ, notifications, distributed tracing, and observability).
- **[Current Stage TODO](./docs/todo.md)** — actionable task checklist and open decisions for the Orders stage.
- **[Catalog OpenAPI](./applications/catalog/docs/openapi.yaml)** — Catalog API specification (rendered HTML: `applications/catalog/docs/index.html`).

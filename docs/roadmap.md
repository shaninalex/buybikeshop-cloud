# Roadmap

This document outlines the full evolution of **BuyBikeShop**—from an initial online catalog to a secured, load-tested, and automatically deployed microservices platform.

The order of stages mirrors how a real business grows: first validate the ability to sell online, then build out operational domains (customers, inventory, backoffice, staff access control), harden security and performance, and deploy to a real cloud environment.

> See also: [Project Overview](../README.md) · [Orders Implementation Plan](./plans/orders.md) · [Current Stage TODO](./todo.md)

---

## Stage Summary

| Status | Stage | Core Value |
| :---: |---|---|
| `[x]` | **1. Catalog (`catalog`)** | Single source of truth for products, variants, brands, categories, and prices. |
| `[x]` | **2. Storefront (`storefront`)** | Public website for browsing, searching, and filtering the catalog. |
| `[~]` | **3. Orders (`orders` + cart + payments + notifications)** | **Current stage.** End-to-end guest checkout, payment processing, email notifications, and full observability. |
| `[ ]` | **4.0. Primitive Admin Panel (`admin`)** | Minimal internal UI to see orders, their statuses and payments. |
| `[ ]` | **4. Customers (`customers`)** | Customer accounts, sign-up/sign-in, address book, order history, and claiming guest orders. |
| `[ ]` | **5. Inventory (`inventory`)** | Stock levels per variant, order reservations, and saga compensation on cancellation/expiry. |
| `[ ]` | **6. Backoffice (`backoffice`)** | Internal operations UI/API: catalog management, order fulfillment, refunds. |
| `[ ]` | **7. Employee Auth & Permissions** | Strict access boundaries for staff: nobody sees or changes data outside their role. |
| `[ ]` | **8. Security Hardening** | Defense in depth across perimeter, inter-service communication, secrets, and customer data. |
| `[ ]` | **9. Scale & Performance** | Thousands of simulated clients and bots, profiling, bottleneck removal, and fault testing. |
| `[ ]` | **10. Automation & Deployment (Cloud & Ops)** | Kubernetes, IaC, CI/CD, Postgres PITR backups, and deployment to a real cloud provider. |

> Legend: `[x]` done · `[~]` in progress · `[ ]` planned.

---

## Stage Details

### 1. Catalog (`catalog`) — `[x]` Done (Baseline)
- Read-only service for bicycles and parts supporting brands, hierarchical categories, search, filtering, pagination, and product variants (size, color, SKU, price).
- Dedicated Postgres schema `catalog` with a read-only database role (`user_catalog`).
- OpenAPI 3.1 specification, Prometheus metrics, and health check.
- *Future evolution:* batch variant lookup (`GET /api/v1/variants?ids=...`) during the Orders stage; catalog writes will move under `backoffice` control later.

### 2. Storefront (`storefront`) — `[x]` Done (Catalog Browsing)
- Server-rendered web storefront (`templ` + Bootstrap) with catalog listing, filters, and product detail pages.
- Integrates with `catalog` through an instrumented HTTP client with retries and metrics.
- *Future evolution:* shopping cart, checkout, order status page, and later customer account views.

### 3. Orders — `[~]` Current Stage
> Detailed plan: **[plans/orders.md](./plans/orders.md)** · Checklist: **[todo.md](./todo.md)**

Goal: let visitors **place and pay for real orders** without requiring account registration:
- **Cart:** Redis-backed storage owned by `storefront`, cookie session, add/update/remove items, live prices from `catalog`.
- **Orders service (`applications/orders`):** idempotent order creation (`Idempotency-Key`), server-side price lookup, item and shipping address snapshots, human-friendly order number `BBS-YYYY-NNNNNN` and unguessable `public_token` for guest access, domain state machine (`pending_payment` → `paid` → `shipped` → `completed` / `cancelled` / `refunded`).
- **Payments:** `payments` module inside `orders` behind a `PaymentProvider` port (extractable into its own service later), Stripe integration (test mode), webhook signature verification, deduplication, and a reconciliation job.
- **Messaging & Notifications:** `libs/go/messaging` (RabbitMQ with retry/DLQ), `libs/go/outbox` (transactional outbox), and the first event-only service `applications/notifications` (emails via Mailpit).
- **Platform Foundations:** per-service DB schemas/roles/migrations, end-to-end distributed tracing (Tempo), log collection with `trace_id` correlation (Loki + Alloy), dashboards as code, initial alerts, and SLOs.

### 4.0. Primitive Admin Panel (`admin`) — `[ ]` Planned
> Checklist: **[todo.md](./todo.md)**

Why: once real orders flow, the only way to see what happened to them is raw SQL against `orders`. This stage is **not** the real admin panel — it is a deliberately primitive stopgap until `backoffice` (stage 6) and staff auth (stage 7) exist.
- Small server-rendered UI (`templ` + Bootstrap, same stack as `storefront`) reading data through the `orders` internal API, never directly from the DB.
- Orders list (newest first, filter by status, search by order number / email) and order detail: items, shipping address, status history, payment attempts.
- Manual status actions already planned for the internal endpoint: `paid → shipped`, `shipped → completed`, cancel.
- Reachable only on the internal network, guarded by a single shared credential (HTTP Basic Auth from config); no roles, no audit log.
- Thrown away or absorbed into `backoffice` in stage 6.

### 4. Customers (`customers`) — `[ ]` Planned
- Separate customer identity system (e.g., Ory Kratos with a dedicated customer identity schema, strictly isolated from employees).
- `customers` service owning profiles, address books, and order history linked to the identity.
- Nullable `customer_id` added to `orders`; mechanism for newly registered customers to claim previous guest orders via verified email.

### 5. Inventory (`inventory`) — `[ ]` Planned
- Stock tracking per variant (extensible to multiple warehouses).
- Transition from "everything is in stock" to real stock reservations: `orders` requests reservation (`inventory.reserve`), confirmed or rejected before payment.
- Saga compensation: automatic reservation release when an order is cancelled or expires; safe handling of concurrent orders competing for the last unit.

### 6. Backoffice (`backoffice`) — `[ ]` Planned
- Internal web UI / API for store staff:
  - catalog management (CRUD for products, variants, prices, brands, categories);
  - order operations (marking shipped/completed, cancellations, refunds);
  - customer lookup and inventory adjustments;
  - staff audit log recording who changed what and when.

### 7. Employee Auth & Permissions — `[ ]` Planned
- Enforce strict least privilege so **no employee can view or mutate data outside their responsibilities**:
  - dedicated staff authentication completely separate from customer identities;
  - role-based / relationship-based access control (RBAC / ReBAC, e.g., Ory Kratos + Ory Keto or an equivalent policy engine):
    - content managers edit the catalog but cannot see financials or customer PII;
    - order operators process orders but cannot manage roles or alter history;
    - warehouse staff view fulfillment lists and stock levels, not payment details;
    - administrators manage roles and system configuration.
- Authorization enforced at the API/service boundary (defense in depth), never merely hiding UI elements.

### 8. Security Hardening — `[ ]` Planned
- **Perimeter & network:** TLS everywhere, API Gateway / reverse proxy, application-level rate limiting and brute-force protection, strict CORS/CSRF and security headers (CSP, HSTS).
- **Inter-service security:** authenticated internal traffic (mTLS or short-lived service tokens) and Kubernetes NetworkPolicies so internal/admin endpoints are never publicly reachable.
- **Data & secrets:** centralized secret management (Vault / SOPS / cloud Secret Manager), sensitive data encryption, PII minimization in logs, credential rotation, least-privilege DB roles per service.
- **Automated CI checks:** static security analysis (`gosec`, `govulncheck`), container image scanning (Trivy), and dependency auditing.

### 9. Scale & Performance — `[ ]` Planned
- **Synthetic data & load generation:**
  - seed thousands of realistic products, customers, and historical orders;
  - build load tests and bots (k6 and/or custom Go traffic generators) simulating real user behavior: browsing, searching, cart operations, concurrent checkouts, and flash-sale spikes (load/spike/soak/stress testing).
- **Profiling & optimization:**
  - uncover bottlenecks via Prometheus, Tempo, `pprof`, and Postgres `EXPLAIN ANALYZE`;
  - tune SQL indexes, connection pools (`pgxpool`), Redis caching for hot catalog reads, and serialization/rendering hot paths;
  - validate horizontal scaling (HPA) and resilience under faults (chaos testing: Redis outages, slow `catalog` responses, RabbitMQ restarts).

### 10. Automation & Deployment (Cloud & Ops) — `[ ]` Planned
- **Orchestration:** run all services and the observability stack on Kubernetes (Helm charts or Kustomize, migrations as Jobs, `/healthz` readiness/liveness probes, resource requests/limits, PodDisruptionBudgets).
- **Cloud Infrastructure (IaC):** provision real cloud infrastructure (GCP, AWS, DigitalOcean, or Linode) using Terraform / OpenTofu—networking, managed Kubernetes or VM cluster, databases, DNS, and automated TLS (cert-manager / Let's Encrypt).
- **CI/CD:** automated image builds, test gates, registry push, staging/production rollouts, and fast rollbacks.
- **Data durability & backups:** PostgreSQL WAL archiving with Point-in-Time Recovery (WAL-G or pgBackRest) to object storage (S3/GCS/Spaces) and scheduled automated restore drills; Redis treated as disposable.

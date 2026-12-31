# BuyBikeShop

## What This Project Is

**BuyBikeShop** is a hands-on engineering project—an online store for bicycles and spare parts—built to practice **realistic design, implementation, and gradual evolution of a microservices platform**.

The core idea is to follow the same path real product teams take, rather than building "microservices for the sake of microservices" in a vacuum. Note: This acient [repository](https://github.com/shaninalex/buybikeshop) contains my frist attempt to make an ecommerce website. 

---

## Business Scenario & Where We Are Now

Imagine **BuyBikeShop** as a bicycle and parts retailer that has just grown into the idea of opening an online store.

How would a real business start?
1. **Step 1 (done):** Launch a public storefront (`storefront`) backed by a product catalog (`catalog`) so visitors can browse bikes and parts, filter by category and brand, search models, and inspect available variants and prices.
2. **Step 2 (current stage — orders):** Before investing in customer accounts, warehouse inventory, or backoffice tools, the business needs a working **purchase loop** to validate the online channel as quickly as possible.
   - **Done:** cart → guest checkout → payment with Stripe (test mode) → private order status page. The `order` service takes prices from the catalog and marks an order as paid when the Stripe webhook arrives; a regular reconciliation with Stripe covers lost webhooks. Orders left unpaid for 2 hours are cancelled automatically.
   - **Left:** confirmation email.
3. **Next steps:** Once purchasing is live, the platform evolves organically into dedicated customer accounts, warehouse inventory with stock reservations, an employee backoffice with strict role-based permissions, security hardening, load testing, and cloud deployment.

---

## Documentation

- **[Roadmap](./docs/roadmap.md)** — full evolution path of BuyBikeShop from catalog and orders to employee permissions, security, load testing, and cloud deployment.
- **[Orders Implementation Plan](./docs/plans/orders.md)** — detailed technical plan for the current stage (cart, orders service, payments, outbox/RabbitMQ, notifications, distributed tracing, and observability).
- **[Current Stage TODO](./docs/todo.md)** — actionable task checklist and open decisions for the Orders stage.
- **[Catalog OpenAPI](./applications/catalog/docs/openapi.yaml)** — Catalog API specification (rendered HTML: `make catalog_docs`, then <http://localhost:8090>).
- **[Order OpenAPI](./applications/order/docs/openapi.yaml)** — Order API specification (rendered HTML: `make order_docs`, then <http://localhost:8091>).

# Order

API reference: run `make order_docs` and open <http://localhost:8091>. The page renders
[`docs/openapi.yaml`](docs/openapi.yaml); after editing the spec just reload it.

## Events

`order.created`, `order.paid` and `order.cancelled` are stored in `orders.outbox` together with the
change and published to the RabbitMQ exchange `bbs.events` (`RABBITMQ_URL`, required). Payloads are in
[`contract/events.go`](app/modules/order/contract/events.go). While RabbitMQ is down or no queue is bound
to an event, orders keep working and events wait in the table.

## Payments

Customers pay on a page hosted by Stripe (Checkout). An order becomes `paid` only by the
`checkout.session.completed` webhook or reconciliation, never by the customer returning to the shop.

If a webhook is lost, a job that runs every 5 minutes asks Stripe about payments pending for more than
10 minutes and applies the answer. An order with a pending payment is never cancelled, so a paid order
cannot be cancelled because of a lost webhook or while Stripe is unavailable.

Local setup, test mode only:

1. `cp .env.example .env`, then fill in the secret key from the Stripe Dashboard and the
   webhook secret printed by `stripe listen --print-secret`.
2. `make migrate_up`
3. `make order_run`, and in another terminal `make stripe_listen`, which forwards events to the service.
4. Pay with the card `4242 4242 4242 4242`, any future date and any CVC.

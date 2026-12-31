# Order

API reference: run `make order_docs` and open <http://localhost:8091>. The page renders
[`docs/openapi.yaml`](docs/openapi.yaml); after editing the spec just reload it.

## Payments

Customers pay on a page hosted by Stripe (Checkout). An order becomes `paid` only by the
`checkout.session.completed` webhook, never by the customer returning to the shop.

Local setup, test mode only:

1. `cp .env.example .env`, then fill in the secret key from the Stripe Dashboard and the
   webhook secret printed by `stripe listen --print-secret`.
2. `make migrate_up`
3. `make order_run`, and in another terminal `make stripe_listen`, which forwards events to the service.
4. Pay with the card `4242 4242 4242 4242`, any future date and any CVC.

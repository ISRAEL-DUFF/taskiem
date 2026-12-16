# A busy day of orders

Any business must be able to take thousands of orders in a day without the
chat breaking: 3,000 orders in a day at one business, bursts of 300 in ten
minutes, and ordering never slower than on a quiet day. This is the design
agreed with the founder (the build plan "a busy day of orders" and its
drawing); it is built in seven phases, each recorded here as it lands.

## The four decisions

- **Chats stay for talking.** The Taskiem chat gets a pinned bar and one
  card a day; the work happens in the Orders tab, upgraded, not replaced.
- **Auto-accept is on or off, nothing else.** On, every order is accepted
  at once, any time, any day. Orders that cannot be met are stopped at
  checkout instead.
- **Every action works on many orders.** Accept, decline, take, mark ready
  and "We're out for today" all act on a selection.
- **One model for every business.** Stages, taking ("I'm on it") and
  places serve a one-person shop and a branch business alike; a one-place
  business never sees places.

## Phase 1: foundations (engine/orderqueue, migration 01509)

Every order a business receives, whatever door it came through (shop,
page, form, app, WhatsApp or app chat, linked business), is a row of
`storefront_orders`, so the foundations sit on that one table.

### Stages

One stage on every order:

| Stage | Means | From the status |
|---|---|---|
| `to_accept` | The business is to accept or decline it | received, proposed, changed |
| `awaiting` | The customer's turn: to pay, or to agree a new price | awaiting_payment, price_changed |
| `working` | Accepted, being made ("Preparing") | accepted, paid |
| `working2` | A second named step (Cutting, then Sewing) | set by a person |
| `ready` | Ready for pickup or a rider | set by a person; a linked order's ready |
| `on_the_way` | Out for delivery | dispatched, on_the_way, arrived |
| `done` | Delivered or collected | completed (and a delivered order refunded later) |
| `cancelled` | Declined, cancelled, expired, refunded, no-show | the rest |

The database keeps the stage with the status, whoever changes the status
(the business, a rider's taps, the customer, the sweeps). The steps only a
person takes (working, working2, ready, and on the way for an order with no
rider) are kept as the person moves them, and stay when the status is
written again: an order marked ready, then paid, is still ready. A rider
who lets an order go puts it back to ready.

A business chooses which middle stages it uses and what it calls them
(`order_settings`): the skeleton is to accept, working on it, ready, on the
way, done. It may turn working, ready or on the way off, rename them (a
tailor's "Sewing", a distributor's "Dispatched"), and split working into two
named steps. Defaults: Preparing, Ready, On the way. An order in a stage the
business does not use is shown in the next open stage it does, or the last
one before it (an order out with a rider, at a business with no "on the
way", is ready: never done until delivered). Customers see the business's
names.

### Taking ("I'm on it")

An order is taken by one person at a time, with who and when. Two people
taking it at once: one wins, the other is told who ("Ada is on it."). It
stays theirs until they let go, it is done or cancelled, they sign out or
end their shift, or they leave it idle for the business's idle time (30
minutes by default, 5 to 480). Moving it to its next stage starts the time
again; it is never swept, only read as free once idle. "Still on it?" is
asked in the last five minutes (the answer carries `let_go_at`). Owners and
managers see what each person holds and can put the order on someone else.

### Places

`business_places`: name, address, pickup point or not, the delivery areas
sent from it. Every business that takes orders has its main place, made with
its first order, never shown while it is the only one. Every order belongs
to a place. Adding places and working by place is phase 7.

### Item kinds

Each item is counted stock, made daily (with a most per place a day), made
to order (a cap per day) or not limited (`product_kinds`,
`product_place_limits`). An item never set works as before: counted where
its stock is on, else not limited.

### Live counts and the day

`order_day_counts` holds the orders and their total per business, place,
day and stage, changed by a trigger in the same transaction as each order,
so the pinned bar, the Orders tab and the day card read them at once at any
volume. Enquiries and callbacks are not orders and are not counted.

"Today" runs to the business's day end, 10pm by default and changeable,
the same for every place: an order at 10:30pm counts on the next day. A day
ending after midnight (a bar's 2am) counts what comes before the end on the
day before. Each order keeps the day it counts on (`business_day`); a
changed day end counts orders from then on.

### API

| | |
|---|---|
| `GET /v1/orders/today` | Each stage the business uses with its orders and total today; every order not cancelled; `need_you` (to accept) |
| `GET`, `PUT /v1/order-settings` | Stages, their names, the day end, the idle time |
| `POST /v1/orders/{reference}/take`, `/let-go` | I'm on it, and no longer |
| `POST /v1/orders/{reference}/reassign` | Owners and managers: someone else, or nobody |
| `POST /v1/orders/{reference}/move` | To a working stage, ready or on the way; `back` for Undo |
| `GET /v1/orders/holding` | Owners and managers: who is on how many |
| `GET`, `PUT /v1/order-items/{id}/kind` | How an item is sold |

An order's own view carries its `stage`.

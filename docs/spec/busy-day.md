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

## Phase 3: auto-accept and checks at checkout (migration 01514)

### Auto-accept

A switch per place (`business_places.auto_accept`, `PUT /v1/order-places/{id}`
`{auto_accept}`; Orders settings on the phone and the web). On, every order
of the place is accepted the moment it comes in, any time, any day; off (as
it starts), every order waits in To accept. Turning it on accepts the orders
already waiting too.

It accepts through the order's own workflow: the API's sweep
(`api/order_auto_accept.go`, every 3 seconds in the api role, and first in
the chat notifier's tick so no request to accept is sent for these) answers
the order's approval to accept as approved, by `system:auto-accept`, so
everything a person's Accept does follows: the customer told, a payment link
sent where it is paid after acceptance, stock taken, and the approval's
cards closed on every channel. The order is marked `accepted_by_itself`
("Accepted by itself" in the queue).

A linked business's order is not taken by this switch: its link's own
auto-accept (Links › trade settings) takes it, with the buyer's credit
checked. A chat order is accepted when it is placed, as before.

### Checks at checkout

An order that cannot be met is stopped before it becomes one, so
auto-accept never accepts what cannot be fulfilled:

| Door | What is stopped |
|---|---|
| A person's chat (the app, the web) | An item not available now; more than is left ("Only 2 of Parfait left."); a price higher than the one shown in the last two hours (the bug fixes' Fix B) |
| An order read from a chat or WhatsApp | Confirmed only with every item available and in stock |
| The shop page | An item gone or sold out, or a price changed: the order waits for the customer to agree, or is cancelled when nothing is left |
| A linked business | Over its credit limit: checked when the order arrives, never accepted by itself, both sides told |

Daily limits for what is made daily are phase 5.

### Never stuck

A form paid online (at ordering, or after acceptance) at a business that
cannot take the money (no Paystack connected, no Taskiem wallet receiving
money) is saved with a warning; an order of it, once accepted, is not sent a
way to pay that never comes: its payment link is refused for good, the order
says why for the business, and the customer's page says the business will
send a way to pay or contact them. Pay on delivery with no wallet is saved
with a warning that the rider can take cash only. The business can cancel an
order it took (`POST /v1/storefront/orders/{reference}/cancel`).

## Phase 4: the Taskiem chat and notifications (migration 01515)

The Taskiem chat stays a conversation. No order has a card or an alert of
its own in it any more: not the page order card, not "New order" from a
linked business, not the request to accept, not "needs a rider" (all are
worked in the Orders tab). Offers from a linked business and deliveries
offered to a rider are still answered in the chat. Orders reach it as:

- **The pinned bar** under the chat's head, from `GET /v1/orders/today`:
  "214 orders today · 3 need you ›", opening the Orders tab, refreshed every
  few seconds while the chat is open; hidden when no order is open and for
  those who do not work the orders.
- **One day card** (chat_history kind `order_day`), written with the day's
  first order to each person who works the orders, when the chat tools are
  on. It keeps only its day; each time the chat is read it is given the
  day's counts (`OrderDayCard`, the same as `GET /v1/orders/today?day=`),
  and the apps show today's from the pinned bar's live counts, so it updates
  in place. At the business's day end it closes into the day's record
  ("Monday: 188 orders", "₦1,021,500 · 182 done · 4 cancelled"), which is
  sent once in the bell and on WhatsApp, Telegram and Slack.

`order_days` keeps, per business and day, when the day's first order came,
when its card was written and when it closed; the order counts trigger
(`taskiem_order_count`) adds the row, and the API's sweep (every 10
seconds, `OrderDaysTick`, through `taskiem_order_days_due`) writes the
cards and closes the days that ended. A day closed more than three days
late (the API was down) closes without being told.

### Notifications

Each person chooses, per business (`GET`/`PUT /v1/order-notices`,
`order_notice_prefs`; the business's Settings › Just for you on the phone, Settings › Notifications on the web):

| Choice | Requests to accept | Busy summaries | The day's record |
|---|---|---|---|
| Every order | each, at once | no | yes |
| Summaries when busy (the default) | each, except while busy | yes | yes |
| Only what needs me | none | no | no |

A business is busy while it has more than 5 orders in the last 5 minutes.
While busy, the requests to accept are held back for those on summaries
(set aside in `whatsapp_notices` as `summarised`, in the bell and on every
chat app), and each gets one summary at most every 5 minutes (sweep
`OrderSummariesTick` through `taskiem_order_summaries_due`;
`order_summaries` keeps what each was last told): "12 new orders ·
₦184,000", "9 accepted by themselves · 3 waiting", opening Orders. Once it
calms, one more summary tells of the orders since the last one, within
half an hour. What only a person can answer (an offer, a cancellation
request, a failed payment) goes at once whatever is chosen.

## Phase 5: what is made daily (migration 01516)

For what a business makes each day (parfaits, jollof, small chops) or makes
to order (cakes), the question is "can we still make it today?".

- **Counted as orders come.** `product_days` keeps each item's business
  day at each place: `sold` (the day's orders that have it, not
  cancelled; a trigger on `storefront_orders` keeps it as orders come,
  change and are cancelled, for shop, app, chat and linked orders),
  `made` (the kitchen's "+10 made", `POST /v1/order-items/{id}/made`) and
  `out_at` (out for today).
- **Refused at every door.** `taskiem_product_left` answers for these too:
  a made-daily item's daily limit at the main place less what is sold
  today, a made-to-order item's cap a day less what is taken, and 0 for
  anything out for today; the least where it is also counted stock. Every
  door that refuses what is sold out (the shop page, a person's chat, an
  order read from a chat, a linked business) reads it, and the business's
  own read (`storefront.LeftTx`) merges it, so the 201st parfait is
  refused and the shop shows it sold out. It comes back with the
  business's next day by itself. Places other than the main one count
  from phase 7.
- **An item's page** (`GET /v1/order-items/{id}/kind`) adds `today` at
  each place: sold, made, its limit, out.
- **We're out for today** (`POST /v1/order-items/{id}/out`, `DELETE` to
  put it back on sale): the item is sold out at the place until tomorrow.
  The orders not made yet that have it (to accept, waiting to be paid,
  being made; `GET …/orders`) are kept, or, for those who run the
  storefront:
  - **Remove it from all**: the item is taken off each order
    (`Orders.RemoveItem`), the rest stays, the total drops, and a customer
    who paid more than the order now costs gets the difference back, each
    its own record (`order_part_refunds`): through Paystack for one card
    payment (`refund_transaction` with an amount), else owed by hand
    (`GET /v1/storefront/part-refunds`, `POST …/{id}/refunded`). An order
    of nothing else is declined. A linked business's order is changed from
    the order; one being paid for or decided on by its customer now is left
    with why. A later full refund gives back only what is left
    (`RefundKobo` less `part_refunded_kobo`).
  - **Decline all**: each declined (to accept) or cancelled (accepted),
    refunded where paid, through the ordinary paths.
  Each customer is told.
- **To make today** (`GET /v1/orders/to-make`): each item made daily (sold,
  made, still to make, its limit, sold out), each made to order with its
  next jobs, and the counted items sold today with how many are left.

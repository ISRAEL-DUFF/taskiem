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

A linked business's order is taken by this switch at the seller's prices, for
no more than is left, when it is to be paid now, or paid later by a business
the seller lets, within its limit; any other waits and says why
([business-links.md](business-links.md) §16.11). A chat order is accepted when it is placed, as before.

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

## Phase 4: the Taskiem chat and notifications (migrations 01515, 01517)

The Taskiem chat stays a conversation. No new order has a card or an alert
of its own in it: not "New order" from a linked business, not the request
to accept a shop order, not "needs a rider" (all are worked in the Orders
tab; the alerts' read leaves the shop's order steps out in its query). An
order that comes to be finished has one card ("One order card", below). Offers from a
linked business and deliveries offered to a rider are still answered in
the chat. Orders reach it as:

- **The pinned bar** under the chat's head, from `GET /v1/orders/today`:
  "214 orders today · 3 need you · 2 need a rider ›" (`need_you`: to
  accept; `need_rider`: paid for delivery with no rider asked yet, where the
  business has riders), opening the Orders tab, or, when only a rider is
  wanted, those orders to give (`GET /v1/orders/queue?needs_rider=true` on
  the web), refreshed every 15 seconds
  while the chat is in front and after live events (at most one read every
  two seconds); hidden when no order is open and for those who do not work
  the orders. `to_make` says whether To make today has anything to show.
- **One day card** (chat_history kind `order_day`), written with the day's
  first order to each person who works the orders, when the chat tools are
  on, and to one who starts working them later that day as their chat is
  read (`order_day_cards`). It keeps only its day; each time the chat is read it is given the
  day's counts (`OrderDayCard`, the same as `GET /v1/orders/today?day=`),
  and the apps show today's from the pinned bar's live counts, so it updates
  in place. At the business's day end it closes into the day's record
  ("Monday: 188 orders", "₦1,021,500 · 182 done · 4 cancelled"), which is
  sent once in the bell and on WhatsApp, Telegram and Slack.

`order_days` keeps, per business and day, when the day's first order came,
when its card was written and when it closed; the order counts trigger
(`taskiem_order_count`) adds the row, and the API's sweep (every 10
seconds, `OrderDaysTick`, through `taskiem_order_days_due`, which answers
only the days whose card is still to write or whose day has ended
unclosed) writes the cards and closes the days that ended, the day's row
locked so two replicas never send a record twice. A day closed more than
three days late (the API was down) closes without being told. A card open
past its day's end (before the sweep closes it) shows its day's name, not
"Today's orders".

### One order card, asking only what comes next (24 December 2026)

A customer's order that is accepted (and paid, where it is paid online)
used to ask "Approve this? Delivered by the rider, or collected" before
anyone had taken it. It is now one card in the Taskiem chat
(`page_order`, `api/order_finish.go`), written when its workflow comes to
its finish step, changing in place, with one thing to press:

| The order | The card asks | Also |
| --- | --- | --- |
| For delivery, the business has riders | **Give to a rider** | I'll deliver it myself |
| For delivery, no active riders (or deliveries not set up) | **I'll deliver it myself** | Add a rider |
| A rider was asked, or accepted | nothing | Give to someone else |
| Picked up, at the door | nothing (Call) | in the ⋯: Mark delivered for Musa |
| Out with the business | **I've delivered it** | Give to a rider instead |
| Delivered by a rider, the fee not paid | nothing | Pay Musa's fee |
| To be collected | **It's ready**, then **They've collected it** | |

A pickup never mentions a rider. The rule behind it is the server's, on
every road (the approval, WhatsApp, Telegram, the Orders tab, the order's
page, the batch): an order for delivery is **delivered only once a rider
picked it up or the business took it out** (`engine/storefront/finish.go`,
`CanFinishTx`); refused, it says which ("Give it to a rider first, or say
you will deliver it yourself."). Taken out by the business is the stage
`on_the_way` with no rider (`deliver_self` in `POST /v1/orders/batch`,
"order REF on the way" in chat): the customer is told. Offered to a rider
after all, it goes back to `ready`. A linked business's order keeps its own
steps. Requests kept from before become the card when the chat is read.
In WhatsApp and Telegram the same step is a message saying what it needs,
with a button for what can be done there.

A customer who collects is **told their order is ready, once**, whatever
stages the business uses. `ready_told_at` on the order keeps that they
were. Where Ready is not used, or the order shows in it with nobody having
pressed anything (Preparing not used), the queue's next step for it is
`tell_ready` ("Tell them it's ready"), before `done`. Everyone who works
the orders hears of a new one and may answer it from a chat app, at the
places they work. An order nobody accepted cannot be finished on any road.

### Notifications

Each person chooses, per business (`GET`/`PUT /v1/order-notices`,
`order_notice_prefs`; the business's Settings › Just for you on the phone, Settings › Notifications on the web):

| Choice | Requests to accept or finish a shop order | Busy summaries | The day's record |
|---|---|---|---|
| Every order | each, at once | no | yes |
| Summaries when busy (the default) | each, except while busy | yes | yes |
| Only what needs me | none, unless nobody else would hear of the order (owners) | no | no |

When everyone who works an order's place chose "Only what needs me", its
request to accept goes to the owners all the same (`heardByNobodyTx`):
otherwise nobody would know of it, and it would be declined after 24 hours.

The choice is for the people who work the orders; an approver who does not
(a delegate, an approver role without the orders) gets every request as
before. A business is busy while it has more than 5 orders in the last 5
minutes. While busy, the requests to accept and to finish (mark delivered)
a shop order are held back for those on summaries (set aside in
`whatsapp_notices` as `summarised`, in the bell and on every chat app) and
kept in `order_held`, once per person whatever the channel. Each person's
summary tells exactly what was held for them and not yet told, at most one
every 5 minutes (sweep `OrderSummariesTick` through
`taskiem_order_summaries_due`; the person's `order_summaries` row locked,
so two replicas never send one twice): "12 new orders · ₦184,000", "9
accepted by themselves · 3 waiting · 2 to finish", opening Orders. Once the
business calms, requests go one by one again, what was held last goes in
one more summary, and no summary follows until something is held again.
For one who hears only what needs them, what is held is never told; one
who switches to every order gets what was held in a last summary. The
record and the summaries are in the person's language.

What only a person can answer goes at once whatever is chosen: an offer
from a linked business, a delivery offered to the business's riders, and
any approval that is not a shop order's own step, and a customer's money
waiting to be sent back with nobody having decided it:

- an order part paid (shares, or parts matched to it) and not in full by
  its time closes as refund due. The people who manage the shop hear at
  once ("Send back ₦1,000 for ORD-…", opening the order, where it is marked
  refunded), and the customer hears that what they paid comes back (in
  place of "not paid in time"; a booking's own message says it);
- a share paid after its order closed is refund due on its own, and they
  hear at once too ("A share of ₦2,000 was paid after ORD-… closed").

Both come from `storefront.Orders.RefundDue` (`api/order_refund_due.go`).
A card that is declined or a checkout left is not told: the customer sees
it on the card page and pays again, or the order lapses unpaid. A customer's
request to cancel was set aside (the chat with the business carries it),
and complaints do not exist as notices yet: when they are built, they go
at once too.

## Phase 5: what is made daily (migrations 01516, 01517)

For what a business makes each day (parfaits, jollof, small chops) or makes
to order (cakes), the question is "can we still make it today?".

- **Counted as orders come.** `product_days` keeps each item's business
  day at each place: `sold` (the day's orders that have it, not
  cancelled; a trigger on `storefront_orders` keeps it as orders come,
  change and are cancelled, for shop, app, chat and linked orders, each
  order's change in one pass in product order so no two orders wait on
  each other; a size's or colour's lines count on its product, where its
  limit is set; an order waiting for its customer to agree new prices
  counts what it would now be; an unpaid checkout holds its place until it
  lapses),
  `made` (the kitchen's "+10 made", `POST /v1/order-items/{id}/made`) and
  `out_at` (out for today).
- **Refused at every door.** `taskiem_product_left` answers for these too:
  a made-daily item's daily limit at the main place less what is sold
  today, a made-to-order item's cap a day less what is taken, and 0 for
  anything out for today; the least where it is also counted stock. Every
  door that refuses what is sold out (the shop page, a person's chat, an
  order read from a chat, a linked business) reads it, and the business's
  own read (`storefront.LeftTx`) merges it, so the 201st parfait is
  refused and the shop shows it "Sold out today" (`taskiem_product_out_today`;
  "Sold out" for counted stock). Orders sent together that each saw the
  last one left are checked again as each is recorded
  (`storefront.OverDailyTx`, the item's day row locked): what is over is
  taken off as the price check takes off what is gone (the customer agrees
  the rest), or the order is cancelled when nothing else is on it. It comes
  back with the business's next day by itself. Places other than the main
  one count from phase 7: until then out for today, made and To make today
  act on the main place.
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
    (`GET /v1/storefront/part-refunds`, `POST …/{id}/refunded`). A card
    part refund Paystack refuses (an earlier refund of the payment still
    pending, nothing left) is failed, never taken for one made; one it does
    not answer is failed with a note to look in Paystack before sending it
    by hand (it may be on its way); neither is tried again by itself, and
    one Paystack is still making cannot be marked sent. What the order took
    of the item's stock goes back (once: the order ending later puts back
    nothing twice). An order of nothing else is declined. Left, with why:
    a linked business's order (changed from the order), one being paid for
    or decided on by its customer now, one with a balance or instalment to
    pay, an open account number to pay into, or an invoice (change or void
    it), and a package's line. A chat order's lines in its chat follow. A
    later full refund gives back only what is left (`RefundKobo` less
    `part_refunded_kobo`; nothing is asked of Paystack when that is 0).
  - **Decline all**: each declined (to accept) or cancelled (accepted),
    refunded where paid, through the ordinary paths, the note naming the
    item.
  Remove and decline send what the person was shown (`expect_count`,
  `expect_refund_kobo`): changed since, nothing is done (409, with the
  numbers now). They need those who run the storefront, and an account
  key, not one limited to an environment. Each customer is told, in the
  business's customer language.
- **To make today** (`GET /v1/orders/to-make`): each item made daily (sold,
  made, still to make: sold less unpaid checkouts less made, its limit,
  sold out), each made to order with its next five jobs, and the counted
  items sold today with how many are left.

## Phase 6: what the customer sees (migration 01518)

An order placed in a person's chat with a business (the Taskiem app, the
web) is one card there that moves through the business's stages, never a
new message per step. Each time the chat is read the order card is given
its order as it is now (`order`, api/order_card.go, both sides of the chat):

- its stage and what the business calls it, and its steps: Accepted, the
  business's working steps (Preparing, or its own names), Ready, On the way
  (for delivery), and Delivered or Collected, each done or not, the one it
  is at now, and when it got there (`storefront_order_stages`, written by
  the database whenever an order's stage changes);
- where it is in words: "Ready for pickup" (at the place, where a business
  has several), "Ready. Waiting for a rider", "On the way with Bayo" (the
  rider's first name);
- the items taken off it ("Parfait was sold out", with what went back,
  `order_item_removals`);
- how long the place's orders usually take to be ready, while it is being
  made, where the place shows that (`business_places.show_wait`, off
  unless turned on in Orders settings, `PUT /v1/order-places/{id}
  {show_wait}`): the middle of its last 30 days' orders from placed to
  ready, rounded to five minutes, with at least five of them;
- once collected or delivered, Rate your order on the card (the person's
  side), and their rating once given; an order rated from its card is not
  asked about again later.

The customer hears of each step by message only where messages cannot
change (`storefront.StepTold`): in the app the card shows it, and only a
pickup that is ready is also said, with where to collect it; on
WhatsApp, SMS and email only the steps that matter, accepted, paid, ready
(for pickup; an order for delivery hears "on its way" next instead), on its
way (from a rider's tap, or the business's move when no rider has it), and
delivered or collected (the business's done, or the rider's with the link
to rate the delivery), each once (`step:<step>:<reference>`). So a WhatsApp
or SMS customer hears three messages for an order delivered that was not
paid online: accepted, on its way, delivered. What asks something of the
customer is always sent: a link to pay, paying at the door, a price
change, an item taken off with what goes back.

## Phase 7: places, for businesses with several (migration 01519)

Every business has its main place, made with its first order, never shown
while it is the only one: a one-place business sees nothing of this phase.
A business adds a branch or a pickup point in Settings › Places
(`POST /v1/order-places`): its name, address, whether customers collect
there, the shop's delivery areas it serves, and its opening hours (as the
shop card's; none, the shop's). A place's page changes the same and its
auto-accept and usual wait (`PUT /v1/order-places/{id}`); the places are
put in order (`PUT /v1/order-places {order}`); a place is taken off
(`DELETE`), never the main one, its open orders moving to the main place.

Where an order goes (`taskiem_route_place`, at recording and in the
new-order trigger for any order that names none):

- for pickup, the pickup point its customer chose, when it is one of the
  business's live pickup points;
- for delivery, the first place (main first, then in the business's
  order) serving its area;
- anything else, and any choice that is not a place, the main place.

The customer chooses where to collect only when two or more places take
pickups: in the app (`pickup_places` on their shop, `pickup_place_id` on
the order) and on the shop's page (Pick up from, `taskiem_public_pickup_places`,
read live, not from the published copy). With one, it is where they
collect, said and not chosen (Pick up from, below). The ready message names the place when there are
several: "Ada Stores: your order AD-K7Q2PM is ready at Lekki shop, 4
Admiralty Way." (`customer.order_ready_at`). An order made from a chat
(WhatsApp or the app) asks too: on Send to confirm the customer is asked
"Which shop will you pick up from?" with the places numbered (and as
buttons), and their number, the shop's name or its button is their yes;
staff confirming, or making the order from the customer's words, choose
the shop (`pickup_place_id`).

**Pick up from** (24 December 2026, the founder's drawing; migration
01840, `api/pickup_from.go`): a customer who chooses pickup always knows
where to go. Orders are collected from the pickup places or, with none,
the main place, which customers read by the business's name while it is
the only one or still called Main; with no address (or hours) of its own,
the published shop page's are used (`taskiem_places_shown`). `pickup_places`
therefore has one row for a business with one place (none only from an
older server), its `address` left out when none is said.

- Every checkout says the one place, or "<Business> will tell you here in
  the chat where to collect it." and the order can still be placed.
- The order's card gives the place (`order.pickup_from`) from accepted
  until collected, with Directions on the person's side.
- At ready the customer is told where, in the app too ("Your order
  GI-8KD2PM is ready at Gina Peanut Plug, 14 Allen Avenue, Ikeja.").
- A business offering pickup with no address its customers can read is
  asked once in the Taskiem chat (`pickup_address`, closed for good), and
  on the card of an accepted order whose customer does not know where
  (`address_missing`, the place's id, for those who run the shop).
- `GET`/`PUT /v1/order-pickup-address` starts from the shop page's address,
  saves one, and tells the customers waiting to know (`where:<reference>`).
- Turning pickup on in the order form with no address (`pickup_address` in
  the same request, a place's, or the shop page's) is refused: "Add the
  address customers collect from." Businesses already offering it keep it.

Staff by place (`member_places`; `GET /v1/order-staff`, `PUT
/v1/order-staff/{user} {place_ids}`, none: every place). Those who run
the shop (storefront.manage) always work every place and cannot be
limited. A member limited to places:

- sees only their places' orders in the queue, and their counts in its
  tabs, the pinned bar (`/v1/orders/today`), the day's card and the day's
  record; the Orders place picker lists only their places, and none with
  one;
- takes, moves, accepts or declines only their places' orders (403, or in
  a batch "It is another place's order.");
- is never told of another place's requests, one by one or in summaries;
- opens To make today, out for today and made on their first place, and
  may pick only theirs.

Each place keeps its own daily counts and its own out for today (phase 5):
an item sells out for customers only when every place is out, and a made
to order item's day cap is the business's across places.

### Phases 6 and 7: fixes from the review (migration 01521)

- The stage history is written for every change of stage, including one
  that follows a change of status (accepted, done, a rider's on its way),
  so each step on the card has its time.
- The card's Accepted is done only once the order was accepted: an order
  waiting to be paid at checkout, or for the customer to agree a changed
  price, is not.
- The customer's card shows the rider's number while the rider has the
  order (`rider_phone`), as the "on its way with Bayo (0803…)" message
  did before the card replaced it in the app. A rider's name erased or
  empty shows no name, never a failed read.
- "On its way" is told once, whoever says it first: the business's move
  (only when no rider has it or is offered it) and the rider's pickup share
  the step's key.
- "Order X ready" said on WhatsApp sends the same words as the Orders tab,
  naming the place where there are several.
- A pickup with no place chosen goes to the first place customers collect
  from (the only one, where there is one), not the main place when that
  one does not hand orders over. With two or more, the app, the shop's
  page and a shared basket need the customer's choice.
- A made-to-order item's business-wide cap holds across places: one lock
  for the business per such item before the day's count is read.
- A delivery area renamed in the shop (the list as long as before, the
  name at its place changed) is renamed on every place serving it; an area
  taken off the shop is taken off them.
- A place's own hours are cleared with `hours: null` (the shop's again).
- Closing a place keeps its staff limited: one who worked only there works
  the main place, never every place.
- Every road to an order keeps to the person's places: its page, cancel,
  invoice, rider offer and release, let go, linked businesses' orders and
  their steps, the order and approvals lists, deciding on the web, from a
  WhatsApp claim link or flow, and the WhatsApp shop commands.
- An item's page lists, and marks out, only the person's places.
- Down of 01521 restores the stock-left functions of 01517, so 01519 can
  be undone after it.

Gaps closed:

- An open order is handed to another place (`POST
  /v1/orders/{reference}/place {place_id}`): its counts go with it, and
  those who work the new place are told of its requests as of any order
  there.
- To make today adds up every place a person works (`?place=all`): sold
  and made added up, a daily limit the places' limits added up (none when
  any has none), out only when every one is out.
- Places are put in order on the phone and the web; a shared basket for
  pickup says where it is collected (`people_baskets.pickup_place_id`).

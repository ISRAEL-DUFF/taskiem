# Volume orders, places and branches: how it works, and testing it on a server

This guide is for setting up a Taskiem server to test the **busy day of orders** work: a business taking thousands of orders a day, with stages, "I'm on it", auto-accept, what is made daily, and places (branches and pickup points). The full design and its history are in [docs/spec/busy-day.md](../spec/busy-day.md); this guide says how it works, how to run it, and how to test it.

The targets it was built for: **3,000 orders in a day at one business, bursts of 300 in ten minutes, and ordering never slower than on a quiet day.**

---

## 1. How it works, in short

Every order, whatever door it came through (the shop page, a form, the app, a WhatsApp or app chat, a linked business), is one row of `storefront_orders`. Everything below sits on that table.

| Part | What it does | Where |
|---|---|---|
| **Stages** | One stage on every order: `to_accept`, `awaiting`, `working`, `working2`, `ready`, `on_the_way`, `done`, `cancelled`. The database sets it from the status; people move the middle ones. | `engine/orderqueue`, migration 01509 |
| **Taking ("I'm on it")** | One person holds an order at a time; it frees itself when idle (30 min by default). | 01509 |
| **Places** | Every order belongs to a place: the main place, then branches and pickup points. | 01509, 01519, 01521 |
| **Live counts** | `order_day_counts` keeps orders and money per business, place, day and stage, updated by a trigger in the same transaction as the order, so counts stay instant at any volume. | 01509 |
| **The business day** | "Today" ends at the business's day end (22:00 by default). An order after it counts on the next day. | 01509 |
| **Auto-accept** | A switch per place. On: every order there is accepted the moment it arrives, by a sweep every 3 seconds. | 01514 |
| **Checks at checkout** | What cannot be met is stopped before it becomes an order, so auto-accept never accepts what cannot be made. | 01514, 01516 |
| **The Taskiem chat** | No card per order any more: a pinned bar ("214 orders today · 3 need you") and one card a day that closes into the day's record. | 01515, 01517 |
| **Notifications** | Each person picks every order, summaries when busy (default), or only what needs them. "Busy" is more than 5 orders in 5 minutes. | 01515 |
| **Made daily** | Parfaits, jollof: a most-per-day per place, "+10 made", "We're out for today", To make today. Made to order: a cap per day for the business. | 01516, 01517 |
| **The customer's card** | One card in the customer's chat that moves through the stages; WhatsApp/SMS customers get only the messages that matter. | 01518 |

### 1.1 The life of an order

1. **It arrives.** The order is written to `storefront_orders`. If it names no place, `taskiem_route_place` picks one (see 2.2). The counts trigger adds it to `order_day_counts` for its place, its business day and its stage.
2. **To accept.** It sits in To accept. Either a person accepts it (alone or in a batch), or its place has auto-accept on and the sweep accepts it within about 3 seconds, through the order's own workflow (the customer is told, a payment link goes out where needed, stock is taken). An auto-accepted order is marked `accepted_by_itself`.
3. **Working.** Someone takes it ("I'm on it") and moves it: working (or the business's own name, e.g. "Preparing", "Sewing"), optionally a second step, then ready.
4. **Ready, on the way, done.** A rider's taps move it on the way and done; without a rider, a person moves it. Collected or delivered is done.
5. **The day closes.** At the day end a sweep (every 10 seconds) closes the day's card into the day's record ("Monday: 188 orders · ₦1,021,500 · 182 done · 4 cancelled") and sends it once in the bell and on the chat apps.

### 1.2 Stages a business can shape

`PUT /v1/order-settings` can turn working, ready and on the way off, rename them, and split working into two named steps. The skeleton is always to accept → working → ready → on the way → done. An order in a stage the business does not use shows in the next open stage.

---

## 2. Places and branches

### 2.1 What a place is

`business_places`: name, address, whether customers collect there (`pickup`), the shop's delivery areas it serves (`zones`), its own opening hours (none: the shop's), auto-accept on or off, and whether customers see the usual wait (`show_wait`).

- Every business that takes orders has a **main place**, made with its first order (or when Orders settings are first read).
- **A one-place business never sees places.** Places appear in the app and web only once there are two.
- A branch or pickup point is added in Settings › Places (`POST /v1/order-places`).
- A place can be closed (`DELETE /v1/order-places/{id}`), never the main one. Its open orders move to the main place, and staff who worked only there now work the main place.

### 2.2 Where an order goes

At recording, and in the new-order trigger for any order that names no place:

| Order | Goes to |
|---|---|
| Pickup, the customer chose a live pickup point | That pickup point |
| Pickup, no choice | The first place that takes pickups (the only one, where there is one) |
| Delivery | The first place (main first, then in the business's order) serving the order's area |
| Anything else, or a choice that is not a place | The main place |

The customer is asked where to collect only when **two or more places take pickups**: in the app, on the shop's page ("Pick up from"), and in a chat order ("Which shop will you pick up from?"). The ready message names the place when there are several: "your order AD-K7Q2PM is ready at Lekki shop, 4 Admiralty Way."

An open order can be handed to another place (`POST /v1/orders/{reference}/place`). Its counts move with it.

### 2.3 Staff by place

`member_places` limits a member to some places (`PUT /v1/order-staff/{user} {place_ids}`; empty: every place). People who run the shop (`storefront.manage`: owners, admins) always work every place.

A member limited to places:

- sees only their places' orders, counts, pinned bar, day card and day record;
- can take, move, accept or decline only their places' orders (403, or "It is another place's order." in a batch);
- is never told of another place's requests;
- opens To make today, out for today and made on their first place.

### 2.4 Made daily, by place

Each place keeps its own daily counts (`product_days`) and its own "out for today". An item shows sold out to customers only when **every** place is out. A made-to-order item's day cap is the **business's**, across places.

---

## 3. Who may do what

| Permission | Roles that have it | Can |
|---|---|---|
| `order.handle` | owner, admin, cashier, shift_manager | See and work the orders: queue, take, move, accept, decline, batch, made, out for today, To make today, their own notices |
| `storefront.manage` | owner, admin | All of the above, plus settings, places, staff by place, reassign, item kinds, part refunds; always every place |

Places routes and settings changes also need an account-wide key (`tenantWide`), not one limited to an environment.

---

## 4. Setting up a test server

### 4.1 Build and database

1. Build from `main` (the work merged in PR #297).
2. **Before migrating: take the fix for the duplicate migration number.** On main today, `01509_order_stages.sql` and `01509_bills_iswallet_api.sql` share version 1509, and migrating fails with "found duplicate migration version 1509". PR #298 renames the bills one to `01523_bills_iswallet_api.sql`; use main once #298 is merged, or apply the same rename.
3. The busy-day migrations are: `01509_order_stages`, `01514_auto_accept`, `01515_order_days`, `01516_made_daily`, `01517_busy_day_fixes`, `01518_order_card`, `01519_places`, `01521_places_fixes`.

### 4.2 Run the API role

The sweeps run in the **api role** (`taskiem serve --role api`, or `--role all` on a one-box server):

| Sweep | Every | Does |
|---|---|---|
| Auto-accept (`AutoAcceptTick`) | 3 s | Accepts waiting orders at places with auto-accept on |
| Order days (`OrderDaysTick`) | 10 s | Writes the day cards, closes days that ended |
| Busy summaries (`OrderSummariesTick`) | 10 s | Sends held requests as one summary, at most one per person every 5 minutes |

Several API replicas are safe: each day's row and each person's summary row is locked, so nothing is sent twice.

For the shop page (customers ordering from a browser), run the public host too (`--role public`, or `TASKIEM_PUBLIC_ENABLED` inside `--role all`).

### 4.3 A test business

1. `taskiem bootstrap --tenant "Ada's Kitchen" --email owner@test.example` (password from `TASKIEM_BOOTSTRAP_PASSWORD`).
2. Sign in as the owner, set up the shop (name, slug), turn on the Order action and **publish** the shop.
3. Add a few products. Set one as made daily with a daily limit, one as made to order with a day cap, and leave one counted stock.
4. Add staff: a `cashier` per branch and a `shift_manager`.
5. Optional, for the full flow: Paystack or a Taskiem wallet for payments online, WhatsApp for customer messages, riders for delivery. Without them, use "payment: none" (orders taken without online payment) and pickup.

---

## 5. API reference

All routes are under `/v1`. Money is in kobo. "orders" = `order.handle` or `storefront.manage`; "manage" = `storefront.manage`.

### 5.1 The day and the queue

| Route | Who | Body / query | Answers |
|---|---|---|---|
| `GET /orders/today` | orders | `?place=<id>` (else every place the person works), `?day=YYYY-MM-DD` | Each stage with its orders and total today, `orders`, `total_kobo`, `done`, `cancelled`, `need_you` (to accept), `need_rider` (paid for delivery, no rider asked yet), `to_make` (whether To make today has anything) |
| `GET /orders/queue` | orders | `?stage=` (default `to_accept`), `place`, `kind=customer\|linked`, `payment`, `cursor`, `limit` (≤200, default 50) | One tab's orders, oldest waiting first, and what each tab holds |
| `POST /orders/batch` | orders | `{"action": "accept\|decline\|take\|let_go\|working\|working2\|ready\|on_the_way\|done", "references": [...], "key": "<8-100 chars, same on retry>", "note": "..."}` | Each order: moved, or why not. Up to **500** orders a batch; the key makes a retry safe |
| `POST /orders/{reference}/take` | orders | none | Taken, or who has it (`Ada is on it.`) |
| `POST /orders/{reference}/let-go` | orders | none | Let go |
| `POST /orders/{reference}/move` | orders | `{"stage": "working\|working2\|ready\|on_the_way", "back": false}` (`back: true` is Undo) | The order's stage |
| `POST /orders/{reference}/reassign` | manage | `{"user_id": "<uuid>"}` or `{"user_id": null}` | Put on someone else, or nobody |
| `POST /orders/{reference}/place` | orders | `{"place_id": "<uuid>"}` | Handed to another place |
| `GET /orders/holding` | manage | none | Who is on how many orders |

### 5.2 Settings and places

| Route | Who | Body | Notes |
|---|---|---|---|
| `GET /order-settings` | orders | none | `settings`, `stages` (with their names), `places`, `zones` (the shop's delivery areas), `my_places` (absent: every place) |
| `PUT /order-settings` | manage | `{"working_on": true, "working_name": "Preparing", "working2_name": "", "ready_on": true, "ready_name": "Ready", "on_the_way_on": true, "on_the_way_name": "On the way", "day_end": "22:00", "take_idle_minutes": 30}` | What is left out stays. Idle time 5 to 480 |
| `POST /order-places` | manage | `{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true, "zones": ["Lekki"], "hours": {...}}` | A branch or pickup point |
| `PUT /order-places/{id}` | manage | Any of the above, and `{"auto_accept": true, "show_wait": true}`; `"hours": null` clears its own hours | |
| `PUT /order-places` | manage | `{"order": ["<id>", "<id>", ...]}` | The places' order (delivery routing takes the first that serves an area) |
| `DELETE /order-places/{id}` | manage | none | Not the main place; its open orders move to the main one |
| `GET /order-staff` | manage | none | Each member and their places |
| `PUT /order-staff/{user}` | manage | `{"place_ids": ["<id>"]}`; `[]` for every place | Owners and admins cannot be limited |
| `GET`, `PUT /order-notices` | orders | `{"mode": "every\|busy\|needs"}` | The person's own choice, per business; `busy` is the default |

### 5.3 Items and what is made daily

| Route | Who | Body / query | Notes |
|---|---|---|---|
| `GET /order-items/{id}/kind` | orders | none | How it is sold, and `today` at each place: sold, made, limit, out |
| `PUT /order-items/{id}/kind` | manage | `{"kind": "counted\|daily\|to_order\|unlimited", "day_cap": 20, "limits": {"<place id>": 200}}` | `day_cap` for made to order; `limits` per place for made daily |
| `POST /order-items/{id}/made` | orders | `{"add": 10, "place_id": "<id>"}` | The kitchen's "+10 made" |
| `POST /order-items/{id}/out` | orders | `{"place_id": "<id>", "orders": "keep\|remove\|decline", "expect_count": 4, "expect_refund_kobo": 0}` | We're out for today. `remove` and `decline` need manage, and the numbers the person was shown (409 when they changed) |
| `DELETE /order-items/{id}/out` | orders | `?place=<id>` | Back on sale |
| `GET /order-items/{id}/orders` | orders | `?place=<id>` | The orders not made yet that have it |
| `GET /orders/to-make` | orders | `?place=<id>` or `?place=all` | Made daily (sold, made, still to make, limit, sold out), made to order (next five jobs), counted items sold today |
| `GET /storefront/part-refunds` | manage | `?reference=` | Money owed back after an item was taken off a paid order |
| `POST /storefront/part-refunds/{id}/refunded` | manage | none | Marked sent by hand |

---

## 6. Test plan

Each step says what to do and what should happen. "Owner", "Yaba cashier" and "Lekki cashier" are three people of the test business.

### 6.1 One place

1. **Settings.** `GET /order-settings`: one place, `main: true`; stages Preparing, Ready, On the way.
2. **Orders arrive.** Place five orders from the shop page. `GET /orders/today`: 5 orders, `need_you: 5`. The Taskiem chat shows the pinned bar and one day card (no card per order).
3. **Accept in a batch.** `POST /orders/batch {"action": "accept", "references": [all five], "key": "test-accept-1"}`. Send it again with the same key: the same answer, nothing done twice.
4. **Take.** The owner takes one order; the cashier tries the same order: "Ada is on it." Leave it 30 minutes (or set `take_idle_minutes` to 5): it reads as free.
5. **Move.** Move it to working, ready, then `back: true`: it returns to working. Mark done.
6. **Rename stages.** `PUT /order-settings {"working_name": "Sewing", "working2_name": "Finishing"}`: the queue, the pinned bar and the customer's card use the new names.

### 6.2 Auto-accept and checks at checkout

1. `PUT /order-places/{main} {"auto_accept": true}`: orders already waiting are accepted within about 3 seconds, and each new one too, marked "Accepted by itself".
2. Set an item to made daily with a limit of 3 at the main place. Order it 4 times: the 4th is refused at checkout, and the shop shows it "Sold out today".
3. Send two orders for the last one at the same moment: one gets it; the other has the item taken off (or is cancelled if nothing else is on it).
4. Change the day end to 5 minutes from now: after it passes, the item is on sale again, and the day's record arrives in the bell.

### 6.3 Places and branches

1. **Add branches.** `POST /order-places` for "Yaba shop" (pickup, zone Yaba) and "Lekki shop" (pickup, zone Lekki). Places now appear in Orders and Settings.
2. **Pickup choice.** On the shop page, the customer must choose where to collect. Order once from each branch; each order lands at its branch (`place_id` in the queue).
3. **Delivery routing.** Order for delivery to Lekki: it goes to Lekki shop. Re-order the places so Yaba comes first and add Lekki to Yaba's zones: the next Lekki delivery goes to Yaba.
4. **Staff by place.** `PUT /order-staff/{yaba cashier} {"place_ids": [yaba]}`. The Yaba cashier:
   - sees only Yaba's orders and counts;
   - gets 403 on taking a Lekki order, and "It is another place's order." for it in a batch;
   - is not told of Lekki's requests.
5. **Hand over.** `POST /orders/{ref}/place {"place_id": lekki}` for an open Yaba order: it leaves Yaba's counts and appears in Lekki's.
6. **Made daily per place.** Give the parfait a limit of 2 at Yaba and 2 at Lekki. Sell out Yaba: Lekki still sells it. Mark Lekki out for today too: customers see it sold out.
7. **Made to order across places.** A cake with a day cap of 3: three orders split across the branches fill the cap; the fourth is refused at either branch.
8. **Close a branch.** `DELETE /order-places/{lekki}`: its open orders move to the main place, and a cashier who worked only Lekki now works the main place.

### 6.4 Notifications when busy

1. The cashier keeps the default (`busy`). Place 6 orders within 5 minutes with auto-accept off: the first come as requests one by one, then the business is busy and requests are held.
2. Within 5 minutes the cashier gets one summary ("12 new orders · ₦184,000"), then at most one every 5 minutes.
3. Stop ordering: requests go one by one again, and one last summary covers what was held.
4. Switch the cashier to `needs`: nothing held is ever told. Switch to `every`: each request at once, and a last summary of what was held.

---

## 7. Testing the volume

**There is no load test for orders in the repo yet** (`tools/loadtest` drives workflow runs, not orders). To test 3,000 a day and 300 in ten minutes, a script has to place orders through a real door:

- **The shop page** (closest to real customers): the public host's order form, `POST /a/<action>` on the shop's address (the action is the shop's order action, e.g. `order`), as a browser submits it. Each submission goes through `taskiem_public_submit`.
- **The app's chat order**, through the API as a signed-in customer.
- In Go tests, the helper `orderToMatch` in `api/matching_orders_test.go` shows how an order is placed straight through `taskiem_public_submit`.

What to measure while it runs:

| Check | Should be |
|---|---|
| Time to place an order (p95), quiet versus at 300 in 10 minutes | No slower when busy |
| `GET /orders/today` and `GET /orders/queue` (p95) | Flat as the day fills; they read `order_day_counts`, not the orders |
| Auto-accept lag (arrival to accepted) | About 3 seconds, not growing with the queue |
| `order_day_counts` against `SELECT count(*) FROM storefront_orders` for the day | Equal, per place and stage |
| Made-daily limit under parallel orders | Never oversold (`product_days.sold` ≤ limit) |
| Requests to accept while busy | Held and summarised, not one message per order |
| Errors and lock waits in the API log | None |

A good first script: 300 orders over 10 minutes split across two branches (pickup and delivery), auto-accept on at one branch and off at the other, a made-daily item with a limit below demand, and two cashiers working batches of 50.

---

## 8. Known limits

- No order load test exists yet (section 7).
- A customer's request to cancel, a failed payment and complaints are not notices yet.
- Part refunds go back through Paystack only for a single card payment; others are owed by hand (`/storefront/part-refunds`).
- A linked business's orders follow the link's own auto-accept (with its credit check), not the place's switch.
- The day end is the same for every place.

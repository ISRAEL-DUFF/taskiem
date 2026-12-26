# Bills on iswallet — response to Taskiem's request of 4 December 2026

**From:** iswallet Engineering · **Date:** 2026-12-05
**Re:** "Bills on iswallet: what Taskiem needs"

---

## The short version

Thank you — this is the clearest integration request we have had, and building against a
stand-in first was the right call. It has done its job: it found the gaps before either
side wrote integration code against the other.

**The gap is wider than "confirm or correct".** All five calls differ from ours in path,
field names or shape, and three of your six assumptions do not hold today. One of them is
load-bearing for your design:

> **A prepaid token comes on the payment and on its event, never only by SMS.**

Our event does **not** carry the token. It carries four fields — the payment id, the
wallet id, the biller code and the amount — and nothing else. Your "how it ends: by your
event" flow cannot deliver a meter token today without a follow-up fetch.

Below: every difference, every assumption, and answers to all twelve questions. Where we
are the ones who should move, we say so.

---

## 1. The five calls, side by side

### Call 1 — list billers

| | Taskiem | iswallet today |
|---|---|---|
| Path | `GET /v1/bills/billers?category=` | **same** ✓ |
| Categories | `airtime`, `data`, `electricity`, `tv` | `airtime`, `data`, `electricity`, **`cable_tv`**, `internet`, `betting` |
| Biller identifier | `id` → sent back as `biller_id` | **`biller_code`** throughout |

`tv` is `cable_tv` for us. We also carry `internet` and `betting`, which you have not asked
for.

The remaining fields you list — `customer_field`, `meter_types`, `min_amount_kobo`,
`max_amount_kobo`, `fixed_price` — are **not** all present on our biller records. We carry
`requires_validation` and `customer_ref_label` (the UI label: "Meter number", "Smartcard
number"). We will confirm the exact per-field list against the catalogue in writing rather
than guess here, because the catalogue is synced from the aggregators and the field set
depends on which aggregator supplied the row.

### Call 2 — list a biller's products

| | Taskiem | iswallet today |
|---|---|---|
| Path | `GET /v1/bills/billers/{id}/products` | `GET /v1/bills/billers/{biller_code}/**plans**` |
| Item key | `code` → `product_code` | **`plan_code`** |
| Response key | `products` | **`plans`** |

Same idea, different noun throughout.

### Call 3 — validate the customer

| | Taskiem | iswallet today |
|---|---|---|
| Body | `biller_id`, `customer`, `meter_type`, `product_code` | `biller_code`, `customer_ref`, **`plan_code`**, `category`, `aggregator_preference` (only the first two are required) |
| `meter_type` | sent; you try prepaid then postpaid | **not accepted** — send **`plan_code`** instead, which names the product directly |
| Response | `valid`, `customer_name`, `address`, `current_product`, `min_amount_kobo`, `outstanding_kobo` | one `customer` object; field set is aggregator-dependent |
| Unknown customer | `INVALID_CUSTOMER`, read as `valid: false` | **400 with a message**, not a typed code |

Two things to note, **both corrections to what we told you on 7 December**.

**`category` is optional, not required.** We said you would have to send it. You do not —
the biller defines its own category and we derive it. If you do send one, it is checked
against the biller and a mismatch is refused rather than used for routing.

**Prepaid versus postpaid is selectable after all, via `plan_code`.** We previously said
`meter_type` was something you would be "doing against a parameter we ignore", on the
grounds that the distinction was already baked into the biller code. That was wrong. On
Flutterwave a biller holds one or more *items*, and for a disco those items are precisely
the prepaid and postpaid sides — Ikeja, for example, carries both under a single biller
code. We were collapsing them and keeping whichever arrived last, which is the bug behind
our earlier answer.

That is fixed. `GET /v1/bills/billers/{biller_code}/plans` lists the products, and
`plan_code` selects one on both validate and pay. Where a biller has only one product the
field is optional and we fill it in. Where it has more than one we **refuse the request**
rather than choose: `PLAN_REQUIRED`, with the available codes in the message. We would
rather hand you that error than validate a prepaid meter against a postpaid account and
tell your customer it was fine.

### Call 4 — pay

| | Taskiem | iswallet today |
|---|---|---|
| `Idempotency-Key` | required | **required** ✓ |
| Amount field | `amount_kobo` | **`amount`** (still integer kobo, and **must be divisible by 100**) |
| Also required | — | — (`category` and `currency_code` are now **optional**; we derive them) |
| Product | `product_code` | **`plan_code`** |
| Customer | `customer` | **`customer_ref`** |
| `meter_type` | sent | **not accepted** — `plan_code` names the product instead |
| `reference` | the key again | not a field; the key is the header |
| Status | one: `pending` \| `successful` \| `failed` | **two** (below) |
| `fee_kobo` | expected | **not a field today** — but a fee now applies on some categories, so this will change; see §4 q2 |
| `token` | expected | **`fulfillment_token`** |
| `units` | expected | **does not exist** |
| `failure_code` | expected | **`failure_type`** + **`failure_reason`** |

**The two statuses are the biggest modelling difference.** We return both:

- `payment_status` — `pending` \| `success` \| `failed`: did the money move?
- `fulfillment_status` — `pending` \| `delivered` \| `failed`: did the customer get the thing?

They are deliberately separate, because they genuinely come apart: a payment can succeed
and fulfilment fail, which is the case that produces a refund. Your single `status` cannot
express that state, and collapsing ours into it would lose the distinction exactly when it
matters. We would rather keep both and help you map them than flatten it.

We return **HTTP 202** when fulfilment is pending and **200** when it is already terminal.

### Call 5 — fetch a payment

Path and purpose match. Same field differences as above, and **no `reversed` state exists**
(§2). We will confirm the allow-list behaviour you describe — a payment on a wallet outside
the key's allow-list should not be shown — rather than assert it here.

### Bonus — `GET /v1/requests/{idempotency_key}`

**This one works exactly as you assume.** It is live, it covers `kind: "bill_payment"`, and
it returns the `resource_id` to fetch. It was built as the crash-recovery endpoint and it is
safe to act on: every kind writes its idempotency key in the same database transaction as
its first ledger entry, so a 404 means nothing posted and the request is safe to resend.

---

## 2. The event

This is where our two designs differ most.

| | Taskiem | iswallet today |
|---|---|---|
| Names | `bill_payment.completed` / `.failed` / `.reversed` | **`wallet.bill.completed`** / **`wallet.bill.failed`** |
| `.reversed` | expected | **does not exist** |
| `data` | the whole payment, token and units included | **four fields only** |
| Signing | `X-iSpend-Signature: sha256=HMAC(timestamp.body)`, `X-iSpend-Timestamp` | **correct** ✓ |
| Routed by `wallet_id`, matched on `data.id` | | `wallet_id` ✓; the id field is **`bill_payment_id`** |

What `wallet.bill.completed` actually carries today:

```json
{ "bill_payment_id": "…", "wallet_id": "…", "biller_code": "…", "amount": 1000000 }
```

and `wallet.bill.failed`:

```json
{ "bill_payment_id": "…", "wallet_id": "…", "failure_type": "…", "reason": "…" }
```

**No token. No units. No status. No fee.** So the sentence in your request — *"A prepaid
token comes on the payment and on its event, never only by SMS"* — is true of the payment
and false of the event. As things stand you would receive `wallet.bill.completed` and then
have to `GET /v1/bills/payments/{id}` to read `fulfillment_token`.

We think you are right and we are wrong here. An event that tells you something completed
but not *what the customer gets* forces a fetch on the one path where the customer is
waiting. **We propose to put the payment object on the event**, token included.

---

## 3. Your six assumptions

| # | Assumption | Holds? |
|---|---|---|
| 1 | One payment per `Idempotency-Key`, same answer replayed; `GET /v1/requests/{key}` after | **Yes.** A replay returns the original payment. |
| 2 | A pending payment always ends in an event | **No — and the failure mode is worse than "no event".** See below. |
| 3 | When `failed` is sent, money is already back in the wallet | **Yes on the normal path** — the refund posts before the event. **Not on the path in #2**, where neither happens. |
| 4 | Token on the payment **and on its event** | **No.** Payment yes, event no (§2). |
| 5 | Fee in `fee_kobo`, taken from the same wallet | **Partly, and this reverses our 7 Dec answer.** The wallet that buys does bear the provider's fee on some categories; `fee_kobo` is not a field yet. See the revised §4 q2. |
| 6 | Bill payments count toward tier limits like payouts | **Yes.** Same `AuthorizeOutflow` call as a payout, same limits. |

**On #2 — correcting an earlier draft of this reply.** We first told you there was no
timeout. That was wrong: there **is** a bound of ten requery attempts. Reading it properly
turned up something worse than a missing timeout.

When that bound fires, our code marks the payment failed in our database and then tries to
refund it — in that order. The refund step refuses to act on a payment that is already
marked failed, so **it does not run**. The customer stays debited, no money returns, and no
event is sent. Our records show a failed payment, which is exactly what a correctly refunded
one looks like.

This is a bug on our side, it is the most serious thing either of us found in this exchange,
and we are fixing it ahead of everything else in this document — including anything you are
waiting on. We are also auditing past payments that hit this path to refund anyone affected.

It is not a reason to delay your integration, but you should know it exists while it is
open, and you should not build on "failed means refunded" until we confirm the fix is live.

**On #5 — we have to correct this one.** On 7 December we told you bills carry no fee at
all, in any category, and called it settled rather than provisional. That is no longer
accurate, and we would rather say so now than have it surface in your reconciliation.

What changed is not our margin — we still add nothing of our own. It is that the
aggregator charges a per-transaction fee on some categories, and that cost is borne by the
wallet making the purchase rather than absorbed by us. Airtime and data are unaffected and
remain exactly face value. See the revised question 2 below for the detail and for what is
still being confirmed.

---

## 4. Your twelve questions

**1. Which billers in each category, and their ids?**
The catalogue is synced from the aggregators at startup, so it is not a fixed list we can
paste — it is whatever the live aggregator carries. Call `GET /v1/bills/billers?category=`
against the sandbox for the authoritative set. We will send a snapshot alongside this reply.
Note the identifier is `biller_code`, not `id`.

**Treat that listing as live rather than fixed**, because a biller can leave it between one
call and the next — either the aggregator drops it, or we withdraw it ourselves when it
starts misbehaving (we added an operator control for that on 7 December 2026, so that one
broken disco does not mean pulling a whole category). Payments naming a withdrawn biller come
back `BILLER_INACTIVE`, which is **not retryable**: show the customer "unavailable right now"
and offer an alternative rather than looping. No money moves — the request is refused before
the wallet is touched.

**2. What fee applies to each category, and who sets it?**
**Revised 18 December 2026.** Our 7 December answer — none, in any category — was right
about our own margin and wrong about the aggregator's charge. The corrected position:

- **iswallet adds no margin to a bill, in any category.** That part is unchanged and is
  still structural rather than a setting: the bills code path resolves no fee schedule at
  all, and our fee-schedule table's own constraint refuses a `bills` row outright, so a
  margin cannot be introduced by configuration. Both are covered by regression tests.
- **Airtime and data cost exactly face value.** A ₦1,000 top-up debits ₦1,000. The
  aggregator charges nothing on these, so nothing is passed on.
- **Electricity, internet and cable TV carry a flat per-transaction fee charged by the
  aggregator**, and that fee is debited from the purchasing wallet on top of the bill
  amount rather than absorbed by us. It is a pass-through: we take no cut of it.

**What we are not yet stating is the amount.** The figure appears per-product in the
aggregator's own catalogue, but its exact treatment — whether it is deducted from us as
published, and in what unit — is being confirmed with the aggregator directly. We would
rather give you no number than one we have to correct a second time, having already
corrected this answer once.

Two consequences for your integration, both of which we will confirm before you need them:

1. **The amount you send will not always equal the amount debited.** On the three
   categories above, expect `amount + fee`. Your insufficient-funds handling should assume
   the debit can exceed the bill.
2. **You will need the fee before you charge, not after.** A customer has to see
   "₦1,000 + fee" before confirming, so we will surface it on the catalogue — on the biller
   and plan listings — and on the payment itself. `fee_kobo` is not a field today; when it
   lands it will be additive and we will tell you the shape before it ships.

Nothing here is blocking: airtime and data are unaffected, and you can build against the
full contract today.

**3. Does the sandbox simulate pending, failed, reversed and tokens?**
Pending and failed, yes. **Reversed, no** — the state does not exist. Tokens come from the
aggregator, so what the sandbox returns depends on the aggregator's own sandbox rather than
on us. We will answer this precisely once we have confirmed the sandbox credentials below.

> **Subscribing to the bill events:** use `event_types: ["*"]` on
> `POST /v1/webhooks/subscriptions`. It works as documented as of 2026-12-07 — it did not
> before, so if you created a `["*"]` subscription while evaluating us and saw no events,
> that was us, not you. It needs no change and will start receiving. `["*"]` is also the
> better choice than naming types: it covers events we add later, and our own documented
> list of valid names was missing `wallet.bill.completed` and `wallet.bill.failed`
> entirely.

> **Wallet scope:** your key is client-scoped, so every `wallet_id` you send on a bill
> payment must be one of your own wallets, and `GET /v1/bills/payments/{id}` returns only
> payments on your wallets. Another client's wallet is `403 WALLET_NOT_OWNED_BY_CLIENT`, an
> unknown one is `404 WALLET_NOT_FOUND`. This matches transfers and convert; bills was
> missing the check until 2026-12-07 and now behaves like the rest of the API.

> **One contract point worth reading before you build:** `amount` must be a **whole number
> of major units** — divisible by 100 for NGN. `100000` is fine; `100050` and `99` come back
> `400 FRACTIONAL_AMOUNT`. Every bills aggregator takes the amount in major units as an
> integer, so there is no faithful way for us to pass on ₦1000.50: we would debit the full
> amount and buy ₦1000. We refuse the request instead of silently short-delivering. (This is
> bills only. Payouts are transfers, not purchases, and take any kobo amount.)

> **On field names and shapes:** our spelling stands and does not change — one name per
> field, no aliases, unknown fields refused with a `400` that names them. The full mapping
> from your vocabulary to ours, the two fields that are now optional (`category`,
> `currency_code`), why `meter_type` is not accepted, how to collapse our two statuses into
> your one, and the error codes are all in one page:
> the bills request contract (iswallet's own `how-it-works/bills/03-field-reference.md`, not in this repository). Build against
> that rather than against examples.

**4. How long can a pending last before you fail it?**
**Thirty minutes.** That is now a hard bound on elapsed time, and it is the one to build
against.

There are two bounds and they answer different questions. Ten requery attempts at a
thirty-second poll — **about five minutes** — is what normally fires, and it means "we asked
ten times and never got an answer". The thirty-minute age cap is the backstop, and it is the
one we can promise: attempts only advance when our poller is running, so an outage or a
restart loop used to stretch the attempt bound indefinitely. It no longer matters how long we
were down for.

Either bound ends in a **refund and a `wallet.bill.failed` event**, never in a payment that
sits paid-and-undelivered waiting for a human — that was the bug under assumption #2, now
fixed. `failure_reason` tells you which bound fired.

One detail worth knowing because it affects what you can conclude from a late event: a
payment past the age cap is re-queried one last time before we give up, so if the aggregator
delivered it during an outage you get `wallet.bill.completed` with the token rather than a
refund, even well past the thirty minutes. We will not refund a payment the aggregator says
was fulfilled.

The number is configurable on our side; if thirty minutes is wrong for your flows, tell us
what you need and why, and we will take the aggregators' own settlement behaviour into
account rather than just raising it.

**5. Can a prepaid vend be reversed after a token is issued, and what do you send?**
**We send nothing, and — being straight with you — we would not know it had happened.** We
traced this properly rather than answering from the model:

- our poller only re-queries payments that are *not yet delivered*, so once we have settled
  one we never ask about it again;
- we have no bills webhook endpoint, so an aggregator cannot tell us either;
- and our nightly reconciliation compares the aggregator's **float balance** against our
  ledger, not payment by payment. A clawback would surface as a balance that does not match,
  with nothing to say whose vend it was.

So there is no `reversed` state *and* no channel to put one on. We have made the one case we
can already see loud rather than silent — a signal that contradicts a payment we have closed
now raises an alert naming the payment, the wallet and the amount — but that is an internal
alarm, not an event you can act on.

**Our decision, taken 7 December 2026: we are carrying this risk for now, knowingly.**
`reversed` will not exist at launch, and you should build on the two statuses you have. We
would rather tell you that plainly than ship a status value you must handle for a case that
may never occur — an empty terminal state is a liability for both of us.

To be explicit about what that means for you: if a disco ever claws back a vend we have
reported as `delivered`, you will receive **no event and no status change**. The payment stays
`delivered` in our records. Internally it would surface only as a float discrepancy with no
payment attached, which is to say we would know *something* had happened without knowing to
whom. We are not pretending that is adequate; we are saying it is the honest state of things
and we have chosen it deliberately while bills carries no live traffic.

**What would change our mind is your data, and the question still stands:** **have you seen a
disco reverse a vend after a token was issued, and roughly how often?** One confirmed
occurrence moves this to the top of the queue. The design is written and ready to build — a
third terminal state (not a flavour of `failed`: the customer *was* served and then un-served,
and the token they were shown is void), the reversal posted as its own ledger movement, a
`wallet.bill.reversed` event, and the ingestion channel that is the actual missing piece. We
have scoped it; we have not built it. Tell us you have seen one and we will.

**6. Do you return `outstanding_kobo` for postpaid meters?**
Not as a named field. What validation returns is aggregator-dependent; we will send the
exact shape with the catalogue snapshot rather than guess.

**7. Are Startimes and Showmax available, and with what `customer_field`?**
Catalogue-dependent — same answer as question 1, and in the snapshot.

**8. When can we expect this in the published API and sandbox?**
We will not give a date in the same breath as discovering the gap. We will come back with
one once we have decided the three items in §5.

**9. For a person's wallet, what does a tier upgrade need, and can Taskiem ask through the API?**
We will confirm the upgrade path in a follow-up. What we can confirm now is the limits
(question 10's table).

**10. Can a person hold a `client_end_user` wallet while also being director of a business wallet?**
**Yes.** Wallets are keyed on `(owner_ref, currency)`, and the person's own wallet and the
business's wallet are different owner refs with different owner types. Being named as the
director on a business wallet's KYC does not touch their own wallet.

**11. Does a person's wallet need anything beyond email and BVN?**
**Email is the only hard requirement** to create the wallet and issue a permanent account
number. BVN is required by us only for *business* owner types — but **send it anyway**:
it is needed for TIER_2, and one of our bank partners requires a BVN for a permanent
account even for an individual. Your plan to send email + BVN is right.

**12. Your `client_end_user` claims**

| Your claim | Verdict |
|---|---|
| Can pay bank payouts and bills like a business wallet | **Correct** |
| `TIER_1` on opening: ₦50,000 per payment and per day | **Correct** — 5,000,000 kobo both dimensions |
| `LIMIT_EXCEEDED` above that | Limits enforced ✓; the exact error code we will confirm |
| Deposits, payouts and bills to the same subscription, carrying `wallet_id` | **Correct** |
| Email and BVN enough to open it and issue its account number | **Correct** (email is the hard requirement; see 11) |

One correction to the wallet-creation body in your request: it omits `client_id`. Send it,
set to the `client_id` issued with your API key — or omit it, once the change making it
optional is deployed. Until then an omitted `client_id` is refused `403 SCOPE_INSUFFICIENT`.
Your other document from us covers this.

---

## 5. What we propose

Three gaps are ours, not yours, and we would rather close them than ask you to work around
them:

1. **Put the payment on the event**, token and units included. Your design is better than
   ours and the current event is close to useless on the path that matters.
2. **Fix the dead-letter refund** (assumption #2) and bound a pending payment by elapsed
   time as well as attempts, so a terminal state always means a refund and an event.
3. **Reversal — decided, not deferred.** We are launching without `reversed` and carrying
   the exposure (question 5). Your answer on whether you have actually seen a post-token
   reversal, and how often, is what would reopen it.

The naming differences (`biller_code` vs `biller_id`, `plans` vs `products`, `cable_tv` vs
`tv`, `amount` vs `amount_kobo`, two statuses vs one) are a straight choice between us
renaming and you adapting. We are open to either and have no pride in the current names —
but we would rather agree them once, in one pass, than discover them one at a time during
integration. **Tell us which you prefer and we will do the work.**

The two-status model is the one thing we would argue to keep, because it describes
something real that a single status cannot.

---

## 6. One thing to settle before any of this

**Neither bills aggregator is configured in the environment we can see.** `EBILLS_USERNAME`,
`EBILLS_PASSWORD` and the Flutterwave bills key are all unset, and the service logs
"eBills Africa disabled" at boot when they are.

Separately, bills draws on a **prefunded float held with the aggregator**. When it runs dry,
**every bill payment fails** while the rest of the platform looks perfectly healthy. Before
Taskiem sends real traffic we need to confirm that float is funded and monitored.

One correction to an earlier version of this note, which said that float was a separate pot
from the one behind payouts. On **Flutterwave it is the same pooled balance as payouts** —
there is no separate bills wallet. That cuts both ways and you should know which way: a surge
of payouts can starve bill payments, and the reverse, so the two products share a single
funding gauge. On **eBills** it genuinely is a separate float. We mention it because "bills
started failing and nothing else did" and "bills started failing because payouts drained the
pool" look identical from your side.

We are raising it unprompted because it is the kind of thing that looks like an integration
bug at 9pm and is actually an empty account.

---

*Prepared by iswallet Engineering in response to Taskiem's request of 4 December 2026.
Every behaviour above was verified against the code, not from memory. Where we were not
certain we have said so rather than guessed.*


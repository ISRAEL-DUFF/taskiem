# Airtime, data, electricity and TV: buying bills in Taskiem

Status: built on iswallet's real bills API (18 December 2026; iswallet's
answers of 5 December, [iswallet-answers-2026-12-05-bills.md](../integrations/iswallet-answers-2026-12-05-bills.md)),
waiting on iswallet's aggregator keys, its float and the open questions in
§10 before live traffic (the founder, 4 December 2026: "go, all four"). Phase 3 of
[Smartos](saved-smart-objects.md) (§9), and the first purchases Taskiem makes
that are not bank transfers.

## 1. Summary

A business, or a person on their own, buys airtime, data, electricity and TV
subscriptions from Taskiem, in words ("recharge N500 MTN airtime to @adeyemi",
"buy 1GB data for @adeyemi", "pay light bill for @shop 10k", "renew DStv
compact for @home") or from the Pay sheet. Each purchase is confirmed like a
payment (PIN, fingerprint or passkey; limits; the owner's OK over a limit),
paid from the business's iswallet wallet through iswallet's bills service, and
recorded in the money log. A prepaid electricity token is shown when it
arrives, and kept.

iswallet's bills service was not in its published API when this began (82
endpoints, 4 December 2026), so Taskiem first built against a stand-in of the
interface it asked for and sent that interface to iswallet's team. iswallet
answered with its real API on 5 December 2026: different paths, names and
shapes, which Taskiem adapts to (the founder's decisions, 18 December 2026).
**§4 is that real contract**, as the connector speaks it; the stand-in is
gone, and the test fake (§8) speaks iswallet's real shapes.

## 2. What is bought

| Kind | Who it is for | What is chosen | Customer checked | Answer |
| --- | --- | --- | --- | --- |
| Airtime | A phone number | Network (from the number, or said), amount | The number is a phone of that network (prefix; a guess, shown) | Done |
| Data | A phone number | Network, a plan (size, days) at its price | As airtime | Done |
| Electricity | A meter | Disco (Ikeja, Eko, Abuja…), prepaid or postpaid (the disco's plan), amount | The meter, on that side: the name and address on it | Prepaid: a token (20 digits); postpaid: done |
| TV | A smartcard or IUC | Provider (DStv, GOtv, Startimes, Showmax), a bouquet at its price | The smartcard: the name on it, its bouquet now | Done |

## 3. One purchase, from words to done

```mermaid
flowchart TD
  A[Words, or the Pay sheet] --> B[What, for whom: a Smarto's part, a number typed]
  B --> C[Biller and product: network or disco or provider; plan or bouquet]
  C --> D[Customer checked with iswallet: the name on the meter or card]
  D --> E[A card: what, who, the name found, the price and fee; Check and pay]
  E --> F[Confirmed: PIN, fingerprint or passkey]
  F --> G{Over a limit?}
  G -- yes --> H[The owner's OK] --> I
  G -- no --> I[Paid from the wallet: pay_bill, its key the purchase]
  I --> J{iswallet's answer}
  J -- done --> K[Done: a diary line; a token shown and kept]
  J -- failed --> L[Money back to the wallet; Try again]
  J -- pending --> M[Waits for the event, or asks again]
```

Nothing is bought on words alone: every purchase is a card first.

## 4. The contract: iswallet's bills API

iswallet's own style: the wallet pays; `Authorization: Bearer <key>`; writes
take `Idempotency-Key` (`tsk_` + 32 characters) and answer `X-Request-ID`;
errors are `{"error": {"code", "message", "request_id"}}`; amounts are
integer kobo. **iswallet's names stand** (one name per field, no aliases, an
unknown field refused with a 400 naming it): Taskiem adapts, in the connector
(`connectors/iswallet/bills.go`, `manifest.yaml`). Taskiem's provider-neutral
capabilities keep their own words, so the mapping is:

| Taskiem (capability) | iswallet |
| --- | --- |
| `biller_id` | `biller_code` |
| category `tv` | `cable_tv` (asked and read; `internet` and `betting` not offered) |
| `list_bill_products`, `products`, `code`, `amount_kobo` | `GET …/billers/{biller_code}/plans`, `plans`, `plan_code`, `amount` |
| `customer` | `customer_ref` |
| `amount_kobo` | `amount` (kobo, **whole naira**: divisible by 100, else `FRACTIONAL_AMOUNT`) |
| `product_code` (a plan, a bouquet, a meter's side) | `plan_code` |
| `meter_type` | not sent: a meter's prepaid or postpaid side is the disco's plan |
| one `status`: `settled`, `pending`, `failed` | two: `payment_status` (`pending`, `success`, `failed`) and `fulfillment_status` (`pending`, `delivered`, `failed`): `delivered` is settled; either `failed` is failed (iswallet refunds before it says so); anything else pending (HTTP 202) |
| `token` | `fulfillment_token` |
| `units` | none (optional everywhere; not shown) |
| `reason` | `failure_type` (in words when Taskiem knows it) or `failure_reason` |
| `payout_id` | `bill_payment_id` |
| events `bill_payment.completed`, `.failed` | `wallet.bill.completed`, `wallet.bill.failed` (no `reversed`) |
| `fee_kobo` | not a field yet (additive later): read from billers, plans, payments and events when present |

Never sent: `meter_type`, `reference` (the key is the header), `category`
and `currency_code` (iswallet derives them from the biller).

| Call | Does | Sent → answered (as read) |
| --- | --- | --- |
| `GET /v1/bills/billers?category=` | Billers of a category (`airtime`, `data`, `electricity`, `cable_tv`) | `billers: [{biller_code, name, category, requires_validation, customer_ref_label, …}]`; a biller marked inactive is left out. Taskiem derives `customer_field` from the category (phone, meter_number, smartcard_number) |
| `GET /v1/bills/billers/{biller_code}/plans` | A biller's plans: data plans, bouquets, a disco's prepaid and postpaid sides | `plans: [{plan_code, name, amount?, validity_days?}]`; a plan with no amount is bought at any amount |
| `POST /v1/bills/validate` | Checks a customer | `{biller_code, customer_ref, plan_code?}` → one `customer` object whose fields depend on the aggregator (name, address, current plan, read under the names they may come by). An unknown customer is a **400 with a message, no typed code**: read as `valid` false when the message is about the customer (customer, meter, smartcard, phone, not found…) and names no plan, biller code or field (an old plan or a field refused is Taskiem's mistake: an error, never "we couldn't find that number"). `PLAN_REQUIRED` (several plans, none said; the codes in its message) and `BILLER_INACTIVE` fail with their code. A biller whose listing says `requires_validation: false` is not asked |
| `POST /v1/bills/payments` | Pays from a wallet (Idempotency-Key) | `{wallet_id, biller_code, customer_ref, amount, plan_code?}` → the payment: `{bill_payment_id, wallet_id, biller_code, plan_code, amount, payment_status, fulfillment_status, fulfillment_token?, failure_type?, failure_reason?}`; 202 while delivery is pending, 200 when terminal |
| `GET /v1/bills/payments/{bill_payment_id}` | A payment now (only the client's wallets) | as above |
| `GET /v1/requests/{key}` | What became of a key (crash recovery, `kind: bill_payment`) | `resource_id`, the payment to fetch; 404: nothing posted, safe to resend |
| Event `wallet.bill.completed` | Delivered | today four fields: `{bill_payment_id, wallet_id, biller_code, amount}` (no token: the wait looks the payment up for it); once iswallet puts the payment on the event, its token is read from it (as `data` or `data.payment`) and nothing is fetched |
| Event `wallet.bill.failed` | Not delivered, refunded first | `{bill_payment_id, wallet_id, failure_type, reason}` |

Refusals of a payment after which nothing moved answer `failed` with why, in
words: an unknown customer (the 400), `BILLER_INACTIVE` ("unavailable right
now": final, never retried), `PLAN_REQUIRED`, `FRACTIONAL_AMOUNT` (never sent:
refused before), `INSUFFICIENT_FUNDS` (the fee may make the debit exceed the
amount), a limit (`LIMIT_EXCEEDED` is not confirmed: any 4xx whose code names a
limit, or whose message says a wallet's, a day's or a transaction's limit,
never a field's length or a rate), `WALLET_NOT_OWNED_BY_CLIENT` (403) and
`WALLET_NOT_FOUND` (404). The same key with another body
(`IDEMPOTENCY_KEY_REUSED`, or `DUPLICATE_REFERENCE`) parks the step for a
person.

**Fees.** iswallet adds no margin. Airtime and data are face value.
Electricity, cable TV (and internet) carry the aggregator's flat fee,
debited on top of the amount; its amount is not published yet. So Taskiem
says "plus the provider's fee" before an electricity or TV purchase is
confirmed (its amount once a biller, plan or payment carries `fee_kobo`),
records the fee from the payment when given, and refuses for the balance
only when clearly short (the amount and a fee known).

**Pending.** iswallet bounds a pending payment at 30 minutes (refund and
`wallet.bill.failed`; a delivery found on the last look is completed even
later). Taskiem's wait stays 72 hours with a look up at its end: an earlier
look up within the same wait would end the race on a still-pending answer,
which the engine's waits cannot do cheaply yet.

When an answer cannot be read (a biller with no `biller_code` or name, a
plan with no `plan_code` or name), those are left out and the connector logs,
once per call, how many and the field names the first came with, never its
values. A list left empty says so: "Airtime isn't available just now. Try
again later." (data, electricity and TV in their own words), with no picker
and the buy button off, in the app and on the web. A biller iswallet
withdrew leaves its list too.

## 5. In Taskiem

- **Capabilities** (connector/v1 rule 16): `list_billers`, `list_bill_products`,
  `validate_bill_customer` (read), `pay_bill` (reconcilable write),
  `get_bill_payment` (read), and the events `bill_payment.completed` and
  `bill_payment.failed` (`.reversed` stays in the capability for rails that
  have it; iswallet does not); iswallet's manifest maps them to §4.
  `buy_airtime` (phase 3a's check) is `pay_bill` for the airtime and data
  categories. A bill's `await_settlement` looks the payment up as soon as
  its completed event comes without a token (`engine/expansion`).
- **A purchase is a payment of kind `bill`**, so it is prepared, carded,
  confirmed, limited, approved, paid by a managed workflow
  (`validate_bill_customer`, approval when over a limit, `pay_bill` with seed
  `payment:<id>`, await the outcome, `payments@1 finish`), recorded in the money
  log and in the chat's diary as any payment. Its bill fields (category, biller,
  product, the customer number sealed and shown masked, meter type, the name
  found, the token sealed) are kept beside it.
- **Saved things**: an account with a provider (`provider_account`: type
  `phone`, `electricity`, `tv`) is what a bill is paid for, and a Smarto gives
  the part a bill points to (§6.2: an MTN recharge his MTN number, a light bill
  his electricity account).
- **What for**: airtime and data are `airtime`, electricity `utilities`, TV
  `subscriptions`, in the money log's spending.

## 6. Safety

The same as payments: a card before anything is bought; PIN, fingerprint or
passkey; per-role limits and the owner's OK over them; staff buy only for the
business; a person's own purchases are their own. A network guessed from a
prefix is shown, never bought on alone. A meter's or card's name is shown
large, as a bank's name is. A token is sealed, shown to who bought it, and in
the receipt.

## 7. Words

"recharge N500 MTN airtime to @adeyemi", "recharge @adeyemi N500 MTN airtime",
"buy 1GB data for @adeyemi", "send 1k airtime to 0803…", "pay light bill for
@shop 10k", "buy 5k electricity for meter 45012345678", "renew DStv compact for @home", "pay GOtv
for 7027…". Missing pieces are asked (which plan, which bouquet, how much).

## 8. The fake iswallet

A Go fake that speaks iswallet's real bills API (§4):
`connectors/iswallet/iswallettest`, served by `go run ./tools/fakeiswallet`
for the web's end-to-end server and for trying bills by hand. Billers by
`biller_code` (MTN, Airtel, Glo, 9mobile airtime; their data plans; Ikeja
and Eko Electric, each a prepaid and a postpaid plan, ₦100 fee; DStv and
GOtv as `cable_tv`, with bouquets, ₦100 fee), unknown fields refused,
`PLAN_REQUIRED`, the unknown customer's 400, a meter checked on the wrong
side not found, whole naira only, a wallet balance (amount and fee taken),
and switches for every outcome: a biller withdrawn (`BILLER_INACTIVE`, out of
the list), a refusal by code (a limit, a wallet not the client's), pending
(202) then delivered (a prepaid plan's token) or failed (refunded, then the
event) by a signed `wallet.bill.*` event of four fields, or with the payment
on it (`PaymentOnEvent`, `-payment-on-event`), the fee published as
`fee_kobo` (`PublishFees`, `-fees`). Its operator routes are `/_fake/…`
(complete, fail, down, refuse, pending, balance, payments). Used by the
connector's and server's tests and the web's end-to-end tests.

## 9. Phases

1. The interface, the stand-in, the connector's calls and capabilities.
2. Purchases on the payments pipeline; words in the chat; the money log.
3. The card and the Pay sheet in the app and on the web; the token.
4. The request to iswallet.

### Built: phases 1 and 2

Built on the stand-in; on 18 December 2026 the connector, the fake, the
server and the screens moved to iswallet's real API (§4, and "As built" in
§10). What follows is as it was then, except where §10 says otherwise.

- **The stand-in** (now the fake, §8) is `connectors/iswallet/iswallettest` (and `go run
  ./tools/fakeiswallet -addr 127.0.0.1:12830`, with `/_fake/complete`,
  `fail`, `down`, `refuse`, `pending` and `balance` to drive it by hand).
  The web's end-to-end server does not start it yet: point
  `TASKIEM_ISWALLET_TEST_URL` at it to buy against it.
- **The connector**: iswallet 1.6.0's `list_billers`, `list_bill_products`,
  `validate_bill`, `pay_bill` and `get_bill_payment`, and the
  `bill_payment_event` trigger ([iswallet.md](../integrations/iswallet.md#bills-airtime-data-electricity-and-tv)).
  `pay_bill` answers as a payout; a bill settles by the `bill_payment.*`
  events and `get_bill_payment` (`capability.SettleOf`).
- **Purchases**: `payments.kind` is `bill`, the biller standing where a bank
  does (`bank_name`, `bank_code`), the number sealed as the account with its
  last four digits, the name found as the account's name; `payment_bills`
  keeps the category, the product, the meter type, a network guessed, the
  meter's address and the token (both sealed) and the units. The managed
  workflow is `templates/library/buy-bill.json` (`bill_settings`), under the
  `taskiem_payments` policy. API: `GET /v1/bills/billers?category=`,
  `GET /v1/bills/billers/{id}/products`, `POST /v1/bills/validate`,
  `POST /v1/bills/purchases`; confirmed, cancelled and tried again as any
  payment (`/v1/payments/{id}/…`), its `bill` on the payment, the token on
  the payment read alone once paid.
- **Prefixes** (8 December 2026): each airtime and data biller Taskiem's
  `GET /v1/bills/billers` answers carries `prefixes`, its network's phone
  prefixes (`["0703", "0803", "07025", …]`), filled by Taskiem from its own
  table (`engine/saved`, `NetworkPrefixes`, by the biller's `short_name` or
  name: MTN, Airtel, Glo, 9mobile), never iswallet's. The app and the web
  pick a number's network by them as it is typed. Electricity and TV
  billers have none (the field is left out).
- **Words**: `api/airtime_chat.go` (airtime, data) and `api/bills_chat.go`
  (electricity, TV).

### Built: phase 3 in the app

- **The card** (`mobile/lib/chat/pay_diary.dart`, `PayReadyCard`): a
  purchase's card says what is bought ("₦500 MTN airtime", "1GB data, 7
  days", "₦10,000 Ikeja Electric prepaid", "DStv Compact"), for whom (the
  name found large in the accent, the number masked, a meter's address) and
  the fee; no Smarto's Change. Once paid, a prepaid token in groups of four
  with Copy, and its units (`BillToken`, `mobile/lib/chat/bills.dart`).
- **Confirm** (`PaymentSheet`): "You are buying", the amount, what, the
  name found; nothing to tell or save after paying; once paid the token
  first. A purchase on its way is asked after until it ends.
- **Airtime, data and bills** (the Wallet card's Bills, You's wallet's
  Bills, and a row after the pay forms in the Taskiem chat's Pay menu;
  since 8 December 2026 no longer on Send's page): the four kinds, then the
  biller, the plan or bouquet, prepaid or postpaid, the number (typed, or
  Saved: a phone, a meter, a TV account), the amount where it is not fixed;
  a meter or smartcard is checked (`POST /v1/bills/validate`) and its name
  shown before Continue. `no_provider` says "Bills aren't set up for this
  business yet"; `which_biller` and `which_product` are asked with their
  options and bought again. A kind whose list comes back empty says so
  ("Airtime isn't available just now. Try again later."), with no picker
  and Continue off.

### As built: the familiar flows (web)

The founder (8 December 2026): "bills payment doesn't have the same flow
as other banking or fintech applications." So each kind on the web's
"Airtime, data and bills" (`web/src/pages/BillBuy.tsx`; opened from
Payments' Pay sheet, the Wallet and You's wallet, as before) follows the
flow people know from Nigerian bank and fintech apps. The calls, the
request bodies (`billBody`), confirming and step-up, the refusals
(`no_provider`, `which_biller`, `which_product`, a list that comes back
empty) and You's `/v1/me/` addresses are unchanged; the button is now
"Continue · ₦…".

- **Network marks** (`NetworkMark.tsx`): a round mark with the network's
  short name, in its own colour (MTN `#FFCC00` with dark words, Airtel
  `#E40000`, Glo `#50B651` with dark words, 9mobile `#006B3F`), the colours
  only as `--net-*` variables in `styles.css`, the one place brand colours
  are allowed, as the charts' are. It shows `/networks/<mtn|airtel|glo|9mobile>.png`
  from `web/public/networks/` when that file is there and draws the mark
  when it is not (an `onError` fallback, remembered for the visit). It is
  never an imitation of a network's logo.
- **Airtime**: the phone number first, with "My number" (the account's
  own phone, when it has one) and the saved phones. Its first four digits
  pick the network by the billers' `prefixes` (the longest that fits),
  shown pressed with "From the number" under the marks. A tap on another
  network replaces it until the number's start shows another network.
  Without `prefixes` nothing is guessed: the person taps the network, or
  leaves it to the server as before. Then the quick amounts as pills
  (₦100, ₦200, ₦500, ₦1,000, ₦2,000, ₦5,000, only those within the
  network's range) under the amount box.
- **Data**: the same number and network, then the network's plans in tabs
  by `validity_days`: Daily (1 day or less), Weekly (2 to 7), Monthly (8 to
  31), Other (longer, or not said). Each plan is a card with its size, how
  long it lasts and its price; empty tabs are left out.
- **Electricity**: the company, prepaid or postpaid, the meter number
  (typed or Saved), checked as before with the name and address shown
  (and prepaid or postpaid taken from the meter), then quick amounts
  (₦1,000, ₦2,000, ₦5,000, ₦10,000, ₦20,000 within range) under the box.
- **TV**: the provider, the smartcard (typed or Saved), checked with the
  name and the bouquet it is on now, then "Renew <bouquet> · ₦…" first
  when that bouquet is one of the provider's (by its code or name), and
  "Or another bouquet" with the rest.
- **Saved**: a saved phone, meter or TV account fills the number, and the
  provider it names (a saved account's `provider`, as "Ikeja Electric" or
  "DSTV") picks the network, company or TV provider; a phone with no
  provider named takes its network from its digits. The purchase is still
  sent for the saved thing (`payee: "@name"`), so it stays linked to it; a
  saved meter or smartcard is checked by its number before Continue.
- **Words and sums** live in `web/src/lib/billbuy.ts` (`billerForNumber`,
  `networkKey`, `groupPlans`, `planDays`, `quickAmounts`,
  `currentProductOf`, `savedNumber`, `billerNamed`), unit-tested in
  `billbuy.test.ts`; `web/e2e/bills-buy.spec.ts` buys airtime (0803 picks
  MTN, Airtel chosen instead and sent, a quick amount), data (a saved phone
  fills the number and network, a monthly plan), electricity and TV (Renew
  the current bouquet) against the stand-in, with axe in both themes at
  360 px.

### As built: the familiar flows (app)

The same founder's ask, in the phone app (8 December 2026):
`mobile/lib/chat/bills.dart`, `BuyBillPage`, one page per kind, opened as
before (the Wallet card's Bills, You's wallet's Bills, the Taskiem chat's
Pay menu row, `buyBills`). The server calls, the bodies, `RequestKey` on
You, Confirm and the PIN (`PaymentSheet`), `BillFor`, `BillToken`, the
refusals and the words for a kind not set up or not available are
unchanged. One Continue fixed at the bottom; a problem said in words
under its field.

- **Network marks** (`NetworkMark`, `mobile/lib/kit/network_mark.dart`):
  a round mark with the network's short name under it, the one chosen
  ringed in the accent; its colours are the theme's `net*` tokens, made
  from the web's `--net-*` (one source for both). It shows
  `assets/networks/<mtn|airtel|glo|9mobile>.png` when the app holds that
  file (read from the asset list; none yet, none declared) and otherwise
  draws the mark, with the name's initial where the name does not fit.
  TV providers are drawn in the same marks, soft grey with their names:
  their colours are not in the theme, as on the web.
- **Airtime**: the phone number first, with Saved (`pickSavedPhone`) and
  My number (the signed-in person's phone, `me.user.phone`, in its 0803
  form). The number picks its network by the billers' `prefixes` (the
  longest that fits) as it is typed, with "From the number" under the
  marks; a network tapped stays until the number shows another. Then the
  quick amounts as pills (₦100, ₦200, ₦500, ₦1,000, ₦2,000, ₦5,000, those
  within the network's range; with no network yet, within all of them)
  over the amount box.
- **Data**: the same number and network, then chips Daily, Weekly,
  Monthly, Other (by `validity_days`, as the web; empty ones left out) and
  the group's plans as rows: the size ("2GB data"), how long ("30 days"),
  the price, a tick on the one chosen.
- **Electricity**: the company (a picker of names), Prepaid or Postpaid
  (the biller's types), the meter number with Saved, checked as before
  with the name and address; then ₦1,000, ₦2,000, ₦5,000, ₦10,000,
  ₦20,000 within the range, and the box. The type is the biller's to say
  (checked without one) until one is tapped, so a saved meter fills the
  company (its `provider`), the number and the type.
- **TV**: the provider's marks, the smartcard with Saved, checked with the
  name and "On <bouquet> now"; then "Renew <bouquet>" with its price first
  when the bouquet it is on is the provider's (by code or name), and
  "Other bouquets".
- **Tests**: `mobile/test/bills_test.dart` (0803 picks MTN, Airtel tapped
  is sent, a saved phone and My number fill the number and network, a
  quick amount sent, pills outside the range left out, large text; data
  grouped and a monthly plan bought; a saved meter filling all three; TV's
  Renew sending the current bouquet), with pictures `bills-airtime`,
  `bills-data`, `bills-electricity` and `bills-tv`, light and dark.

## Settled with the founder (5 December 2026)

- **Staff buy within their limits only.** A purchase for a number, meter or
  smartcard the business never bought for needs no owner's OK (a first
  payment to a new bank account still does): airtime and bills go to a phone
  or a meter, not to someone's bank account.
- **"Token"** is the prepaid electricity number's name on every screen, as
  people and discos say it. The web's plain-words list allows it for
  electricity only.
- **The token is on the receipt** (the PDF and its link), since light is often
  bought for someone else; the receipt link says that anyone holding it can
  load the token on that meter.

## 10. The request to iswallet, and its answer

Taskiem sent iswallet its interface, every call, field, refusal and event,
on 4 December 2026. iswallet answered on 5 December (revised 18 December):
[iswallet-answers-2026-12-05-bills.md](../integrations/iswallet-answers-2026-12-05-bills.md).
All five calls differed; Taskiem adapts to iswallet's names (§4).

### As built: on iswallet's real API (18 December 2026)

- **Connector** (`connectors/iswallet`, manifest 1.7.0): the calls of §4;
  `list_bill_plans` in place of products; the two statuses read as one;
  refusals as above; `bill_payment_event` subscribes `wallet.bill.completed`
  and `wallet.bill.failed`, correlated on `bill_payment_id`; the platform's
  one subscription asks for every event (`event_types: ["*"]`, as iswallet
  advises; an event no trigger sends is acknowledged as ignored). A
  connection's own subscriptions stay one per trigger with its exact names.
  Capability fixtures cover each call, `PLAN_REQUIRED`, the unknown
  customer's 400, `BILLER_INACTIVE`, `FRACTIONAL_AMOUNT`, a limit, 202
  pending, the four-field completed event, the event with the payment on
  it, and the failed event.
- **The wait**: after a bill's completed event without a token, the
  payment is looked up (`get_bill_payment`) for its `fulfillment_token`; an
  event that carries one is not followed by a look up.
- **Server** (`api/bills_buy.go`): billers need no least, most or fixed
  price to be offered; what the number is comes from the category, labelled
  as the biller calls it (`customer_ref_label`); data and TV by plan;
  airtime and electricity by amount from ₦100 (Taskiem's least; no most
  unless iswallet gives one), whole naira (`whole_naira`, before anything is
  sent). A meter's side is its disco's plan: the one chosen, the only one
  unless it plainly says the other side, or the side said (by the words
  prepaid or postpaid in a plan's name or code); otherwise asked
  (`which_product`, "Is it a prepaid or postpaid … meter?", the plans to
  pick from, on the web and in the app when the meter is checked too),
  never tried one side then the other. A company whose only plan is the
  other side than the one said refuses it (`meter_side`). A smartcard or
  phone checked where iswallet wants a plan is asked with one of the
  biller's. An unknown customer reads "We couldn't find that … with …"; a
  withdrawn biller is `biller_inactive`. `fee_on_top` and `fee_quote_kobo`
  say the provider's fee; the chat says "Plus the provider's fee". The
  buy-bill workflow is shape 2 (no `meter_type`; `requires_validation` kept
  on the purchase so a biller that checks no customer is not asked; a
  biller code up to 60): businesses' managed runs are made again on their
  next purchase.
- **Storage**: migration `01523_bills_iswallet_api` (numbered 01509 until it was found to share that number with the busy day's) widens
  `payments.bank_code` and `payment_bills.biller_id` to 60 and adds
  `payment_bills.requires_validation`. Tokens and customer numbers stay
  sealed.
- **Web and app**: the meter's side before it is checked, the number's
  label as the biller says it, whole naira, the provider's fee on Confirm,
  no units with the token.

### Still open with iswallet

- The exact limit code (`LIMIT_EXCEEDED` assumed; matched leniently).
- The validate answer's `customer` fields per aggregator (name, address,
  current plan, a postpaid meter's debt) and the catalogue's per-field list
  for billers and plans (`amount` on a plan read as kobo; `short_name`,
  `fee_kobo`, an inactive flag read when present).
- The fee's shape and amount (`fee_kobo` assumed, on billers, plans,
  payments and events).
- The event with the payment on it (proposed): read as `data` or
  `data.payment`.
- Whether `POST /v1/bills/validate` answers for a biller with
  `requires_validation: false`, and whether airtime and data billers say
  false (Taskiem does not ask them then).
- iswallet's dead-letter refund fix (assumption #2) before "failed means
  refunded" is relied on; the aggregator keys and the float.

---

Taskiem's original request, as sent, follows.

A page for iswallet's team: every call, field, refusal and event of the
interface Taskiem first built on (replaced in §4 by iswallet's own), why
Taskiem needs each, what it assumes, and the cases its tests run, so iswallet
can confirm or correct each before Taskiem goes live on their bills service.

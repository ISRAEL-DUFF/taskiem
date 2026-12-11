# Airtime, data, electricity and TV: buying bills in Taskiem

Status: building (the founder, 4 December 2026: "go, all four"). Phase 3 of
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

iswallet's bills service is not in its published API yet (82 endpoints, live
and test, 4 December 2026). So Taskiem builds the whole feature against **the
interface in §4**, served in tests by a stand-in iswallet (§8), and then sends
that interface to iswallet's team as a request ([§10](#10-the-request-to-iswallet)):
what we built on, field by field, so their implementation matches it.

## 2. What is bought

| Kind | Who it is for | What is chosen | Customer checked | Answer |
| --- | --- | --- | --- | --- |
| Airtime | A phone number | Network (from the number, or said), amount | The number is a phone of that network (prefix; a guess, shown) | Done |
| Data | A phone number | Network, a plan (size, days) at its price | As airtime | Done |
| Electricity | A meter | Disco (Ikeja, Eko, Abuja…), prepaid or postpaid, amount | The meter: the name and address on it | Prepaid: a token (20 digits) and units; postpaid: done |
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

## 4. The interface we build on (iswallet bills)

In iswallet's own style: the wallet pays; `Authorization: Bearer <key>`;
writes take `Idempotency-Key` (`tsk_` + 32 characters) and answer
`X-Request-ID`; errors are `{"error": {"code", "message", "request_id"}}`;
amounts are integer kobo. Paths and fields below are what Taskiem's connector
sends and reads.

| Call | Does | Answer |
| --- | --- | --- |
| `GET /v1/bills/billers?category=` | Billers of a category (`airtime`, `data`, `electricity`, `tv`) | `billers: [{id, name, short_name, category, customer_field (phone, meter_number, smartcard_number), meter_types?, min_amount_kobo, max_amount_kobo, fixed_price}]` |
| `GET /v1/bills/billers/{id}/products` | A biller's products: data plans, bouquets | `products: [{code, name, amount_kobo, validity_days?}]` |
| `POST /v1/bills/validate` | Checks a customer before paying | `{biller_id, customer, meter_type?, product_code?}` → `{valid, customer_name?, address?, current_product?, min_amount_kobo?, outstanding_kobo?}` |
| `POST /v1/bills/payments` | Pays a bill from a wallet (Idempotency-Key) | `{wallet_id, biller_id, customer, amount_kobo, product_code?, meter_type?, reference}` → `{id, reference, status (pending, successful, failed), fee_kobo, token?, units?, failure_code?}` |
| `GET /v1/bills/payments/{id}` | A payment's state now | as above, plus `reversed` |
| `GET /v1/requests/{key}` | What became of a key (as for every write) | the payment, if iswallet has it |
| Event `bill_payment.completed`, `.failed`, `.reversed` | The outcome, signed as iswallet's events are | `{id, reference, wallet_id, status, token?, units?, failure_code?, amount_kobo, fee_kobo}` |

Refusals Taskiem tells apart: `INVALID_CUSTOMER`, `BILLER_UNAVAILABLE`,
`PRODUCT_UNAVAILABLE`, `AMOUNT_OUT_OF_RANGE`, `INSUFFICIENT_FUNDS`,
`LIMIT_EXCEEDED`, `DUPLICATE_REFERENCE` (the same key with another body).

When iswallet's answer cannot be read (a biller with no `id` or `name`, a
product with no `code` or `name`, as it would be if iswallet names its fields
otherwise), those are left out and the connector logs, once per call, how
many and the field names the first came with, never its values. A biller
with neither a minimum nor a maximum that is not fixed-price is left out by
the server too. A list left empty this way says so: "Airtime isn't available
just now. Try again later." (data, electricity and TV in their own words),
with no picker and the buy button off, in the app and on the web.

What Taskiem relies on (and asks iswallet to confirm): one payment per
`Idempotency-Key` for at least 24 hours, and `GET /v1/requests/{key}` after;
a `pending` always ends in an event; a failed payment's money is back in the
wallet when `failed` is sent; a token arrives on the payment and its event,
never only by SMS.

## 5. In Taskiem

- **Capabilities** (connector/v1 rule 16): `list_billers`, `list_bill_products`,
  `validate_bill_customer` (read), `pay_bill` (reconcilable write),
  `get_bill_payment` (read), and the event `bill_payment`; iswallet's manifest
  maps them to §4. `buy_airtime` (phase 3a's check) is `pay_bill` for the
  airtime and data categories.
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

"recharge N500 MTN airtime to @adeyemi", "buy 1GB data for @adeyemi",
"send 1k airtime to 0803…", "pay light bill for @shop 10k", "buy 5k
electricity for meter 45012345678", "renew DStv compact for @home", "pay GOtv
for 7027…". Missing pieces are asked (which plan, which bouquet, how much).

## 8. The stand-in iswallet

A Go stand-in serving §4 exactly, with billers (MTN, Airtel, Glo, 9mobile;
data plans; Ikeja and Eko Electric prepaid and postpaid; DStv, GOtv), a wallet
balance, and switches for every outcome: an unknown meter, a biller down,
not enough money, pending then done or failed by event, reversed, a token.
Used by the server's tests, the web's end-to-end tests and the app's tests
against the server.

## 9. Phases

1. The interface, the stand-in, the connector's calls and capabilities.
2. Purchases on the payments pipeline; words in the chat; the money log.
3. The card and the Pay sheet in the app and on the web; the token.
4. The request to iswallet.

### Built: phases 1 and 2

- **The stand-in** is `connectors/iswallet/iswallettest` (and `go run
  ./tools/fakeiswallet -addr 127.0.0.1:12830`, with `/_standin/complete`,
  `fail`, `reverse`, `down`, `pending` and `balance` to drive it by hand).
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

## 10. The request to iswallet

A page for iswallet's team: every call, field, refusal and event of §4, why
Taskiem needs each, what it assumes, and the cases its tests run, so iswallet
can confirm or correct each before Taskiem goes live on their bills service.

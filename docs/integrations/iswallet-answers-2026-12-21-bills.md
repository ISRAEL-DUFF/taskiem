# Bills: what Taskiem needs to change — iswallet, 21 December 2026

**From:** iswallet Engineering · **Date:** 2026-12-21
**Re:** bill payments returning no billers (reported by Taskiem)

Kept verbatim, as received.

---

# Bills: what Taskiem needs to change (21 December 2026)

Hi Taskiem team,

Thank you for reporting that bill payments were returning no billers. It was our fault, and
it's fixed. Details are below, followed by the changes we need on your side so that
electricity and internet payments work end to end. Please work through section 2 before
you retry.

---

## 1. What was wrong on our side (fixed)

1. **Empty biller lists.** Our catalogue had filed every biller under `airtime`. So
   `?category=electricity`, `?category=internet` and `?category=cable_tv` returned
   `{"billers": []}` even though the billers existed. The catalogue now rebuilds itself
   with the correct categories every time we deploy.
2. **Payments could not have succeeded.** We were sending payments to the wrong
   Flutterwave route, so any payment you made would have failed and been refunded. That is
   fixed too.
3. **Wrong category names used to return an empty list.** They now return an error that
   tells you what's wrong (see 2.1).

No customer money was lost. Every failed attempt was refunded to the wallet before the
failure was reported.

---

## 2. What you need to change

### 2.1 Use our category names exactly

The valid values are:

```
airtime   data   electricity   cable_tv   internet   betting
```

- TV is **`cable_tv`**, not `tv`.
- Values are lower-case.
- An unknown value now returns **`400 UNKNOWN_CATEGORY`**, and the message lists the valid
  ones. It no longer returns an empty list. If you were treating an empty list as "no
  billers", you can now tell a typo apart from a real gap.
- `GET /v1/bills/categories` returns this list if you'd rather not hard-code it.

### 2.2 Read the biller and plan listings with these field names

The biller and plan listings use **capitalised field names**. They are different from the
snake_case fields on payments, so please map them as follows:

`GET /v1/bills/billers?category=electricity` → `{"billers": [ … ]}`

| Field in the listing | Meaning | Send it back as |
|---|---|---|
| `Code` | biller identifier, e.g. `BIL113` | `biller_code` |
| `Name` | display name | — |
| `Category` | e.g. `electricity` | (optional) `category` |
| `CustomerRefLabel` | what to ask the customer for, e.g. "Meter number" | — |
| `RequiresValidation` | `true` means call validate before you pay | — |

`GET /v1/bills/billers/{biller_code}/plans` → `{"plans": [ … ]}`

| Field in the listing | Meaning | Send it back as |
|---|---|---|
| `PlanCode` | product identifier, e.g. `UB159` | `plan_code` |
| `Name` | product name, e.g. "IKEDC PREPAID", "IKEDC POSTPAID" | — |
| `Amount` | fixed price in kobo, or `null` when the customer chooses the amount | `amount` |

The listings contain other fields too. Please ignore them, because they are internal and
may change.

### 2.3 Always send `plan_code` for electricity (and for any biller with more than one plan)

Most electricity companies (discos) have **two products under one biller**, prepaid and
postpaid. For example, Ikeja Electric (`BIL113`) has `UB159` "IKEDC PREPAID" and `UB160`
"IKEDC POSTPAID".

- Call `GET /v1/bills/billers/{biller_code}/plans` and let the customer pick prepaid or
  postpaid.
- Send that `plan_code` on **both** `POST /v1/bills/validate` and `POST /v1/bills/payments`.
- If you leave it out on a biller with more than one plan, we return **`400
  PLAN_REQUIRED`**, and the message lists the valid codes. We won't guess, because a
  prepaid meter validated against a postpaid account is a wrong answer.
- If a biller has exactly one plan, you can omit `plan_code` and we fill it in.
- Internet billers also list their bundles as plans. Pick one and send its `plan_code`.

### 2.4 Request bodies use our field names only

Both bodies reject unknown fields with a `400` that names the field. In particular:
`biller_id`, `customer`, `amount_kobo`, `product_code` and `meter_type` are **not
accepted**.

**Validate** — `POST /v1/bills/validate`

```json
{
  "biller_code": "BIL113",
  "plan_code": "UB159",
  "customer_ref": "45012345678"
}
```

Response: `{"customer": {"name": "…"}}`. An invalid meter or account returns a `400` with a
message, not `200` with `valid: false`.

**Pay** — `POST /v1/bills/payments`, with an `Idempotency-Key` header (required, one unique
value per purchase)

```json
{
  "wallet_id": "<the customer's wallet>",
  "biller_code": "BIL113",
  "plan_code": "UB159",
  "customer_ref": "45012345678",
  "amount": 500000
}
```

- `amount` is in **kobo** and must be a **whole naira amount**, i.e. divisible by 100.
  `500000` (₦5,000) is fine. `500050` returns `400 FRACTIONAL_AMOUNT`.
- For a plan with a fixed `Amount`, send exactly that amount.
- `category` and `currency_code` are optional. We derive them, and if you send them we
  check them against what we derived.
- Make the `Idempotency-Key` unique per purchase, for example your own order id. Retrying
  with the same key returns the original payment and does not charge twice. If you lose
  the response, `GET /v1/requests/{idempotency_key}` tells you whether the payment exists.

### 2.5 Read two statuses, not one

The payment (and the `wallet.bill.*` event) carries:

- `payment_status`: `pending` | `success` | `failed`
- `fulfillment_status`: `pending` | `delivered` | `failed`

| `payment_status` | `fulfillment_status` | Treat as |
|---|---|---|
| `success` | `delivered` | **Successful** |
| `success` / `pending` | `pending` | **Pending**. Wait for the event or poll `GET /v1/bills/payments/{id}` |
| `success` | `failed` | **Failed**. The money has already been refunded to the wallet |
| `failed` | anything | **Failed**. The money has already been refunded to the wallet |

On failure, branch on `failure_type`. Show `failure_reason` to support staff only.

HTTP status: **200** when the payment is already final, **202** when it is still pending.

### 2.6 Events

- Names: **`wallet.bill.completed`** and **`wallet.bill.failed`**. There is no
  `.reversed`.
- `data` is the full payment object (the same as `GET /v1/bills/payments/{id}`), matched
  on `data.id`.
- Subscribe with `event_types: ["*"]` to receive them.

### 2.7 Errors you should handle

All are `400` and **none of them debits the wallet**, unless the table says otherwise.

| Code | What to do |
|---|---|
| `UNKNOWN_CATEGORY` | Fix the category value (see 2.1) |
| `PLAN_REQUIRED` | Ask the customer to pick a plan (prepaid or postpaid) and resend |
| `UNKNOWN_PLAN` | The `plan_code` isn't one of this biller's. Re-read its plans |
| `UNKNOWN_BILLER` | Re-read the biller list |
| `BILLER_INACTIVE` | Temporarily unavailable. **Don't retry.** Offer another biller |
| `FRACTIONAL_AMOUNT` | Send a whole naira amount |
| `INSUFFICIENT_FUNDS` | The wallet can't cover it |
| `CATEGORY_MISMATCH` / `CURRENCY_MISMATCH` | Drop the optional field or fix it |
| `WALLET_NOT_OWNED_BY_CLIENT` (403) / `WALLET_NOT_FOUND` (404) | The `wallet_id` isn't one of yours |

Errors that carry a code look like this:
`{"error": {"code": "...", "message": "...", "request_id": "...", "doc_url": "..."}}`

---

## 3. Two things still open on our side

1. **Prepaid electricity token.** The payment does not include `fulfillment_token` yet. We
   will add it after we confirm where Flutterwave puts it in a live response. Until we
   tell you it's there, please don't promise customers an on-screen token.
2. **Provider fee.** No fee is charged today: the wallet is debited exactly `amount`.
   Flutterwave charges a flat fee per transaction on electricity, internet and cable TV, and
   when we start passing it through it will be debited from the purchasing wallet on top of
   `amount`. We will tell you the amount and the field name before that goes live.

---

## 4. Quick test once you've made the changes

1. `GET /v1/bills/billers?category=electricity` should return about 9 billers.
2. `GET /v1/bills/billers?category=internet` should return about 6 billers.
3. `GET /v1/bills/billers/BIL113/plans` should show IKEDC PREPAID and IKEDC POSTPAID.
4. `POST /v1/bills/validate` with a real meter number and a `plan_code` should return the
   customer's name.
5. Make one small real payment and check that you received `wallet.bill.completed`.

If any of these don't match, send us the request, the response and the `request_id`, and
we'll look straight away.

iswallet Engineering

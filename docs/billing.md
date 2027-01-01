# Plans and billing

Taskiem sells flat-priced plans (spec 16): a monthly or annual fee per tier, never a charge per run. A plan sets a tenant's capacity (concurrent runs, workers, ingest rate, retention, AI tokens, WhatsApp templates...) and its features (single sign-on, Git, embedding...). Pass-through costs, WhatsApp templates beyond the plan's allowance and, where a plan allows it, AI beyond its budget, are invoiced at cost. Prices are in naira and paid through Paystack (or Flutterwave). Design: [decision 0017](decisions/0017-plans-and-billing.md).

**Billing is off by default.** A self-hosted deployment, and any deployment without `TASKIEM_BILLING=on`, puts every tenant on the internal `self_hosted` plan: the platform's default limits (`TASKIEM_DEFAULT_*`), every feature, no invoices. Nothing on this page applies until billing is turned on.

> Prices were decided on 21 October 2026 (B1): three public tiers, Starter Trader, Growing Business and Enterprise & Regulated, as [the website](strategy/website.md) shows them. The storefront plans and Business stay active for tenants on them but are not offered self-serve.

## For operators

### Turning billing on

1. Edit `deploy/plans.yaml` (below) and check it: `taskiem billing plans --file deploy/plans.yaml`.
2. Put internal and design-partner tenants on a plan first, or they start a trial when billing comes on:
   `taskiem billing grant <tenant> self_hosted` (internal, indefinitely) or `taskiem billing grant <tenant> business --until 2027-03-31` (a comp).
3. Set on the `api` and `scheduler` roles (with `all`, once), from the Secret:

| Variable | Default | Notes |
| --- | --- | --- |
| `TASKIEM_BILLING` | `off` | `on` turns plans, subscriptions and payments on |
| `TASKIEM_BILLING_PLANS` | `deploy/plans.yaml` | The catalogue; validated and loaded into the database at start (and by `taskiem billing plans --load`) |
| `TASKIEM_BILLING_PROVIDER` | `paystack` | Provider for new checkouts: `paystack` or `flutterwave` |
| `TASKIEM_BILLING_PAYSTACK_SECRET_KEY` | — | The **platform's** Paystack secret key (the merchant account Taskiem is paid into; never a tenant's connection). Also verifies Paystack's webhook signatures |
| `TASKIEM_BILLING_FLUTTERWAVE_SECRET_KEY`, `TASKIEM_BILLING_FLUTTERWAVE_WEBHOOK_HASH` | — | The platform's Flutterwave secret key and the secret hash set on its dashboard |
| `TASKIEM_BILLING_PAYSTACK_URL`, `TASKIEM_BILLING_FLUTTERWAVE_URL` | the providers' APIs | Tests only |
| `TASKIEM_SMTP_URL`, `TASKIEM_ALERT_FROM` | — | Dunning and receipts by email (the same mail settings as alerts); without them the banner, the bell, the phone and the linked chat tell the owners |
| `TASKIEM_PUBLIC_URL` | — | Checkout return links and links in emails |

4. In the provider's dashboard set the webhook URL to `https://<api host>/v1/billing/webhooks/paystack` (or `/flutterwave`). It is on the API, not the edge.
5. Turn on signup if tenants should sign themselves up (`TASKIEM_ALLOW_SIGNUP=true`, [onboarding](onboarding.md)); each new tenant starts its trial.

### The catalogue

The tiers, cheapest first: `shop` (the storefront plans **Shop** and **Shop Plus**, [moderation](moderation.md#plans)), `starter`, `growth`, `business`, `enterprise`.

`deploy/plans.yaml` has the commercial terms and the plans. Amounts are kobo. Limits use the keys of `taskiem tenants limits` ([plan limits](operations.md#plan-limits)); a key left out keeps the platform default, and `0` is no limit.

| Field | Meaning |
| --- | --- |
| `placeholder_prices` | `false` since B1 decided the prices; `true` makes the CLI warn and the billing page say so |
| `vat_percent` | VAT shown separately on invoices (7.5) |
| `invoice_prefix` | Invoice numbers: `TKM-2026-000001`, without gaps, from 1 each year (in Lagos) |
| `trial_days`, `trial_plan` | Each new tenant's trial |
| `grace_days` | How long a past-due subscription keeps working before everything but [the essentials](#an-unpaid-plan) pauses |
| `dunning_days` | Days after falling past due when the card is retried and owners reminded |
| `due_days` | Invoice payment terms |
| `whatsapp_template_kobo` | Meta's price per template beyond the allowance, by category (marketing, utility, authentication), passed through at cost |
| `plans[].limits` | Any `tenant_limits` key, including `max_retention_days` (history kept at most this long after a run ends) |
| `plans[].features` | `sso`, `scim`, `custom_roles`, `white_label`, `byok`, `git`, `ai`, `embedded`, `storefront_pay_on_order` (a storefront taking payment when customers order; every plan but Shop), `receive_money` (receiving money with Taskiem, [decision 0052](decisions/0052-taskiem-as-a-collection-rail.md); every plan for now, the founder's to set) |
| `plans[].partner` | Embedded tiers: `subtenant_runs_per_day`, `subtenant_runs_per_month` (used when the operator set none with `taskiem tenants partner`), `max_subtenants` (how many sub-tenants the partner may create when the operator set no cap with `taskiem tenants partner`; a downgrade below the partner's count is refused) |
| `plans[].overage.ai_kobo_per_million_tokens` | Bill AI beyond the budget instead of refusing it (0: the budget is a hard cap) |
| `plans[].public`, `active` | Offered self-serve; retired (subscribers keep it). A plan removed from the file is retired, never deleted |

Limits layer: platform defaults, then the plan's limits, then the tenant's own overrides (`taskiem tenants limits --set`), which still win. A sub-tenant runs on its partner's plan and overrides, lowered by what the partner sets for it.

### Commands

```sh
taskiem billing plans [--file FILE] [--load]               # validate, print, and with --load write the catalogue
taskiem billing grant TENANT PLAN [--until YYYY-MM-DD]      # a plan without payment (comped); audited
taskiem tenants limits TENANT                               # effective limits (plan and overrides) and usage
```

A grant forgives open invoices (voided) and is audited (`billing.grant`) in the tenant's chain. It is refused while a saved card is being charged, and `--until` may not be before what the business has paid for, or its trial, runs out. Credit an unpaid renewal had used is given back.

At `--until` the business goes back to what it had: the plan it chose (or was on, for a trial) and an invoice for that one; its plan free with no end, still free; or, if it had cancelled, nothing. To give a plan that is free with no end an end, grant the same plan with `--until`: that one, and one given to a business that never had a plan, ends like a trial, with an invoice for it. Meanwhile the owner can cancel what comes after, or undo that, on the Billing page. Staff do the same from the [operator console](operator-console.md#plans-trials-and-limits).

### What runs where

The scheduler role runs the billing job every minute: trials and periods that ended are invoiced (and charged to a saved card), past-due tenants are reminded on the dunning days and degraded after the grace period, cancellations take effect at period end, payments pending over two minutes are verified with the provider (a lost webhook, a bank transfer) and abandoned after a day, and usage is snapshotted hourly (each day's snapshot also counts the credits and payouts on a business's Taskiem wallet, `rail_credits` and `rail_payouts` with their sums, for metering the rail of [decision 0052](decisions/0052-taskiem-as-a-collection-rail.md)). Every transition is audited (`billing.renew`, `billing.dun`, `billing.degrade`, `billing.cancel`, `billing.invoice.issue`, `billing.invoice.paid`, `billing.payment.mismatch`, ...).

A payment whose verified amount or currency differs from its invoice is recorded as `mismatch` with what it brought (`paid_kobo`, `paid_currency`), logged as an error, raises a money alarm, and leaves the invoice open. A payment that arrives for a voided invoice, or for an invoice another payment already paid (two checkouts both completed), or for a business that is [closed](operator-console.md#close-a-business), is audited as `billing.payment.unapplied` (reason `already_paid` for the second, `closed` for a closed one) and raises a money alarm; it changes nothing else. Staff send either back, or count one of too much as paid, in the console ([payments to Taskiem](operator-console.md#payments-to-taskiem), `billing_refunds`). Some of a paid invoice is given back as credit off the next, or as money with a [credit note](operator-console.md#credit-notes) (`billing_credits`, `billing.credit`, `billing.note.issue`). An upgrade that was begun and not paid is voided when the period ends, since it counted the time and credit that were left then. While a card charge of an invoice is still pending at the bank, dunning sends its reminder but does not charge the card again. A card charge whose answer is lost (a timeout, a gateway's error) is not taken as failed: the provider is asked how it ended, and when it cannot say, the charge stays pending for reconciliation, so the card is not charged twice for one invoice.

## For tenants

**Settings > Billing** (`/settings/billing`) shows the plan, the subscription, usage against the plan's limits, the last month of daily usage, invoices, credit notes and the saved card. Owners hold the `billing.manage` permission (grant it to a custom role for a finance person); every member sees the plan and the banner.

| State | What it means |
| --- | --- |
| Trial | Everything the trial plan allows, for `trial_days`. Choose a plan and pay before it ends |
| Active | Paid for the period. Renewals are charged to the saved card, or invoiced |
| Past due | An invoice is unpaid (choosing another plan replaces the invoice, over the same period). Everything keeps working until the grace period ends; reminders by email, and to the owners in Taskiem (bell, phone, linked chat) |
| Degraded | Still unpaid after the grace period: reports and automations pause (402 `billing_degraded`), and [the essentials](#an-unpaid-plan) go on. Runs already running, approvals, signals, timers and reconciliation continue, so no payment in flight is stranded. Paying restores service at once |
| Cancelled | Ended at the period end you asked for. Workflows and history are kept; reports and automations pause until you choose a plan, and [the essentials](#an-unpaid-plan) go on |
| Comped | Granted by the operator |

### An unpaid plan

A plan that is degraded or cancelled refuses new runs, except what a business and its customers cannot be left without:

| What | Until |
| --- | --- |
| Withdrawals to the business's bank: Withdraw, and sending money to the bank on a schedule | Always. The money is the business's own |
| Orders, bookings and requests its page takes | 30 days after the plan went unpaid (or ended). Then every form on the page says the business is not taking orders. An order the page took always goes on to its workflow |
| Orders from another tool or a linked business | The same 30 days, by when the order came in. After that it is kept with the note "Not started: your Taskiem plan is unpaid." |
| Workflows a customer's payment starts: a payment received, a transfer into an account number, a card machine sale, an invoice paid | The same 30 days. The payment itself is always recorded |
| Workflows started by a run that was let through | With that run |

Everything else is refused: reports, schedules, webhooks, forms, tools, starting a workflow by hand, and paying people, riders or bills. Runs already running carry on.

The owners get an email when the plan goes unpaid and another 7 days before orders stop; the banner says the same, and they are told on WhatsApp or Telegram when the page stops taking orders. Paying, or choosing a plan, brings orders back within minutes.

For developers: the code that starts a run says what it is (`runtime.StartRequest.WhenUnpaid`), never the request. The 30 days are `runtime.OrdersAfterUnpaid`. The page is closed by the job that pauses orders (`pauseOrders`, `storefronts.orders_paused = 'unpaid'`).

**Paying.** Choose a plan (monthly or annual) and pay on the provider's page by card or bank transfer. A card payment is saved for renewals. Invoices list the plan, any WhatsApp template overage at Meta's cost (by category and month), any AI overage, credits, and VAT separately; open one as a printable page from the invoice list.

**Changing plans.** An upgrade starts a new period at the new price now, less a credit for the unused part of the current one, and takes effect when paid (at once with a saved card). A downgrade takes effect at the end of the period; it is refused while you use more than the smaller plan allows, with a list of what to remove first (workflows over its count, SSO connections, custom roles, Git connections, embed apps...). Changing plans during the trial just changes the plan you try. Cancelling takes effect at period end and can be undone until then.

**Features** a plan lacks are refused when you set them up (402 `plan_feature_required`): single sign-on and SCIM, custom roles, Git, AI building, embedding (the partner API), white-label custom domains and bringing your own key ([BYOK](byok.md); returning to Taskiem's key, rotating and checking need no feature).

## API

| Method and path | Permission | Does |
| --- | --- | --- |
| `GET /v1/billing/status` | any member | Plan, features, status and banner |
| `GET /v1/billing` | `billing.manage` | Plan, subscription, plans offered, limits and usage, daily snapshots, sub-tenants' summed usage (partners), invoices, open invoice, saved card, banner |
| `GET /v1/billing/invoices/{id}` | `billing.manage` | An invoice; `?format=html` for a printable page |
| `POST /v1/billing/checkout` | `billing.manage` | `{plan, interval, email, channels, provider}` subscribe from a trial or after cancelling, or pay what is owed (`{invoice}`, or nothing while past due): returns `checkout_url` |
| `POST /v1/billing/plan` | `billing.manage` | `{plan, interval}`: returns `effective` (`now`, `on_payment` with `checkout_url`, `period_end`), and `card_refused` with a `checkout_url` where the saved card was refused; the plan in use again undoes a move waiting for the period's end; 409 `downgrade_blocked` with `blockers` |
| `DELETE /v1/billing/card` | `billing.manage` | Forget the saved card: each bill is paid by hand from then on |
| `POST /v1/billing/cancel` | `billing.manage` | Cancel at period end (at once where a bill is unpaid, which is closed); `{resume: true}` undoes it |
| `POST /v1/billing/payments/{reference}/check` | `billing.manage` | Asks the provider now how a payment went (the page a payer comes back to): `status`, `amount_kobo` |
| `POST /v1/billing/webhooks/{provider}` | provider signature | Paystack `charge.success`, Flutterwave `charge.completed` |

With billing off, `GET` answers the internal plan and the others answer 409.

## Security model

- Payment credentials are the operator's, from the environment; tenants' Paystack and Flutterwave connections are never used for billing.
- A webhook must carry the provider's signature (Paystack: HMAC-SHA512 of the body under the secret key; Flutterwave: the secret hash), checked by the same code as connector triggers, else 401. Its body is then **not trusted**: the payment is re-verified with the provider's API, and settled only if the amount and currency equal the invoice's. Redelivered webhooks are no-ops (receipts), settling is idempotent, and the payment reference carries the tenant so the webhook is processed inside that tenant's row-level-security scope.
- Invoices cannot be changed or deleted once issued (a database trigger, even for the superuser); numbers have no gaps; plan prices are written only through an audited definer function from the operator's file.
- Saved card authorizations are never returned by the API; they are useless without the platform's secret key.
- Tenants cannot raise their own limits or change their plan without paying: plan changes go through the service, which issues the invoice and applies the change only on a verified payment.

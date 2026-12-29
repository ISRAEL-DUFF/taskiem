# Invoices and the money log: specification and build plan

Status: **Accepted**; T0 partly done (§4.3), **T1 to T8 built** · Decision: [0045](../decisions/0045-tally-in-taskiem.md) · Workstream **T0 to T8**, one pull request per milestone · Source: [Tally overview](../strategy/tally-overview.md)

What a small business needed from Tally, built in Taskiem: invoices that settle themselves, an account number per invoice that the customer asks for when they are ready to pay, one record of every naira that moved, payments matched to what they pay for, and the leaks and summaries that come from that record. Lending is out of scope.

Contents:

1. [Summary](#1-summary)
2. [Words used here](#2-words-used-here)
3. [Where we are](#3-where-we-are)
4. [One-time accounts: `collect_transfer`](#4-one-time-accounts-collect_transfer)
5. [Invoices](#5-invoices)
6. [Paying an invoice](#6-paying-an-invoice)
7. [The money log](#7-the-money-log)
8. [Matching](#8-matching)
9. [Leaks, summaries and exports](#9-leaks-summaries-and-exports)
10. [What comes from Tally](#10-what-comes-from-tally)
11. [Milestones](#11-milestones)
12. [Order and timing](#12-order-and-timing)
13. [Testing](#13-testing)
14. [Risks and open questions](#14-risks-and-open-questions)
15. [Out of scope](#15-out-of-scope)

---


What is not covered yet, across the milestones built, is listed in [open items](invoices-open-items.md).

## 1. Summary

| Tally feature | In Taskiem | Kind |
| --- | --- | --- |
| Invoices with a lifecycle, paid only by reconciliation | The invoice record and `invoices@1` (§5) | Platform |
| A dedicated account number per invoice | `collect_transfer` one-time accounts, asked for on the invoice page or in chat (§4, §6) | Capability, platform |
| Payment links | `collect_link`, on the same invoice page (§6) | Capability (built) |
| Overdue nudges, invoice sent and paid messages | Templates on scheduled triggers and `notify@1` (§5.4) | Template |
| Ingestion, dedup, raw payload kept | Rails' events and lookups, written to the money log (§7) | Platform (mostly built) |
| One ledger for every channel | The money log, a kept table (§7) | Platform |
| Statement upload for channels with no API | A form whose file is parsed into the log (§7.4) | Template, platform parser |
| Auto-matching, suggestions, confirm, reject, undo | Matching (§8) | Platform |
| Exceptions in naira | Checks on the log (§9.1) | Templates on the log |
| Dashboard, settled versus pending, take-rate | A daily summary in chat and a Money page (§9.2) | Template, web |
| Ledger and journal exports (VAT later) | Monthly exports (§9.3) | Template |
| Payables | Money-out rows from a form or chat (§7.4) | Template |
| Roles, audit, tenant isolation, kobo amounts | Already platform guarantees | Built |
| Working capital, analyst queue, BVN capture | Dropped (0045) | — |

## 2. Words used here

| Word | Meaning |
| --- | --- |
| **One-time account** | A bank account number a rail issues for one payment, which stops accepting new payments after a time (a dynamic or temporary virtual account) |
| **Permanent account** | An account number a rail issues to one customer for good (`virtual_account`) |
| **Invoice page** | The public page of one invoice, at `/i/<token>` on the form host |
| **Money log** | The kept table holding one row for every movement of the business's money (§7) |
| **Kept table** | A data table Taskiem writes and nobody can change or delete rows of through Taskiem (§7.1) |
| **Match** | A row saying which part of a payment pays which invoice, order or other thing (§8) |
| **Leak** | A shortfall the log can show: an unmatched payment, a fee above the agreed one, a duplicate (§9.1) |

## 3. Where we are

| Piece | State | Where |
| --- | --- | --- |
| `collect_link`, `get_payment`, `virtual_account` capabilities and `payment.received`, `virtual_account.credited` events | Built (R1) | `schemas/capabilities-v1.json` |
| A trigger on rails' normalised payment events, and `await_payment` | Built (R4) | [wd-v1](../contracts/wd-v1.md) |
| `payment-link-per-order`, `virtual-account-per-customer` (Moniepoint only), `transfer-received-notify` | Built (R4); credits to customers' accounts are told and logged, not matched | `templates/library/` |
| `invoice-follow-up` | Built earlier, Paystack only, invoices kept in another tool | `templates/library/invoice-follow-up.json` |
| Storefront orders: a platform record, an inbox from the public host, a status page, Paystack checkout | Built (S3) | [storefronts](../storefronts.md) |
| POS sales in data tables, inserted never merged | Built (0040, 0041) | `pos_sales` |
| Data tables | Built; every row editable with `table.edit` | [data tables](../data-tables.md) |
| Messages to customers on WhatsApp and Telegram after one tap; their vocabulary is STOP and START | Built (0039) | [messages](../messages.md) |
| One-time accounts, invoices, the money log, matching | **Missing** | This plan |

## 4. One-time accounts: `collect_transfer`

### 4.1 The capability

| | |
| --- | --- |
| Input | `amount_kobo`, `currency` (default NGN), `customer {name, email, phone}`, `description`, `expires_minutes` (wanted; the rail may shorten or lengthen it) |
| Output | `payment_id`, `account_number` (`x-pii`), `bank_name`, `account_name` (`x-pii`), `amount_kobo` (what the customer must send), `expires_at` (as the rail set it) |
| Class | idempotent or reconcilable; unsafe allowed only when declared, as for `virtual_account` |
| Events | `payment.received` with that `payment_id`, as for `collect_link`; and a new `payment.returned` (`payment_id`, `amount_kobo`, `reason`: `late`, `wrong_amount`, `other`) for rails that send the money back and say so |
| Lookup | `get_payment` by `payment_id`, for a missed event |
| Facts | Each rail's mapping also declares `on_late` (`returned` or `credited`), `on_wrong_amount` (`returned`, `credited` or `excess_returned`) and its lifetime range, so the page and chat say the right thing (§6.3) |

As with every capability, the rail's reference is derived from the step's idempotency key, so a retried request returns the same account instead of opening a second (§6.4).

**Changed in T0:** the first draft reported payments as `virtual_account.credited`. Paystack reports a pay-by-transfer payment as an ordinary payment (`charge.success`), OPay as a payment callback and Flutterwave as `charge.completed`, all carrying our reference. So a one-time account is treated as what it is, one payment: it answers a `payment_id` and its money arrives as `payment.received`, like a payment link. A rail that reports it as an account credit (iswallet) maps that credit to `payment.received`.

### 4.2 First rails

iswallet, Flutterwave, Paystack and OPay first (OPay's temporary account is already noted in [rails and products §3.1](rails-and-products.md#31-what-each-rail-can-do-today)), then the rest as their documentation allows. For each, T0 records from the rail's **public documentation** (clean-room policy):

| Fact | Why it matters |
| --- | --- |
| The lifetimes it allows, and its default | `expires_at` and the countdown |
| What happens to a transfer that lands after expiry: refused and returned, credited, or held | §6.3 case 1 |
| Whether it refuses an amount that differs from the one asked, or credits any amount | §6.3 case 2 |
| Its fee per account issued or per payment, and any rate limit on issuing | The cap in §6.4 |
| The event or webhook for a credit, and the field carrying our reference | Exact matching (§8.1) |
| A lookup by reference | Recovering a missed event |

### 4.3 What the rails do (T0, 23 October 2026)

From each rail's public documentation, read 23 October 2026, and from our own connectors where they already cover the endpoint. "Not documented" means it must be asked or tested in sandbox before T1 maps it.

| | Paystack | Flutterwave | OPay | iswallet |
| --- | --- | --- | --- | --- |
| Endpoint | `POST /charge` with `bank_transfer` ("Pay with Transfer"); Paystack support must turn it on for the business | `POST /v3/virtual-account-numbers` with `is_permanent: false` (a dynamic account); also `POST /v3/charges?type=bank_transfer` | `create_bank_transfer_payment` (already in `opay@1`) | `POST /v1/wallets/{id}/virtual-account`; the response has `amount_kobo`, `expires_at` and `is_permanent`, but the request fields for a temporary account are **not documented** |
| Amount | Kobo | Naira in the examples, unit not stated | Kobo | Kobo |
| Our reference | `reference` | `tx_ref` | `reference` (idempotent in our connector) | `client_reference` |
| Lifetime | 15 minutes to 8 hours (`account_expires_at`); the support article says checkout accounts last 30 minutes | 60 seconds to about two months (`expires`, seconds); the default is given as 60 seconds on one page and 1 hour on another | `expire_minutes`, default 30; range not documented | Not documented |
| Late transfer | **Returned**: the account becomes invalid and the money is refunded within about 24 hours (support article) | Not documented | Not documented | Not documented for temporary accounts; an inactive account **still credits** |
| Wrong amount | **Returned** in full (`bank.transfer.rejected`); paying twice into one account is returned too | Dynamic account: **less is returned**; **more is accepted and the excess returned** | Not documented | Credited as sent (documented for permanent accounts) |
| Fee | Not stated for Pay with Transfer; local payments 1.5% + ₦100 (₦100 waived under ₦2,500), capped at ₦2,000 | 2% for local methods (1.4% + 0.6%) plus VAT, no cap stated | Not documented | Deposits arrive net of the provider's fee (Flutterwave behind it: 1.4%, capped at ₦2,000) |
| Event and lookup | `charge.success` (`data.reference`) and `bank.transfer.rejected`; `GET /charge/:reference` | `charge.completed` (`data.tx_ref`); `GET /v3/transactions/verify_by_reference` | Payment callback (`reference`); `get_payment` | `wallet.credit.posted` (`source_type: va_deposit`); the reference field to confirm |
| Issue limits | Not documented | 429 per merchant, no numbers | Not documented | Not documented |

Sources: Paystack's documentation mirror docs-v2.paystack.com (payment channels; charge API) and support.paystack.com (Pay with Transfer; transaction charges); developer.flutterwave.com (NGN virtual accounts; create a virtual account number; NGN bank transfer; verify by tx_ref; rate limits) and flutterwave.com/ng/pricing; OPay from our connector and [its guide](../integrations/opay.md) (documentation.opaycheckout.com, read 6 October 2026; the site did not load on 23 October); iswallet's OpenAPI (`/iwallet/openapi.json`) and its answers of [5 October](../integrations/iswallet-answers-2026-10-05.md) and [12 October](../integrations/iswallet-answers-2026-10-12-pgdock.md).

**What this changes:**

- **Late and wrong-amount transfers are usually sent back, not credited.** On Paystack, and for less on Flutterwave, the customer's bank gets the money back and the invoice stays unpaid. So the countdown matters to the customer, and the page must say plainly what happens after it ("Send exactly ₦25,000 before 14:35. A transfer after that, or of another amount, goes back to your bank").
- **Paying part of an invoice by transfer needs an account for that part.** A rail that returns a wrong amount cannot take a part payment into an account issued for the whole. Whether a customer may choose to pay part, and get an account for that amount, is a business setting (§6.6).
- **A returned payment is told.** Where the rail says so (`bank.transfer.rejected`), the customer and the owner are told the transfer went back, so nobody thinks the invoice was paid.
- **The fee can be known in advance** on rails that take only the exact amount, so "the customer pays the fee" (§6.5) works there.
- **Paystack's Pay with Transfer must be turned on by Paystack.** The connection's readiness says so until a first account has been issued.

**Still to find out** (questions to the rails, or sandbox tests):

| Rail | Question |
| --- | --- |
| iswallet | The request fields for a temporary account (amount, lifetime), its lifetime range, what happens to late and wrong-amount transfers, and which field of `wallet.credit.posted` carries our reference |
| Flutterwave | Late transfers; whether `amount` is in naira; the v4 equivalents. The dynamic account is the first choice over the bank-transfer charge, because it documents wrong amounts and lifetimes |
| OPay | Lifetime range, late and wrong-amount transfers, fees (when documentation.opaycheckout.com loads again, or from OPay) |
| Paystack | The fee for Pay with Transfer specifically; any limit on accounts issued; whether API-created accounts follow the documented 15 minutes to 8 hours or the support article's 30 minutes |

## 5. Invoices

### 5.1 The record

A platform record like a storefront order, in Taskiem's database, listed and exported from the web app.

| Field | Notes |
| --- | --- |
| `number` | Per business, `INV-0001` upwards, with an optional prefix the business sets |
| `customer` | Name, phone, email: sealed under the customer's personal-data subject |
| `lines[]` | Description, quantity, unit price in kobo; or a single amount |
| `total_kobo`, `currency` | NGN first |
| `due_on` | Optional |
| `paid_kobo` | Sum of the invoice's matches (§8); never written directly |
| `status` | §5.2 |
| `token` | For the invoice page; 24 random bytes, kept as a hash |
| `accounts[]` | Every one-time account issued for it (§6) |
| `connection` | The rail connection that takes its payments; when none of that name can, the business's one connection that can (such as Taskiem's wallet), and with several none is chosen |
| `fee_paid_by` | `business` or `customer`, from the business's invoice settings unless set on the invoice (§6.5) |

### 5.2 Statuses

| Status | Set by |
| --- | --- |
| `draft` | Creating it |
| `sent` | `invoices@1` `send`, or the web app's Send |
| `part_paid` | Matches summing to less than the total |
| `paid` | Matches summing to the total or more; more is also flagged as an overpayment (§9.1) |
| `overdue` | A sent or part-paid invoice past `due_on` (a daily check) |
| `void` | The owner, with a reason; a void invoice takes no new account numbers, and money that still arrives for it is flagged |

`part_paid` and `paid` come only from matches; a match undone moves the invoice back.

### 5.3 `invoices@1`

A platform connector, no connection needed, acting only for the organisation running the workflow: `create`, `send` (by SMS, email and, when the customer is reachable there, WhatsApp or Telegram, with the invoice page link), `get`, `void`, `notify_customer`, and the signal `invoice.paid` (correlated by number) for a run waiting on it. There is no action that sets a status.

### 5.4 Templates

| Template | Does |
| --- | --- |
| `send-invoice` | From chat ("invoice Ada 25,000 for 5 bags"), a form or the web: create and send, tell the owner when paid |
| `chase-overdue-invoices` | Daily: a reminder to each overdue customer, at most every three days, then the owner after three reminders. Supersedes `invoice-follow-up` |
| `invoice-paid-receipt` | On `invoice.paid`: a receipt to the customer, a note to the owner |

## 6. Paying an invoice

### 6.1 On the invoice page

The page (form host, the business's theme, [0042](../decisions/0042-public-page-themes.md)) shows the business, the lines, what is due and the status. It offers:

- **Pay by bank transfer.** The page writes a request to the inbox (the public host has no rail keys). The `api` role issues the account within a second with `collect_transfer` on the invoice's connection, for the amount still due, and the page shows the account number, bank, account name, amount and a countdown to `expires_at`. Reloading shows the same account while it is valid.
- **Get a new account number**, once the shown one has expired.
- **Pay with card or USSD**, where the connection offers `collect_link`: a payment page made once per amount due.
- After payment, the page says **Paid** (or how much is still due) as soon as the match is made. The page asks the server every few seconds while an account is shown.

### 6.2 In chat

When `send` reaches the customer on WhatsApp or Telegram ([0039](../decisions/0039-reaching-people-outside.md)), the message carries the amount due and two buttons: **Pay by transfer** and **Open invoice**. Pay by transfer answers with an account number, bank, account name, amount and "valid until 14:35"; when it has expired, **New account number** issues another. These buttons are the only addition to an outsider's vocabulary (0045, point 7). The invoice page also offers the one-tap link to get updates on WhatsApp or Telegram.

### 6.3 Cases

1. **A transfer lands after expiry.** On a rail that sends it back (Paystack), it never arrives; where the rail says so, the customer and owner are told (`payment.returned`). On a rail that credits it (iswallet, as far as is known), it carries the payment's reference and is matched to the invoice like any other. Taskiem never uses the countdown to refuse or ignore money that arrived.
2. **The amount differs.** On rails that send a wrong amount back (Paystack; Flutterwave for less), nothing arrives and the customer is told when the rail says so. Flutterwave keeps the amount due from an overpayment and returns the excess itself. On rails that credit any amount: less makes the invoice part-paid and the page and chat offer an account for the rest; more marks it paid and flags the excess for the owner (refund or keep as credit).
3. **The customer paid the old account after taking a new one.** Both accounts belong to the invoice; both payments count, and any excess is case 2.
4. **The invoice is already paid or void.** No account is issued; the page and chat say so. Money that still arrives is matched (paid) or flagged (void).
5. **Many requests.** At most five accounts per invoice an hour and twenty in all; the current valid account is shown again rather than a new one issued.
6. **The rail's answer is lost.** The issue step is retried with the same idempotency key, so the rail returns the same account. A rail whose `collect_transfer` is unsafe parks the request for the operator and the page says to try again shortly.

### 6.4 Idempotency

The key for an account is derived from the invoice and a counter (`invoice:<id>:acct:<n>`), where `n` advances only when the previous account has expired or been used. A double tap or a retried request therefore returns the same account.

### 6.5 Who pays the rail's fee

Configurable: a business sets it in its invoice settings, and may change it on one invoice.

- **The business pays** (the default): the account is issued for the amount due, and the rail's fee is a `fee` row in the log, against the business.
- **The customer pays**: the page and the chat message show the fee as its own line, and the account is issued for the amount due plus the fee, as the rail states it (T0 records how each rail charges: per account issued, per payment, flat or a percentage). The fee part of the payment is matched to the fee, not counted as an overpayment, and the invoice's total is unchanged.

A rail whose fee cannot be known before the payment is offered only with the business paying. On rails that take only the exact amount (§4.3) the fee is known in advance from the rail's published rate; on rails that credit any amount net of a fee (iswallet) it is known only afterwards, so there the business pays.

### 6.6 Paying part

A business setting, off by default: **customers may pay part of an invoice.** With it on, the page and chat ask how much before issuing the account, and the account is for that amount (at least ₦1,000, or the balance if that is less). With it off, the account is always for the balance due.

### 6.7 Pay in the chat, then a receipt

As built (part 1, the server; the founder's decisions, December 2026; the drawing "Pay in the chat"). Every sale ends with its papers in the chat it happened in: order → invoice → receipt, invoice → receipt, or order → receipt.

**Receipts.** Every payment counted towards an invoice or an order, whatever path counted it (its account number or pay link, matching, a wallet, cash posted in the chat, the customer's credit), gets a numbered receipt of the business's own: `RCT-YYYY-NNNN`, per business and year (Lagos's), from a counter locked by its row (`customer_doc_counters`, migration 01496). It is written in the transaction that counts the payment, once per payment part (`customer_receipts.part_key`; an order paid with no money log entry has one for the order), by `Invoices.CountPayment` itself (`engine/invoicing/receipts.go`) and `Orders.CountPayment` (`engine/storefront/matched.go`), in `engine/receipts`. It names the invoice or order, the amount, what is still to pay after it (part payments get a receipt each: "₦600 still to pay"), how it was paid (transfer and its bank, wallet, cash, card, credit, other) and when. **How it was paid** (16 December 2026) is read from how the payer paid, never from the channel alone: Taskiem's wallet channel (`iswallet/taskiem`) carries both wallet to wallet transfers and bank transfers into the business's one-time (`tot_`, `payment.received`) and permanent (`virtual_account.credited`) numbers, so only a wallet to wallet entry (its reference `transfer:<id>`, `moneylog.WalletTransferRef`, as every payer's own wallet path writes it: `/v1/me/payments`, a bill's pay-now wallet route, `pay_wallet`) is the wallet ("From their Taskiem wallet"); a credit to a number is a bank transfer, with the bank of the number where Taskiem knows it ("Bank transfer, Wema Bank": the one-time number's `customer_invoice_accounts.bank_name`, else the permanent number's `customer_accounts.bank_name`), else "Bank transfer" (`receipts.MethodOf`, `receipts.EntryMethod`). Receipts, credit notes and payment rows say so, and so do their PDFs, pages and the sale's steps; a number closed by such a transfer is closed as paid, not "paid from your wallet". Migration 01506 corrected what was stored as the wallet before (receipts with their bank, credit notes, `closed_by`); chat messages and notes already sent are not rewritten (the founder's decision). A school's term invoice keeps the school's own receipts (`school_receipts`, `RCT-2026T1-0079`) and gets none here; the schools' `Counted` and `Undone` hooks are chained, never replaced (`invoicing.ChainCounted`). An undone payment (`UndoPayment`, an order's undo, or money that went back: the matcher's reversal undoes the part) voids its receipt, never deletes it; the database refuses deleting or changing one.

**Credit notes.** Money of the customer's kept as their credit with the business gets a credit note, `CRN-YYYY-NNNN` (`customer_credit_notes`, one per money log entry and invoice): a transfer into an invoice's account number after the invoice was paid (`paid_twice`), more than was due (`overpaid`), or a wallet payment that came after a transfer paid it (`wallet_after_paid`). The credit pays the customer's next invoice as before (its receipt says paid by credit); for a refund, the customer asks the business in the chat.

**The paper and the check page.** A receipt and a credit note each have a PDF (A5, as a school's: the business, the number, Paid in full or what is still to pay, whom from, when, how, the invoice and order, the lines, a QR of the check link) and a token of their own, sealed, unrelated to the number: `/r/<token>` on the public host answers Valid or Voided, the business, the number, the amount, the date, what it was for and what was left (`taskiem_public_receipt`, which answers school receipts too). Routes: `GET /v1/invoices/{id}/receipts`, `GET /v1/receipts/{id}` and `/pdf`, `GET /v1/credit-notes/{id}` and `/pdf` (invoice.read); the person's own through the door (`customer.pay`): `GET /v1/me/chats/{id}/receipts/{receipt}` and `/pdf`, `GET /v1/me/chats/{id}/credit-notes/{credit}` and `/pdf`. A linked buyer's copy of the card reads the seller's PDF through the link (invoice.read): `GET /v1/link-chats/{link}/receipts/{receipt}/pdf` and `/v1/link-chats/{link}/credit-notes/{credit}/pdf`, its own bills of that link read on its side, then the door (`link.bill.receipt`, `link.bill.credit`, audited in both chains), the paper answered only when it is of one of those invoices and made out to this buyer; 404 otherwise.

**Sending.** A receipt not yet told is the outbox (`told_at`; its voiding `void_told_at`): within seconds of the commit the API sends it (`api/receipts.go`, `TellReceipts`, every three seconds beside the invoices' other loops), into the chats the invoice or order went through, each step idempotent. A server claims what it tells with a lease (`tell_claimed_until`, two minutes, taken in the claiming `UPDATE … RETURNING`, cleared once told, taken again by another once it runs out), so two servers never send one twice. One that cannot be told is let go and tried again later, backing off (`tell_tries`, `tell_after`: a minute, doubling, at most six hours), while the rest are told; after ten tries it is given up on, with an error logged for a person to look at (migration 01499). Credit notes the same.

- a linked business's chat: a receipt card on both sides (`links.DocCard`, doc `receipt`, event `issued` or `voided`, with the receipt), its note the line above it, "Vedhub paid ₦1,400 by transfer" on the seller's side and "You paid ₦1,400 by transfer" on the buyer's; a credit card (doc `credit`) likewise;
- the person's app conversation the invoice's card went to (an order's: the person who made it): a `receipt` (or `credit`) card in both copies, "Taskiem made this receipt for" the business;
- WhatsApp or Telegram, where the customer asked the business for updates there (the invoice's reach rules): "✓ Paid. We received ₦85,000 for invoice INV-0031 at 12:14. Thank you! Receipt RCT-2026-0117" and View receipt (its link; a button on Telegram), the `taskiem_receipt` template outside WhatsApp's window; an order made on WhatsApp: the words in its thread. This is also the message when money lands in the account number the chat gave (nothing was sent before). The PDF is not sent as a document: the channels' clients send no files yet; the link opens the check page;
- SMS and email, for an invoice's customer none of those reach;
- the business's own Taskiem chat, to those who handle invoices: "Received ₦1,400 from Vedhub · RCT-2026-0042" (`chat_history` kind `customer_receipt`).

A voiding goes to the same places: "Receipt RCT-2026-0042 was voided: the payment was undone."

**Live cards.** An invoice, order or pay card is a copy kept as it was sent; both sides now read its state as it is (`status`, `paid_kobo`, `due_kobo`, `paid_at`), and a receipt card whether it still stands, so the invoice card turns Paid when it is paid. An order or pay card of an order invoiced (an invoice sent and not voided, made from it or a linked order's) carries `invoice` {id, number, status}: "Invoiced as INV-0007"; the order is paid through its invoice, never on its own, so its card offers no `ways_to_pay` nor `pay_from_wallet`, its account number is closed as the invoice is sent (`closed_by` invoiced), `POST …/orders/{ref}/transfer` is refused (409, naming the invoice; `GET` carries `invoiced_as`), and so are paying it from the wallet (409 `invoiced`) and any other way a number is asked for it (`IssueForOrder`). The person's own lists say it too: an order of `GET /v1/me/chats/{id}/orders` ("Your orders with"), a row of `GET /v1/me/orders` (Orders on You, `taskiem_person_orders`, 01501; never on an earlier order's short row) and `GET /v1/me/orders/{business}/{reference}` carries `invoice`, with `pay` and `pay_from_wallet` false, and its pay link (`…/orders/{reference}/pay`, both) is refused (409, naming the invoice). An invoice made and not sent yet does not invoice the order; one voided gives it back its own ways to pay.

**Paying in the chat.** On the person's side an invoice or order card still due carries `ways_to_pay`: `transfer` and `wallet` (with `pay_from_wallet`), both offered while a transfer number is open. Transfer puts the account card into the chat: `POST /v1/me/chats/{id}/invoices/{invoice}/transfer` as before, and now `POST /v1/me/chats/{id}/orders/{ref}/transfer` for an order (the same shape, `order` in place of `invoice`). A linked supplier's bill carries `wallet_now` (the owner, or anyone with money.pay holding the role that approves paying bills) or `wallet_approval` (anyone else) beside `taskiem`: `POST /v1/bills/{id}/pay-now` {pin} pays at once (the pay-linked-bill run is started and the payer's vote cast with the payer's step-up when it reaches its sign-off; the approval's own rules still hold, so a business whose policy forbids self-approval still waits for a second person; over ₦100,000 the fingerprint or passkey in the sheet, below), or sends it for approval, naming who approves. Reopened, `GET /v1/bills/{id}` carries `pending` {state approval (with `approvers`, first names) or paying, `payment_id`, `amount_kobo`, `since`} while a payment from Taskiem is under way ("Sent to Tunde to approve"), and offers none of `taskiem`, `wallet_now`, `wallet_approval` meanwhile.

**Pay from wallet, wallet to wallet** (as built, the server; the drawing's phone 2, "Pay from wallet"). When both businesses hold Taskiem wallets in the same mode and the buyer's bills are paid from its Taskiem wallet, Pay from wallet moves the money wallet to wallet, at once and free (`api/bill_wallet.go`):

- *The route, told first.* `GET /v1/bills/{id}` carries `pay_now` with `wallet_now` or `wallet_approval`: `route` wallet or bank, for the bank `why` (`supplier_no_wallet`, `not_from_wallet`, `other_mode`, `not_ready`: the workflow that can pay wallets not live yet: waiting for a second person, or turned down; one set up before wallet to wallet is told as it will go, since the first payment upgrades it), `fee_kobo` (0 wallet to wallet; by bank the payments account's quote, absent when it quotes none: asked of it only with `?quote=true`, as the PIN sheet opens, and kept ten minutes for the bill and amount; otherwise the one kept is shown, or none), `arrives` (now, minutes), `note` (the sheet's words: "Kola Supplies has no Taskiem wallet, so this goes by bank transfer. Fee about ₦25 · arrives in a few minutes.") and `step_up` (how the caller confirms what is due: pin up to ₦100,000, fingerprint up to ₦500,000, passkey). The supplier is found through the bill's link (active), its wallet read on its own side by the server, never by an account number.
- *Confirmed in the sheet.* `POST /v1/bills/{id}/pay-now` takes `pin`, `fingerprint` {key_id, challenge, signature} (the words from `POST /v1/bills/{id}/pay-now/fingerprint`, bound to the bill, the amount and the key, once, two minutes) or `passkey` (money.pay on `bill:{id}`), never sent to Approvals; with none, 400 `pin` or 403 `step_up` with `methods`. `route`, given, is what the sheet showed: another route now is 409 `route_changed` with `pay_now`, nothing paid. The PIN's and the fingerprint's day totals count the business's payments, not these (their per-payment limits hold).
- *The run.* On the Taskiem wallet the managed pay-linked-bill workflow has a wallet branch (`billWalletSteps`, shape 2): `approve_wallet` (the run's first step, the payer's own vote cast at once with their step-up), `pay_wallet` (iswallet's transfer, carrying the bill's token, keyed by the payment), its outcome recorded on the payment (`bill_payments.route` wallet). One payment of a bill under way at a time, as before; the Idempotency-Key answers the payment it started (`bill_payments.pay_key`): the key is held (a session lock) from the request's start until its payment is written, so a second tap at the same moment waits and gets the first one's answer, its PIN never tried twice. The payer's vote refused by the approval's rules is left to the approvers; any other failure to cast it is tried again in the background, a few times, logged. The answer waits a few seconds for the transfer: `state` paid, failed (with `reason`), or paying (the bill tells how it ends).
- *Counted with its line.* The transfer's line of money in, in the supplier's money log (`walletTransferIn`), counts it towards the supplier's invoice exactly and matched, in the same transaction (as a wallet payment on You is), so its receipts go to both sides as any count's; the buyer's payment is marked counted (`paired_at`) and the bill mirrored, reading paid. An account number open for the bill is closed once the payment is paid, never before (`bill_payments.close_transfer`, `transfer_closed_at`): at once wallet to wallet (`closed_by` wallet), by bank once the payout is confirmed (`closed_by` paid, the bill payments tick); one that fails or is rejected leaves it open. Landing after the invoice was paid, it is the buyer's credit with a credit note (`wallet_after_paid`).
- *Final, and no bank behind it.* A transfer between wallets is final; nothing reverses it. One the wallet refuses is failed, never paid by bank after it (the payer was shown no bank fee): "Your wallet can't send this much at once; pay by transfer instead." (`LIMIT_EXCEEDED`, a tier's cap), or too little in it, nothing having left the wallet.
- *On for everyone, with no setup* (as built; the founder's drawing "Paying bills, on for everyone", December 2026; `api/bill_pay_on.go`, migration 01503). A business with a Taskiem wallet is offered Pay from wallet (`wallet_now` or `wallet_approval`, and `taskiem`) on its linked suppliers' bills before paying bills was ever set up; `pay_now` tells the way it will go, as the first payment will make it (the Taskiem wallet; a setup from before wallet to wallet, the wallet shape). Reading bills changes nothing. The first `POST /v1/bills/{id}/pay-now` (or Pay, `POST /v1/bills/{id}/pay`, never set up), after the payer's step-up, makes paying bills ready: never set up, with the usual choices (the Taskiem wallet; the owner, or anyone allowed to pay with the role, approves with their PIN); set up before wallet to wallet (`shape` 1, from the wallet), upgraded to the wallet shape keeping its account and approver; a change turned down by the second person, asked for again. It is one setup however many first taps come at once (a transaction lock per business: the second finds the first's). Then it pays as above, the answer carrying `turned_on: true` the first time, and the app says "Paid. Paying bills from your wallet is now on. Change it in Money › Bills". Nothing else changes a business's settings: one that never pays from the wallet keeps them as they are.
- *Four eyes.* Where publishing needs a second person (`four_eyes_publish`, or prod among `four_eyes_publish_environments`), the first Pay from wallet makes the workflow and asks for it to be published (`publish_requests`, approved in Approvals as any publish), pays nothing, and answers `state: setup_approval` with `approvers` (the first names of those who may publish, not the one who asked) and `since`. Meanwhile `GET /v1/bills/{id}` has `pending: {state: setup_approval, approvers, since}` ("Waiting for Tunde to approve paying bills from your wallet"), every bill offers no way from the wallet (the supplier's transfer and page stay), and a second tap answers the same. Once approved, every bill offers Pay from wallet again, with nothing more for the payer to do.
- *Money › Bills, "Paying bills".* `GET /v1/bills/pay/settings` (invoice.manage) answers `{on, account: {connection, name, wallet}, approver_role, roles, accounts, shape, set_up, waiting?: {approvers, since}}`; `PUT` `{on?, account?, approver_role?}` (money.pay: the owner, or one allowed to pay) turns it off (`bill_pay_settings.off`: bills offer transfer only, Pay from wallet and Pay are refused in words, "Paying bills from your wallet is turned off. Turn it on in Money › Bills, or pay by transfer"), on again, or changes the account or the role, making the workflow ready as the first payment would (with four eyes, `waiting`). Never set up is on; a row turned off before any payment has no workflow (`workflow_id` null). `PUT /v1/bills/pay/setup`, for older apps, now does the same as turning it on, keeping what was chosen when it is left out.

**Paid another way, paid twice.** When an invoice or order is paid, an account number still open for it is closed (`customer_invoice_accounts.closed_at`, `closed_by` wallet or paid; an order's also invoiced, above): its card's state is `closed` ("Closed: paid from your wallet. Don't send to this number."). A payment of it undone, or whose money went back, opens again the numbers closed as paid (or wallet) that have not expired, while something is due on it again. The first payment to arrive pays it. A transfer that arrives second is kept as credit with a credit note (`paid_twice`), and the chat says "Your transfer of ₦1,400 also arrived, after the bill was paid. It's kept as your credit with Kola Supplies and pays your next bill from them. To get it back, ask them for a refund here." A wallet payment that arrives second cannot be sent back to the wallet by Taskiem without the business paying it out, so it too is kept as credit, with a credit note (`wallet_after_paid`) and the words "Your wallet payment of ₦1,400 came after …; ask them for a refund here" (the founder asked for it to go back to the wallet by itself: that waits for a rail that can). Confirming a wallet payment of an invoice already paid is refused before any money moves, as before.

### 6.8 Sales between two parties

As built (part 1, the server; the founder's decisions, December 2026; the drawing "Sales between two parties"). A long chat buries its sales: each relationship gets a sales list, opened from the chat's menu ("Sales · 14 · ₦486,500"), and a sale opens to one page holding its order, its invoice, every payment with its receipt and any credit note, in the order they happened. Nothing is kept: sales are worked out as they are read (`engine/sales`, `api/sales.go`).

**What a sale is.** An order (`storefront_orders`) with the invoice made from it when it has one, or an invoice of no order. An order counts once it is accepted, or paid (paid at its checkout and waiting to be accepted, a booking that took place or was missed): never an enquiry, a callback or a quote; never an order still waiting to be accepted or to be paid at checkout, nor one declined or lapsed; one cancelled (or refunded) after it was accepted or paid counts, as Cancelled. A draft order in a chat (`order_drafts`) is no order until it is confirmed, and a linked business's proposal none until it is accepted (`proposed`, and `changed` or `price_changed` before acceptance, are left out). An invoice counts once sent, or recorded as owed in the debtor book; never a draft, but an order's invoice made and not sent yet stays on its order's sale (the seller's side only) as not sent; voided with no order, as Cancelled. An order's invoice is the one made from it (`customer_invoices.order_id`, below) or, for a linked business's order, `link_orders.invoice_id`; an order's voided invoices stay on its page. Its payments are what its invoice and order were paid (`customer_invoice_payments`, `storefront_order_payments`, those undone left out), each with its receipt (§6.7); its credit notes are its invoice's.

**The figures.** A sale's amount is its invoice's total (with what was paid on the order before it was invoiced, its "Paid already on order …" line) or else its order's (with its extras); paid, its invoice's and order's payments (money that reached the order after it was invoiced counts once, as paid, and never makes the sale more than it is); left, the rest. An order's invoice not sent yet leaves the order's own figures. Its state: to pay, part paid, paid or cancelled. Over a relationship: sold (and how many sales), paid (and its receipts), still owed (and by how many sales), and their credit with the business now (`money_entry_customers` left, as the debtor book counts it; a linked buyer's: its credit notes less the credit it used) and its credit notes; cancelled sales count in none.

**Each side.** The seller's "Sales to Vedhub", a linked buyer's "Purchases from Kola Supplies", a person's "Your orders with Ada's Kitchen":

- a business and its customer's thread, both its lines (WhatsApp and the app): their orders found by their number now (the thread's subjects) and, in the app, as the person; the invoices to that number (`GET /v1/customer-chats/{id}/sales`, orders and invoice.read);
- a business and a customer with no thread (one on Telegram), from one of their documents: `GET /v1/customer-sales/{who}/sales`, who `order:<reference>` or `invoice:<id or number>`;
- two linked businesses (`GET /v1/link-chats/{link}/sales`, invoice.read): by how this side sees the other (a customer: the seller's side; a supplier: the buyer's; `?side=` when both). The seller's are its orders from the buyer (`link_orders`) and its invoices to it (`key:link:<buyer>`). The buyer's are read from its own rows only: its purchase orders the seller accepted, its bills (`bills.purchase_id` names the purchase order a bill was raised for, mirrored with it), and the receipt and credit note cards the seller sent into the chat; the seller's papers for Download all and an invoice's PDF are read through the door (`taskiem_link_enter`, `link.bill.sale`, audited in both chains), answered only when of the buyer's own bills;
- a person, through the customer door (`customer.sales`, audited, taken even from a person the business blocked: a business cannot hide what someone bought): their orders made in the app, and those found by their phone now and made since it was verified on their account (an earlier phone order is left out, as `taskiem_person_order_ids`'s earlier rule leaves it to the short view), and the invoices sent to that phone since then (`GET /v1/me/chats/{id}/sales`); with no verified phone, nothing by a phone. Their credit is only money that came since then too: a number someone else had before never shows that person's credit.

**The list.** `…/sales` answers `{side, title, title_party, since, totals: {sales, sold_kobo, paid_kobo, receipts, owed_kobo, owed_sales, credit_kobo, credit_notes}, sales: [{id, kind order|invoice, references, what, at, amount_kobo, paid_kobo, left_kobo, state, receipts}], more, next, chat}`, newest first (the app groups by month), 30 a page (`?cursor=` the `next` before, by time and id), `?filter=` all, to_pay, part_paid, paid or cancelled, `?q=` a reference or number (the order's, the invoice's, a receipt's, a credit note's), an item's words, or an amount (24000, ₦24,000: what it came to, or what is left). `?summary=true` answers the totals alone, for the chat's menu: read without the lines or the payments with no receipt, and on the person's side not written to the chain (the list, a sale and its papers are). The credit is read in one query, never one per customer.

**A sale's page.** `…/sales/{sale}` answers the sale with the bar (`ordered`, `invoiced`, `paid` none, part or full) and `steps`, in time order: the order (its lines, and `progress`, each status it took and when: `storefront_order_steps`, below; a buyer's from its purchase order's cards, else what its row keeps), each invoice (sent, due, its total, paid and due), each payment with its receipt (how, the still to pay after it; voided when undone), a payment with no receipt (a school's term invoice's), each credit note, a cancellation. Each step has its time, words, document (`doc`: type, id, number, `pdf_path`) and the message it came in, when known (`message_id`: the customer's thread, the person's copy and a linked chat by their cards and the ids receipts were sent under; an invoice sent on WhatsApp is not in the thread). See in chat opens the chat around it: `GET /v1/customer-chats/{id}/messages?around=`, `GET /v1/me/chats/{id}/messages?around=` (the message and 25 either side, `more` older, `newer` newer: each side reads one more than it shows, to know) and `GET /v1/link-chats/{link}/messages?around=`. `actions`, while something is left: the seller's `remind` (send the invoice again), `send` (the order's invoice made and not sent yet) or `invoice_order`; the person's or the buyer's `pay`. `remind` and `send` are `POST /v1/invoices/{id}/send` with an Idempotency-Key: the key is held while the first is answered and keys the messages, so a double tap sends once. Each step's message is found by the card indexes (migration 01500), never a scan of the chat per step.

**A sale's words** (the founder's drawing "Sales and purchases with a linked business", phone 4, December 2026). Each step is titled from the side reading it, not by its document's name; the reference stays in the step's box, its first row (`doc.label` and `doc.number`: "Purchase order PO-0012", "Their invoice INV-0001", "Their receipt RCT-2026-0031"; the seller's "Order", "Invoice", "Receipt", "Credit note"). A payment's words are only how it was paid ("Bank transfer, Wema Bank", "Taskiem wallet"), the figure being in the title; a voided receipt keeps "₦8,000 · … · voided: why". `engine/sales/steps.go` (`words`):

| Step | The buyer (a linked business) | The person | The seller |
| --- | --- | --- | --- |
| The order | You ordered | You ordered | Vedhub ordered |
| An invoice | ismarty billed you | Ada's Kitchen invoiced you | You invoiced Vedhub (made, not sent: Invoice for Vedhub) |
| An invoice voided | ismarty voided their bill | Ada's Kitchen voided their invoice | You voided the invoice |
| A payment | You paid ₦8,000 | You paid ₦8,000 | Vedhub paid ₦8,000 |
| A receipt voided | ismarty voided their receipt | Ada's Kitchen voided their receipt | You voided the receipt |
| A credit note | ismarty credited you ₦1,400 | Ada's Kitchen credited you ₦1,400 | You credited Vedhub ₦1,400 |
| A cancellation | Cancelled | Cancelled | Cancelled |

Before 15 December 2026 the steps were their documents ("Purchase order PO-0012", "Invoice INV-0007", "Paid · receipt RCT-2026-0031", "Credit note CRN-2026-0003"); the public orders page (§6.9) still says them so, as it has no side (`sales.Where` with no `Party`). The page ends with what is left: on the phone a row while anything is ("You still owe ₦17,000", the seller's and the person's "Still to pay"), the pill saying "Paid in full"; on the web the timeline's last row, "You still owe ₦17,000" ("Vedhub still owes ₦17,000", "₦17,000 still to pay") or "Paid in full".

**On the web** (`web/src/pages/Sales.tsx`, `web/src/lib/sales.ts`, 15 December 2026), as the phone's. A linked chat's ⋯ has Sales under Contact info, and a customer's chat's ⋯ Sales first, each with its note under it ("14 · ₦486,500"; a link both ways "2 sales · 3 purchases", only the sides with any); shown with invoice.read (a customer's with the orders too). `/chat/link/{link}/sales` and `/chat/customer/{id}/sales`: the back link to the chat, "With ismarty" both ways else the server's title, the line under it ("2 sales · 3 purchases since November 2026"), on a link both ways the Sales | Purchases switch landing as the phone's `landingSide` (only purchases: Purchases; both: the newest; `?side=` from a sale or a document: that side; neither: one empty page, no switch; a side with nothing "No sales to ismarty yet" / "No purchases from ismarty yet"), the four tiles, the search and All, To pay, Part paid, Paid, Cancelled, the sales by month as rows (the items, the references with "their" before the seller's on a purchase, the day, the amount, its state in words), the next 30 as the end comes into view or with Show more. A sale (`…/sales/{sale}`): the pine hero with what is left ("You still owe", "Still to pay") or Paid in full, the bar of stages, See in chat (a linked chat at the newest step's message, `?with=&msg=`; a customer's chat opens at its newest) and Download all, then What happened with the words above, each document's box with its View: the business's own page (the order, the invoice, the bill, the purchase order) or its PDF (receipts, credit notes), and the last row "You still owe ₦17,000" ("ismarty still owes ₦17,000" on the seller's side) or "Paid in full". The phone's actions on a sale (Pay, Remind them, Send invoice, Invoice this order) are not on the web's page yet: they are on the invoice's, the bill's and the order's own pages. Tests: `src/lib/sales.test.ts`, `e2e/chat-sales.spec.ts`, and the pages in `e2e/accessibility.spec.ts`.

**Download all.** `…/sales/{sale}/pdf` is one PDF of every document of the sale, a page each: the order (A5 as the invoice: its lines, total, what was paid, its statuses with their times; a buyer's purchase order), each invoice, each receipt, each credit note. `…/sales/{sale}/order/pdf` and `…/sales/{sale}/invoices/{invoice}/pdf` are one each, for every side (the person's and the buyer's too). The invoice's and receipt's PDFs are drawn on a shared page (`invoicing.Draw`, `receipts.Draw`, `receipts.DrawCredit`, `sales.DrawOrder`), each document's own PDF as before.

**Invoice this order.** `POST /v1/storefront/orders/{reference}/invoice` {due_on, note, send} (invoice.manage): the order's invoice, of its lines, its delivery and extras, and what was paid on it already taken off ("Paid already on order …", a discount line), to its customer, named as the order's (`customer_invoices.order_id`, in the same business: a foreign key on both, and one invoice not voided an order, a unique index), sent unless `send` is false; once sent, the order is paid through it (§6.7, live cards: its numbers closed as invoiced). An invoice of the order made and not sent yet (`send` false, or a send that failed) is sent by asking again (200), never a second made; a send that fails answers the invoice all the same, `sent` false with `problem` in words, and the sale offers Send. Refused (409) for an order that is not a sale yet, cancelled, a linked business's (its invoice is raised from the linked chat), paid in full, already invoiced (sent), or whose customer has no phone or email.

**An order's steps.** `storefront_order_steps` keeps each status an order takes and when (and who decided an acceptance or a decline, or `customer` through the door), written by a trigger whoever changes it, filled once from what the orders kept (placed, decided, paid, completed, refunded; a linked order's ready, picked up, arrived, delivered; the status it is in now at its last change; a cancellation's acceptance before it is not known). A linked order's ready, picked up (on the way), arrived and delivered times write their steps as they are set, once each (a trigger on `link_orders`, migration 01499).

**Receipts for earlier payments.** Payments counted before receipts were issued are given theirs once (migration 01498 named the businesses with any, `receipt_backfill_due`; `api/sales_backfill.go` runs a minute after the start and every ten minutes while any is left; `receipts.Backfill`): each invoice payment part and order payment part, and each order paid with no money log entry, counted before then and with no receipt, in the order they were paid, numbered by the year (Lagos's) each was paid in. Past and live numbers never interleave out of order: a business's first live receipt, while its past payments are still due theirs, issues those first (up to 500, in a savepoint that never fails the payment being counted; while the sweep is at it, the live number waits for the sweep's on the counter's row), and its row is done; past receipts numbered in a year a live one was already numbered in (more than 500, or a backfill that failed) take their own clearly marked series, `RCT-YYYY-Pnnnn` (migration 01499). Each is written told, so nothing is sent into any chat; a part since undone is issued and voided (its voiding told), an order refunded likewise. A school's term invoice is left to its own receipts. Run again, it issues nothing more. The sweep takes businesses with fewest tries first, logs each failure, and gives a business up after twenty tries with an error logged.

### 6.9 Your orders, outside the app

As built (the founder's approved drawing "Your orders, outside the app", December 2026; migration 01502; `engine/orderslink`, `api/orders_link.go`, `engine/publicweb/orderslink.go`). A customer who only uses WhatsApp, Telegram or SMS has no app to open a sales list in. The business's messages carry a link to their own: every order, invoice and receipt with that business (§6.8, the seller's side, for them), on a page of the form host in their phone's browser, `/s/<token>`.

**The link.** One per customer per business (`orders_links`, unique by the business and the customer's phone's personal-data subject), made by Taskiem the first time it is needed: a receipt or an invoice going to them, or their "my orders". The token is 27 base64url characters (160 random bits; a family page's is 32, a form status link's a reference, so the three share `/s/`), sealed under the customer's subject as an invoice page's token is; only its hash is looked up. Where it last reached them is kept sealed under the same subject, for its codes: the latest chat (a WhatsApp number, a Telegram chat), and a phone for SMS only while no chat reached them. The business never sees or types it.

**Where it appears.**

- WhatsApp, inside the 24-hour window: a line under the receipt and the invoice, "Your orders with Ada's Kitchen: <link>" (the invoice's three reply buttons open no page, and a receipt goes as words); outside the window the templates (`taskiem_receipt`, `taskiem_invoice`) carry their own fixed words and buttons, approved by Meta, so the link is not in them.
- Telegram: a button "Your orders with Ada's Kitchen" under the invoice's and receipt's (`whatsapp.Message.MoreLinks`).
- A receipt in a customer's WhatsApp thread with the business's own number (an order made there): the same line.
- SMS (a receipt to a customer no chat reaches): the line after the receipt's check link when the SMS still fits its three parts, in the check link's place when only that fits (the page has the receipt and its PDF), else not at all. An invoice's SMS is unchanged.
- "my orders", "orders", "receipts" and their words in each language (`my_orders` in `engine/lang/intents/*.json`, `lang.MatchMyOrders`, any language whatever the business's), written to a business's own number (the words stay in the thread) or to the shared number or the bot by someone businesses reach (each business's link, the latest three, at most five answers in ten minutes): "Here are all your orders, invoices and receipts with Ada's Kitchen. The link is for you only." with the link. A link turned off is never given: the words are then answered as before.

Making a link never stops a message: it runs in a savepoint, and one that fails is logged.

**The code.** A browser opens the sales only after a code. The page first shows the business, "Your orders · Chidi O." and where the code goes ("your WhatsApp, the number ending 2222"; "your Telegram"; "your phone by SMS"), with Send me a code (a GET never sends one: a link preview would). The code is 6 digits, made on the public host, kept as a keyed hash (`forms.Keys.CodeHash`) and sealed for the api role, which sends it within a second: to the WhatsApp number as Taskiem's own `taskiem_otp` template (by SMS when WhatsApp refuses), to the Telegram chat, or by SMS. It is never on the page. It works for ten minutes, once; another may be asked for after a minute (the page counts down: Didn't get it? Send again in 0:42), five an hour and ten a day per link; one client address asks for five in ten minutes and twenty a day across links (the database counts both), and fewer per process. Five wrong codes lock the link's codes for an hour and drop the codes waiting ("Too many wrong codes. This link is locked for 42 minutes"); a browser that passed one before still opens the page. A right code sets the page's cookie, `__Secure-tko`: HttpOnly, Secure, SameSite=Lax, for the link's own path, 30 days, an expiry and an HMAC over the token's hash and the link (keyed from the public key). It is the one cookie the public host lets through (`noCookies`), on the form host's `/s/` pages only. Another browser needs its own code; a forwarded link shows nothing more than the code page; a cookie never opens another link, nor the same link's new token. Forms from another site (`Sec-Fetch-Site: cross-site`) do nothing.

**The pages.** Server-rendered, Taskiem's calm look whatever the business's theme (Inter, pine and lime, light and dark by the phone's setting), no inline style, a small script only to count down and send six digits typed (`orders.js`). The list: the four tiles (Ordered and how many sales, Paid and its receipts, Still to pay in amber and by how many sales, Your credit and its credit notes), Search a reference or item (and an amount, as §6.8's `q`), All, To pay, Paid, Cancelled, the sales by month (what, the reference and the date, the amount and its state or "₦12,000 left", a cancelled one struck), 30 at a time with Show more, and "Kept for you by Taskiem · Get the Taskiem app". A sale: the business, invoice or order and its reference and date, what, the amount, its pill, the bar (No order or Ordered, Invoiced, Not paid or Part paid or Paid), What happened (each step with its time, words, its document's lines or figures, View invoice PDF, View receipt PDF, View order PDF, View credit note PDF), Still to pay, Download all, and the foot: WhatsApp (the business's own number's `wa.me` link, when it has one) and Pay ₦12,000 (the invoice's own page, `/i/<token>`, with its account number and countdown or card checkout; an order with no invoice, its status page). An order's invoice not sent yet is not the customer's: not shown, not drawn.

**Whose sales.** The customer's subject: their orders and the invoices sent to them (`sales.Party{Subjects, SentOnly}`), all of them with this business (for a WhatsApp, Telegram or SMS customer the subject is their number). The api role works them out (`sales.Seller` and `sales.Build`, the newest 200 with each one's steps, the totals of them all) into the link's view, sealed under the public key: when a code is asked for (so it is ready with the code), when one passes, and when a page opened in a remembered browser finds it over half a minute old (over ten minutes, the page waits for the new one: "Getting your orders…"). PDFs are drawn by the api role when asked (`orders_link_pdfs`, sealed, kept an hour; the page waits, "Preparing your PDF…"), each only of a sale of the customer's and a document of that sale: Download all, the order, an invoice (as §6.8's), a receipt or a credit note (their own PDFs).

**The public role.** Reads a link by its token's hash alone and acts through five functions: `taskiem_public_orders_link` (off, locked, the tries, the sealed face and view, the latest code), `…_code_ask`, `…_code_check`, `…_refresh`, `…_pdf`; none answers a name, a number or a sale in the clear, and none reads more than the one link. The api role claims the work across businesses through `taskiem_orders_link_codes_claim`, `…_views_claim`, `…_pdfs_claim` and `…_events_claim` (ids only), and does it in each business's scope.

**The business's switch.** The customer's chat's ⋯ menu: Orders link On or Off (`GET`/`PUT /v1/customer-chats/{id}/orders-link`, and `/v1/customer-sales/{who}/orders-link` for a customer with no thread; invoice.read to see it, invoice.manage to change it; `{available, on, made}`, never the link). Off: the page says "This link is off. Ask Ada's Kitchen on WhatsApp.", its codes and PDFs stop, no message carries it, "my orders" is not answered with it. On again: a new token; the old link, its codes and the browsers it remembered never open anything again. A customer only in the app has none (`available` false).

**The audit log.** The business's: `orders_link.made`, `orders_link.code_sent` (the channel, how it went), `orders_link.opened` (a code passed in a browser), `orders_link.locked`, `orders_link.off`, `orders_link.on`; the link's id, never the token.

### 6.10 A payment made outside Taskiem, confirmed

As built (the founder's approved drawing "Confirming a payment made outside Taskiem", December 2026; migration 01504; `engine/matching/paid_claims.go`, `api/payment_claims.go`). A customer who paid by a transfer from their own bank, in cash or some other way says so, and the business confirms it in one tap or says it did not get it. Only what the business confirms counts on the invoice.

**Who says it.** A linked business on its bill (`POST /v1/bills/{id}/declare`, [business links](business-links.md) §6.2), or a person in their chat with the business, from the invoice's card: **I paid another way** (the amount, default what is due; transfer, cash or other; a note), `POST /v1/me/chats/{id}/invoices/{invoice}/declare`, offered where the card says `can_declare` (an invoice still due). Each is a **claim** kept by the business on its invoice (`payment_claims`: `open`, `confirmed`, `not_received`), and a "Paid, they say" card in the chat: the linked chat's card (its pair the claim's id) or the person's chat's message (its id the claim's id; read live, as the invoice cards are). Orders are paid through their invoice or their own ways and take no claim.

**Confirm.** `POST /v1/invoices/{id}/claims/{claim}/confirm {amount_kobo, how, paid_on, entry_id? | same_entry_id? | apart?}`, `invoice.manage`. The sheet shows From, Received (changeable), How (changeable), On (changeable) and, when money already waiting in To match could be this payment (`waiting` on the claim: the same amount left, within seven days before or after the claim, the one whose payer's name is the customer's first, else the nearest in time), a callout offering **Use this payment** (the default) or **Record it apart**, so nothing is counted twice. When a payment of theirs counted already could be it (`counted` on the claim: recorded by hand or matched from the bank, of that amount, on this invoice or another of the customer's), it is named and asked about with nothing chosen: **It's the same payment** (`same_entry_id`) closes the claim and counts nothing more, with no new receipt; **It's another payment** (`apart: true`) counts it. Where either could be it and the request says neither, it is refused (409) with which money it could be. The web's sheet (`web/src/pages/ConfirmClaim.tsx`) asks the same as the phone's. In a school, a payment at or above the cash threshold answers 202 `needs_approval`: only the request for a second person is kept, the claim says `waits_approval`, and it is counted when they approve. Then, in one transaction: that money, or a new money-log entry (a transfer to `bank`, cash to `cash`, other to `other`; its receipt says the same), is counted towards the invoice by matching's own path (`ConfirmPaidClaimTx`), so paid_kobo, part paid or paid, the receipt (§6.7), a linked buyer's bill, the sales lists (§6.8) and the money log follow; nothing marks an invoice paid by itself. The business's figure wins over the claim's; more than is left is the customer's credit, with a credit note. A claim is confirmed once: confirming it again answers it as it is.

**I didn't get it.** `POST /v1/invoices/{id}/claims/{claim}/decline {words}`: nothing counted, the claim `not_received`, the words ("We haven't received ₦8,000 for INV-0001 yet. Please send the transfer receipt.", changeable) sent to them as a chat message (the linked chat, quoting the card; the person's chat). The card keeps **It came after all: confirm**: a claim not received may still be confirmed.

**Where it shows.** The card in the chat (Paid, they say → Counted, "… · you confirmed it", or Not received); the receipt card follows the payment into the chats its invoice or claim card went to; the invoice page's **They say they paid** lists the open claims with Confirm received and I didn't get it (`GET /v1/invoices/{id}/claims`). Its **Payments** say how and who paid ("Transfer from Xenos cloud"), who counted it by name ("Confirmed by Ada" for a claim, "Matched by Ada" otherwise), the date and the receipt's number, never a payment's raw reference or a member's id (`method`, `claimed`, `by_name`, `payer` on each payment, the payer masked as the customer is).

## 7. The money log

### 7.1 Kept tables

A data table can be marked **kept** by Taskiem. In a kept table:

- rows are written only by Taskiem's own writers (the money log, matching);
- the table page, the rows API, chat and workflows can read, search and export, but not add, change or delete rows; `table.edit` does not change that;
- the columns cannot be changed or the table deleted while the feature that keeps it is on;
- a business that brings its own Xenibase project could still edit rows there, outside Taskiem; the table's page says so.

### 7.2 `money_log`

One row per movement, inserted once, never updated:

| Column | Notes |
| --- | --- |
| `entry_id` | Taskiem's id, unique (the writer checks before inserting, as data tables offer no unique constraint) |
| `occurred_at`, `recorded_at` | When it happened at the rail; when Taskiem wrote it |
| `direction` | `in` or `out` |
| `kind` | `payment`, `account_credit`, `payout`, `refund`, `pos_sale`, `fee`, `statement`, `cash`, `expense`, `correction` |
| `amount_kobo`, `fee_kobo`, `currency` | Integer minor units |
| `status` | `settled`, `pending`, `failed`, `reversed`, as the rail reported at the time; a later status is a new row naming the first |
| `channel` | The connection (`paystack/main`) or `upload`, `cash` |
| `reference` | The rail's reference, or ours |
| `payer` | Name and account as the rail reports them; `personal` |
| `source` | `event`, `lookup`, `upload`, `entered` |
| `corrects` | The `entry_id` a correction or later status refers to |

Readers take the latest row per movement, as `pos_sales` readers do.

### 7.3 Where rows come from

- **Every connected rail's normalised events** (`payment.received`, `payment.returned`, `virtual_account.credited`, `payout.settled`, `.failed`, `.reversed`, `pos.sale`), whether or not a workflow listens. Each rail connection gets the log's own intake: a remote subscription where the rail allows it (as Xenibase does), polling where it offers lookups (as storefront payments poll Paystack), otherwise the URL on the connection page. Built: each prod connection of a rail with events carries `money_log_webhooks` in `GET /v1/connections` (one address per trigger its events come from, under `TASKIEM_HOOKS_URL`, with the events, how deliveries are verified, the manifest trigger's `title` and `where`, and `poll_minutes` when Taskiem also polls; remotely registered triggers are left out, and an address that would carry a secret shows a placeholder instead), shown under **Webhook for the money log** below the Connections page's list.
- **POS sales** from `moniepoint_pos@1` and `opay_business@1`, alongside the `pos_sales` rows they already write.
- **Payouts Taskiem makes** (Run payroll, Pay a list, refunds) through the same events.

### 7.4 Rows people add

- **Statement upload.** A form takes a statement as a CSV in **one common format**: the columns date, description, amount (money in positive, out negative, in naira), and optionally reference and balance. A file with other column names can be uploaded once its columns are matched to these on the form, and the match is remembered per channel. Each line becomes a `statement` row, skipped when a row with the same channel, reference, date and amount exists. Formats specific to one bank can follow from Tally's parsers.
- **Cash and expenses.** From a form or chat ("spent 12,000 on diesel"): `cash` or `expense` rows with a vendor and category, marked `entered` and attributed to the person.

## 8. Matching

### 8.1 Exact

A payment is matched without asking anyone when its reference is one Taskiem issued:

- a one-time account's reference: that invoice;
- a payment link's `payment_id`: that invoice or order;
- a customer's permanent account (`virtual_account`): that customer's oldest open invoice, then the next, with the rest flagged as credit.

### 8.2 Suggested

Any other money in (a bank transfer with "PAYMENT" as its narration, a POS sale, a statement line) gets up to three suggestions among open invoices and orders, ranked by Tally's features (amount, payer name against customer name, days since the invoice), each with its reason ("same amount, payer 'ADA OBI' matches the customer, two days after INV-0104"). A business can turn on **automatic matching**: a suggestion scoring above the threshold (from Tally's scoring, tuned in T5) is then matched without asking, recorded as `how: suggested_auto` with its reasons, and can be undone like any match. It is off by default. Below the threshold, or with it off, a person confirms in the web app or with one tap in chat. A rejected suggestion is not offered again.

### 8.3 The matches table

`money_matches`, a kept table: `match_id`, `entry_id`, `target` (`invoice:INV-0104`, `order:AK-7QX4KD`), `amount_kobo`, `how` (`exact`, `suggested`, `suggested_auto`, `manual`), `by`, `reasons`, and `undoes` for an undo. An invoice's `paid_kobo` is the sum of its matches not undone.

## 9. Leaks, summaries and exports

### 9.1 Leaks

| Leak | First version |
| --- | --- |
| Money in with nothing to match, after a day | Yes |
| Invoice overdue | Yes |
| Duplicate (the same reference and amount twice on one channel) | Yes |
| Overpayment, and money for a void invoice | Yes |
| Fee above the agreed one, against a rate the owner sets per connection | Yes |
| Short or late settlement | Later: needs each rail's settlement report as a capability |
| Customer debited, business never credited | Later: rail by rail, where a lookup shows it |

Each leak is shown in naira, can be assigned, and is closed as recovered (with the amount), written off or not a leak. The total recovered is shown on the Money page.

### 9.2 Summaries

- **Daily in chat** to the owner: money in, settled and pending, by channel, invoices paid, leaks opened.
- **A Money page** in the web app: the period's money in and out, settled versus pending, by channel, the effective fee rate, open leaks and the amount recovered.

### 9.3 Exports

Monthly by email, and on demand from the Money page: the log, invoices and an accounting journal (Tally's format). A VAT summary is not needed at launch and follows later.

## 10. What comes from Tally

| From Tally | Used for |
| --- | --- |
| The eight exception definitions | §9.1 (five first) |
| The matching features and scoring | §8.2 |
| Fee and take-rate calculations | §9.1, §9.2 |
| Statement parsers | §7.4 |
| Journal export format (and later VAT) | §9.3 |
| Its invoice lifecycle and user stories | §5, and the acceptance cases of T3 to T6 |

Tally's code is the team's own and may be copied in; it is adapted to Taskiem's conventions (kobo, sealed personal data, the egress guard), with its tests.

## 11. Milestones

Sizes: S up to a week, M one to two weeks, L two to four weeks, for one engineer.

### T0: decisions and rail facts (people, alongside T1)

| Item | Owner | Blocks |
| --- | --- | --- |
| Accept decision 0045, including the amendment to 0039 | Founders | T4 |
| For iswallet, Flutterwave, Paystack and OPay, the facts of §4.2 from their public documentation | Engineering | Done 23 October 2026 (§4.3), with questions left for each rail |
| Ask iswallet, OPay, Flutterwave and Paystack the questions in §4.3 | Whoever holds each relationship | iswallet's mapping in T1; the help text of §6.3 |
| Whether customers may pay part of an invoice by default | Founders | T4 (§6.6 proposes off) |
| ~~Which bank statement formats to support first~~ | Founders | Decided 2026-10-23: one common CSV format, with the columns matched on upload (§7.4) |
| ~~Whether VAT exports are needed at launch~~ | Founders | Decided 2026-10-23: not at launch (§9.3) |
| ~~Who pays the rail's fee for an account~~ | Founders | Decided 2026-10-23: configurable per business and per invoice (§6.5) |
| ~~Whether a business can turn on automatic matching~~ | Founders | Decided 2026-10-23: yes, off by default (§8.2) |

### T1: `collect_transfer` (M)

The capability and the `payment.returned` event in `schemas/capabilities-v1.json`, with the `on_late`, `on_wrong_amount` and lifetime facts in the mapping; the SDK's types; `GET /v1/capabilities` listing it. The rail actions it needs, from §4.3:

- Paystack: a new action for `POST /charge` with `bank_transfer`, and `bank.transfer.rejected` mapped to `payment.returned`; readiness noting that Paystack must turn Pay with Transfer on.
- Flutterwave: a new action for a dynamic account (`/v3/virtual-account-numbers`, `is_permanent: false`), its `charge.completed` already mapped to `payment.received`.
- OPay: the connector's first capability block, mapping `create_bank_transfer_payment` and its payment callback.
- iswallet: mapped once its answers to §4.3's questions arrive; until then it does not declare the capability.

**Done when:** each mapped rail passes conformance on recorded fixtures; a retried issue returns the same account; a payment into it produces `payment.received` with its `payment_id`; a returned transfer on Paystack produces `payment.returned`.

**Built** (T1): `collect_transfer` and `payment.returned` in `schemas/capabilities-v1.json`; the `transfer` facts in connector/v1 (required for `collect_transfer` by rule 16, refused elsewhere); `await_payment` waiting on a `collect_transfer` payment as on a payment link; the SDK's `collect.transfer`; the catalogue's "take payments by bank transfer". Rails:

| Rail | Action | Class | Late | Wrong amount | Lifetime (minutes) | Events |
| --- | --- | --- | --- | --- | --- | --- |
| Paystack | `pay_with_transfer` (`POST /charge`, `bank_transfer`); a reused reference reads the charge back (`GET /charge/:reference`) | idempotent | returned | returned | 15 to 480, default 480 | `payment.received` (`charge.success`), `payment.returned` (`bank.transfer.rejected`) |
| Flutterwave | `create_dynamic_account` (`POST /virtual-account-numbers`, `is_permanent: false`) | unsafe (no lookup by `tx_ref`) | unknown | excess returned | 1 to 87,840, default 60 | `payment.received` (`charge.completed`, by `tx_ref`) |
| OPay | `create_bank_transfer_payment`, its first capability block, with `get_payment` | idempotent | unknown | unknown | 1 to 30, default 30 | none yet |

Differences from the plan above:

- **iswallet was not mapped** until its guide of 27 October documented one-time accounts (`type: dynamic`); they are now `collect_transfer` (unsafe: not idempotent; on late: credited; Taskiem's window, 1 to 1,440 minutes, default 60; `payment.received` by its `tot_` reference), in [iswallet account numbers](iswallet-account-numbers.md) I2.
- **OPay's payment callback is not mapped** to `payment.received`: its amount's unit is unconfirmed, so a payment is confirmed with `get_payment` and `await_payment` does not run on OPay.
- **Paystack's `bank.transfer.rejected` has no documented example body**: it is read like Paystack's other charge events (`data.reference`, `data.amount`) with reason `other`, to confirm in sandbox. Whether Paystack sends an event when it refunds a late transfer is not documented.
- **Flutterwave's expiry** is counted from when the request was sent, since its `expiry_date` carries no time zone; amounts are sent in naira, as its examples show.
- **The readiness note for Paystack** (Pay with Transfer must be turned on) is in the capability's notes and the step's error, not yet on the connection page: readiness changes come with T4.

### T2: kept tables and the money log (L)

Kept tables in data tables; `money_log` and its writer; the log's intake per rail connection (remote subscription, polling or URL); POS rows; payouts Taskiem makes.

**Done when:** every event from a connected rail writes exactly one row whether or not a workflow listens; a replayed or duplicated event writes none; no person or workflow can change a row through Taskiem (tests on the page, the API, chat and the tables connector).

**Built** (T2): migration 00200 (`money_entries`, inserted once and never changed, keyed by connection, event and reference) and `engine/moneylog` (the writer, and the copy to the kept `money_log` table); migration 00201 and `engine/datatables` kept tables (`kept_by`, `EnsureKept`), refused for writes and schema changes on the tables page and API, in chat, as a storefront's catalogue, and in workflow steps (checked in the worker on the resolved input, so a table named by an expression is refused too); the normalised event `pos.sale` for `moniepoint_pos@1` and `opay_business@1`; the poller asks every active prod connection whose triggers it can poll ([money log](../money-log.md), [kept tables](../data-tables.md#kept-tables)). Differences from §7:

- **The record of reference is `money_entries` in Taskiem's database**, and `money_log` is its copy, as T3 did for payments: data tables have no unique constraint, so "exactly once" is kept where one exists. The copy looks for an entry by its id before inserting it and carries a key derived from the id, so a lost answer does not copy it twice.
- **Each status is its own entry**, keyed by its event (`payout.settled`, then `payout.reversed` naming it); a POS sale's status is part of its key (`pos.sale.settled`).
- **Only prod is recorded**; sandbox and staging events are not the business's money.
- **Remote subscriptions for the log** are not needed for any rail today: no rail registers webhooks remotely. Paystack is polled; the others need the URL set in their dashboard.
- **OPay deliveries are decrypted before they are read** as events (the trigger's enricher now runs for the normalised event too).
- **Not recorded yet**: payouts a rail settles at once with no event after (no event reaches Taskiem), and refunds (the capability set has no refund event).

### T3: invoices (L)

The record, numbering, statuses, `invoices@1`, the Invoices pages (list, new, detail, void), and the `send-invoice` template.

**Done when:** an owner creates and sends an invoice from the web and from chat; no action or page can set `paid`; a voided invoice takes no new account.

**Built** (T3): migration 00197 (`customer_invoices`, `customer_invoice_settings`, `customer_invoice_payments`: the table `invoices` is Taskiem's own billing); `engine/invoicing` (numbering from a locked counter, drafts, sending by SMS and email with the page link, voiding, payments recorded and undone, the `invoice.paid` signal, the hourly overdue check); `invoices@1` (`create`, once per step key; `send`; `get`; `void`; `notify_customer`); `/v1/invoices` and `/v1/invoice-settings` with `invoice.read` and `invoice.manage`, customers masked unless revealed; the web app's Invoices pages and settings; the invoice's page at `/i/<token>` on the form host, read-only, in every theme; chat's `invoice <name> <amount> [for <what>]`; the `send-invoice` template ([invoices](../invoices.md)). Differences from §5:

- **Payments live in Taskiem's database**, in `customer_invoice_payments`, inserted and never changed (an undo is a row naming the payment). The database computes an invoice's status, `paid_kobo` and `paid_at` from them; no role may write those columns. The money log's `money_matches` (T2, T5) will mirror these rows for the owner rather than be the source of an invoice's status, so the invariant holds in one database.
- **Overdue is a status of its own**, computed from the due date (Lagos time) whenever the invoice is touched and by the hourly check; a part-paid invoice past its date shows overdue, with what was paid.
- **Sending was by SMS and email only**: T4 added WhatsApp and Telegram with the Pay by transfer button.
- **The page showed no payment options**: T4 added them.
- **Chat understands the English command words** (`invoice`, `bill`); its replies are in all five catalogues (four as unreviewed drafts). The other languages' command words come with T8.
- **The template's keywords avoid the word "invoice"** for now, so the offline builder still picks the follow-up template for "chase an unpaid invoice"; T8 settles the builder and its evals.
- **Editing a draft without `pii.reveal`** asks for the customer's details again, since the API returns them masked; the payments connection is typed by name, not picked.

### T4: paying an invoice (L; needs T1, T3)

The invoice page, the inbox request and issuing, the countdown and new numbers, `collect_link` on the page, the chat buttons and the 0039 amendment, the caps of §6.3.

**Done when:** a customer pays an invoice by transfer from the page and from WhatsApp on each T1 rail in sandbox; a transfer after expiry still pays the invoice; a sixth request in an hour shows the current account.

**Built** (T4): migration 00198 (`customer_invoice_accounts`, one row per account or link with the payment id derived before the rail is asked; `customer_invoice_requests`, the page's and chat's queue; `taskiem_public_invoice_request` and `taskiem_public_invoice_payment` for the public role); `engine/invoicing` `Issue`, `Drain` (every second) and `CheckPayments` (every 30 seconds, `get_payment` on each account still waiting, counted exactly and once, then `invoice.paid`; each pass claims the accounts it looks up, so api replicas split them, and runs in a loop of its own so a slow provider never holds back `Drain`), over `RegistryRails` (the tenant's prod connection, its vault credentials and the egress guard); the page's **Pay by bank transfer**, **Get a new account number**, **Pay by card** and part-payment amount, refreshing itself without script ([invoices](../invoices.md#paying-from-the-page)). Differences from §6:

- **Payments are found by polling `get_payment`**, not by events: OPay maps no event yet and webhooks need setting up per business. Events can be added in T5 without changing what is counted.
- **The business pays the fee** whatever the setting says: no T1 rail documents its dynamic-account fee in a form Taskiem can show as a line. The setting is stored for when they do.
- **Paystack needs an email**: a customer without one is sent as `invoices+<number>@<page host>`.
- **The limits are checked twice**: by the public function when the page asks, and by `Issue` (which also refuses part amounts the invoice does not take).
- **Chat** (migration 00199, `api/invoice_chat.go`, `engine/invoicing/chat.go`): `send` also queues the invoice on WhatsApp or Telegram when the customer's phone opted in to the business there (0039's reach book; the same per-person limit as SMS), with **Pay by transfer** and **Open invoice**. A button carries a signed code naming the action, business, invoice and contact, and works only from that contact, for an invoice sent to their phone, while they have not sent STOP; the answer gives the account with **New account number**. Everything else an outsider types still gets STOP and START only.
- **No WhatsApp template yet**: outside the 24-hour window the WhatsApp message is not sent and SMS and email carry the invoice, as the risk row in §14 says.
- **Not yet verified in sandbox** on each T1 rail; the docs page stays internal until it is.

### T5: matching (M; needs T2, T3)

Exact matching, suggestions with reasons, confirm, reject and undo in the web app and chat, `money_matches`, invoice statuses from matches, the permanent-account rule.

**Done when:** a one-time account payment marks its invoice paid with no person involved; an unreferenced transfer gets a suggestion with its reason; an undo moves the invoice back and leaves both rows.

**Built** (T5): migration 00202 (payments name their money log entry; `money_suggestions`; `money_match_state`; `auto_match` in the settings); `engine/matching` (exact matches from one-time accounts and links, scored suggestions with reasons, automatic matching, confirm, reject, match by hand); `/v1/money/suggestions` and `/v1/money/entries/{id}/match`; matches copied to the kept table `money_matches` ([matching](../matching.md)). Differences from §8:

- **A match is a row of `customer_invoice_payments`**, as T3 built it, naming the entry it counts; `money_matches` is its copy, as `money_log` is of the entries. One entry counts towards one invoice at a time, checked under a lock on the entry.
- **An undone payment may count again.** 00197's unique index made a payment count towards an invoice once ever, so an undone match could not be redone; it is replaced by a check under a lock.
- **The score is Taskiem's own**, not Tally's: amount, a reference naming the invoice, the payer's name against the customer's, and days since sending, with fixed weights listed in [matching](../matching.md). Automatic matching needs 85 and a 15-point lead.
- **Reasons never quote a name**, since they are stored and shown as they are.
- **Not yet**: storefront orders (matched by their own payment check), and the permanent-account rule (no customer's permanent account is linked to invoices yet).

### T6: leaks, statements, cash and expenses (M; needs T5)

The first five leaks, their lifecycle and the amount recovered; statement upload for the first formats; cash and expense entry; `chase-overdue-invoices` and `invoice-paid-receipt`.

**Built** (T6): migration 00204 (entries' description, vendor, category and who entered them; `money_statement_formats`; `money_fee_rates`; `money_leaks`); `engine/moneylog` statements (the common format, a bank's own columns matched once and remembered per account, money in and out in one column or two) and cash and expenses; `engine/leaks` (the first five leaks of §9.1, as six kinds, every 15 minutes; assign, close as recovered, written off or not a leak; resolved by itself when the cause goes away); `/v1/money/leaks`, `/fee-rates`, `/statements`, `/entries` ([leaks](../leaks.md), [money log](../money-log.md#statements-cash-and-expenses)). Differences from §7.4 and §9.1:

- **A file with any unreadable line adds nothing**, so a wrong match of columns cannot fill the log with wrong lines; the answer lists the lines and why.
- **The first statement formats are the common one and any bank's columns matched to it**; formats parsed from a bank's own export without matching (Tally's parsers) can follow.
- **"Overpayment, and money for a void invoice" are two kinds** (overpaid, void_paid), and money for a void invoice is not also "money in with nothing to match".
- **POS sales and cash are not "money in with nothing to match"**: they are takings, not money owed.
- **A duplicate is one movement reported as two kinds of event** on one connection (a credit to a customer's account number is known by its `credit_id`, since the reference is the account's); the log already keeps each event once, and statement lines without a reference repeat by nature.
- **Leaks use the invoice permissions** (`invoice.read`, `invoice.manage`) for now.
- **Expenses in chat**: "spent 12k on diesel at Total", "expense 5000 fuel", "cash in 20,000 till", confirmed with Yes and recorded once; categories from a short word list.
- **`invoice-paid-receipt` runs hourly** over invoices paid in the last 3 hours, because nothing starts a run when an invoice is paid (the `invoice.paid` signal only resumes runs waiting on it); `chase-overdue-invoices` runs daily. Both use a new read-only `invoices@1` action, `list`. Their keywords are only "chase" and "receipt" so the offline builder's other cases are not taken over.

### T7: summaries and exports (M)

The daily summary, the Money page, monthly exports (log, invoices, journal).

**Built** (T7): `engine/moneyreport` (a period's summary, each movement counted once at its latest status; the money log, invoices and a balanced double-entry journal as CSV, guarded against formulas); `GET /v1/money/summary` and `/v1/money/exports/{log|invoices|journal}`, audited; the web app's **Money > Overview** with a period picker, totals, by channel and the three downloads (Leaks moved to `/money/leaks`); `engine/moneydigest` and migration 00205 (`money_digests`, sent once per business and period): yesterday's money in chat to owners after 08:00 Lagos, and last month's by email on the 1st after 09:00 ([money reports](../money-reports.md)). Differences from §9.2 and §9.3:

- **The monthly email links to the exports** instead of attaching them: Taskiem's mail has no attachments, and the link needs a sign-in.
- **Summaries go to owners only**, with no opt-out yet (the notification settings have no money group).
- **Outside WhatsApp's 24-hour window** the daily summary goes as the `taskiem_alert` template, cut to one line.
- **The journal's accounts are fixed names** (Accounts receivable, Sales, Money in to identify, Bank: <channel>, Expenses: <category>, …); no chart of accounts is set per business, and no VAT export.

### T8: templates and AI (S)

Start page entries, the AI builder's knowledge of invoices and the log (an `invoice` request uses `invoices@1`, never a data table with a status column), eval cases, `invoice-follow-up` superseded.

**Built** (T8): the builder's instructions gain rule 17 (invoices to customers are `invoices@1`'s, sent, chased and receipted with its actions, paid only by payments counted towards them and waited for with a `signal` step on `invoice.paid`; never a data table with a status or paid column, never a payment link or account number made per invoice) and rule 12 describes the money log's kept tables, `money_log` and `money_matches`, with their columns, to read and never write; "billing" and "owe" reach `invoices@1` in retrieval, and the best starting template brings its connectors' schemas; the builder warns of a proposed invoice table with a status (`invoice_as_table`) and never proposes the money log's tables. Templates can `require` words (or phrases) a goal must name: the three invoice templates require "invoice" (`send-invoice` also "bill a customer", "bill a client" or "bill someone"), which makes them distinctive and adds 8 to their score, and their keywords now include "invoice" (`send-invoice`), "overdue", "unpaid", "remind" and "nudge" (`chase-overdue-invoices`) and "receipts" (`invoice-paid-receipt`). `invoice-follow-up` is superseded by `chase-overdue-invoices`. Seven builder eval cases in `evals/builder/invoices.jsonl` (an invoice sent on WhatsApp, a customer billed, overdue invoices chased, a receipt when paid, who paid from the money log, money not matched, POS totals from the log), and the offline baseline regenerated ([AI](../ai.md#what-it-does), [templates](../templates.md)). Differences from §11's T8:

- **The data-table check is a warning, not a correction.** A proposed table named with `invoice` and a status or paid column is flagged for the reviewer, as the other table warnings are; it is not fed back to the model, and an existing table, or one named otherwise, is not checked. A hand-made payment link per invoice is in the instructions only: from the definition it cannot be told from a storefront's link per order.
- **The money log in the eval runs without data tables**: the eval's context has no tables, so the model is told the log's tables may be read before they appear in its context.
- **`sme-chase-unpaid-invoice` expects `invoices@1`**, no longer a wait and a branch: with invoices in Taskiem, "remind them if they have not paid" is `chase-overdue-invoices`.
- **Invoice requests naming another system** (a Remita RRR paid, an invoice in MySQL or a billing system) now meet the invoice templates too; the offline heuristic then starts from one, which moved its ungated connector recall on two such cases from 0.33 to 0. Over the 249 cases the old baseline shares, the gated measures did not move and connector recall went from 0.537 to 0.536, step recall from 0.744 to 0.741 and trigger accuracy from 0.554 to 0.550 (cases that started from `invoice-follow-up` now start elsewhere or from nothing).

Also built for T8 (Start page and chat):

- **Get started** (`/start`) has a "Get paid and see your money" list beside the checklist: **Send your first invoice** (`/invoices/new`, for `invoice.manage`) and **See your money** (`/money`, for `invoice.read`). They are links, not checklist steps, since not every business invoices: the checklist and its count (`GET /v1/onboarding`) are unchanged. `send-invoice` and `chase-overdue-invoices` are starter templates, third and sixth, so both are among the first six cards ([onboarding](../onboarding.md#getting-started)).
- **Chat command words in Pidgin, Yoruba, Hausa and Igbo** for an invoice, an expense, cash in and cash out, and each language's word for "for", are new intents in `engine/lang/intents/<language>.json` (`invoice`, `expense`, `cash_in`, `cash_out`, `for_words`), matched like the other commands (without case or accents, after a polite word, in the person's language), and read by the same parsers as English. English's words work in every language. An expense or cash word counts only with an amount right after it, so ordinary chat that starts with it is left to the model as before. All the words are unreviewed drafts ([languages](../languages.md#how-it-works)); Yes and No were already in every word list.

## 12. Order and timing

| Order | Milestone | Why here |
| --- | --- | --- |
| 0 | T0 | Rail facts decide T1's mappings and §6.3 |
| 1 | T1 | Small, and everything about paying depends on it |
| 2 | T3 | The record the page and matching need |
| 3 | T4 | The visible feature: an invoice the customer pays by transfer |
| 4 | T2 | The log; can run beside T3 and T4 with a second engineer |
| 5 | T5 | Needs the log and invoices |
| 6 | T6, T7 | Built on the log and matches |
| 7 | T8 | Last, over what exists |

About 12 to 16 weeks for one engineer; 8 to 10 for two, one on T1, T3, T4 and one on T2, T5.

## 13. Testing

| Level | What | Where |
| --- | --- | --- |
| Capability conformance | `collect_transfer` on each rail's fixtures; the event carries the reference | `engine/conntest`, `connectors/<rail>/testdata` |
| Exactly once | A lost answer when issuing returns the same account; an event delivered twice writes one log row and one match | `engine`, `e2e/` with rail fakes |
| Kept tables | No write through the page, API, chat or the tables connector; corrections as new rows | `api`, `engine/datatables` |
| Invoices | Statuses only from matches; void; numbering under concurrency | `api` |
| Paying | Expired account still pays; underpayment, overpayment, two accounts, paid and void invoices; caps | `e2e/`, Playwright for the page |
| Chat | Buttons work only for the contact's own open invoice of that business; other text gets the fixed answer | `engine/reach`, `api` |
| Matching | Exact, suggested with reasons, reject remembered, undo | `engine` |
| Templates | Every new template on every capable rail | `templates/templates_test.go` |

## 14. Risks and open questions

| Risk or question | Mitigation or owner |
| --- | --- |
| A rail refuses transfers after expiry and returns them slowly; the customer thinks they paid | The page and chat say the time clearly, and a refused late transfer is the rail's to return; T0 records each rail's behaviour and the help text names it |
| A rail charges for each account issued | The caps of §6.3; T0 records the fee; the owner is told which rail is cheaper per payment |
| WhatsApp needs an approved template for an invoice with buttons outside the 24-hour window | A utility template submitted in T4; until approved, the message goes by SMS with the page link |
| Kept tables in a business's own Xenibase project can be edited there | Said on the table's page; the guarantee is against edits through Taskiem (0045) |
| Matching a permanent-account payment to the wrong invoice | Oldest first is the rule; an undo moves it, and the owner can match by hand |
| A business passing the fee on when the rail's fee is a percentage of what arrives | Offered only with the business paying (§6.5) |
| Automatic matching attaching a payment to the wrong invoice | Off by default; the threshold is tuned on Tally's data in T5; every automatic match shows its reasons and can be undone |

## 15. Out of scope

Working capital and anything a lender needs, double-entry accounting, tax filing, VAT exports at launch, an accounting system or ERP (exports only), holding customers' money, and multi-currency invoices beyond NGN at first.

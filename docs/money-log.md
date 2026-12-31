# The money log

The money log is a business's record of every movement of money on its connected payment services: payments received, credits to its accounts, payouts and what became of them, refunds to customers, and sales on its POS terminals. Taskiem writes each movement once and nobody changes it, following [decision 0045](decisions/0045-tally-in-taskiem.md). It is what invoices, matching and summaries will be built on ([build plan](spec/invoices-and-money-log.md), T2).

## What is recorded

Every event a connected payment service sends Taskiem in its prod connections, whether or not a workflow listens to it:

| Event | Entry |
| --- | --- |
| `payment.received` | Money in, a payment, settled. Where the account number paid into takes more than one transfer (iswallet's one-time numbers), each transfer is its own entry, known by the service's id for it (`credit_id`); the entry's reference is still the number's |
| `payment.returned` | Money in that the service sent back to the payer (paid late, or not the amount asked), reversed |
| `virtual_account.credited` | Money in to a customer's account number (a student's, for a school), settled: what the payer sent, the service's fee where it reports one, and the payer's name and account where given. The entry's reference is the account's; each payment into it is its own entry (known by the service's id for the credit) |
| `payout.settled`, `payout.failed`, `payout.reversed` | Money out, a payout, with its outcome |
| `refund.pending`, `refund.processed`, `refund.failed` | Money out, a refund of a payment to the customer: pending, settled (it went out) or failed (the money stayed). The entry's reference is the payment refunded; its note names it, with the service's own refund reference when the event gives one. Paystack sends these |
| `pos.sale` | A sale on a POS terminal (Moniepoint, OPay Business): approved, pending, declined or reversed, with its fee where the service gives one |

Payments that Taskiem finds by asking the payment service (an invoice paid into its one-time account number) are recorded too, as the same entry the service's own event would make.

A payout that a workflow makes (pay a bank account, a wallet or a mobile money number) and that the service answers as settled there and then is recorded when the step finishes, as the same entry the service's `payout.settled` event would make, so the event, if it comes later, adds nothing. A payout answered pending is recorded when its event comes; one answered failed moved no money and is not recorded.

Sandbox and staging connections are not recorded: the log is the business's real money.

## How each movement is recorded once

An amount is never negative in the log: which way money went is the entry's direction. A service that reports a negative amount or fee is not believed and the sign is not dropped: the movement is recorded with no amount and a note of what was sent, counts nowhere, and waits in **To match** for a person to check with the service.

A movement is known by where it happened (the connection, such as `paystack/main`), what was heard (the event) and the service's reference. A credit to a customer's account number is known by the account's reference and the service's id for that credit, since one account takes many payments; so is a transfer into a one-time number on a service that refuses no second transfer into it (iswallet), so two transfers into one number are two entries and neither is lost. The same event sent twice, sent and also found by polling, or found by asking, is one entry. A later status is a new entry that names the first in `corrects`: a payout that settled and was then reversed has two entries.

A payment is also heard without the service's id for the transfer: when Taskiem asks about it by its reference alone, or in entries written before transfers into one-time numbers had ids. Such an entry and the same transfer heard later with its id are one entry: the id-less entry stands for it unless the service's own times put the transfer more than five minutes after that entry's, which makes it another transfer into the same number. A transfer with no time of its own is taken as the same, so no transfer is recorded twice; the cost is that a second transfer within five minutes of a first recorded without an id is not told apart.

If Taskiem cannot record an event, it answers the payment service with an error, so the service sends it again.

## Hearing from each connection

- **Webhooks:** on the Connections page, each prod connection of a payment service shows its address under **Webhook for the money log**, with where to paste it in the service's dashboard. Paystack takes one address per account: paste the payments one, which also carries refunds; transfers still arrive because Taskiem checks Paystack every few minutes.
- **Polling:** for Paystack, Taskiem also asks for new payments and transfers every few minutes, for every connected account, so a business that never set the webhook up is still recorded. The first look starts when the connection is made; nothing earlier is replayed. Refunds are not polled: they arrive only through the webhook.

## Accounts paid

Taskiem remembers the bank accounts a business has paid, so an approval to pay one it has never paid can say so. A changed account number on a supplier's invoice, or a new staff member's account slipped into payroll, is a common way money goes astray; the warning asks the person approving to check before the money leaves.

- **What is remembered:** each account a workflow's payout step (`pay_bank`, and each account in a `pay_many` batch) sent money to in prod, whether the service answered settled or pending, with the bank's code. One the service answered failed moved no money and is not remembered, nor is an account in a batch whose own transfer failed. Sandbox and staging payouts are not remembered.
- **How:** not the account number. Each account is kept as a pseudonym made from its digits with the business's own key, the way personal data is sealed, so the table means nothing without that key and another business's payments say nothing about this one's (`payout_accounts`).
- **The warning:** an approval in prod whose subject names an account (`account_number`, else `nuban` or `account`) that the business has not paid shows **First payment to this account**: a chip on its card on Approvals, the line under it in Home's Needs you, and a note in the confirm sheet. Where both the approval and the remembered payment have a bank's code, they must agree: the same ten digits at another bank are another account. `GET /v1/approvals` gives it as `first_payment`.
- **Lists:** an approval whose subject has `accounts` (a list of `{account_number, bank_code}`: riders' weekly pay, pay a list) says first payment when any of them was never paid. The approver sees an account masked to its last four digits, and a list as how many (paying people H7).
- **Not yet:** payouts made before this was added are not remembered, so the first approval to each account after it says first payment; payments made outside Taskiem (the bank's own app) are not known; WhatsApp and Telegram approvals do not show the warning yet.

## Payments to people: what for, and the fee

A payout that pays one of Taskiem's own payments to a person (Pay in Tools and the chat, [paying people](spec/chat-pay-people.md)) is recorded with what the payment was for as its category: *delivery*, *wages*, *bill*, *refund*, *stock bought*, or the payer's own word for other; reports and the journal split by it (*Payouts: Delivery*). Its fee is not on the payout's line: it is a line of its own, kind `fee`, category *bank charges*, written when the provider reports it as the payment ends. A fee already on the payout's own line (the rail's answer heard before the payment knew its payout) is not written again, so it is counted once. A paid payment the bank later sends back (`payout.reversed`) turns *reversed* on the payment too; its fee line stands (the business bears the fee), unless the rail says the fee came back (the reversal's `fee_kobo`): a line of that much, reversed, then names the fee's line.

A purchase of airtime, data, electricity or TV ([bills](spec/bills-airtime.md)) is a payment too: its payout is the bill payment (`pay_bill`'s `payout_id`, the `bill_payment.*` events recorded as `payout.settled`, `.failed` and `.reversed` on its channel), its category *airtime* (airtime and data), *utilities* (electricity) or *subscriptions* (TV), and its fee a line of its own, *bank charges*, as for a payment to a person.

## POS terminals: sales, withdrawals and payouts

- **A withdrawal is not a sale.** A customer who withdraws cash at a terminal pays by card and takes the same money from the till. It is recorded as `pos_withdrawal` (event `pos.withdrawal`), shown apart as **Cash given out at your POS**, and is in no figure of money in. The charge the shop took for it is not in the service's event, so it is recorded by hand as cash in. Moniepoint tells withdrawals apart; OPay's documentation names no type for them, so on OPay they are still recorded as sales.
- **A payout of sales is not new money.** When a POS or payment company sends the day's sales to the bank, the sales were counted as customers paid. The statement's line is explained as **A payout of our sales** ([matching](matching.md#money-that-is-not-for-an-invoice)) and shown apart as **Payouts of your sales**. A terminal or service that is not connected has no sales in the log: its payout is then the only record of them and stays money in.
- **Terminals by name.** The Overview's **By terminal** totals each terminal's sales, withdrawals and fees in the period. Someone with `invoice.manage` gives a terminal a name, such as *Counter 1* (`PUT /v1/money/terminals`, audited).

## Payouts to the business's bank

Payment companies hold what customers paid and send it to the business's bank in payouts. Taskiem keeps each one, following the [reconciliation plan](spec/reconciliation-plan.md) (R1 and R2), and shows it on **Money › Paid to your bank**. The company's word is the answer; no bank statement is asked for.

- **Never money in.** The sales in a payout were counted when customers paid. A payout is kept beside the log (`money_settlements`, `money_settlement_payments`), not in it.
- **How it is known.** Paystack and Flutterwave are asked every 3 hours. Monnify tells Taskiem of each one as it is paid, if its Settlement URL points here.
- **What a payout says:** when, how much customers paid, the company's charges, what else was taken off, its number, and the sales in it. A payment in it that the log never heard of is counted: "1 payment in it is not in your records".
- **Where it went.** Flutterwave can pay into the business's balance with it; the page then says "your Flutterwave balance", not the bank.
- **I didn't get this.** Someone with `invoice.manage` says a payout did not arrive. It is a [leak](leaks.md) until they say it has, and the page gives the words to send the company. Both are audited.
- **Still held.** Payments in no payout yet, before charges, for the companies that list their payouts and are still connected.
- **A payout whose sales cannot all be read** (the company does not give them yet, or there are more than one read holds) holds up no other: the page says so, and only a sale that could be in it, by its date, is left out of what is still held.
- **Failed, then sent again.** A failed payout is something to ask about until at least half its payments are in a later one (one may have been refunded in between), or, where the company lists none for it, until the same amount is paid within two weeks; it then reads **Sent again**. It is a leak only once the payments of both were asked for.
- **Disconnected.** Of a company no longer connected, the page says since when nothing was heard. What it held is not shown, a payout that was to come reads **Not known yet**, and a leak about a late one closes with that as its note.

API: `GET /v1/money/settlements` (`before` for older), `GET /v1/money/settlements/{id}`, `POST /v1/money/settlements/{id}/missing` with `{"missing": true}`. People with `invoice.read` can see them. Public holidays announced late are added by staff in the [operator console](operator-console.md#public-holidays).

### Terminals paid sale by sale

OPay and Moniepoint pay each terminal sale into the business's own account with them, so there is no payout. The same page shows each **day of sales** under **Into your OPay account** (**OPay terminals** in the phone app), read from the log:

- **A day** is what customers paid, cash given out, the charges, and what reached the account. Sales not finished are counted apart. Moniepoint does not tell its charges, so its days say **Before charges**.
- **I didn't get this** is said of one sale, by someone with `invoice.manage`. It is a [leak](leaks.md) until they take it back or the company reverses the sale.
- **Sales no notice brought.** OPay is asked every 3 hours for each terminal's sales (the `list_sales` capability): 28 days back at first, never before it was connected, then the last five days again. One found is recorded once (`source` is `lookup`), and the owners are told, once a day. Each terminal is read by itself: one that cannot be read is named on the page and does not hold up the others. Only a terminal the log has already heard of can be asked about. Moniepoint has no such list.
- **Sales taken back without a notice.** OPay's list has only sales that stand. One the log has as paid that is no longer in it is asked about by itself (the `get_sale` capability), a day and four days after it was made; if OPay no longer says it was paid, it is recorded as reversed and the owners are told.

API: `GET /v1/money/terminal-days` (`before` for older), `GET /v1/money/terminal-days/{day}?channel=`, `GET /v1/money/terminal-sales/{entry}`, `POST /v1/money/terminal-sales/{entry}/missing` with `{"missing": true}`.

## Where to see it

The log is copied to a data table named `money_log`, a [kept table](data-tables.md#kept-tables): it can be read, searched and exported like any table, and read by workflows and templates, but no person or workflow can add, change or delete its rows through Taskiem. Copying happens within a minute of the entry being recorded; a business without data tables yet keeps its entries until it has them.

| Column | Holds |
| --- | --- |
| `entry_id` | The entry's id |
| `occurred_at`, `recorded_at` | When it happened at the service (when the service says), and when Taskiem recorded it |
| `direction` | `in` or `out` |
| `kind` | `payment`, `account_credit`, `payout`, `refund`, `pos_sale`, `pos_withdrawal` (cash given out at a terminal: not a sale), `statement`, `cash`, `expense` (and, later, `correction`) |
| `amount_kobo`, `fee_kobo`, `currency` | Amounts in kobo; for money a service reports in another currency (`USD`), in that currency's smallest unit, under its `currency`. Only naira is counted: such money is never matched to an invoice or order, is in no total, and waits in **To match** under its currency for a person to see |
| `status` | `settled`, `pending`, `failed` or `reversed` |
| `channel` | The connection, such as `paystack/main` |
| `reference` | The payment service's reference |
| `payer` | The payer's name and account, where the service gives them (personal data); `[erased]` once the payer is erased, the one change Taskiem makes to a row |
| `terminal`, `method` | For a POS terminal: which one (its serial), and how the customer paid (card, transfer…), where the service says |
| `settled_kobo` | What the service says will reach the bank for it, after its fee; empty when it does not say |
| `source` | `event` (the service told Taskiem), `lookup` (Taskiem asked), `step` (a workflow's payout the service answered as settled at once), `upload` (a statement) or `entered` (typed in) |
| `note`, `corrects` | A short explanation, and the entry a later status refers to |

To read a movement's current status, take its latest entry by `recorded_at`.

The log's own copy in Taskiem's database is the record of reference: the `money_log` table is a copy for reading. A business that brings its own Xenibase project can still edit the table there, outside Taskiem; the copy in Taskiem is unaffected.

## Statements, cash and expenses

**Statement upload.** A bank statement is uploaded as a CSV in one common format: the columns `date`, `description`, `amount` (money in positive, money out negative, in naira), and optionally `reference` and `balance`. A statement in a bank's own columns is uploaded once its columns are matched to these; the match is remembered for that account, so the next upload needs nothing. Banks that put money in and money out in separate columns are matched as such. A bank that writes amounts with no sign and DR or CR in a column of its own is read by that column: found by itself when every line has DR or CR (or Debit or Credit) in it, or named as **DR or CR** when matching the columns. The answer says how much of the file was money in and how much money out, so a file read the wrong way round shows at once. Dates are read day first (23/10/2026, 23-Oct-2026) or as 2026-10-23; amounts as banks write them (1,234.50, (1,234.50), 1,234.50 DR). A file with any line Taskiem cannot read adds nothing, and says which lines and why. A line already in the log (the same account, date, amount and reference) is skipped, so uploading overlapping statements is safe. Each line becomes a `statement` entry on the account named at upload, such as `gtbank/current`, attributed to the person who uploaded it. Statement lines are matched to invoices like any money in ([matching](matching.md)).

**Transfers entered by hand.** A transfer a person recorded in chat into an account Taskiem does not read (`Ada paid 2,000 transfer`, into `gtbank/shop`; [WhatsApp](whatsapp.md#the-debtor-book)) is in the log from that moment, so the customer's balance moves at once. When that account's statement is uploaded, its line for the same money is not a second payment:
- A money-in line on the same account, of the same amount and within three days of one such transfer alone, is recorded as the bank's confirmation of it: one movement, counted once in every figure, and never matched again.
- When two or more such transfers fit, or a line is of another amount but is the only line near the only transfer near it, the line waits under **Transfers to confirm** on **Upload statement**, and is not in the log until someone with `invoice.manage` chooses **Same money** (and which transfer) or **Different money** (new money, matched like any other). Uploading the statement again does not add a waiting line twice.
- A transfer no statement ever confirms stays as the person's word, as entered cash does.

**Taking out what was added by mistake.** Money a person added, cash or an expense entered by hand, a school payment posted at the desk or a line of a statement, can be taken out by someone with `invoice.manage`: **Take it out** on its page under Transactions, or **Take out** beside a whole statement under **Statements you uploaded** (the last 20). Nothing is deleted: the entry gets a later `reversed` entry, counts in no figure, and what was said it was is undone with it. A line taken out can be uploaded again. Money that counts for an invoice, an order or a sale stays until that match is undone, and a statement line that confirms a transfer entered by hand stays; so do money the bank or a payment company reported, and an entry written with something else (a sale's cash, a supplier's payment). After a cash entry or an expense is taken out, **Write it again, put right** opens the form filled in. Over the API: `POST /v1/money/entries/{id}/remove`, `GET /v1/money/statements` and `POST /v1/money/statements/{id}/remove`. Statements uploaded before this (29 December 2026) are not listed; their lines are taken out one by one.

**Cash and expenses.** Cash in, cash out and expenses are entered with an amount, a date, what it was for, and for an expense the vendor and a category; each is recorded once, attributed to the person. One amount entered by hand is at most ₦1,000,000,000; more is refused in plain words. Over the API: `POST /v1/money/statements` and `POST /v1/money/entries` (with an `Idempotency-Key`).

### From chat

Members with `invoice.manage` can record cash and expenses from WhatsApp or Telegram: `spent 12,000 on diesel at Total`, `expense 5000 fuel`, `cash in 20,000 till`, `cash out 3,000 float`, and with the bought words (`I bought snacks for 8,000`, `we bought from Dangote 425,000`, `buy 3,000 diesel`; a quantity in a unit, `bought 10 bags of rice`, is stock counted in instead). Cash in may say what it was (`cash in 50,000 loan from Ade`, `cash in 200k my money`, `cash in 50k for POS settlement`): the entry is explained as it is recorded, and the journal credits that reason's account instead of Owner's cash movements ([money in that is not for an invoice](spec/money-in-not-for-an-invoice.md#as-built-phase-3)). Taskiem shows the entry and records it on **yes**, once ([WhatsApp commands](whatsapp.md#for-people-using-taskiem-on-whatsapp)). In Pidgin, Yoruba, Hausa or Igbo, where that language is on, its own words work too, followed at once by the amount (`I spend 12,000 for diesel`, `mo ná 12,000 fún diesel`, `kuɗi ya shigo 20,000`, `ego pụrụ 3,000`); they are unreviewed drafts ([the words](whatsapp.md#invoices-and-money-in-other-languages)). Categories come from English words only.

The money that came in and the money that went out are also checked for [leaks](leaks.md).

**From stock.** A sale paid in cash ([stock](stock.md#sales)) is a `cash` entry in, recorded in the sale's transaction and naming it; a sale by transfer or on the terminal is matched to the money the rail reports. A payment to a supplier for a purchase order is an `expense` with the supplier as its vendor, the category `stock` and the order in its description.

## Money

**Money** in the web app's sidebar is for anyone who may see invoices (`invoice.read`); assigning, closing, uploading and entering need `invoice.manage`. It has five tabs:

- **Overview** (the landing tab, at `/money`): the period's money and the exports; see [Overview and exports](#overview-and-exports) below. The leaks moved to `/money/leaks`; old links to `/money?status=…` still lead there.
- **Leaks:** what Taskiem found the business may be losing ([leaks](leaks.md)), with the number open, their amount and the total recovered at the top. Each leak says what it is in words, with its amount, the day it was opened and a link to its invoice when it has one. It can be assigned to a member (people who cannot list members can assign it to themselves) and closed as **recovered** (with the amount got back), **written off** or **not a leak**, with an optional note. The filter shows open, closed or all; a closed leak says how it was closed, by whom and the amount recovered, and one whose cause went away (the money was matched, the invoice paid) says it closed by itself.
- **Upload statement:** a bank statement as a CSV for an account Taskiem has no connection to, named like `gtbank/current`. A file in the common format (`date`, `description`, `amount` with money out negative, and optionally `reference` and `balance`) goes straight in. A file with the bank's own column names shows a form to match them once, guessed from their names: one amount column, or money in and money out apart. The match is remembered for the account. A file with any line Taskiem cannot read adds nothing and lists each line and why. Afterwards the page says how many lines were added, how many skipped as already in the log, how many confirmed a transfer entered by hand and how many wait under **Transfers to confirm**, so the same days can be uploaded again safely.
- **Cash and expenses:** an expense (with an optional vendor and category), cash in or cash out, with its amount, date and description, and optionally the account it moved through (cash when empty). Each entry is recorded under the person's name, once per form even if it is sent twice.
- **Fees:** the fee agreed with each connection (`paystack/main`): a percent of the amount, a flat fee, or both, with an optional cap. A fee above the agreed one becomes a leak.

### Overview and exports

The **Overview** sums up a period: today (the default), yesterday, this week (from Monday), this month, last month, or two dates chosen by hand, at most 400 days. Days are Lagos days, and the last day is included. It shows:

- **Money in** and **money out**, settled, with what is still pending when there is any.
- **Fees**, with the effective rate: the fees over the money they were taken on, as a percent. It is left out when no fee was reported.
- **Invoices paid** in the period: how many, and what was paid on them.
- **Leaks:** how many were opened in the period, how many are open now with their amount, and the total recovered so far, with a link to the Leaks tab.
- **By channel:** each account (`paystack/main`, `gtbank/current`, cash) with its money in, pending, out, fees, fee rate and the number of movements.

Under the figures, **Exports** download the period as CSV files: the **money log**, the **invoices** sent, and an **accounting journal**, double-entry lines a bookkeeping tool can import, whose debits equal credits. Someone who may see personal data (`pii.reveal`) can tick **Invoices with customers' names** to add each customer's name to the invoices export; that access is audited. The files and their columns are described in [money reports](money-reports.md).

## Not yet recorded

- Refunds on services other than Paystack: Flutterwave's documentation shows a refund webhook body without an event name, and OPay's callbacks are not read yet.
- Two partial refunds of one payment that reach the same status are one entry: Paystack's refund events name the payment, and its own refund reference is empty while a refund is pending.
- Payouts made in one batch (`pay_many`) and answered settled at once, and payouts settled when a workflow looks them up with no event after.
- Matching payments to invoices and orders (T5).

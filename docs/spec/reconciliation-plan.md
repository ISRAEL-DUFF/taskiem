# Reconciliation: the design and the plan

Date: 24 December 2026 · Status: **approved**; R0, R1 and most of R2 are built (none yet tried on a live account). The choices made are in [§8](#8-decisions-made).

What exists today is in [the money log](../money-log.md), [matching](../matching.md), [leaks](../leaks.md) and [POS terminals](../strategy/pos-terminals.md). This plan is about what is missing.

## 1. The promise

An owner should be able to ask, for any day and any place they are paid:

1. **What did I sell?** Every payment, from every terminal, gateway and account.
2. **Did it reach my bank, in full and on time?**
3. **If not, which money, how much, and who has it?**
4. **How sure are you?** Taskiem says what it has not seen, and never shows a day as fine when a source was silent.

Questions 1 and 3 are partly answered today. Questions 2 and 4 are not.

## 2. What is wrong today

Read from the code on 24 December 2026.

| # | Fault | Where |
| --- | --- | --- |
| 1 | **The same money can count twice.** A POS sale is income when it happens; its payout, as a line of an uploaded bank statement, is income again unless a person marks it "From our own account" | `engine/moneyreport` `inByKind` |
| 2 | **The words we suggest make it worse.** "POS settlement" is our own example of *Other*, which counts as other income | [money not for an invoice](money-in-not-for-an-invoice.md) |
| 3 | **Payouts are not known.** Paystack, Flutterwave and Monnify can say what they paid out; Monnify even sends Taskiem a settlement event, and the money log does not record it | `connectors/*/manifest.yaml` |
| 4 | **What will reach the bank is dropped.** OPay reports it for each sale (`settled_kobo`); the money log does not keep it | `moneylog.FromEvent` |
| 5 | **The terminal is only words in a note**, so money cannot be totalled by terminal on the Money page | `moneylog.FromEvent` |
| 6 | **A cash withdrawal at a terminal counts as a sale.** The shop gave out cash for it; only its charge is income | Moniepoint POS mapping to `pos.sale` |
| 7 | **Silence looks like no sales.** Only Paystack is polled for every payment. If another provider's notices stop, nobody is told | `engine/ingest/poll.go`, `engine/lookback` |
| 8 | **A statement is not checked against its own balance**, so a missing page goes unseen | `moneylog.ImportStatement` |
| 9 | **Nothing has been tried on a real account** | [needs people](../needs-people.md) P1, P15, P16 |

## 3. The design: from the sale to the bank

### 3.1 The idea

A sale and the bank alert for it are **one piece of money at two moments**. It moves through places:

> **Customer paid** → **held by the provider** → **paid out** → **arrived in the bank**

The sale is counted as income once, at the first step. Every later step only *moves* it. What is still in "held by the provider" after it should have left is late; what left but was less than it should be is short.

### 3.2 A worked example

Monday, on Paystack: three sales, ₦50,000, ₦30,000 and ₦20,000. Say the charges are ₦1,800.

| | Amount |
| --- | --- |
| Sold | ₦100,000 |
| Charges | − ₦1,800 |
| **Expected in the bank on Tuesday** | **₦98,200** |

- **₦98,200 arrives on Tuesday.** Matched: income ₦100,000, charges ₦1,800, nothing owed.
- **₦93,200 arrives.** Matched, and *₦5,000 short*, naming the sale left out where the provider lists what it paid.
- **Nothing arrives by the end of Wednesday.** *₦98,200 late*, with Paystack.
- **Today, without this:** the owner sees ₦100,000 and then ₦98,200 more, ₦198,200 of income, unless someone marks the bank line by hand.

### 3.3 Two kinds of provider

They do not all pay the same way, and one rule for all of them would be wrong.

| | **Pays in batches** | **The provider is the bank** |
| --- | --- | --- |
| Who | Paystack, Flutterwave, Monnify, most banks' own terminals | Moniepoint, OPay (and Nomba, PalmPay, to be confirmed) |
| What happens | Many sales, less charges, arrive as one sum in the business's bank | Each sale lands in the business's own account *at the provider*; the owner moves it on later, or never |
| What to check | The batch against its sales, then the bank line against the batch | Each sale's amount against what landed; the balance; then the owner's own transfers out, paired with where they arrived |
| "Late" means | The batch is past its day | The sale did not land |

Which kind a connection is, is a setting with a default for each provider, because one business may be set up differently.

### 3.4 What is kept

- **Money accounts.** One for each place money can sit: a bank account, a provider's balance, the till. Today a "channel" is only a name such as `paystack/main`. An account also says what kind it is, which account it pays into, when (at once, the next working day, a number of days) and the agreed charge (the fee rates that exist already).
- **Payouts.** One row for each sum a provider sent: from which account to which, when, gross, charges, taken back (refunds, disputes), net, the provider's reference, and **how it is known** (§3.5).
- **Payout lines.** Which sales and refunds it is made of. A sale is in one payout at most, and the database enforces it, as it does for matches.
- **The arrival.** The bank line that is this payout, explained as *From our own account* and paired with it, on the machinery that already pairs a wallet withdrawal with the bank line it became. So income, the journal and To match need no second set of rules.

Nothing in the money log is changed or deleted. A payout is a record *about* entries, and undoing a pairing adds a row, as undoing a match does.

### 3.5 How a payout is known, best evidence first

1. **The provider lists its sales.** Paystack lists settlements and the transactions in each. Compared line by line, with nothing guessed.
2. **The provider says what each sale pays.** OPay gives the charge and the amount for each payment.
3. **The provider names only the sum.** Taskiem finds the days whose sales make it up, and says so.
4. **The provider says nothing.** Taskiem works out what is due from the sales, the agreed charge and the usual day, and looks for it in the bank.

The screen says which it was: "Paystack says" is not the same as "we worked it out".

### 3.6 Finding it in the bank (optional)

Only for a business that gives Taskiem a view of its bank (R3). Without one, the company's word stands (R1).

A bank line is matched to a payout by its reference if it carries one, else by amount, day and the provider's name in the description.

- **Paired by itself** only when the amount is exact (or the reference is), it is inside the window, and **no other** payout or line fits.
- **Offered, never paired by itself,** when the amount differs, when two fit, when one line holds two payouts, or when one payout came in two parts.
- A bank line that names a provider and fits no payout is not left as unexplained income: it is held as "a payout from OPay we have no sales for", which usually means **Taskiem missed sales**.
- With no view of the bank, a payout is said in the company's words: **"Paystack paid this to your bank"**, never "it arrived".

### 3.7 What can be wrong, and what the owner is told

| State | Example |
| --- | --- |
| On its way | ₦98,200 from Paystack, due Tuesday |
| Arrived | ₦98,200 reached GTBank on Tuesday |
| Late | ₦98,200 from Paystack was due on Tuesday. It is a day late |
| Short | Paystack sent ₦93,200. ₦5,000 is missing: the sale of ₦5,000 at 14:10 is not in it |
| Charged too much | You agreed 1.5%. This payout was charged 1.9%, ₦400 more |
| Taken back | ₦20,000 was held for a customer's dispute |
| More than we know | OPay paid ₦12,000 more than the sales we heard of. We may have missed some |

Late, short and overcharged become [leaks](../leaks.md): assigned, chased, closed as recovered. "Late" counts working days, so weekends and public holidays need a calendar the operator can edit, since some holidays are announced only days before.

### 3.8 Proving nothing is missing

This is what makes it reconciliation rather than a list of payments.

- **Balances.** For each account: opening balance + in − out = closing balance. If it does not add up, something is missing, and the gap is an amount and a date.
- **Every naira is in exactly one state.** A check runs each night: held + on its way + arrived + charges + taken back + short = sold.
- **Every source has a pulse.** "Last heard from Moniepoint 09:14". A shop that sells every hour and goes quiet for three is told that day.
- **A second look.** Wherever a provider can list past payments, Taskiem reads them back and adds what the notices missed.

## 4. What the providers offer

Checked by search on 24 December 2026. "To confirm" means no first-hand source was found; none of it has been tried.

| Provider | Tells us of sales | Tells us of payouts | Past payments |
| --- | --- | --- | --- |
| Paystack | Notices and polling (built) | Yes: settlements, and the transactions in each | Yes |
| Flutterwave | Notices (built) | Yes: settlements; whether version 3 lists each one's transactions, to confirm | Yes |
| Monnify | Notices (built) | Yes: a notice, and a look-up by settlement or transaction | To confirm |
| Moniepoint POS | Notices (built); **card sales to confirm** | None. Moniepoint advertises instant payment into the business's own account | No: its export only |
| OPay Business | Notices (built); **walk-up sales to confirm** | By payment. Timing to confirm | Yes, seven days at a time |
| Nomba | Documented, including terminals (not built) | To confirm | To confirm |
| PalmPay | Transfers in: notices for its business account and virtual accounts (not built). **Sales on its terminals: none documented** | Not by API. Its dashboard shows each sale's settlement (at once, next day or next working day, as agreed) and exports it | Transfers in: yes, 30 days at a time |
| Banks, through Mono | Statements and balances (connector built, not used) | n/a | Yes |

**PalmPay** (docs.palmpay.com, read 24 December 2026; the first search had missed it). What helps and what does not:

- *Pay In Order Notification* and *Bulk Query Pay In Order* tell of money sent to the merchant's account or its virtual accounts: enough to record transfers and to find missed ones. Whether a transfer to a terminal's own account number is among them is to confirm.
- *Pay With POS* lets software ask a terminal for a payment and hear or look up what became of **that** request, by our own order number. It says nothing of a sale the cashier keys in on the terminal.
- *Pos Notification* runs the other way: a bank tells PalmPay of a transfer. It is of no use to us.
- So a card sale at a PalmPay terminal reaches Taskiem only if the shop starts each sale from Taskiem, or if PalmPay offers something it does not publish. That is the question for PalmPay.
- Access is not self-serve: PalmPay approves the business and turns each product on. Requests and notices are signed with RSA over an MD5 (SHA1WithRSA), kobo amounts, the notice answered with the plain word `success`.

**Two cautions about bank data.** Mono is now part of Flutterwave; one public tracker lists Kuda and OPay among its Nigerian institutions but not Moniepoint or PalmPay, and says nothing of business accounts. And the Central Bank's open banking system, planned for August 2025, had no confirmed launch in anything found. So **statement upload has to be good in its own right**, not a stopgap.

## 5. The plan

Each phase is useful by itself and ends with a test an owner would recognise.

### R0. Make today's figures right

**Built, 24 December 2026** ([POS terminals in the money log](../money-log.md#pos-terminals-sales-withdrawals-and-payouts), [the reason](../matching.md#money-that-is-not-for-an-invoice)). Two limits: Moniepoint's event does not carry the charge a shop took for a withdrawal, so it is recorded by hand as cash in; and OPay's type for a withdrawal is not in its documentation, so it waits for a real account (F).

- "POS settlement" becomes a reason of its own meaning *a payout of sales already counted*, and never income. Money already explained that way is listed for the owner to confirm, not changed behind them.
- Terminal, how the customer paid, and what will reach the bank are kept as fields of their own; the Money page totals by terminal, with the owner's name for each ("Counter 1").
- Cash withdrawals at a terminal are a kind of their own: cash out of the till, with only the charge as income.
- **Done when:** a shop with POS sales and its bank statement for the same week sees its income once.

### R1. What the payment company paid you

**Changed by the founder, 24 December 2026.** The first plan looked for every payout in a bank statement. A Nigerian business can rarely get one easily, and asking for it would keep most shops out. So:

1. **The payment company's word is the answer.** "Paystack paid ₦98,200 to your bank on 22 December." Nothing is asked for, and nobody is nagged for a statement.
2. **One tap when it is wrong.** "I didn't get this" keeps the payout under Leaks and gives the owner the words to send the company, with the payout's number and a request for the bank's session ID.
3. **The bank is a second check for those who want one** (an accountant, mostly): R3.
4. **The other companies come before the bank**: R2 before R3.

What this cannot see: a customer's transfer straight into the shop's own bank account, which no payment company hears of. The better answer there is an account number for each customer from a connected company (built), not a statement.

**Built for Paystack, 24 December 2026.** Not yet tried on a live account (F).

| Step | What | State |
| --- | --- | --- |
| 1 | The connection reads its payouts and the payments in each (`list_settlements`, `settlement_payments`) | Built |
| 2 | Taskiem keeps them (`engine/settlements`): read every 3 hours, 60 days back at first and then the last 21, each payout once, its payments joined to the money log by reference. A payout is a record about sales already counted, never money in | Built |
| 3 | Each payout against its sales: the charge, what else was taken off, payments Taskiem never heard of, a sale left out | Built |
| 4 | "I didn't get this", and "It has arrived" to take it back (`invoice.manage`, audited) | Built |
| 5 | Leaks: a payout late or failed, one that did not arrive, a sale in no payout; working days with public holidays | Built ([leaks](../leaks.md)) |
| 6 | Money › Paid to your bank on the web (`MoneyPayouts.tsx`) and in the app (`payouts_page.dart`), with the last payout and what is still held on the Money page | Built |
| 7 | Asked in the chat ("has Paystack paid me?") | Not built |

**What the page says, and does not.** A payout is *Paid* only when the company says so. *Late* is one a whole working day past the company's own date, or one it says failed. A status the company has not explained is "Not known yet". Money in no payout yet is **still held**, never late.

- **Done when:** a shop sees each payout with its sales, and an owner who did not get one can say so and has the words to send. An undo puts everything back.

**What was learned about Paystack** (24 December 2026):

- Its reference has two calls: the settlements, and the payments in one. The fields read (`total_processed`, `total_fees`, `effective_amount`, `status`, `settlement_date`) are named by a published client (pypaystack2); Paystack's own pages refuse automated reading. **To confirm on a live account:** that `effective_amount` is what reaches the bank, the words `status` takes, and whether the path ends in `/transactions` (its reference) or `/transaction` (its SDK); both are tried, and a status not known is never taken as paid.
- No field names the bank account paid.
- Automatic payouts arrive the next working day in Nigeria ([Paystack support](https://support.paystack.com/en/articles/2123586)).
- A business can choose [manual payouts](https://support.paystack.com/hc/en-us/articles/11399428430108-Manual-payouts) and leave its money with Paystack. So a sale in no payout yet is **held by Paystack**, never late: only a payout Paystack says it made can be late.
- Shares of a payment that go to subaccounts are other people's money and are left out.

### R2. Every connected company's payouts

| Company | How its payouts are known | State |
| --- | --- | --- |
| Flutterwave | Listed, with the payments in each. A payout can go to the business's **balance with Flutterwave** instead of its bank (`destination`): the page says so, and does not offer "I didn't get this" for it | Built, 24 December 2026 |
| Monnify (Moniepoint's gateway) | Told: its settlement notice makes the payout (`settlement.paid`), then the payments in it are read by its reference. No list of payouts was found, and a notice can be missed, so nothing is said of what Monnify still holds or left out. The shop must point Monnify's Settlement URL at Taskiem | Built, 24 December 2026 |
| OPay terminals | "The provider is the bank" (§3.3): each sale goes into the business's OPay account by itself, so there is no payout. A **day of sales** is shown instead: customers paid, OPay's charges, what reached the account. "I didn't get this" is said of one sale. OPay is asked every 3 hours for each known terminal's sales, so one whose notice was missed is found, and about a sale no longer in its list, so one taken back is found | Built, 24 December 2026 |
| Moniepoint terminals | The same days and sales, **before charges**: Moniepoint tells neither its charges nor when a sale lands, and has no list of past sales to ask for. The page says so | Built, 24 December 2026 |
| OPay Checkout (online) | By payment | Not built |

- To confirm on live accounts: Flutterwave's status words, and that `autowallet` is its balance; that Monnify's `settlementReference` finds the payments, and that its amount is what reaches the bank.
- To confirm on a live OPay account: that `SUCCESS` means the money is in the account; the word for a reversal, and whether a sale can be asked about by the number we keep; whether a terminal's list holds card sales or only transfers to the terminal's own number; how far back it goes. A terminal is known only once one of its sales was heard, so a shop whose notices never worked finds nothing this way.
- To confirm on a live Moniepoint account: whether card sales reach us, its charges, and when a sale lands (its site says at once; one guide says the next day).
- The gaps in what is heard: OPay Checkout's callback, and Interswitch, Remita and Lenco.
- **Done when:** each company's payouts show with how they are known.

### R3. Seeing the bank, for those who want it

Optional: nothing before it needs a statement, and no shop is asked for one.

- Statements as **Excel and PDF**, not only CSV; ready-made column layouts for the main banks, Moniepoint and OPay, so nobody matches columns.
- The running balance is checked line by line. A gap or a missing page is refused with the dates to upload.
- Payouts found in the bank by the rules of §3.6: paired when certain, offered when not, undone when wrong.
- Mono: link a bank once, and lines arrive each day. First confirm coverage of business accounts, and the price.
- **Done when:** a real statement from each of the six banks our first shops use goes in unaided, and a statement with a page removed is caught.

### R4. Nothing missed

- Balance proofs, the nightly check, each source's pulse, and read-back for every provider that can list past payments (§3.8).
- **Done when:** notices are switched off for a day in a test and the day still ends correct, or says exactly what it could not see.

### R5. One page, and the day closed

- **Reconcile**, on the web and in the app: each place money is, what it holds, what is on its way, what is wrong. One line when all is well.
- The evening message: "₦412,000 sold. ₦398,500 arrived. ₦13,500 due tomorrow. Nothing is missing."
- **Close the day:** cash counted against the till, terminals against the sales book, any difference with a reason and a name. A closed day changes only by a correction that shows.
- A month's reconciliation for an accountant, as PDF and CSV.
- **Done when:** an owner can close a normal day from a phone in under two minutes.

### R6. More places, easier to join

- Nomba, whose terminals are documented. PalmPay's transfers in, by its notices; its terminals' card sales, and the banks' own terminals, by statement until they offer more.
- Connecting from the phone: one guided page for each provider, with pictures, tested before it is saved, that ends "We heard your first sale".
- **Done when:** nine shops in ten connect without help.

### F. Real accounts, from the first day

This runs beside R0 to R6 and is the biggest risk. **No amount of building replaces it.**

| Needed | Settles |
| --- | --- |
| A Moniepoint Business account with a terminal | Whether card sales reach us at all; how fast money lands |
| An OPay Business conversation and test business | Whether walk-up sales reach us; when they pay |
| A live Paystack account taking small real payments | That R1 is right with real money |
| Real statements, names removed, from the main banks | R3's layouts |
| Three to five shops for a month | Everything else |

If Moniepoint does not report card sales, Moniepoint becomes a statement source, and we should know that before promising it to anyone.

## 6. The order, and why

**R0 → R1 → R2 → R3 → R4 → R5 → R6**, with F throughout.

R0 is first because wrong income is worse than missing features. R2 comes before R3 because the company's word is the answer for most shops, and few can get a bank statement easily (the founder, 24 December 2026). R5 waits for R4 because a page that says "nothing is missing" must be able to prove it.

## 7. How we will know it is right

- **A made-up month, checked every time the code changes.** A test invents shops, sales and payouts, then breaks them on purpose: a lost notice, one heard twice, a short payout, a late one, two merged, one split, a refund after the payout, a bank holiday. Taskiem must find each fault, name its amount, and **report none that is not there**.
- **Never sure when wrong.** A wrong automatic pairing is worse than a question, so pairings Taskiem makes by itself are measured apart from its suggestions, and the target for wrong ones is none.
- **In the pilot:** naira explained without a person (target 95%), faults found that the owner agrees with, money recovered, and minutes to close a day.

## 8. Decisions made

The founder approved every recommendation on 24 December 2026, and the same day changed R1 so that no bank statement is needed (R1, decision 6).

| # | Question | Decided |
| --- | --- | --- |
| 1 | May Taskiem pair a payout with its bank line by itself? (R3 only) | Yes, only when certain (§3.6), always undoable, with a switch |
| 2 | When is a payout late? | When a whole working day has passed after the day the company itself gave, or when it says the payout failed |
| 3 | Which provider first? | Paystack, while Moniepoint's real account is found |
| 4 | Who pays for Mono, if its coverage is good enough? | Decide after R3's statements, with its price known |
| 5 | Are withdrawals at a terminal shown to every shop? | Only to shops that have them |
| 6 | Must a payout be found in the bank? | No. The company's word is enough; the owner says when it is wrong. The bank is an optional second check |

## 9. Not in this plan

Lending on the record ([decision 0045](../decisions/0045-tally-in-taskiem.md)), raising disputes with a provider automatically, and tax returns.

## Sources

Read 24 December 2026, by search summaries unless our own guide is named: [Paystack settlements](https://paystack.com/docs/api/settlement/), [Paystack settlement transactions](https://paystack.com/docs/payments/settlement-transactions/), [Flutterwave settlements](https://developer.flutterwave.com/v3.0/docs/settlements), [Monnify settlements](https://developers.monnify.com/docs/collections/settlements), [Moniepoint terminals](https://www.moniepoint.com/ng/payment/pos-terminals), [Nomba webhooks](https://developer.nomba.com/docs/api-basics/webhook), [Mono's institutions, a third-party tracker](https://openbankingtracker.com/api-aggregators/mono-co), [open banking's status, October 2026](https://www.techcrier.com/2026/10/what-is-open-banking-and-is-nigeria.html); our guides to [Moniepoint POS](../integrations/moniepoint_pos.md), [OPay Business](../integrations/opay_business.md), [Monnify](../integrations/moniepoint.md) and [Mono](../integrations/mono.md).

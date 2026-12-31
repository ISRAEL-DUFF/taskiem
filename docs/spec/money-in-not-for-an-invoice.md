# Money in that is not for an invoice

Status: **settled with the founder** (6 December 2026); **phase 1, the server, is built** ([as built](#as-built-phase-1)); phase 2, the web and the app, and **phase 3, the chat** ([as built](#as-built-phase-3)) too; **phase 4, recognised on their own: the server** ([as built](#as-built-phase-4-server)). The answers to its questions are in §11.

The founder: "Why does all money received into the business wallet or bank account have to be matched to an order or invoice?" It does not have to. Today Taskiem treats every payment in as money that should pay something, and calls it a leak when it pays nothing. This plan lets a business say what money was when it was not for an invoice, has Taskiem recognise the obvious cases on its own, and calls money a leak only when it may really be owed.

Builds on: [invoices and the money log](invoices-and-money-log.md) (§8 matching, §9 leaks), [matching](../matching.md), [leaks](../leaks.md), [the money log](../money-log.md), [money reports](../money-reports.md), [the Transactions page](transactions-page.md), [iswallet account numbers](iswallet-account-numbers.md) (the business's own number), [Money on You](personal-money.md) (wallet to wallet), [what a business buys](what-a-business-buys.md) (labels for money out), [schools](schools.md) (§7.5, the bursar's To match).


**Since 24 December 2026** there is a seventh reason, **A payout of our sales** (`settlement`): *POS settlement*, given below as an example of Other, is now that reason when Taskiem has the sales it could be of ([matching](../matching.md#money-that-is-not-for-an-invoice), [reconciliation R0](reconciliation-plan.md#r0-make-todays-figures-right)).

## 1. Summary

- **Say what it was.** Any money in that is not counted towards an invoice, an order or a sale can be marked **Not for an invoice**, with one of five reasons, or **Other**, in its own words (settled with the founder, 6 December 2026):

  | Reason | Meaning, as the person reads it |
  | --- | --- |
  | **Owner's money** | The owner or a partner put their own money in |
  | **A loan** | Money borrowed, to be paid back |
  | **From our own account** | Moved from another of our accounts |
  | **A sale with no invoice** | A customer paid for something we did not invoice |
  | **Not ours: to send back** | Sent to us by mistake |
  | **Other** | Anything else, typed by the person ("Money back from a supplier", "Grant from LSETF", "POS settlement"); counted as other income |

  The five are the reasons that change the books or the leaks; everything else is **Other**, in the business's own words. Words a business has typed are offered again as quick choices the next time, its most used first, so nobody types "POS settlement" every week.

  It can be said from **To match**, from the transaction's own page (web and app), from a leak, and in the chat. It can be said for the whole payment or for what is left after part of it paid an invoice. It leaves To match, is never a leak, shows its reason on Money, in Transactions, in reports and in the accounting journal, and can always be undone.
- **Recognised on their own.** Taskiem marks a payment itself only when it is certain: money from the owner's own Taskiem wallet on You, money from an account the business saved as its own, the other half of a transfer the business made between its own accounts, and money from a payer the business said to "always treat this way". Never when the money could be owed. Each says why, and has **Undo**.
- **Leaks rethought.** Money in becomes a leak only when it may be for an invoice or order: matching suggested one, an open invoice or order is due for exactly what is left, the payer paid for a customer who owes, or matching held it. Other money not yet explained is just **Not explained yet**: listed, counted, mentioned in the daily summary, never a leak.
- **Billing does not change.** Explaining money changes no plan, count or charge.

Phases (§9): the server first, then the web and the app, then the chat, then recognition on their own, and the books (QuickBooks, Zoho Books) last.

## 2. Where we are

- **Every money in is looked at to be matched.** The matcher considers each settled money-in entry of kind `payment`, `account_credit`, `pos_sale`, `statement` or `cash` once (`taskiem_money_unconsidered_tenants`, `engine/db/migrations/00202_money_matching.sql`) and records what it made of it in `money_match_state`: `matched`, `suggested` or `unmatched` (with `held_reason`, 00210). There is no state for "not for an invoice" (`engine/matching/matching.go`, `consider`, `exact`, `suggest`).
- **To match lists what is left.** `matching.Unmatched` (`engine/matching/unmatched.go`) lists `unmatched` entries with something left to count (`taskiem_money_entry_left`), never a customer's credit. The pages: web **Invoices > To match** (`web/src/pages/Invoices.tsx`, "No invoice suggested"), the app's `mobile/lib/chat/invoice_match.dart`, Money's "To look at" (`MoneyParts.tsx`, `mobile/lib/chat/money_page.dart`), the transaction page's **Match** (`web/src/pages/Transactions.tsx`, `mobile/lib/chat/transactions_page.dart`). The only ways out are a match, a split, or a reversal.
- **Leaks.** After a day, any `payment`, `account_credit` or `statement` in that counts towards nothing is a leak: "₦X came in on … and matches no invoice" (`engine/leaks/leaks.go`, the `unmatched` query; `UnmatchedAfter`). POS sales and cash are left out as takings. The only way to quiet one is **Not a leak**, which closes the leak and leaves the money in To match for ever.
- **Wallet to wallet counts as any credit.** A business paid from another Taskiem wallet gets an `account_credit` line (`transfer:<id>`); it was decided that it counts in matching, leaks and billing as any money in ([Money on You](personal-money.md), "Decided: a business keeps its `account_credit` lines from wallet to wallet"). So the owner moving money from their You wallet into the business raises a leak a day later.
- **The business's own number** (`iswallet/taskiem`, [§3.7](iswallet-account-numbers.md#37-taskiem-as-a-collection-rail-workstream-w)): every transfer to it that is not into an invoice's or customer's number reaches To match by design.
- **Money out already says what it was for.** Expenses carry a category and a label (`spend_labels`, migration 00503, `engine/spend`), payments to people a purpose (`engine/moneylog/purposes.go`); reports group spending by them (`engine/moneyreport/spending.go`). Money in has no such thing. The one exception is a thing kept and sold, labelled **Sale of things we had** ([what a business buys](what-a-business-buys.md#10-settled-by-the-founder), Q6).
- **Money log entries are never changed** (`taskiem_money_entry_kept`): anything said about an entry must live beside it, as matches do (`customer_invoice_payments`, inserted once, undone by a row naming it).
- **The journal** (`engine/moneyreport/moneyreport.go`, `Journal`): money in matched to an invoice credits `Accounts receivable`, to an order or a POS sale `Sales`, cash in `Owner's cash movements`, a customer's credit `Customer credit`, and everything else `Money in to identify`.
- **The chat.** Money in with a suggestion is asked about, one message per payment, **Yes, match** and **No** (`api/whatsapp_matching.go`). Money with no suggestion is never asked about. `cash in 20,000 till` records cash in (`parseMoneyCommand`, `api/whatsapp_money.go`), always as the owner's cash movement in the journal.
- **Billing** counts the Taskiem rail's credits per day (`engine/billing/snapshot.go`, `rail_credits`) for metering only; nothing is charged per credit.
- **Books.** The QuickBooks and Zoho Books connectors record matched payments and the day's takings through books templates ([business connectors §10](business-connectors.md)); money in that is not matched is not sent.
- **Schools** planned **Not this school's** (refund outside Taskiem) and **Leave** on the bursar's To match ([schools §7.5](schools.md)); neither is built.

## 3. What changes

### 3.1 Saying what it was

On any money in with something left to count (not reversed, not a customer's credit), a person who may match money chooses **Not for an invoice…** and picks a reason (§1), or **Other** and types what it was (up to 60 characters), or picks one of the business's own words typed before. They may add a note to any reason (up to 120 characters, "Loan from Mama Bisi"), and, when part of the payment already paid something or they want to split it, an amount: what is left by default.

What follows, at once:

- **To match**: the money leaves it (or stays with what is left, when only part was explained). Its suggestions close, as when it is matched.
- **Leaks**: an open leak about it closes itself as resolved, saying "Ada said it was the owner's money". It is never opened again for that part.
- **Transactions**: the row says what it was ("Owner's money", "A loan: from Mama Bisi") where it now says To match, and the transaction's page has **What it was**, who said it and when, with **Undo**. The Matched filter gains **Not for an invoice**.
- **Money > Overview**: a new card, **Money in by kind** (§8.3).
- **Reports and exports**: the money log export gains a column `what_it_was` (the reason and note); the journal credits the reason's account (§3.3); the daily summary splits money in by kind.
- **Billing**: nothing changes (§3.4).
- **Audit**: each saying, and each undoing, is recorded with who, when and how (§6.9).

**Undo** puts the money back in To match as it was: its suggestions are offered again, and it is a leak again only if the leak rule (§5) says so.

**Always treat money from this payer as this.** The same sheet has a tick box, shown when the rail told Taskiem who paid: future money from the same payer is marked with the same reason on its own (§4.3). Only owners may tick it (§11, Q5).

### 3.2 Not ours: to send back

Money sent by mistake is owed, but by the business, not to it. It leaves To match and is not a leak; it is listed on Money under **To send back** with its amount and date until a person presses **Sent back** (naming the payout or refund that sent it, or "sent from my bank") or undoes it. A payout from Taskiem of the same amount to the account that sent it, within 14 days, is offered as the one that sent it back. This is the school plan's **Not this school's**.

### 3.3 The books

Each reason has an account in the journal export and, later, in the books templates:

| Reason | Journal account credited (the bank is debited as today) |
| --- | --- |
| Owner's money | `Owner's money put in` |
| A loan | `Loans received` |
| From our own account | `Transfers between own accounts` (the payout that sent it, when known, is debited to the same account instead of `Payouts`, so the two cancel) |
| A sale with no invoice | `Sales` |
| Other (the person's words) | `Other income`, the words kept on the line's description |
| Not ours: to send back | `Money to send back` (debited again when it is sent back) |
| Not explained yet | `Money in to identify`, as today |

Cash in typed with a reason (`cash in 50,000 loan`) takes that reason's account instead of `Owner's cash movements`.

### 3.4 Billing

None. The billing snapshot counts the Taskiem rail's credits for metering, and nothing is charged per credit. Explaining money changes no count. If billing ever charges by money received, whether owner's money and own transfers are left out is decided then.

### 3.5 The chat

- **On the match question.** A payment asked about in chat ("Is this for INV-0104?") gets a third button, **Not for an invoice**, which offers the reasons as a list; the answer is recorded and repeated back ("Marked as the owner's money. Undo on the transaction's page.").
- **Money with nothing to suggest** is not asked about one by one. The morning summary says how much came in that is not explained yet ("2 payments, ₦85,000, not explained yet") with a link to To match.
- **Typing it.** `cash in 50,000 loan from Ade`, `cash in 200k my money`: cash in with a reason, when its words name one (loan, my money / owner's money / I put in, from our account, sale, sent by mistake); any other words after "cash in 50,000 for …" are **Other** with those words. Without such words, cash in is recorded as today. A reply to a money-in message ("₦50,000 came in from O•••"): `that was my money`, `loan`, `not for an invoice` works the same, with **yes** to confirm.

## 4. Recognised on their own

Taskiem marks money on its own only when it is certain and the money could not be owed. Each automatic one says why ("from your own wallet on You", "from an account you saved as yours", "you said to always treat money from this payer as a loan"), is listed as **Recognised by Taskiem**, and has **Undo**. Undoing it once never marks that payment again; the owner is asked whether to stop the rule that did it.

Order of work for each money in: exact matches first (an invoice's or a customer's own number, Pay from my wallet), as today; then recognition; then suggestions. Recognition never runs on money that matched exactly, that is held, or that the "could be owed" test (§5.1) says may be owed: then it is suggested instead ("Looks like your own money: Yes / No").

### 4.1 The owner's own Taskiem wallet (on by default)

A wallet-to-wallet line from a person's wallet on You, where that person is an **owner** of this business, is **Owner's money**. Taskiem knows who paid (it wrote the line itself, `walletTransferIn`), so this is certain. Not for staff or anyone else: a member who is not an owner paying the business may be paying for something.

### 4.2 The business's own accounts (on by default)

**From our own account** when the money came from:

- the bank account the business withdraws to (**Withdraw to my bank** and the sweep, `receive_money.payout_account_number`), or
- a bank account the business saved and marked **This is our account** (a saved bank account object, [saved objects](saved-objects.md)), or
- the business's own Taskiem number paying out to a saved own account, met by a line on that account's uploaded statement: a money-in line of the same amount within three days of exactly one such payout. Two that fit are left for a person.

The first two need the rail to say which account paid (iswallet and Paystack credits do where the bank gives it; uploaded statements do not). Accounts are compared by the business's own pseudonym of the bank and number, as payer memory and **Accounts paid** already do; no account number is stored again.

Another business owned by the same owner is a different business: its money is suggested as **From our own account**, never marked on its own.

### 4.3 Payers the business named (only when an owner ticked it)

**Always treat money from this payer as …** makes a standing rule for that payer, by the paying account where the rail gave one, else by name. Each rule is listed in **Money > Settings > Money that is not for an invoice**, with how many payments it marked, and can be stopped there. A rule by name alone never marks money from a payer whose name matches a customer with something open; it suggests instead.

### 4.4 Suggested, never automatic

- **Other, with words typed before**: money from a payer whose last money the business explained as Other offers the same words ("Money back from a supplier?"), never marks it alone unless an owner ticked **Always**.
- **A sale with no invoice**: where the business keeps stock, the money is offered to a recorded sale of the same amount that day, as the stock plan already matches transfers to sales; with no such sale, nothing is suggested.
- Anything from another business of the same owner (§4.2).

A switch in Money settings, **Recognise my own money**, turns all of §4 off (on by default; §11, Q3).

## 5. Leaks rethought

### 5.1 When money in is a leak

Money in (a payment, a credit to an account or a statement line, settled, in naira) that has been in the log for a day, with something left that nothing counts and nobody explained, is a leak only when **it could be owed**:

1. matching suggested an invoice or order for it, and the suggestion is still open; or
2. an open invoice, or an order waiting for money, has exactly what is left of the payment due on it (or, for an invoice taking part payments, a part of it), and was sent or placed before the money came; or
3. the payer is remembered for a customer who has something open (payer memory); or
4. matching held it (a credit naming a customer's account with the wrong number or reference).

Its sentence says why: "₦25,000 came in on 3 Dec and matches no invoice yet. It could be for INV-0104 (the same amount is due)."

### 5.2 Otherwise: not explained yet

Money that fits none of these is **Not explained yet**: in To match under that heading, in Money's "To look at", in the morning summary's count, and in the journal as `Money in to identify`. It is not a leak and is never counted in the leaks' totals. If an invoice that fits it is sent later, it is not suggested (money before an invoice is never suggested, as today), so it stays as it is.

### 5.3 A leak closed as Not a leak

**Not a leak** on a leak about money in asks what the money was (the same reasons), so closing the leak also takes the money out of To match. Closing without a reason stays possible ("I don't know yet").

### 5.4 Other leaks

Unchanged: overdue, duplicate, overpaid, paid after voided, fees, riders, stock.

## 6. Edge cases

1. **Part for an invoice, part not.** A payment of ₦100,000: ₦60,000 for INV-0104, ₦40,000 owner's money. The split form (**Split by hand across several…**) gains a last row, **The rest is not for an invoice**, with a reason; or the person matches first and explains what is left. Matches and reasons together never add up to more than the payment counts for: the database refuses, under the same lock on the payment that matching takes.
2. **Explained, then the money goes back** (a rail return, a reversal, a refund): its explanations are undone with its matches, newest first, as today ("system:reversal"), and the money is never offered again. Refunded in part, what is left goes back to To match, as today.
3. **Explained, then an invoice turns out to need it.** Undo the explanation, then match. Matching never takes money that is explained, so an automatic match cannot take it from under a person's word.
4. **Undo.** Always possible, by anyone who may explain; the explanation and its undoing both stay in the record. A recognised one, once undone, is never recognised again for that payment.
5. **Already matched.** Only what is left can be explained. To change a matched payment, undo the match first, as for moving money to another invoice.
6. **A customer's credit** (money into a customer's own number beyond their invoices) is theirs, not the business's: it cannot be explained away. A refund of it is for the customer's credit plan.
7. **Reversed or failed money**, money with no amount, and money still pending are never offered.
8. **Money in another currency** can be explained; it stays outside every naira total, as today.
9. **School fees.** A parent's transfer into a student's own number is matched exactly and never offered. On a school's To match, the reasons are the same; **Not ours: to send back** is the plan's **Not this school's**. Explaining needs no second person (it counts nothing towards fees), but a family's **I have paid** claim that points at money someone explained shows it beside the claim ("Marked as other income by the Bursar on 3 Dec"), so the bursar can undo it.
10. **Wallet to wallet from a customer.** Real money from a person outside Taskiem's invoices: never recognised on its own (only an owner's wallet is). The person picks **A sale with no invoice**, or matches it to an order.
11. **Cash and POS sales** are takings and need no explaining; cash in may carry a reason when typed (§3.5).
12. **Staff.** Explaining one payment needs `invoice.manage`, as matching does. Standing rules (§4.3), **This is our account** and the switch need an owner. Explanations by someone other than an owner are listed in the owners' next morning summary ("Bisi said ₦40,000 was other income").
13. **Audit.** Each explanation, undo, rule made or stopped and account marked as ours is in the audit log (`money.explain`, `money.explain.undo`, `money.in_rule`, `money.own_account`), and copied to the business's `money_matches` kept table as a row with its target `reason:<reason>` (§7.1), so the business's own data has it.

## 7. Data model and API sketch

### 7.1 Tables (one migration)

- **`money_entry_reasons`**: the explanations, append-only as matches are. `id`, `tenant_id`, `entry_id` (money_entries), `reason` (`owner_money`, `loan`, `own_transfer`, `settlement`, `sale`, `not_ours`, `other`), `words` (for `other`: the person's words, ≤ 60, required; empty otherwise), `amount_kobo` (> 0), `note` (≤ 120), `how` (`person`, `recognised`, `rule`), `rule_id`, `by`, `undoes` (the row it undoes), `sent_back_by` (for `not_ours`: the payout or a person's word), `mirrored_at`, `created_at`. A trigger refuses any change but `mirrored_at`, as `taskiem_invoice_payment_kept` does. Row-level security as every tenant table.
- **`money_in_words`**: a business's own words for Other, for its quick choices: `tenant_id`, `words` (folded, unique per business), `uses`, `last_used_at`. Kept from the explanations; a word can be hidden from the quick choices in Money settings.
- **`money_in_rules`**: `id`, `tenant_id`, `reason`, `note`, `by_account` (the payer account's pseudonym) or `by_name` (the name's), `created_by`, `created_at`, `stopped_at`, `stopped_by`.
- **Own accounts**: a flag `ours` on saved bank account objects of the business, plus the withdrawal account; both read through one function returning the business's own account pseudonyms.
- **Counting**: `taskiem_money_entry_left` (and the check under the payment's lock) subtracts reasons not undone as it subtracts matches, so To match, leaks and splits follow without more changes.
- **`money_match_state.state`** gains `explained`: set when nothing is left after matches and reasons, set back to `unmatched` (or `suggested` when suggestions reopen) on undo.
- **Leaks**: the `unmatched` query becomes the §5.1 test; the leak's text names why.

Taskiem is not in production: no data to carry over beyond staging, and §11 Q6 settles what happens to what is in To match there.

### 7.2 Routes

All under `invoice.manage` unless said, `invoice.read` to read:

- `GET /v1/money/reasons`: the five reasons with their words and journal accounts, and the business's own words for Other, most used first (for the pages and the app).
- `POST /v1/money/entries/{id}/explain` `{"reason": "loan", "amount_kobo": 4000000, "note": "From Mama Bisi", "always": false}` or `{"reason": "other", "words": "Money back from a supplier"}`: answers the movement with what is left; `always` needs an owner. Refusals: `nothing_left`, `reversed`, `customer_credit`, `not_money_in`, `too_much`.
- `POST /v1/money/explanations/{id}/undo`; `POST /v1/money/explanations/{id}/sent-back` `{"payout": "…"}` or `{"note": "…"}`.
- `POST /v1/money/entries/{id}/match` and `/v1/money/suggestions/{id}/confirm` take, beside `parts`, `{"rest": {"reason": "owner_money", "note": "…"}}`.
- `GET /v1/money/unmatched`: each payment gains `could_be_owed` (and why), `recognised` (a suggestion of a reason, when §4.4 has one); a new list `to_send_back`.
- `GET /v1/money/entries?movements=true`: `matched` takes `explained`; a filter `reason`. `GET /v1/money/entries/{id}`: `explanations`.
- `GET /v1/money/summary`: `in_by_kind` (§8.3) and `not_explained_kobo`.
- `GET`, `POST`, `DELETE /v1/money/in-rules`; `PUT /v1/money/settings` `{"recognise": true}` (owners).
- `PUT /v1/saved/{id}` takes `ours` for a bank account (owners).
- Chat: the match button's payload gains an action for **Not for an invoice** and the chosen reason (signed as today).

## 8. Screens

Built with the `mobile-screen` skill in the app, and the web's existing components; plain words only ([no technical steps](no-technical-steps.md)).

### 8.1 To match (web and app)

- Two headings in place of **No invoice suggested**: **Could be owed** (money the §5.1 test catches, with why) and **Not explained yet**.
- Each payment's actions: **Match**, **Split…**, and **Not for an invoice…**. The sheet lists the five reasons, each with its line of meaning, then the business's own words as quick choices and **Other…** to type new ones, an optional note, the amount (what is left, editable), and **Always treat money from this payer as this** for owners. A recognised suggestion shows at the top ("Looks like your own money") with **Yes** and **No**.
- **To send back** below, with **Sent back**.

### 8.2 The transaction's page

- **What it was** (reason, note, who said it or **Recognised by Taskiem** and why, when) with **Undo**, where **What it paid for** stands for matched money; both when it is split.
- The **Match** callout gains **Not for an invoice…**.
- Transactions rows read "Owner's money", "A loan", … where they read To match.

### 8.3 Money in by kind (Money > Overview, and the app's Money)

For the period: **Invoices and orders**, **Sales** (POS, cash takings, sales with no invoice), **Owner's money**, **Loans**, **From our own accounts**, **Other** (by the business's own words, its most used shown by name), **To send back**, **Not explained yet** (a link to To match). Each opens Transactions filtered to it. **Money in** stays the total of what moved, equal to Transactions' for the period; under it, **Income** is money in less owner's money, loans, own transfers and money to send back (§11, Q8).

### 8.4 Settings

**Money > Settings > Money that is not for an invoice** (owners): **Recognise my own money** (on), the payer rules with **Stop**, and the accounts marked as ours (with a link to Saved to mark more).

## 9. Phases

1. **Server**: the migration (§7.1), explaining by hand (whole, part, with a split), undo, reversals, the leak rule (§5), `could_be_owed`, the journal, the log export column, the summary's `in_by_kind`, audit and the kept table.
2. **Web and app**: To match's headings and sheet, the transaction's page, the Transactions filter, Money in by kind, To send back, a leak's **Not a leak** asking the reason.
3. **The chat**: the button on match questions, the morning summary's lines, cash in with a reason, the reply to a money-in message.
4. **Recognised on their own** (§4): the owner's You wallet, own accounts and paired own transfers, payer rules, suggestions of §4.4, the settings page; then what §11 Q6 decides for what is already in To match.
5. **The books** (later): a books template that records explained money in QuickBooks and Zoho Books against the reason's account (a deposit), as matched payments are recorded now.

Each phase ends with its tests passing and CI green; 2 and 3 can run side by side once 1 is in.

## 10. Tests

- **Engine (database tests)**: explain whole and part; a split with a rest explained; refusals (nothing left, reversed, a customer's credit, more than is left, another business's money); two people explaining and matching at once never count more than the payment; undo restores To match and suggestions; a reversal undoes explanations with matches; `explained` state both ways; the kept table and audit rows.
- **Leaks**: each of §5.1's four cases opens a leak with its words; money fitting none does not; explaining closes the leak as resolved; the owner's You wallet line raises none; Not a leak with a reason explains the money.
- **Recognition**: owner's wallet (and not a staff member's, nor another person's); the withdrawal account and an account marked ours by pseudonym; a paired own transfer, and two that fit left for a person; a payer rule by account and by name, the name rule passing over a payer who matches a customer with something open; never on money that could be owed or matched exactly; undo never re-marks; the switch off marks nothing.
- **Journal and exports**: each reason's account; an own transfer's payout and credit cancelling; debits equal credits; the log export's column; `in_by_kind` sums to money in.
- **API**: permissions (`invoice.manage`; owners for rules, ours and the switch), refusals, masking unchanged.
- **Chat**: the third button signed and checked as today; `cash in 50,000 loan`; the reply words with **yes**; the summary's lines.
- **Web**: Playwright for To match's sheet, the transaction's page and Money in by kind, axe in both themes at 390 px, `plainwords.test.ts` over the new words.
- **App**: widget tests and pictures for the sheet, the transaction's page and Money in by kind, light and dark.

## 11. Questions settled with the founder (6 December 2026)

| # | Question | Options | Settled |
| --- | --- | --- | --- |
| Q1 | Which reasons? | (a) Seven fixed reasons. (b) A short list of the reasons that change the books or the leaks, and **Other** typed in the business's own words | **Settled (founder, 6 December 2026): (b).** Owner's money, a loan, from our own account, a sale with no invoice, not ours: to send back, and **Other** (typed; counted as other income, the words kept). A business's typed words are offered again as quick choices. "Money back from a supplier" is typed under Other; a fixed reason later if it proves common |
| Q2 | May a business add its own reasons? | (a) No. (b) A note on any reason. (c) Its own words, as Other | **Settled by Q1: (c)**, through **Other**, remembered as quick choices; a note on any reason as well. A typed reason is never a new kind for the books: it is other income |
| Q3 | Is recognising money on its own on by default? | (a) Off until turned on. (b) On for the certain ones (the owner's You wallet, the business's own accounts, paired own transfers); payer rules only when an owner ticks **Always**. (c) On, and also guessing from names | **Settled (founder, 6 December 2026): as recommended.** **(b)**, with one switch to turn it all off. Guessing from names is never automatic, only a suggestion |
| Q4 | Should "other income" (or any reason) still be raised once? | (a) Never. (b) Not a leak, but anything explained by someone other than an owner is listed once in the owners' next morning summary. (c) A leak the owner closes | **Settled (founder, 6 December 2026): as recommended.** **(b).** It keeps staff's word visible to the owner without nagging the owner about their own word |
| Q5 | Who may say money is not for an invoice? | (a) Owners only. (b) Anyone who may match money (`invoice.manage`, such as the Bursar). (c) (b), but owners only for owner's money and loans | **Settled (founder, 6 December 2026): as recommended.** **(b)** for one payment, as matching; **owners only** for standing payer rules, marking an account as ours and the switch, since those decide future money |
| Q6 | How far back does it apply? | (a) Only money from now on. (b) The new leak rule at once for everything; open money-in leaks that could not be owed close themselves ("no longer looks owed"); recognition offered as suggestions for money already in To match, automatic only for new money. (c) Everything, automatically | **Settled (founder, 6 December 2026): as recommended.** **(b).** Nothing old is decided silently, and the leaks list shrinks at once to what may be owed |
| Q7 | Should money nobody explained ever become a leak? | (a) Never. (b) After 30 days. (c) Above an amount | **Settled (founder, 6 December 2026): as recommended.** **(a)**: it stays **Not explained yet**, counted in the morning summary and on Money. A leak means money may be lost, and money that fits no invoice is not that |
| Q8 | Does "Money in" on Money still count owner's money, loans and own transfers? | (a) Yes, it is what moved. (b) No | **Settled (founder, 6 December 2026): as recommended.** **(a)**, so it equals Transactions and the bank, with **Income** beside it for what the business earned |
| Q9 | A sale with no invoice, where the business keeps stock | (a) Just the reason. (b) Offer **Record it as a sale** (what was sold, so stock goes down), matched to this money | **Settled (founder, 6 December 2026): as recommended.** **(b)** where the stock area is on, (a) otherwise |

## As built: phase 1

The server (§9, phase 1), 6 December 2026. No pages, chat or recognition yet.

**Tables** (migration `01140_money_in_reasons.sql` (numbered 01050, then 01120, until main took those numbers)):

- `money_entry_reasons` as §7.1, append-only: an undoing is a row naming it (`undoes`, once: a unique index). A trigger (`taskiem_money_entry_reason_kept`) refuses any change but being copied (`mirrored_at`, once) and, for **Not ours**, being sent back once (`sent_back_entry` or `sent_back_note`, `sent_back_by`, `sent_back_at`, then `sent_back_mirrored_at`). Row-level security forced; the 00213 part trigger runs on every new explanation under the payment's lock.
- `money_in_words` (`folded` unique per business, `words` as last typed, `uses`, `hidden`, `last_used_at`).
- `money_in_rules` as §7.1, with no route yet (phase 4); `rule_id` can name one.
- `money_match_state.state` gains `explained`; `payer_customers` keeps the customers the payer was remembered for when matching looked (payer memory is sealed, so the leak rule reads it here).
- `taskiem_money_entry_counted` adds explanations not undone, so `taskiem_money_entry_left`, To match, the part check and splits follow. The dispatch role reads the explanation columns that function and the copy to `money_matches` need (`dispatch_columns.txt`).
- `taskiem_money_could_be_owed(entry)` (not a definer): why money could be owed, or NULL.

**Routes** (`api/money_explain.go`, `api/matching.go`, `api/money.go`):

| Route | Who | Shape |
| --- | --- | --- |
| `GET /v1/money/reasons` | `invoice.read` | `{reasons: [{reason, label, meaning, account}], words: [{words, uses, last_used_at}]}`, words most used first |
| `POST /v1/money/entries/{id}/explain` | `invoice.manage` | `{reason, words?, note?, amount_kobo?, always?}` → the explanation `{id, entry_id, reason, words, note, amount_kobo, what_it_was, account, how, by, at, undone_by?, undone_at?, sent_back?}` |
| `POST /v1/money/explanations/{id}/undo` | `invoice.manage` | → the explanation, undone |
| `POST /v1/money/explanations/{id}/sent-back` | `invoice.manage` | `{payout}` or `{note}` → the explanation, `sent_back` set |
| `POST /v1/money/entries/{id}/match`, `/v1/money/suggestions/{id}/confirm` | `invoice.manage` | take `rest` (as explain's body); the answer is the split with `rest` |
| `POST /v1/money/leaks/{id}/close` | `invoice.manage` | `explain` with `not_a_leak` → the leak and `explanation` |
| `GET /v1/money/unmatched` | `invoice.read` | each payment `could_be_owed`, `owed_why`; `to_send_back: [explanation + channel, reference, received_at, offered_payout?]` |
| `GET /v1/money/entries?movements=true` | `invoice.read` | rows `what_it_was`; `matched=explained`; `reason=` |
| `GET /v1/money/entries/{id}` | `invoice.read` | `explanations` (undone ones too); the entry's `what_it_was` |
| `GET /v1/money/summary` | `invoice.read` | `in_by_kind` (§8.3, its parts add up to `in_settled_kobo`), `income_kobo`, `not_explained`, `not_explained_kobo` |
| `GET /v1/money/exports/log` | `invoice.read` | a last column `what_it_was`; the `reason` and `matched=explained` filters |

Refusals are 409 with a `code`: explaining `nothing_left`, `reversed` (went back or failed), `not_settled` (pending), `customer_credit`, `not_money_in`, `too_much`; undoing `undone`, `sent_back`; sending back `not_to_send_back`, `undone`, `sent_back`, `not_a_payout`. Bad words (no reason, Other without words, words on another reason, over 60 or 120 characters) are 400. `always` is 403 for anyone but an owner, and 409 `not_yet` for an owner until phase 4 (nothing is explained then). Audit: `money.explain` (also for a split's rest and a leak's reason), `money.explain.undo`, `money.explain.sent_back`, with the reason and amount, never the words or note.

**The leak rule as built.** A `payment`, `account_credit` or `statement` in, settled, in naira, recorded over a day ago, matching's state `unmatched` or `suggested`, not a customer's money, with something left (`taskiem_money_entry_left` > 0), is a leak when `taskiem_money_could_be_owed` gives a reason, first of: matching held it (a held reason that is not money going back nor another currency) "Matching held it: …"; an open suggestion "It could be for INV-0104 (Taskiem suggested it)."; an invoice `sent`, `part_paid` or `overdue`, sent before the money came, with exactly what is left due ("(the same amount is due)") or, taking part payments, more ("(it takes part payments)": To match and the leak then name no invoice, as it would be whichever came first: "It could be part of what a customer owes. Check who paid before you match it."); an order waiting for money, placed before, asking exactly what is left; a customer in `payer_customers` with an open invoice or an order awaiting payment ("The payer paid before for a customer who still owes."). The leak's amount is what is left. Open `unmatched` leaks whose money no longer passes close as resolved: with the explainer as `closed_by` and "Said it was the owner's money" when someone explained it (explaining all that is left also closes it at once), else "No longer looks owed" while money is left (the switch-over of Q6, on the detector's next run), else as before.

**Decisions where the spec was silent.**

- An explanation is a part of its payment like a match: one function counts both, and the existing part trigger refuses more than the payment under the payment's lock, for matches and explanations alike.
- `explained` is the state only when nothing is left and an explanation counts; a payment matched in part and explained for the rest is `explained`, one fully matched stays `matched`.
- Explaining money matching has not looked at yet marks it looked at, so an exact match never takes it from under a person's word.
- Undoing re-decides the payment as undoing a match does (`invoicing.ReopenEntry`): with nothing else counting it, its closed suggestions open again.
- Money that went back undoes every explanation of the payment with its matches (`system:reversal`), Not ours included: the refund is what sent it back.
- Money to send back, sent back by a payout: the journal debits **Money to send back** for that payout instead of **Payouts**. The offered payout is a `payout` or `refund` of the same amount within 14 days after the money came, not named for other money; comparing the account it went to waits for own-account pseudonyms (phase 4).
- A rest with nothing left after the parts is refused (`nothing_left`) and nothing is counted.
- Cash and POS money can be explained (the chat's `cash in 50,000 loan` will use it, phase 3); explained cash credits the reason's account, not **Owner's cash movements**.
- Money in by kind shares out each payment in order (invoices and orders, counter sales and riders' cash, each reason, then the rest as the customer's credit, POS and cash as sales, else not explained yet), capped at the amount, so a payment settled net of its fee never counts twice. `customer_credit_kobo` is a part of its own so the parts add up to money in.
- `not_explained` on the summary is now, whatever the period: To match's Not explained yet.
- Old payments the matcher looked at before 01140 have no `payer_customers`, so case 3 cannot catch them; cases 1, 2 and 4 do.

**Tests.** `engine/matching/explain_db_test.go` (whole and part, refusals, quick choices by use, undo, suggestions closed and reopened, the database refusing more than the payment and an explanation racing a match, a split's rest by hand and on a suggestion, reversed and part-refunded money, customer and student credit refused, pending and money out refused, to send back and sent back); `engine/leaks/owed_db_test.go` (each of 5.1's cases with its words, money fitting none and the owner's wallet-to-wallet line not leaks, not explained yet totals, explaining closing as resolved, Not a leak with a reason, the Q6 switch-over) and `leaks_db_test.go` updated; `engine/moneyreport/explained_db_test.go` (each reason's account, sent back, debits equal credits, the export column, the Transactions filters, `in_by_kind` adding up to money in, income); `engine/moneylog/mirror_db_test.go` (explanation, undoing and sent-back rows in `money_matches`, a sent-back row never changed); `api/money_explain_test.go` (permissions for staff, viewer and owner, refusal codes, to send back, the transaction's page, a match with a rest, a leak closed with a reason, the summary, audit lines; every answer checked against the OpenAPI document).

**Left for later phases.** The pages (phase 2: To match's two headings and the sheet, the transaction's **What it was**, the Transactions filter, Money in by kind, To send back, Not a leak asking the reason, a family's claim showing money someone explained; **Record it as a sale** where stock is on uses the stock plan's existing sale matching). The chat (phase 3: the third button, the morning summary's lines for staff explanations and Not explained yet, `cash in … loan`, replies). Recognition (phase 4: the owner's wallet, own accounts and `ours` on saved bank accounts, paired transfers, payer rules and `always`, `PUT /v1/money/settings`, the in-rules routes, hiding quick words, suggestions of a reason in To match, and journal pairing of own transfers' payouts). The books templates (phase 5). Billing is unchanged.

## As built: phase 2 (app)

The phone app (`mobile/`), 7 December 2026, built with the `mobile-screen` skill; the shared parts are in `mobile/lib/chat/money_in.dart`.

- **To match** (`chat/invoice_match.dart`): money with nothing suggested is under **Could be owed** (each with the server's `owed_why` under it) and **Not explained yet**, in place of No invoice suggested; **To send back** below, each with **Sent back** and **Undo**. Every payment, the suggested ones too, has the row **Not for an invoice**, opening a form sheet (`TkFormSheet`): the reasons with their meanings (from `GET /v1/money/reasons`, the app's own words until it answers), **In your own words** with the business's words as quick choices (most used first, "Said 6 times") and **Other…** to type (60 characters, a count), then a note (120) and the amount (what is left, editable; `amount_kobo` is sent only when it differs). No **Always treat…** (phase 4).
- **Sent back** sheet: **The payout Taskiem found** (`{payout: offered_payout}`, chosen first when offered) or **Sent from my bank** with an optional note (`{note}`, "Sent from my bank" when left empty).
- **Splits**: both the customer's-invoices split and **Split by hand across several…** end with **The rest is not for an invoice (₦X)**, ticked to show the reasons (no amount; the rest is what the parts leave); it is the customer's credit or this, never both (`credit_rest` false when `rest` is sent). What was done says "₦X marked as Owner's money."
- **The transaction's page** (`chat/transactions_page.dart`): **What it was**, each explanation a row (the reason, or Other's words, as the title; the note, who said it — you, Taskiem or "a member", as the log keeps ids — and when; "Undone" or "Sent back" as its state) with **Undo** under it; **What it paid for** shows only when something is matched or nothing is said. The Match callout has **Not for an invoice…** under it. The details' Matched line says **Not for an invoice**.
- **Transactions**: a row's line says what it was right after its time; Filters gain **Not for an invoice** (`matched=explained`) and **Not for an invoice: what it was** (`reason=`), each a chip with ✕.
- **Money** (`chat/money_page.dart`): **Money in by kind** after Where it came from, when money came in: **Income** first (not a link), then each kind with money (Invoices and orders, Sales, Owner's money, Loans, From our own accounts, Other with its two most used words, To send back, Customers' credit, Not explained yet). Each opens Transactions for the period, money in, narrowed: invoices and orders `matched=yes`, each reason `reason=`; **Sales** opens the sales with no invoice (`reason=sale`), as the list has no filter for POS and cash takings; customers' credit opens nothing; **Not explained yet** opens To match.
- **Leaks**: **Not a leak** on a leak about money in (`kind` unmatched with an `entry_id`) shows **What it was** with **I don't know yet** first and chosen (the leak closes, the money stays in To match), then the reasons and words; a reason sends `explain` (no amount, no note of its own: the leak's note stands). The note box of the close sheet is now in a form group, so it shows on the sheet.
- **Refusals** in plain words (`explainRefusal`): nothing_left, reversed, not_settled, customer_credit, not_money_in, too_much, undone, sent_back, not_to_send_back, not_a_payout, not_yet; in the sheet as a red note (it stays open), Undo's as a toast.
- **Permissions**: everything is seen with `invoice.read`; Not for an invoice, Sent back, Undo and the split's rest only with `invoice.manage`.

Not in the app: there is no school bursar's To match in the app (a family's claim pointing at explained money is web only), and no chat or morning summary lines (phase 3).

Tests: `mobile/test/money_in_test.dart` (with `money_in_fixture.dart`): the words and the draft, both headings and To send back, the sheet with a reason, note and part, a quick word and Other typed, refusals, Sent back both ways and Undo, both splits' rest, permissions, What it was with Undo (and refused), the callout's Not for an invoice, the Transactions filters, Money in by kind opening Transactions and To match, Not a leak with and without a reason, large text. Pictures: `money-in-to-match`, `money-in-sheet`, `money-in-sent-back`, `money-in-transaction`, `money-in-by-kind` (light and dark); `invoice-match` and `invoice-match-unsuggested` redrawn for the new row and heading.

## As built: phase 2 (web)

The web pages (§8, §9 phase 2), 7 December 2026. No server change.

**Pages** (`web/src/pages/MoneyIn.tsx`, helpers in `web/src/lib/moneyIn.ts`):

- **Invoices > To match** (`Invoices.tsx`): **No invoice suggested** is now two headings, **Could be owed** (each card says why, from `owed_why`) and **Not explained yet** (by `could_be_owed`). Every payment card, suggested ones included, has **Not for an invoice…**, which opens the sheet: the five reasons, each with its line of meaning; the business's own words as quick choices (most used, then most recent, each once, at most eight); **Other…** to type new words (a count of the 60 characters); an optional note (120); the amount, all that is left by default and editable (sent as no amount when it is all that is left, so money matched meanwhile is not asked for again; not asked for money in another currency). **Always treat money from this payer as this** is left out until phase 4. **To send back** lists money said not to be ours, with **Sent back…** (the money Taskiem found sent out, `offered_payout`, chosen first when there is one; else **Sent from my bank** with a note) and **Undo**.
- **Split by hand across several…** gains a last row, **The rest is not for an invoice**, with the same reasons (no amount: the rest is what the parts leave), sent as the match's `rest`. The suggestion's own split (which can keep the rest as the customer's credit) is unchanged.
- **The transaction's page** (`Transactions.tsx`): **What it was**, each explanation with what it was, the amount, who said it (Recognised by Taskiem for phase 4's) and when, **Undo** while it counts, undone ones struck through with who undid them and when, sent back ones with how. On wide screens it sits beside **What it paid for** when the payment is split; **What it paid for** is left out when nothing was matched and something explained counts. The **Match** call to action gains **Not for an invoice…**.
- **Transactions**: a row's status reads what it was where it read To match (and, matched in part, the rest's words on its line). The Matched filter gains **Not for an invoice**, and with it a **Reason** filter (`matched=explained`, `reason=`), kept in the address and in the downloads.
- **Money > Overview**: **Income** under Money in (when it differs), and the **Money in by kind** card: Money in and Income, then Invoices and orders, Sales, Owner's money, Loans, From our own accounts, Other (its three biggest words by name), To send back and Customers' credit, those with money, each with a bar of its share; **Not explained yet** always, opening To match. Each kind opens Transactions for the same period filtered to it: Invoices and orders `matched=yes`, the reasons `matched=explained&reason=…`; Customers' credit opens nothing. **To look at** gains **To send back**, and its To match line splits what could be owed from what is not explained yet.
- **Money > Leaks**: **Not a leak** on a leak about money in (`unmatched` with an entry) asks **What was the money?** with the same reasons and **I don't know yet**; one must be chosen. A reason is sent as the close's `explain`.
- **Permissions**: `invoice.read` sees the headings, To send back, What it was and Money in by kind; only `invoice.manage` sees Not for an invoice…, the split's rest, Sent back… and Undo.
- **Refusals** are worded by their code (`refusalWords`): `nothing_left`, `reversed`, `not_settled`, `customer_credit`, `not_money_in`, `too_much`, `undone`, `sent_back` (for undoing and for sending back apart), `not_to_send_back`, `not_a_payout`, `not_yet`.

**Left for later.**

- A family's **I have paid** claim showing explained money beside it (§6.9): a claim names no payment (`MoneyClaim` has no entry), so the page cannot tell which explained money it points at; it needs the server to link a claim to the money it found.
- **Record it as a sale** (Q9): recording a counter sale against money already in (`POST /v1/stock/sales` with `entry_id`) takes only a terminal's (POS) money of the whole amount, and does not count explanations; a transfer would need that route changed. The sheet offers **A sale with no invoice** only.
- Sales in Money in by kind opens Transactions filtered to sales with no invoice only: card and cash takings have no filter of their own.

**Tests.** `web/src/lib/moneyIn.test.ts` (the reasons, quick choices' order, the sheet's choices, Other's 60 characters, the note, amounts, the request, every refusal code, permissions, what was said and undone, sent back, the two headings, a split's rest, Money in by kind and its links, the Transactions filter and rows); `plainwords.test.ts` covers the new page and helpers. `web/e2e/money-in.spec.ts`: axe and no sideways scroll at 360, 390 and 1280 px in both themes for To match with both headings, the sheet (and Other typed too long), Sent back, the transaction's page with What it was and Undo, Money in by kind, and Not a leak asking the reason, against a stand-in for the money routes, checking each request's body; a reader sees none of the actions; and against the real server, a payment explained from To match (explaining it again refused as `nothing_left`) and undone on its page, back in To match. `matching.spec.ts` finds its pickers by role, as Not for an invoice now also speaks of invoices.

## As built: phase 2 leftovers (server)

The server for what the web and the app left (7 December 2026): **Record it as a sale** (Q9), a family's **I have paid** claim showing money someone explained (§6.9), a filter for every sale, and who said it by name. Migration `01150_money_in_sales.sql`. No pages: the web and the app build on these next.

### Record it as a sale (Q9)

**Decision: the sale is counted as an explanation, not as a match.** Money explained as **A sale with no invoice** is recorded as the sale it was: a `money_entry_reasons` row of reason `sale` naming the sale (`sale_id`, new), and a `stock_sales` row of the new status `explained` that names **no** money of its own (`entry_id` stays NULL). So the money is counted once, by the explanation: `taskiem_money_entry_counted` (and with it To match, leaks, splits and the part check), the journal (**Sales**), Money in by kind (**Sales**), Transactions' `what_it_was` ("A sale with no invoice"), `reason=sale` and the kept `money_matches` copy all treat it as any sale with no invoice, and the sale-side joins on `stock_sales.entry_id` (Transactions' "sale S-…", the journal's counter sales, the evening's unsold terminal money) never see it. The sale moves the stock, counts in the day's sales (`GET /v1/stock/sales`, the evening total, staff figures) by how the money came (`pos` for a terminal's money, `cash` for cash, else `transfer`), sold when the money came. A sale's JSON (`StockSale`) gives an explained sale's `entry_id` from its explanation.

**Undo** is the explanation's (`POST /v1/money/explanations/{id}/undo`, `invoice.manage`, as for any explanation): the sale is marked undone (`undone_at`, `undone_by`, once; nothing else about it changes) and each item's stock comes back by an **adjustment** of what the sale took ("Sale S-7QX4KD undone", key `sale-undone:<sale>:<movement>`), in the same transaction; an undone sale leaves the day's sales and staff figures. Money that goes back to the payer undoes it the same way (`system:reversal`). There was no undo of a sale before; a sale whose money is matched stays as it was ("correct the stock with an adjustment").

**Database guards** (01150): an explained sale is counted by its explanation, of reason `sale` and the sale's amount, and is undone exactly when its explanation is (deferred constraint triggers `stock_sale_explained` and `money_entry_reason_sale`, checked at commit); `money_entry_reasons.sale_id` once, only on a `sale` explanation that is not an undoing; the kept-sale trigger lets an explained sale change only by being undone. **A sale naming money now goes through the part check** (`stock_sale_part`, after insert or a change of `entry_id`, under the payment's lock): a terminal's sale given its items, a cash sale's takings and a waiting sale matched to its money can never count money already explained or matched. The stock code's "free money" test (`freeSQL`: matching sales to their money, the evening's unsold terminal sales) also leaves out money explained, so a terminal's money said to be the owner's is no longer listed as unsold.

**Routes**

| Route | Who | Shape |
| --- | --- | --- |
| `POST /v1/money/entries/{id}/sale` with `Idempotency-Key` | `invoice.manage` and `table.edit`; the Stock area on | `{lines: [{item_id, quantity, price_kobo?}], amount_kobo?, note?}` → **201** `{explanation, sale}`; the same key again **200** with the same. `amount_kobo` is how much of the money the sale was (the lines' prices added up when left out); no more than is left; part of the money is fine, and the rest can be explained, matched or recorded as another sale. `note` ≤ 120, kept on both |
| `POST /v1/money/entries/{id}/sale` | the same | `{sale_id}` → **200** `{sale}`: a sale **waiting** for its money (the one To match offers, below) matched to this money whole, as Taskiem matches sales to their money (`matched_how` `owner`); a match, not an explanation |
| `POST /v1/money/explanations/{id}/undo` | `invoice.manage` | as before; a sale recorded from it is undone, its stock back (the explanation's `sale.undone_at` set) |
| `GET /v1/money/unmatched` | `invoice.read` | each payment may carry `offered_sale: {id, reference, amount_kobo, items, sold_at}` (§4.4) |

Refusals are 409 with a `code`: explaining's (`nothing_left`, `reversed`, `not_settled`, `customer_credit`, `not_money_in`, `too_much`), `stock_off` (the Stock area is off, or no stock is kept yet), `key_used` (the key recorded another sale), `sale_not_waiting` (the sale was paid or matched meanwhile), `not_free` (the money is not of the waiting sale's amount, is a customer's, or something counts it already). 400 for no lines and no `sale_id` (or both), a missing key, an item that is only counted (a material) or unknown (404), no price and no amount. 503 where stock is not available. Audit: `money.explain` (with `sale_id`), `stock.sale` (with `entry`), `money.explain.undo` (with `sale_id`), `stock.sale_matched`.

**Shapes.** The explanation (`MoneyExplanation`) gains `sale: {id, reference, items, undone_at?}` (reason `sale` only; `items` in words, "2 bags Rice, 1 Garri"). `StockSale.status` gains `explained`, and `undone_at`, `undone_by`. **The offered sale** (§4.4): a sale recorded the same Lagos day, paid by transfer or on the terminal (a terminal's money is offered only terminal sales), still **waiting**, of the payment's whole amount, when nothing counts the payment yet; the nearest in time. Matching usually takes such a sale itself within 12 hours; the offer catches the rest (money later the same day, or a sale said to be by transfer paid on the terminal). It is offered only where the Stock area is on.

**For the pages.** On **Not for an invoice…**, choosing **A sale with no invoice** where the Stock area is on (`GET /v1/settings/areas`) and the person has `table.edit` offers **Record it as a sale**: the items (from `GET /v1/stock`), how many, the price (the item's by default) and the amount (what is left by default; `amount_kobo` sent always, so the price and the money can differ), then this route. Without stock, or without `table.edit`, the reason alone (`/explain`). **What it was** shows `sale.reference` and `sale.items` under the reason, and Undo says the stock comes back. When `offered_sale` is there, To match shows "Could be sale S-… (2 bags Rice) recorded at 10:15" with **Yes, it paid this sale** (`{sale_id}`).

### A family's claim showing money someone explained (§6.9)

**Matching rule.** A claim names no payment and its payer is sealed, so it is matched on what the parent typed: an explanation **not undone**, of settled naira money in that came from **one day before to three days after** the day the parent says they paid (Lagos days), where either the explained part or the whole payment is the **claimed amount**. At most five, the nearest to the day first (`matching.ExplainedNear`, `ClaimDaysBefore`, `ClaimDaysAfter`). Any reason counts (Other income, Not ours, a loan…): the point is that someone said it was not the school's fees.

**Fields.** Each open claim gains `explained: [MoneyExplainedNear]` — the explanation (with `by_name`, `what_it_was`, `amount_kobo`, `at`) plus the money's `channel`, `reference`, `received_at` and `entry_amount_kobo` — on `GET /v1/schools/claims` (`school.read`; `[]` for claims not open, and on the resolve answer) and on `GET /v1/money/unmatched`'s `claims` (`invoice.read`). The bursar undoes it with `POST /v1/money/explanations/{id}/undo` (`invoice.manage`), and the money is back in To match to match to the student's fees. The words for the page: "Marked as Donation by Ada Bursar on 3 Dec" with **Undo**.

### Every sale: the takings filter

`GET /v1/money/entries?movements=true&sales=all` and `GET /v1/money/exports/log?sales=all` (any other value 400; the PDF statement says "Sales only"): every movement of which some is a sale as **Money in by kind** counts **Sales** — settled naira money in, some of it not counted towards an invoice or order, that a counter sale or a rider's cash counts, that was said to be a sale with no invoice, or that is POS or cash takings with money left nothing else counts (not a customer's). Its totals' `in_settled_kobo` is the whole of each such movement (as for every filter); `in_by_kind.sales_kobo` is the sales' share of them. Money in by kind's **Sales** opens Transactions with `direction=in&sales=all` for the period.

### Who said it, by name

Every explanation (the transaction's page `explanations`, To send back, the explain, undo and sent-back answers, claims' `explained`) carries `by_name` beside `by`, `undone_by_name` beside `undone_by`, and `sent_back.by_name`: the member's name as the business's pages show it (trimmed; never their email or number); **Taskiem** for what Taskiem recognised or did on its own (`system:…`, `how` `recognised` or `rule`); **A member** for a member with no name or someone no longer a member; "A workflow", "An API key", "An assistant", "Taskiem support", "An app connected to Taskiem" for those (`matching.ActorName`). The Transactions rows and the money log export name no one, so nothing changed there.

### School pages in the app (item 5)

The app has the bursar's money To match already: the school's close page opens the same `InvoiceMatchPage` (`GET /v1/money/unmatched`), which counts the families' claims but sends the bursar to the web for them ("under Schools, on the web"); a student's page lists that student's open claims with **Dismiss** (`GET /v1/schools/claims?status=open&student=`, `POST /v1/schools/claims/{id}/resolve`). The server needs nothing new for the app to show the claims in To match: the same routes as the web — `claims` on `GET /v1/money/unmatched` (each with `explained`), or `GET /v1/schools/claims` (open by default; `student=`, `family=`, `status=any`, `reveal=true` with `pii.reveal`), dismiss with `POST /v1/schools/claims/{id}/resolve {reason}` (`school.manage`), undo explained money with `POST /v1/money/explanations/{id}/undo` (`invoice.manage`), and match the money to the student's invoice as any payment (`POST /v1/money/entries/{id}/match`).

### Tests

`engine/stock/sales_money_db_test.go` (a transfer recorded as a sale in part and the rest, stock down, counted once, the state `explained`, the same key, `too_much`, `nothing_left`, the key used for other money, no amount; the day's sales; a waiting sale not taking explained money; the database refusing a sale counting explained money, a change to an explained sale, and an undo of one without the other; undo giving the stock back and the money left again, undone twice refused; a terminal's money explained not given to a sale nor listed unsold; the offered sale and taking it, twice refused); `engine/matching/explain_names_db_test.go` (names: a member's, no name, not a member, Taskiem for an undo by the system, sent back by name, other actors; a claim's explained money within the window and not outside it, nor of another amount, nor undone; a sale from money undone with its reversal); `api/money_sale_test.go` (permissions, refusals and their codes, 201 and the same key 200, stock, To match, the transaction's page, Money in by kind's Sales and the journal's one Sales line, `sales=all` on Transactions and the log export equal to the summary's Sales, undo, the offered sale taken and refused twice, `not_free`, audit, the Stock area off); `api/schools_family_test.go` (a claim showing money the bursar explained, by name, on both reads, undone from there). Every answer is checked against the OpenAPI document.

## As built: leftovers (app)

The phone app (`mobile/`) on the leftovers' routes, 7 December 2026, built with the `mobile-screen` skill.

- **Record it as a sale** (`chat/money_in.dart`): in **Not for an invoice**, choosing **A sale with no invoice** where the Stock area is on and the person has `table.edit` (and `invoice.manage`) shows **The sale**: **Just say it was a sale** (the reason alone, `/explain`, as before) or **Record what was sold**. Recording adds items from `GET /v1/stock` (`pickOneOf`, with a search over eight; materials and a product's parent with sizes left out, each size its own item), each with **How many** and **Price each** (the item's price to start) and **Remove**; the sheet's foot says what they come to ("2 things · ₦30,000"), and the amount follows that total until it is typed (part of the money is fine; no more than is left). **Record the sale** sends `POST /v1/money/entries/{id}/sale {lines: [{item_id, quantity, price_kobo}], amount_kobo, note?}` with an `Idempotency-Key` from a `RequestKey` (`sale-…`): after no answer, a 429 or a 5xx the button reads **Try again** and sends the same key; after any other refusal the next try is a new key. Done: "₦30,000 recorded as sale S-9ZZ2: 2 bags Rice. Undo it on the transaction’s page."
- **The offered sale**: a payment in To match with `offered_sale` shows it under **May be for** ("Sale S-7QX4KD", "2 bags Rice · recorded at 10:15", its amount) with **This is it** (`{sale_id}`, with its own key) for `invoice.manage`; done: "₦40,000 matched to sale S-7QX4KD."
- **What it was** shows a sale's reference and items first in its line ("Sale S-9ZZ2: 2 bags Rice · Said by Ada Bursar, …"); its action is **Undo the sale**, which asks first ("Undo sale S-9ZZ2?", what was sold comes back into the stock) and says "Undone: the money is back in To match and the stock is back."; an undone sale's line ends "the stock back".
- **Refusals** gain `stock_off`, `key_used`, `sale_not_waiting`, `not_free` in plain words (the explain ones as before).
- **School claims in To match** (`school/claims.dart`, `ClaimCard`): To match (and so the school's close page, whose claims open it) lists **Families say they paid** from `claims` on `GET /v1/money/unmatched`, in place of "on the web": each claim ("₦30,000 by transfer", the student, class, the day paid, its reference), then each `explained` money ("Maybe this: ₦30,000 on 3 Dec", "Marked as Donation by Ada Bursar · Paystack (main) · TRF-12") with **Undo** (`invoice.manage`; the money is back in To match, to match to the fees with the cards above as any payment), and **Dismiss** (`school.manage`, the reason sheet, `POST /v1/schools/claims/{id}/resolve`). The student's page shows its claims with the same card (without the student's name), moving its Dismiss sheet to `DismissClaimSheet`.
- **Sales filter**: Money in by kind's **Sales** opens Transactions with `direction=in&sales=all`; Filters gain **Sales: takings and sales with no invoice** (Any, Sales only), a chip **Sales** with ✕, kept in the export's query.
- **Names**: who said it, who undid it and who sent it back are `by_name`, `undone_by_name`, `sent_back.by_name` where the server gives them ("you" for the person's own); "a member", Taskiem or an API key as before when absent.

Left: matching the claim itself (a claim names no payment; the bursar matches the money as any payment once found), and the explained money on the school's close page's own list (it opens To match).

Tests: `mobile/test/money_in_left_test.dart` (the words; the sale form with the total, the amount following and the key; part of the money with a note and nothing added refused; Try again keeping the key after 503 and 429, a new one after a refusal; refusals and only the reason without `table.edit`; the offered sale taken, refused, and not offered to a reader; What it was with the sale and names, Undo asking and the stock back; the claims with the explained money, Undo and Dismiss, by permission; the Sales filter from Money and in Filters; large text). Pictures: `money-in-sale`, `money-in-offered-sale`, `money-in-sale-transaction`, `money-in-claims` (light and dark).

## As built: leftovers (web)

The web pages for the phase 2 leftovers (7 December 2026), on the server's routes above. No server change. Helpers in `web/src/lib/moneyIn.ts`.

- **Record what was sold** (Q9): in **Not for an invoice…**, choosing **A sale with no invoice** offers a tick, **Record what was sold**, where the Stock area is on, the person has `table.edit`, `GET /v1/stock` says stock is kept with something to sell (products, not materials, not a product of sizes), and the money is naira. Ticked: lines of an item, how many and the price for one (the item's when left empty), **Add another item**, and **Amount of this money the sale was** (left empty: the lines' prices; part of the money is fine, never more than is left). **Record the sale** sends `POST /v1/money/entries/{id}/sale {lines, amount_kobo, note?}` (`amount_kobo` always) with an `Idempotency-Key`, kept for the next try only after no answer, a 429 or a 5xx; any other answer and the next try is a new key. What was done: "₦60,000 recorded as sale S-7QX4KD (2 bags Rice): the stock went down." Without stock the sheet is as before (`/explain`).
- **What it was** shows the sale under its reason ("Sale S-7QX4KD: 2 bags Rice"; undone: "Undone: the stock came back"), says under Undo that it undoes the sale too and the stock comes back, and after Undo says the stock of the sale comes back.
- **The offered sale** on To match: a card with `offered_sale` shows **May be this sale**, "Sale S-12 (2 bags Rice, 1 Garri) — same day, same amount, recorded at 10:15" (the card's clock), and **This is it** (`invoice.manage` and `table.edit`), sending `{sale_id}`.
- **Refusals** in plain words: the sale's `stock_off`, `key_used`, `sale_not_waiting`, `not_free`, besides explaining's.
- **A family's claim** (the bursar's To match and a student's claims, both through `ClaimRow` in `SchoolFamily.tsx`): an open claim's `explained` money is shown under it, "Maybe this: ₦40,000 on 5 Dec 2026 via Paystack (main), marked Donation by Ada Bursar", linking to the transaction, with **Undo** for `invoice.manage`; then "Undone: ₦40,000 is back in To match, to match to the student's fees." (on a student's page with a link to To match).
- **Sales filter**: Money in by kind's **Sales** opens Transactions with `direction=in&sales=all`. Transactions gains a **Sales** filter (**Every sale**, which also sets Money in), saying what it covers, kept in the address and sent to the list, the CSV and the PDF statement.
- **Names**: who said it, who undid it and who said it was sent back read `by_name`, `undone_by_name` and `sent_back.by_name` ("you" for the person reading; the server's "A member", "An API key"… in lower case mid-sentence), falling back to the members list and "a member" when absent; To send back rows say who said it.

**Tests.** `web/src/lib/moneyInLeft.test.ts` (sellable items, when the sale is offered, the lines' total, every problem, the request body, key reuse, the offered sale's words and body, the four refusals, names with and without `by_name`, a claim's explained money, the Sales filter in the address, list and downloads); `plainwords.test.ts` now covers `SchoolFamily.tsx` and `schoolFamily.ts`. `web/e2e/money-in.spec.ts`: axe and no sideways scroll at 360, 390 and 1280 px in both themes for the offered sale on To match (taken), a claim beside explained money (undone), the sheet recording what was sold (a 503 retried with the same key, a 409 then a new key, the body checked), the transaction's page with a sale and names, and Transactions with every sale; and against the real server, which keeps no stock (no Xenibase in `serve.sh`): recording a sale refused as `stock_off`, the sheet offering no sale, money marked as a sale listed under every sale and in the CSV.

**Left.** Recording a sale end to end against the real server needs stock kept, which the e2e server cannot (no Xenibase); the API tests cover it.

## As built: phase 3

The chat (§3.5, §9 phase 3), 7 December 2026: WhatsApp, Telegram, Slack and the Taskiem chat on the web and in the app, the answers all the server's (`api/chat_money_in.go`; the words in `engine/lang`). Migration `01160_chat_money_sent.sql`.

**On the match question.** The question about a payment ("₦9,000 came in on 7 Dec 10:15 through Paystack (main). Is this for INV-0104…?") has a third button, **Not for an invoice**, beside **Yes, match** and **No**, on every question (`matchAsk`, so also the next one after **No**). It offers what the money was: a WhatsApp list (one section, at most ten rows, titles of 24 characters at most; button "Choose"), and buttons on Telegram (one to a row), Slack and the Taskiem chat (titles of 20 at most):

> What was the ₦9,000 that came in on 7 Dec 10:15?
>
> Owner's money · A loan · Our own account · Sale, no invoice · Not ours: send back · POS settlement · Other…

The five reasons, then the business's own words for Other (`QuickWords`, most used first, as many as fit ten rows with **Other…**; words longer than 60 bytes are left to be typed), then **Other…**, which asks "What was it? Say it in a few words, like *POS settlement* (up to 60 characters)." and takes the next message as the words (longer is asked again; another button lets the words go). A reason is recorded at once through `matching.ExplainTx`, the API's path (`invoice.manage`, the audit's `money.explain` with `channel`), for all that is left, and said back: "Marked as the owner's money. Undo on the transaction's page: https://…/money/transactions/<id>" (without the link where no web address is set). Refusals are the engine's, in its words: "I could not mark it: nothing is left of this payment to explain…".

**Signed payloads.** Each button carries `mx1.` + base64url(what it does — `a` the reasons, `r` a reason, `o` Other… —, the business, the money, the member, the reason's index in `matching.Reasons`, and a business's words) + an HMAC-SHA256 under the chat token key ("taskiem/explain-button/v1"), at most 200 characters: a WhatsApp row's id holds it; Telegram keeps it behind a 24-byte `c:` id (64 bytes of callback data), as every button there; Slack's value holds 2,000. A press counts only from the member it was signed for, in a business they belong to, holding `invoice.manage` then ("You cannot match payments in Ada Foods."); it is about the money, not the suggestion, so it works after **No** too, and **Yes, match** after it finds the suggestion closed.

**The Taskiem chat** (web and app) is never sent match questions (they go to chat apps through the outbox); its payment card (`GET /v1/chat-alerts`, kind `unmatched`) carries `not_for_invoice`, for those with `invoice.manage`: the signed reply that, sent as `POST /v1/taskiem-chat {reply}`, answers with the reasons as buttons, as above. The cards themselves do not show it yet (below).

**A reply to a money-in message.** Each question sent is kept under the id the channel gave it, for its member, two weeks (`chat_money_sent`: business, member, channel, message id, the money; nothing personal). A reply quoting it is read before anything else the conversation is in the middle of:

> (quoting the question) that was a loan from Mama Bisi
>
> Mark the ₦5,200 that came in on 7 Dec 10:20 as a loan? **Yes** / **No**
>
> yes
>
> Marked as a loan. Undo on the transaction's page: https://…

`that was my money`, `loan`, `sale`, `from our account`, `sent by mistake`, `for POS settlement` (Other, those words): what follows a reason's words is its note ("from Mama Bisi", 120 characters); `not for an invoice` offers the list; words that say none of these go on as any message. **No** says "Left as it was." Tied by WhatsApp's `context.id`, Telegram's `reply_to_message` and Slack's thread (`thread_ts`, the question's `ts`). The Taskiem chat quotes no message, so there is no reply there; its card does the same.

**Typing it.** `cash in <amount> <words>` (`parseMoneyCommand`, and each language's cash-in words, `parseMoneyWords`) reads what the cash was from the words after the amount (`cashInReason`):

| Typed | Shown, then recorded on yes |
| --- | --- |
| `cash in 50,000 loan from Ade` | Record ₦50,000 cash in: loan from Ade, as a loan? → Recorded. ₦50,000 in, marked as a loan. (note "from Ade") |
| `cash in 200k my money` | … as the owner's money? |
| `cash in 30k sale` | … as a sale with no invoice? |
| `cash in 40k from our account`, `transfer from my account` | … as money from our own account? |
| `cash in 5k sent by mistake`, `not ours` | … as not ours, to send back? |
| `cash in 50k for POS settlement` | … as other income: POS settlement? (Other, the words after *for*, 60 characters) |
| `cash in 20,000 till` | Record ₦20,000 cash in: till? (as before) |

The entry's description stays the words typed; on **yes** the cash entry is recorded and explained in one transaction (`EnterTx`, then `ExplainTx`, audited), so the journal credits the reason's account (§3.3) instead of **Owner's cash movements**; a **yes** delivered twice records one entry and one explanation. Cash out never takes a reason.

**The words** are each language's (`engine/lang/intents/<tag>.json`, `money_in` by answer and `money_in_lead`, read by `lang.MatchMoneyIn` without case or tone marks, the person's language then English, the longest words winning): English's "my money", "owner's money", "I put in", "loan", "borrowed", "from our account", "transfer from my account", "sale", "sent by mistake", "not ours", "not for an invoice"…, after leads such as "that was", "it was"; Pidgin's "na my money", "na loan"…; Yoruba's "owó mi", "owó yá"…; Hausa's "kuɗina", "bashi"…; Igbo's "ego m", "ego mbinye"…, all drafts, unreviewed, as the messages in the other four catalogues are. The understanding engine (`chatIntents`' `money.cash`) was not changed: its "cash in" still sends the message to the cash-in command, which reads the reason.

**After a question of the model's** (`wholeCommand`), `cash in … <reason>` with its amount stands alone, in English and in the other languages' cash-in words.

**The morning summary** (`sendMoneyDailyItem`), after yesterday's money:

> 2 payments, ₦85,000, not explained yet.
> Say what it was in To match: https://…/invoices/match
>
> Said by your team since the last summary:
> Bisi said ₦40,000 was other income: POS settlement.

The first line, to everyone who gets the summary, is To match's **Not explained yet** that morning (`matching.NotExplained`). The second part goes to owners only: explanations by people (`how` person) who are not owners of the business, not undone, said after the business's previous summary that was sent (or from the start of the day it covers) up to this one's (`matching.ExplainedByOthers`, at most 20, by name), so each is listed once. Neither is in the template sent outside WhatsApp's window, which carries yesterday's line only.

**Decisions where the spec was silent.**

- The button is about the money, not the suggestion (the question names a suggestion): a payment whose suggestions were all turned down can still be said not to be for an invoice, and an explanation closes the suggestion.
- A reason from the list is recorded at once (as tapping a reason on the web does); only a reply in words is shown first and recorded on **yes**, as the spec asks.
- Owner's money, said from chat by an owner, is not listed back to them; an undone explanation is not listed.
- A quiet day still sends no summary; what someone said meanwhile is listed in the next one sent.
- Other's words typed longer than 60 characters in `cash in … for …` or a reply are cut to 60; typed after **Other…** they are asked again.

**Tests.** `api/chat_money_in_test.go`: on WhatsApp the third button (signed, at most 200 characters, another member's refused), the list's rows and limits, refused without `invoice.manage` and nothing recorded, a reason recorded with the link, the transaction's page and the audit line, twice refused, **Yes, match** afterwards matching nothing, Other… with words too long then recorded, the words back as a quick choice (used twice), replies quoting the question (a loan with its note on yes, a sale left on no, "for POS settlement", "not for an invoice" offering the list, "help" going on); on Telegram the third button, the reasons as buttons and a reason recorded, the question kept under its message id and a reply on yes; in the Taskiem chat the card's `not_for_invoice` (none for a viewer), the reasons as buttons, a viewer refused the owner's, a loan recorded and the card gone, Other… and its words, and cash in with a reason typed there; cash in with each reason, Other's words and none, the journal's accounts and Owner's cash movements once, a viewer refused, Pidgin; the morning summary's two lines, To match's link, owners only, an owner's own word not listed, listed once. `chat_money_in_internal_test.go`: cash in's words in English and the other four languages, replies' words, the buttons signed, read back and forged. `chat_pending_question_test.go`: `cash in 50,000 loan from Ade` and `cash in 30k for POS settlement` after a question. `engine/lang`: `MatchMoneyIn` in five languages. Updated: `whatsapp_matching_test.go`, `matching_orders_test.go` (three buttons).

**The cards since.** The Taskiem chat's payment card in the app and on the web now shows **Not for an invoice** as its second action (`mobile/lib/chat/alerts.dart`, `web/src/pages/ChatAlerts.tsx`), when the card carries `not_for_invoice` and the person has `invoice.manage`: it sends `{reply, text}` to `POST /v1/taskiem-chat`, which answers with the reasons as buttons, as above. Typed words and cash in work there too.


## As built: phase 4 (server)

Recognised on their own (§4, §9 phase 4; §11 Q3, Q5, Q6), 7 December 2026: the server only (`engine/matching/recognise.go`, `api/money_recognise.go`). Migration `01170_money_in_recognised.sql`. The web and the app build on these next.

### When Taskiem marks money on its own

Matching looks at each new money in once (as before): exact matches first; then suggestions; then, for money it left for a person (state `unmatched`, not held, no open suggestion, not a customer's credit, something left) of kind `payment`, `account_credit` or `statement` in naira, with the switch on, **recognition**. It marks the money only when it is certain **and** `taskiem_money_could_be_owed` says nothing (§5.1): the whole of what is left, as an explanation with `how` `recognised` (by `system:recognised`) or `rule` (by `system:rule`, naming the rule), a `why` in words, audited as `money.explain` (actor `system:…`, `how` in the detail) and copied to the kept `money_matches` table as any explanation (its `why` among the row's `reasons`). Money that went to a suggestion, matched exactly, was held or could be owed is never marked: To match offers it instead. A failure to recognise is logged and leaves the money in To match; it never stops matching.

| Case (§) | Marked as | Why (the words people read) | Example |
| --- | --- | --- | --- |
| 4.1 | Owner's money | From the owner's own wallet on You | Ada, an owner, sends ₦50,000 from her wallet on You into Ada Foods' wallet: marked at once. Bisi, staff, does the same: not marked, not suggested |
| 4.2 | From our own account | From the account you withdraw to | ₦400,000 comes in from 111-222-3334, the account Ada Foods withdraws to |
| 4.2 | From our own account | From an account you saved as yours | ₦300,000 from 0123456789, a saved bank account an owner marked This is our account |
| 4.2 | From our own account, paired | The same amount as the ₦20,000 sent to our own account on 5 Dec | Ada Foods pays ₦20,000 from Taskiem to its GTBank account (saved, ours); the GTBank statement uploaded later has a ₦20,000 money-in line two days on: the line is marked and the payout named, so the journal cancels the two |
| 4.3 | the rule's reason, words and note | You said to always treat money from this payer as a loan | An owner said Mama Bisi's ₦100,000 was "A loan: From Mama Bisi" and ticked Always; her next ₦40,000 from the same account is marked so |

Only new money: what was in To match before is never marked (Q6), even after an account is marked as ours or a rule made; undone, a payment is never marked again (matching looks at money once).

**Own accounts.** Accounts are compared by the business's own pseudonym of the account's **digits** (`moneylog.AccountKey`, the pseudonym **Accounts paid** keeps): no number is stored again. The bank's code is not compared: rails rarely give the paying account's bank, and the same ten digits at another bank paying the business are taken as the same account (decision). Own accounts are the withdrawal account (`receive_money.payout_account_number`) and the saved bank accounts of the business marked `ours` (opened when looked at, so a changed number counts at once; removed ones not).

**Paired own transfers.** Where a payout went is now kept, by the same pseudonym (`money_payout_to`, written with a prod `pay_bank` step's completion, by its payout id). A money-in **statement** line (any channel: an uploaded statement names its account only by the channel the person typed, so it is not tied to the saved account) is paired with a settled naira payout of **the same amount**, **within three days** either way (`OwnTransferDays`), to one of our own accounts, not gone back and not paired with other money yet: exactly one → marked, `paired_entry` naming the payout; two or more → left for a person and suggested ("The same amount as 2 payouts to our own accounts"). In the journal, a payout paired with money from our own account (not undone) is debited to **Transfers between own accounts** instead of **Payouts**, and the line credits the same account, so the two cancel. Payouts made before this phase (no `money_payout_to`) and payouts by `pay_many` are not paired (decision: a batch's results name no payout per item).

**The owner's wallet.** `taskiem_money_wallet_payer(entry)` (a definer, reviewed in `definers.tsv`): for a wallet-to-wallet line (`account_credit`, `transfer:<id>`) of the business in scope, `owner` when the payer's wallet is the money space on You of an **owner** of this business, `owners_business` when it is another business (not a money space) one of whose owners is also an owner here, else NULL. Nothing else of the payer is read or answered.

**Payers' rules (§4.3).** `always: true` on `POST /v1/money/entries/{id}/explain` (owners only) explains the payment as asked, then makes a rule in the same transaction: by the payer's **account** pseudonym when the rail gave an account (six digits or more), else by the pseudonym of the payer's **name** (its words, lower case, in order, as payer memory: "OBI ADA C" and "Ada Obi C." are one payer). A rule before for the same payer is stopped (one open rule per payer). The rail named no one: 409 `no_payer`, and nothing is explained. The payer is kept sealed on the rule for the settings page (name; the account's last four only). A rule by account always marks; a rule by name alone marks unless the payer's name is that of a customer with an invoice (sent, part paid, overdue) or order open (every word of the customer's name in the payer's), when it is suggested instead.

### Suggested, never marked (§4.4, Q6)

`GET /v1/money/unmatched` gives each payment, where Taskiem has one, `recognised`: `{reason, words?, note?, what_it_was, why, rule_id?, paired_payout?}`. It is any of the cases above that fits money already in To match, or money that could be owed; and only ever suggested:

- **Another business of the same owner** (wallet to wallet): From our own account, "From another business of the same owner".
- **Two or more payouts that fit** a statement line: From our own account (no `paired_payout`).
- **A rule by name** where the name is an open customer's: the rule's reason.
- **Other, with words typed before**: the payer's (by account or name pseudonym) last money a person explained was Other: those words, "What you said this payer's money was last time". Only money matching looked at from this phase on has its payer's pseudonyms kept (`money_payer_keys`); money from before is worked out from its payer when To match is read.
- **A sale with no invoice**: `offered_sale`, as before (not repeated as `recognised`).

With the switch off nothing is suggested either. Yes is `POST /v1/money/entries/{id}/explain` with the suggestion's `reason`, `words`, `note` and, for a paired one, `payout` (= `paired_payout`).

### Routes

| Route | Who | Shape |
| --- | --- | --- |
| `GET /v1/money/settings` | `invoice.read` | `{recognise}` (on by default) |
| `PUT /v1/money/settings` | `invoice.manage` and an **owner** | `{recognise: bool}` → `{recognise}`; 400 without it |
| `GET /v1/money/own-accounts` | `invoice.read` | `{withdrawal: {bank_name, account} \| null, accounts: [{id, name, title, bank_name, account, ours, marked_by?, marked_by_name?, marked_at?}]}`: the business's saved bank accounts, ours first, numbers masked (`••6789`) |
| `PUT /v1/money/own-accounts/{id}` | `invoice.manage` and an **owner** | `{ours: bool}` on a saved bank account of the business (its `/v1/saved` id) → the account; 404 for anything else |
| `GET /v1/money/in-rules` | `invoice.read` | `?stopped=true` for stopped ones too, `?reveal=true` (`pii.reveal`, audited) for payers unmasked → `{rules: [{id, reason, words?, note?, what_it_was, by (account \| name), payer (masked "M•••"), payer_account? ("••4445"), times, created_by, created_by_name, created_at, stopped_at?, stopped_by?, stopped_by_name?}], revealed}`, newest first; `times` counts the payments it marked, not undone |
| `DELETE /v1/money/in-rules/{id}` | `invoice.manage` and an **owner** | → the rule, stopped; 409 `stopped` when it was |
| `GET /v1/money/words` | `invoice.read` | `{words: [{words, uses, last_used_at, hidden}]}`, hidden ones too, most used first |
| `PUT /v1/money/words` | `invoice.manage` | `{words, hidden: bool}` → the words; found as quick choices tell them apart (case and spaces aside); 404 for words never typed; hidden ones leave `GET /v1/money/reasons`' `words` |
| `POST /v1/money/entries/{id}/explain` | `invoice.manage`; `always` an **owner** (403) | `always: true` now makes a rule (answer's `rule`, as on in-rules); 409 `no_payer`. `payout` (own_transfer only): the payout that sent it, paired; 409 `not_a_payout`, `paired` (another explanation not undone names it) |
| `GET /v1/money/unmatched` | `invoice.read` | each payment may carry `recognised` (above) |

**The explanation** (`MoneyExplanation`, everywhere it appears) gains, all optional: `why` (recognised and rule), `rule_id` and `rule_open` (the rule still marks money: after **Undo** of a rule's mark, an owner is offered to stop it), `paired_payout`, and on the explain answer `rule`. Undo is as for any explanation (`invoice.manage`).

Audit: `money.recognise` (`recognise`), `money.own_account` (`marked` or `unmarked`), `money.in_rule` (`made` with the reason, `by` and the entry; `stopped`), `money.words` (`hidden`), and `money.explain` for each mark (actor `system:recognised` or `system:rule`, with `how`, the rule and the payout). Never a number, name, word or note.

### Decisions where the spec was silent

- `PUT /v1/saved/{id}` was sketched to take `ours`; it is its own route under money (`/v1/money/own-accounts/{id}`) because saved things are changed with `saved.manage` while "ours" is an owner's (Q5) and lives on the settings page; marking does not touch the saved thing's `updated_at`, so it never conflicts with an edit of it.
- `POST /v1/money/in-rules` was sketched; a rule is made only from a payment with Always, as a rule needs a payer the rail named.
- Hiding words is `invoice.manage`, as choosing them is; Q5's owners-only list does not name it.
- Recognition is of `payment`, `account_credit` and `statement` money only: POS sales and cash are takings (§6.11).
- The words-before suggestion follows the payer's latest explanation by a person: offered only when that was Other.
- "Owner" means a member with the role `owner` (partners included); a member with another role paying from their wallet is never recognised (§6.10).

### For the screens

- **To match** (web and app): when a payment has `recognised`, show it at the top of its card ("Looks like your own money", the `why` under it) with **Yes** (explain with its `reason`, `words`, `note`, and `payout: paired_payout` when there is one) and **No** (nothing is sent; it simply stays). In the **Not for an invoice…** sheet, owners get **Always treat money from this payer as this** (`always: true`); a 409 `no_payer` reads "Taskiem was not told who paid this, so it cannot know their money next time." (the answer's `error`); new refusal codes to word: `no_payer`, `paired`, `stopped`.
- **What it was** (the transaction's page): `how` `recognised` or `rule` → "Recognised by Taskiem" with `why` under it (`by_name` is "Taskiem"); after **Undo** of one with `rule_open`, owners see "Stop treating money from this payer this way?" → `DELETE /v1/money/in-rules/{rule_id}`.
- **Money > Settings > Money that is not for an invoice** (owners change, everyone with `invoice.read` sees): **Recognise my own money** (`GET`/`PUT /v1/money/settings`); **Our accounts**: the withdrawal account (always ours, "The account you withdraw to") and each saved bank account with a **This is our account** switch (`PUT /v1/money/own-accounts/{id}`), with a link to Saved to add more; **Payers we always treat the same way**: each rule ("M••• (••4445): A loan: From Mama Bisi", "Marked 3 payments", who made it and when) with **Stop**, and stopped ones under a toggle (`?stopped=true`); **Your own words**: each word with its uses and a **Hide**/**Show** switch (`GET`/`PUT /v1/money/words`).

### Tests

`engine/matching/recognise_db_test.go`: the owner's wallet marked, said why, audited, not a staff member's nor a stranger's, not when an invoice of the same amount is due (could be owed), undone and never marked again but suggested; another business of the same owner suggested only; the switch off marking and suggesting nothing; a saved account marked ours and the withdrawal account, an account not marked, marked later only suggested for money already in To match and marked for new money; a statement line paired with one payout (not with a payout to someone else's account), the payout paired once, the journal's two lines on Transfers between own accounts, two payouts suggested, a person naming the payout (and refused `paired`, `not_a_payout`), five days apart not paired; rules by account (marked with reason and note, counted, audited, undone with the rule still open, a second rule stopping the first, stopped and refused `stopped`, nothing more marked), by name (marked; a customer's name with an invoice open suggested instead), `no_payer`; words before suggested, hidden and shown again. `engine/moneylog/mirror_db_test.go`: a recognised row in `money_matches` with its why. `engine/runtime/moneylog_test.go`: `pay_bank` payouts remembered in `money_payout_to`. `api/money_recognise_test.go`: permissions (owners for the switch, ours, stopping; `invoice.manage` for words and undo; `invoice.read` to read; `pii.reveal` to reveal), the switch off then on, money already in To match offered (Q6), money from an account marked ours recognised and undone, unmarked, Always making a rule that marks the next payment, listed with its count, revealed, stopped (and 409, 404), words before offered and hidden, the audit lines; every answer checked against the OpenAPI document. `api/money_explain_test.go`: Always is now 409 `no_payer` for money with no payer. `engine/db` definers and dispatch columns lists updated.

## As built: phase 4 (app)

The phone app (`mobile/`) on phase 4's routes, 7 December 2026, built with the `mobile-screen` skill; direct transport calls, as the other money-in screens.

- **To match** (`chat/invoice_match.dart`, `RecognisedRow` in `chat/money_in.dart`): a payment with `recognised` shows **Looks like** right under its own row: `what_it_was` as the title, `why` under it, and **Yes** and **No** in green words (`invoice.manage`; a reader sees the suggestion only). **Yes** sends `POST /v1/money/entries/{id}/explain` with its `reason`, `words`, `note` and `payout` (= `paired_payout`) when there is one, and says what was done ("₦40,000 marked as Owner’s money. …"); **No** sends nothing and hides it for as long as To match is open (kept by the page across its 30-second refresh).
- **Not for an invoice** sheet: once a reason is chosen, an owner (role `owner`) sees **Always treat money from this payer as this** (a ticked row, "Taskiem marks their next money so; stop it in Money’s settings"), sent as `always: true`. Not offered to anyone else, for cash or a terminal's sale in To match, on a transaction's page whose answer names no payer (`payer`/`payer_account`), nor while recording a sale's items. Done with a rule: "… Their next money will be marked so too. …". New refusals in plain words: `no_payer` (the server's words), `paired`, `stopped`.
- **The transaction's page**: an explanation with `how` `recognised` or `rule` says **Recognised by Taskiem** in its line, the `why` before it ("From Mama Bisi · You said to always treat money from this payer as a loan · Recognised by Taskiem, 11 Nov 2026, 10:00"). After **Undo** of one with `rule_id` and `rule_open`, an owner is asked "Stop treating money from this payer this way?" (`askSure`, **Stop the rule** / **Keep it**) → `DELETE /v1/money/in-rules/{rule_id}`. A paired one has **The payout it came from**, opening that payout's own page.
- **Money › Settings › Money that is not for an invoice** (`chat/money_in_settings.dart`, page title "Money not for an invoice" to fit the head; the Settings section now shows with `invoice.read`, Labels still `invoice.manage`): **Recognise my own money** (a switch, owners); **Our accounts**: the withdrawal account ("••3334 · The account you withdraw to, always ours") and each saved bank account with a **This is our account** switch (owners), who marked it, and **Save another bank account** (opens Saved, `saved.manage`); **Payers we always treat the same way**: each rule ("M••• (••4445): A loan: From Mama Bisi", "Marked 3 payments · by their account · made by Ada, 5 Nov 2026") with **Stop** (owners, asked first), **Show stopped** / **Hide stopped** (`?stopped=true`, a stopped one marked Stopped with who and when); **Your own words**: each with its uses and a switch, on when offered as a quick choice (`PUT /v1/money/words`, `invoice.manage`). Others see the page with the switches off and "Only an owner changes what Taskiem recognises."

Decisions: To match carries no payer, so Always is offered there for everything but cash and a terminal's sale, and the server's `no_payer` says the rest; payers are not revealed on the settings page (no `?reveal=true` in the app).

Tests: `mobile/test/money_in_recognised_test.dart` (the words; Yes with and without a paired payout, No hiding it and sending nothing, a refusal, a reader without Yes; Always ticked and sent, `no_payer` in the sheet, not offered to staff nor for cash, offered on a transaction by its payer; Recognised by Taskiem with why, Undo then Stop the rule or Keep it, not asked of staff nor for a stopped rule; the paired payout opened; the settings page from Money: the switch, ours, words hidden and shown, a rule stopped, stopped ones shown, a refusal, staff and a reader; large text). Pictures: `money-in-recognised`, `money-in-always`, `money-in-recognised-transaction`, `money-in-settings` (light and dark).

## As built: phase 4 (web)

The web pages for recognised money (§4, §8), 7 December 2026, on the server's routes above. No server change. Helpers in `web/src/lib/moneyRecognise.ts`; the settings page `web/src/pages/MoneyInSettings.tsx`.

- **To match**: a payment with `recognised` shows it at the top of its card: a heading by its reason ("Looks like your own money" for owner's money and our own account; "Looks like a loan", "Looks like a sale with no invoice", "Looks like money sent to you by mistake", "Looks like <words>" for Other), then "From our own account: From the account you withdraw to" (`what_it_was`: `why`). **Yes** (`invoice.manage`) sends `POST /v1/money/entries/{id}/explain` with its `reason`, `words`, `note` and `payout` = `paired_payout` when there is one; **No** sends nothing and hides it until the page is read again. A reader sees the suggestion without the buttons.
- **The sheet** (To match and the transaction's page): **Always treat money from this payer as this** for owners (role `owner`), in naira, and not while recording what was sold. `GET /v1/money/unmatched` names no payer, so on To match it is offered for money of a kind a rail can name a payer for (`payment`, `account_credit`, `statement`); on the transaction's page only when the page has a payer (decision). Ticked, the body gains `always: true`, and what was done says "Money from this payer will be marked the same way from now on; stop it in Money settings."
- **Refusals**: `no_payer` ("Taskiem was not told who paid this, so it cannot know their money next time. Untick Always and save it for this payment only."), `paired`, `stopped`.
- **What it was**: `how` `recognised` and `rule` both read "Recognised by Taskiem" with the `why` under it; a `paired_payout` reads "Paired with money sent to our own account: the two cancel out in your books." with a link to it. After **Undo** of one with `rule_id` and `rule_open`, an owner with `invoice.manage` is asked **Stop treating money from this payer this way?**: **Stop it** sends `DELETE /v1/money/in-rules/{rule_id}`; **Keep it** closes the question.
- **Money > Settings** (`/money/settings`, a new **Settings** tab under Money for `invoice.read`): **Money that is not for an invoice**. **Recognise my own money**, a switch for owners with `invoice.manage` (`PUT /v1/money/settings`), On or Off for everyone else, with what it does. **Our accounts**: the account you withdraw to (always ours) and each saved bank account with its bank, its masked number and who marked it ours and when, with a **This is our account** switch for owners (`PUT /v1/money/own-accounts/{id}`), and **Save another bank account** (Saved). **Payers we always treat the same way**: each rule's what it was, the masked payer ("M••• (••4445)"), by account or by name, "Marked 3 payments", who made it and when, **Stop** for owners; **Show stopped** asks `?stopped=true` (stopped ones struck through, who stopped them); **Show payers' names** for `pii.reveal` asks `?reveal=true`, as other pages' reveal ticks. **Your own words**: each with its uses, Hidden ones marked, **Hide**/**Show** for `invoice.manage` (`PUT /v1/money/words`). Others are told only an owner can change what Taskiem recognises.

**Tests.** `web/src/lib/moneyRecognise.test.ts` (the suggestion's words and Yes's body with and without a paired payout, when Always is offered, its body, the rule's line, the three refusals, Recognised by Taskiem for a rule, permissions per the table, the settings' paths, accounts', rules' and words' lines, stopped rules shown); `moneyIn.test.ts` words the new codes; `plainwords.test.ts` covers the new page and helpers; `accessibility.spec.ts` lists `/money/settings`. `web/e2e/money-recognised.spec.ts`: axe and no sideways scroll at 360, 390 and 1280 px in both themes against a stand-in for the recognised suggestion (No sends nothing; Yes's body with the payout), the sheet with Always ticked (its body) and refused for `no_payer`, What it was recognised with why and a paired payout, the stop question after Undo (the DELETE), and the settings page (stopped shown; the switch, an account marked, a rule stopped and words shown, each request checked); someone not an owner sees no switches, Stop, reveal or Always but hides words; a reader sees no Yes or No. Against the real server: the switch off and on (read back, audited) and a saved bank account marked ours and unmarked (the answer and the audit). `money-in.spec.ts` now expects an owner's Always unticked on the sheet.

**Left.** The server's `GET /v1/money/own-accounts` can fail with "conn busy" once an account is marked ours: `listOwnAccounts` (`api/money_recognise.go`) looks up who marked it (`matching.ActorName`) while the accounts' rows are still open on the same transaction; the page then shows the error until the list is read again. `money-recognised.spec.ts` keeps "a marked account is listed with who marked it" as `test.fixme` until it is fixed.

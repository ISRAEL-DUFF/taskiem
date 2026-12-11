# Money and stock series: coverage check (phone app), second pass

Date: 11 December 2026. Read-only re-check of the phone app (`mobile/lib`, `mobile/test`, `docs/`)
on branch `claude/busy-lovelace-brevob`, merged with main `eb2b864f`. It replaces the 25 November
version. Rule used throughout (`FILM-GUIDE.md`): every step shown is one a viewer can repeat in the
real app by real taps; never invent a screen. Business: **Ada's Kitchen**.

**Not done.** No Flutter, test, film or render was run. Everything is from reading code, tests
and docs, and the server only in `api/chat_actions.go` (the menu). "Test" below means a test
exists that drives the screen; it does not mean I saw it pass. Anything unverified says
**could not confirm**.

## 1. Earlier claims that are now wrong

| Old claim (25 Nov) | Now |
| --- | --- |
| "Money tab" is a bottom tab; film route "Today, Money" | **Wrong.** The bottom bar is Chats, Today, **Wallet**, Orders (School, Results or Deliveries in a school, teacher or rider business) with the mic in the middle (`main.dart` 873). Money is the **Money** round button on the Wallet card (`wallet_page.dart` 326), or Open tools in the Taskiem chat, then the Money tile. |
| Today's menu cannot open Payments, Payroll or Payees (finding 2) | **Wrong now.** Today's menu has `onPage` that opens the real page (`today_tab.dart` 532, 836; `appPageOf`, `taskiem.dart` 2040). Today, **More**, **Pay**, **Your payments** / **Payroll** / **Your payees** open the pages. The Today shortcuts show 4 topics then **More** (`today_tab.dart` ~822); Pay is the tenth topic, so it is always under **More**. |
| "Pay films must use passkey only" / the Pay sheet takes a passkey on every confirm | **Wrong.** `pay_confirm.dart`: fingerprint first (this phone's pay key, up to ₦500,000), then the **PIN** pad (up to ₦100,000 a payment; the PIN is not allowed for a changed account, the owner's OK or a batch), then the **passkey**. The passkey is first only for a list of people ("Paying several people at once needs your passkey"), a changed account, or over the limits. Tests: `pay_fingerprint_test.dart`, `pay_test.dart` 387, 499, 539, 605. |
| Pay is a sheet; balance and fee "not yet" | Paying and withdrawing are now **pages**, not sheets (`openPay`, `TkPageScreen(foot:)`): balance under How much?, **Fill from a photo** in the head, Add money, the fee, **Confirm** page with **Pay ₦X** (`pay_sheet.dart` 1049, 1464), **Share receipt** / **Put it in the chat** / **Try again** after. |
| "No money log screen" | **Partly wrong.** There is no page called "Money log", but **Transactions** (`transactions_page.dart`: filters by date, account, in or out, matched, reason; **Export** as PDF or CSV; a transaction's page with Not matched yet, What it paid for, What happened, Undo) is the phone's view of it. Reach: Wallet tab, Recent transactions, **See all transactions**; or Money, Recent; or a row of Money in by kind. Money's Download as a spreadsheet offers a "Money log" CSV (`money_page.dart` 243). |
| "POS and wallet money: no dedicated screen" | Still true for POS. The **Wallet tab** is now the wallet's screen: balance, account number with Copy and Share, Add money, Send, Bills, Money, Withdraw, Recent transactions, Withdrawal account, Automatic transfers, Statement (PDF or CSV). |
| To match only on the Money page | Also **in the Taskiem chat**: money-in cards with a likely invoice (**No**, **Yes, INV-…**), or **Later** and **Which is it for?**, and **See them in To match** (`money_in_card.dart`); the unmatched payment's alert card shows **Another invoice** (`alerts.dart` 813) and "May be for", with **Undo** on the matched message. |
| Leaks only on Money | Also a **leak card** in the Taskiem chat: **Recovered**, **Written off**, **Not a leak**, **Assign to**, **Undo** for 24 hours (`leak_card.dart`). |
| "Money reports: daily summary and monthly email have no app setting" | Still no setting found. But the **weekly money card** (Mondays) is in the Taskiem chat: **Get the statement (PDF)**, **Send to my accountant**; **Your accountant** is saved once in Money, Settings (`money_week_card.dart`, `AccountantRow`). |
| Stock page: "Order what is low" | The Stock page has **Running low**, with **Order them** (opens Supplies). **Order** (callout "N items are low") on the Supplies page drafts them. The words "Order what is low" are only the spoken label. |
| `film_pay_test.dart` puts Pay under Today's Money topic | Still wrong (server puts it in topic **Pay**). Also now needs the Wallet or **More** route. Whether it still runs after the Pay page change: **could not confirm**. |

Still true: `statement_page.dart` is a linked business's statement, not the bank's; bank file upload
is `MoneyStatementsPage`; `second_proof.dart` is sign-in, not payments; no printed shelf labels;
no POS screen; claims ("Families say they paid") only in Schools.

## 2. Real routes (button words as in code)

| To reach | Taps | Who and conditions |
| --- | --- | --- |
| Wallet | Bottom bar **Wallet** | Business signed in. Send needs `money.pay`; Withdraw needs `run.start` and a Taskiem wallet; Bills needs `money.pay` |
| Send money | Wallet, **Send**; or Taskiem chat, **Attach**, **Send money**. Sheet "Send money": **Bank account**, **Saved person**, **Several people** | `money.pay`; only ways the server offers; Bank account owner only (`pay.account`); Several people not on You |
| Pay a bill (airtime, data, electricity, TV) | Wallet, **Bills**; or Taskiem chat, Attach, **Pay a bill** (or Today More, Pay, the bills row) | `money.pay`; kinds with no biller are said in words |
| Pay someone / Pay an account number | Today, **More**, **Pay**, **Pay someone** / **Pay an account number** | `money.pay` in a business with a payments account |
| Pay a saved person from chat | Type "send 45k to @bayo for a delivery" in the Taskiem chat, then the link; or an **account card** under a message with an account number: **Pay** (opens Send money filled in), **Save as @name** | Pay: `money.pay`; Save: `saved.manage` (`account_card.dart`) |
| Pay from a message in another chat | Chats, a chat, a message with a 10-digit account, **Pay this account**, or **Add to the list**, foot **N to pay**, **Pay these** | `money.pay`; staff cannot pay an unsaved account |
| Payments page (list, limits, **Pay several people**, **Payroll** row) | Today, More, Pay, **Your payments** | Limits owner only |
| Saved accounts | Today, More, Pay, **Your payees** | `saved.manage` to change |
| Withdraw | Wallet, **Withdraw** (saved account, **All of it**, **Continue**, **Confirm**, PIN on its sheet, then waits for approvers) | `run.start`; an owner sets **Withdrawal account** first |
| Money page | Wallet, **Money** | `invoice.read`. A person with `table.read` but no `invoice.read` sees only **Things we have** |
| Matching | Money, **To match**; or Taskiem chat money-in card | `invoice.manage` to act, else seen only |
| Leaks | Money, **Leaks**; or the chat's leak card | Act: `invoice.manage` (card has no buttons for others) |
| Bank statement upload | Money, **Go to**, **Bank statement** | OS file picker (see 5) |
| Cash and expenses | Money, Go to, **Cash and expenses**; or type "spent 12,000 on diesel at Total" in the Taskiem chat for the **expense card** (**Change**, **Save**) | `invoice.manage` |
| Spending by label | Money, Spending card; chat answer to "what did I spend this month?" (bars, **See it on Money**); **Labels** in Money, Settings | `invoice.read`; Labels `invoice.manage` |
| Weekly money card | Taskiem chat, Mondays | Readers of Money; others no buttons |
| Stock page | Taskiem chat, **Open tools**, **Stock**; or Today, **Stock** tile, then its rows | `table.edit` to change |
| Products page | Open tools, **Products**; or Today, **Products** tile, **Your products** | `table.read`; switches and prices `table.edit` |
| Orders to suppliers, Goods came in, Record a payment | Stock, **Orders to suppliers**; or Stock, **Running low**, **Order them** | Buttons by role (`approve`, `confirm`, `receive`, `pay`) |
| Suppliers | Open tools, **Suppliers**; or Supplies page head **Suppliers** | `storefront.manage` to edit |
| Count the shelf | Stock, **Counts and losses**, **Count the shelf** | `table.edit` |
| New order for a customer | Orders tab, round **+** ("New: order, sale, stock, booking"), **New order**, pick the customer, lines, **Send to <name> to confirm**, or **They’ve already agreed** | `storefront.manage` or `order.handle`; **Record a sale** (stock), **Stock in** (`table.edit`), **Booking** (`storefront.manage`) are the other items |
| Sale card | Taskiem chat, Sell sheet (Open tools, Sell), then the card: **See the sale**, **Send receipt** | `table.edit` |
| Payroll | Today, More, Pay, **Payroll**; or Payments, **Payroll** row | `payroll.read`; owner by default |
| Voice | Round mic in the bottom bar opens its arc: **Talk**, **To sort**, **Notes**, **Recordings**, **Settings** | Not for gate-only people |

## 3. Coverage by feature

Columns: In phone app now / Real route (section 2) / Role or condition / Existing test in `mobile/test` / Filmed.

### Payments

| Feature | In app | Test | Filmed |
| --- | --- | --- | --- |
| Send money sheet (Bank account, Saved person, Several people) | Yes | `attach_send_arcs_test` 368 to 448; `attach_by_chat_test` 248, 284 | No |
| Pay one person (page, bank name large, first-payment warning) | Yes | `pay_test` 209; `pay_finished_test` 148; `film_pay_test` | `film_pay_test` exists (stale route); no episode uses it |
| Confirm: fingerprint, PIN, passkey | Yes | `pay_fingerprint_test` 190, 227, 272, 294; `pay_test` 387, 451, 499, 539 | No |
| Pay an account number | Yes (owner only) | `pay_test` 641, 909, 997 | No |
| Pay from a chat message / account card | Yes | `conversation_test` 323; `account_card_test` 148, 206; `pay_collect_test` 345 to 594 | No |
| Several people (Saved, Riders, Staff, Paste, photo, From your list) | Yes | `pay_many_test` 168, 370, 629, 729 | No |
| Pay a bill by transfer (account number card, countdown) | Yes | `pay_transfer_test` 241, 596 | No |
| Airtime, data, electricity, TV | Yes | `bills_test` 318 to 639; `wallet_page_test` 283 | No |
| Withdraw, Withdrawal account, Automatic transfers | Yes | `wallet_page_test` 191 | No |
| Saved accounts, bank name checked | Yes | `saved_accounts_test` 161, 210, 244 | No |
| Photo reading of account details | Yes, camera and ML Kit are hooks | `photo_text_test`, `photo_ai_test` | No |
| Pay it back (refund by transfer) | Yes (Orders tab, order in Refund due, owner, transfer-paid) | `pay_finished_test` 355; `storefront_orders_page_test` | No |
| Owner's OK for a payment | Yes | `approve`, `pay_many_test` 370, `confirm_proof_test` | **Yes**, `food-approve-a-payment` (Ep 10) |

### Reconciliation, money in and out, expenses, statements

| Feature | In app | Test | Filmed |
| --- | --- | --- | --- |
| Money page (period, in and out, Needs a look, Money in by kind, By channel, Recent, Spending) | Yes, redrawn calm | `money_page_test` 239; `money_in_test` 526 | Only Today's money in `food-know-your-numbers` |
| To match, confirm a suggestion, split, rest as credit | Yes | `invoice_match_test` (189 to 297) | **Yes**, `food-match-payment` (Ep 4), chat Money tool |
| Money-in card in chat (Yes, No, Later, Which is it for?, Another invoice, Undo) | Yes | `money_in_card_test` 194, 230, 272, 300; `alerts` via `taskiem_test` | No |
| Not for an invoice (reason, Always), Recognised by Taskiem, record as a sale | Yes | `money_in_test` 224; `money_in_recognised_test` 246; `money_in_left_test` 220 | No |
| Leaks (page and chat card, Undo 24 h) | Yes | `money_page_test` 297; `leak_card_test` 128, 183 | No |
| Expense card (check, Change, Save) and spending bars | Yes | `expense_card_test` 138, 223 | No |
| Cash and expenses page | Yes | `money_page_test` 387; `money_sheets_test` 265 | No |
| Weekly money card and Your accountant | Yes | `money_week_card_test` 125, 199 | No |
| Sale card (paid how, total, low items, See the sale, Send receipt) | Yes | `sale_card_test` 139 to 171 | No (Ep 3 films the counter sale) |
| Bank statement upload (CSV only; Transfers to confirm) | Yes, picker is a hook | `money_page_test` 322 | No |
| Wallet statement / Transactions export (PDF, CSV) | Yes, share sheet | `wallet_page_test`; `transactions_page_test` | No |
| Fees (agreed rate; above it becomes a leak) | Yes | `money_page_test` 405 | No |
| Invoices, Bills | Yes | `invoices_page_test`, `bills_page_test` | `food-send-invoice` (Ep 4) |
| Daily WhatsApp summary, monthly email settings | **Could not confirm** (no row in `mobile/lib`) | none | No |

### Stock, counts, receiving, reorder, suppliers

| Feature | In app | Test | Filmed |
| --- | --- | --- | --- |
| Products page (search, categories, switch with Undo, change a price, Correct a count) | Yes, new | `products_page_test` 101 to 245 | No (`food-put-goods-in` is the older product form) |
| Stock page (Needs a look, Running low, Orders to suppliers, What you count, Counts and losses, Kept not counted) | Yes, redrawn | `stock_page_test` 174, 267, 436, 491 | No |
| Add something to count (Do you sell it?) | Yes | `stock_page_test` 491 | No |
| Count the shelf, why, limit; Scan to count | Yes; camera is a hook | `stock_page_test` 267, 294, 360 | No |
| Low stock grouped in chat, **Reorder from <supplier>**, Later | Yes | `stock_card_test` 138 to 209 | `food-reorder` (Ep 7). Whether that film still matches the grouped card: **could not confirm** |
| Order them / Order, Goods came in, All came / Not all came, Record a payment | Yes | `purchases_page_test` 342, 324; `purchase_view_test` 138 | Reorder only |
| Suppliers, supplier items, bills from suppliers | Yes | `purchases_page_test` 727 | `food-find-a-supplier` (Ep 7) |
| Things we have (and stock-only staff view) | Yes | `things_page_test` 90, 232, 346 | No |
| Labels (spending) | Yes. Printed shelf labels: no | `labels_page_test` | No |
| New order from Orders tab, sent to customer to confirm; They’ve already agreed | Yes | `new_order_test` 345 to 536 | No (Ep 3 films customer-placed orders) |

### Payroll (Payrolla)

| Feature | In app | Test | Filmed |
| --- | --- | --- | --- |
| Payroll page, team, account changes, settings, run (Approve, Lock and pay), payslip, My pay | Yes | `payroll_test`, `payroll_team_test`, `payroll_run_test`, `payroll_settings_test`, `payroll_schedules_test`, `payslip_test` | No |
| Payrolla connection on the phone | Link by code yes; **connecting happens on the web** | `payroll_settings_test` | No |

## 4. Docs status

- **D7 (security review of saved things and paying people).** Still **not done as far as the docs say**.
  `docs/spec/build-plan-saved-tools-payments.md` line 58 and `docs/spec/build-plan-gaps.md` `g-saved-review`:
  "before launch", nothing newer; `needs-people.md` I3 ("Internal security review") is unticked. Careful:
  `needs-people.md` also has a **different** "D7" (webhook URLs registered with iswallet), also unticked.
  Both D6 (production iswallet credentials) and D5 (production deploy; only staging) are open. Verdict:
  **not confirmed done**; the founder must say.
- **Payrolla registration of Taskiem.** Docs still say "not yet in production, waiting for Payrolla to
  register Taskiem" (`chat-pay-people.md` 313, dated 24 November) and "runs use Payrolla's test company,
  whose wallet has no money" (line 605, 7 December). Nothing in the docs says registration happened.
  Payroll is built and tested against a fake Payrolla. Status: **not live; could not confirm otherwise**.
  Payrolla's own product already pays staff through iswallet; that is Payrolla's film, not ours.

## 5. System screens a film cannot draw

Fingerprint prompt (a drawn overlay, `Film.system('biometric')`), camera and photo gallery, OS file
picker (statement upload), share sheet (receipts, CSV, PDF, payslips), the code typed from another device
(Payrolla). The film can cut or overlay and must say so.

## 6. Proposed films (each step a real button; Ada's Kitchen)

Names `money-<name>`; 30 to 60 s each. Numbers: 20 bags of rice at ₦32,500 = ₦650,000 from Bayo Rice
Mills (Ep 7); Chidi Okonkwo's ₦37,500 for INV-0014 (Ep 4); Emeka the rider; Tunde the cashier.

**M1. Send money (Wallet and Pay)**
1. `money-send-to-bayo`: Wallet, **Send**, **Saved person**, @bayo, ₦650,000, "stock bought", **Continue**, bank's name, **Confirm**, **Pay ₦650,000**, fingerprint (overlay), Done. Test base: `pay_test` 209, `pay_fingerprint_test` 190, `attach_send_arcs_test` 381.
2. `money-pay-small-with-pin`: Wallet, Send, Saved person, @emeka ₦8,000 for a delivery, **Pay**, PIN pad. Base: `pay_test` 387. Shows the PIN path.
3. `money-pay-from-chat`: Chats, Bayo's chat, "Pay this account", **Save as @bayo**; or the Taskiem chat account card **Pay**. Base: `account_card_test` 148, 206; `conversation_test` 323.
4. `money-pay-a-bill-by-transfer`: Wallet or Money, Go to, Bills, a bill, **Pay**, By transfer. Base: `pay_transfer_test` 596.
5. `money-airtime-and-power`: Wallet, **Bills**, Airtime then Electricity (meter name shown), token with **Copy**. Base: `bills_test` 318, 341, 377.

**M2. Many people, and back**
6. `money-pay-the-team`: Today, More, Pay, **Your payments**, **Pay several people** (Riders, Staff), Check, one passkey. Base: `pay_many_test` 629, 729, 370. Needs the passkey said first.
7. `money-take-money-out`: Wallet, **Withdraw**, **All of it**, **Continue**, **Confirm**, PIN, "waiting for the OK". Base: `wallet_page_test` 191.
8. `money-pay-it-back`: Orders tab, order in Refund due, **Pay it back**. Base: `pay_finished_test` 355.

**M3. Where the money went**
9. `money-know-the-week`: Wallet, Money; In and out, Money in by kind, By channel; Monday card **Send to my accountant**. Base: `money_page_test` 239; `money_week_card_test` 125.
10. `money-match-in-chat`: a money-in card, **Yes, INV-0014**, then **Undo**; another with **Which is it for?**. Base: `money_in_card_test` 194, 230, 272. (Extends `food-match-payment`; do not repeat its steps.)
11. `money-spend-and-check`: type "spent 12,000 on diesel at Total" in the Taskiem chat, expense card, **Change** label, **Save**; then "what did I spend this month?". Base: `expense_card_test` 138, 223.
12. `money-find-a-leak`: leak card **Recovered**, how much, then **Undo**; or Money, Leaks, **Assign to**. Base: `leak_card_test` 128; `money_page_test` 297.
13. `money-upload-a-statement` (partial): Money, Bank statement, account, **Choose the file** (cut at the picker), Upload, Transfers to confirm. Base: `money_page_test` 322.

**M4. What you buy and count**
14. `money-low-stock-reorder`: low-stock card, **Reorder from Bayo Rice Mills**; Stock, Orders to suppliers, **Goods came in**, **All came**. Base: `stock_card_test` 138; `purchases_page_test` 342. Re-check `food-reorder` first so it is not repeated.
15. `money-add-something-to-count`: Stock, **Add something to count**, flour, **Do you sell it?** No. Base: `stock_page_test` 491.
16. `money-count-the-shelf`: Stock, Counts and losses, **Count the shelf**, why, ₦ missing. Base: `stock_page_test` 267.
17. `money-products-page`: Open tools, Products; search, switch off with **Undo**, change a price. Base: `products_page_test` 101 to 148.
18. `money-order-for-a-customer`: Orders, +, **New order**, Chidi, lines, **Send to Chidi to confirm**. Base: `new_order_test` 415, 485.

**M5. Payroll (HELD)**
19. `money-payroll-this-month`: Today, More, Pay, **Payroll**, run, **Lock and pay**. Do not publish until Payrolla's registration is live and D7 is confirmed. Base: `payroll_run_test` 256. Needs two phones and a code from another device.

## 7. Questions for the founder

1. **D7:** has the outside security review of saved accounts and paying people been done? Until yes, no public how-to of paying.
2. **Payrolla:** has it registered Taskiem for production? Until yes, film 19 stays held. May the how-to say the approval is Payrolla's code, not a passkey?
3. **Money's place:** Money is now a button on the Wallet card, not a tab. Right place to teach?
4. **Test or live:** the Pay page has no "practice account" mark. Film in Test and say nothing, or caption?
5. **System screens:** may films cut at the fingerprint, picker, camera and share sheet, with a caption?
6. **Pay amounts:** show the fingerprint (to ₦500,000) and the PIN (to ₦100,000) as two films, or the passkey only for batches?
7. **Reports:** are the daily summary and monthly email set anywhere in the app? I found none.
8. **Story:** Ada's Kitchen for all, or Zuri Atelier for stock?
9. **`film_pay_test.dart`:** rebuild on the Wallet and Send sheet route, or retire?

## 8. Could not confirm

- That any film or test passes; nothing was run.
- That `film_pay_test.dart`, `film_food_reorder_test.dart` and `film_food_match_payment_test.dart` still match the redrawn Pay page, grouped low-stock card and money-in cards.
- Whether the real server shows the Pay topic and the Wallet's Send ways for a typical business (read only from `chat_actions.go` and tests).
- Whether Today's More row lists Pay in the order I read (`chatTopics`, `chat_actions.go` 105): Pay is tenth, so likely.
- Whether a transfer-paid order reaches Refund due in the real flow.
- Daily and monthly money messages as an app setting.
- D7 review and Payrolla registration (docs say pending; no newer evidence).
- Exact button text on the voice arc's payment prompts beyond **Pay** (`voice_news.dart`).

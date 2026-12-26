# Money and stock series: coverage check (phone app), second pass

**Rechecked at 5436991b on 16 December 2026** (the frozen app; the branch contains it). Sections 1 to 5 below are the 11 December text; section 0 is what the recheck changed, and sections 6 to 8 are rewritten with the final list. Still read-only: no Flutter, test, film or build was run, so "test exists" never means "passes".

Date: 11 December 2026. Read-only re-check of the phone app (`mobile/lib`, `mobile/test`, `docs/`)
on branch `claude/busy-lovelace-brevob`, merged with main `eb2b864f`. It replaces the 25 November
version. Rule used throughout (`FILM-GUIDE.md`): every step shown is one a viewer can repeat in the
real app by real taps; never invent a screen. Business: **Ada's Kitchen**.

**Not done.** No Flutter, test, film or render was run. Everything is from reading code, tests
and docs, and the server only in `api/chat_actions.go` (the menu). "Test" below means a test
exists that drives the screen; it does not mean I saw it pass. Anything unverified says
**could not confirm**.

## 0. Recheck at 5436991b (16 December 2026)

App changes since `eb2b864f` that touch this series (read in `mobile/lib`, `mobile/test`, `mobile/CLAUDE.md`):

| Change | Effect on the films |
| --- | --- |
| **Paying a supplier's bill from the chat and from Money > Bills** (`bill_pay_now.dart`, `bills_page.dart`, `pay_transfer.dart`; 13 and 14 Dec). A linked bill's card has **Pay by transfer** and **Pay from wallet** (**Ask to pay from wallet** for staff); the bill's page has a **Pay ₦X** button and a **Paying bills** setting (**Pay bills from Taskiem** switch, **Pay from**, **Who approves**). Pay from wallet opens the PIN sheet titled **Pay ₦X to <supplier>**, line "For bill <ref> · From your Taskiem wallet"; fingerprint on the pad, **Use passkey**, the passkey for the bill when over the PIN's limit; the toast "Paying <supplier>. The bill turns Paid when it lands." | New real route for "pay a bill". The old route "Money, Go to, Bills, a bill, Pay, By transfer" still exists (the bill page's **By transfer** section), but the stronger film is **Pay from wallet** with the PIN. Test base: `pay_in_chat_test` 161 to 200 (not `pay_transfer_test`). |
| **Airtime, data, electricity and TV** are bought from the Wallet card's **Bills** (`buyBills`, `bills.dart`), not from Send's page. Money's **Go to > Bills** is the *supplier bills* page, a different thing. | Film 5 stays on Wallet > **Bills**; never call Money's Bills "airtime". |
| **Send** is a sheet titled **Send money** with **Bank account**, **Saved person**, **Several people**, each with its line (`wallet_page.dart` 205 to 245). Attach in a chat has **Send money** and **Pay a bill**. Several people is not offered on You. | Confirmed as in section 2. |
| **Receipts** (`receipts.dart`, `pay_in_chat_test` 380): after a matched or paid invoice the linked chat holds a **receipt card** ("Taskiem sent this for you", **View receipt**, **Download PDF**) and a receipt page. | Extends the match film (below). |
| **Claims** (`claims.dart`, 15 Dec): a customer's "I paid another way" card; the seller's **Confirm ₦N received** / **I didn't get it**. | Not planned: the founder's rule is that payments work in the app; a claim is the exception path. Left out. |
| **Sales and Purchases** pages, the market and ratings (12 to 15 Dec). | Out of this series. |
| **Pay confirm order** is unchanged and confirmed in `pay_confirm.dart`: fingerprint (to **₦500,000**), then PIN (to **₦100,000** a payment; not for a changed account, the owner's OK or a list), then passkey. A list of people always asks for the **passkey** ("Paying several people at once needs your passkey."). | **The old film 1 (₦650,000 to Bayo) cannot show a fingerprint or a PIN: it is over both limits.** Every PIN film must pay at most ₦100,000 (story: 3 bags, ₦97,500). |
| **A payment typed in the Taskiem chat** ("send 8k to @emeka for a delivery") comes back as a **card** (`pay_ready`, `pay_diary.dart` 301) with **Check and pay**, which opens the Confirm page; it is not a link to the web (docs `chat-pay-people.md` 676). Sections 2 and 3 above say "the link": wrong. After paying, the card says "Paid". | Film 3 (chat) route is the card. Base: `pay_smart_test` 176, `connect_test` 290, `pay_test` 605. |
| The Pay page is a page, not a sheet; **Continue** (not "Next") to the Confirm page; **Pay ₦X**; after: **Transfer successful**, **Done**, **Share receipt**, **Put it in the chat** (`pay_sheet.dart`, `pay_test` 209 to 450). | `film_pay_test.dart` captions say "Tap Next" and start at Today > Money: **stale** (its route and word). Copy it, do not edit it. |

Per proposed film (old numbers of section 6), at 5436991b:

| Old film | Verdict |
| --- | --- |
| 1 send-to-bayo | Route real (Wallet > **Send** > **Saved person**). **Amount must change**: ₦650,000 is over the fingerprint and PIN limits. Kept at ₦65,000, PIN. |
| 2 pay-small-with-pin | Merged into 1 (the PIN is the path now; one strong film). |
| 3 pay-from-chat | Real, two routes: a message with a 10-digit account in a chat shows a chip **Pay this account** or **Pay @name** (**Add to the list**, **Save as…**; `pay_chip.dart`, `conversation_test` 300); and in the Taskiem chat an **account card** (**Pay**, **Save as @name**). Kept as the chat chip film, plus a typed "send 8k to @emeka" film (`pay_test` 605). |
| 4 pay-a-bill-by-transfer | Replaced by the **Pay from wallet** bill film (see above). |
| 5 airtime-and-power | Real (Wallet > **Bills**; `bills_test` 318 to 377, `wallet_page_test` 283). Kept. |
| 6 pay-the-team | Real, passkey (system screen). Route moved to Wallet > Send > **Several people**; use **Riders** (not Staff, so nothing sounds like payroll). The Payments page also shows a **Payroll** row ("Salaries, paid through Payrolla"): do not film that page. Kept. |
| 7 take-money-out | Real (Wallet > **Withdraw**, **Continue**, **Withdraw ₦X**, PIN on its sheet, "Waiting for an owner's OK"; `wallet_page_test` 191). Kept. **All of it** not re-checked as a button label; film types the amount. |
| 8 pay-it-back | Real (Orders tab, a red **Refund due** order, **Pay it back**; only for an owner when the customer did not pay by card; `storefront_orders_page.dart` 1005). Could not confirm that the real flow puts a transfer-paid order in Refund due; the screen and test exist. Kept, flagged. |
| 9 know-the-week | Wallet > Money is already filmed in Food and Gadgets (`know-your-numbers`). Replaced by **find-a-payment** (Transactions) and the Monday card. |
| 10 match-in-chat | Real (`money_in_card.dart`: **Yes, INV-…**, **No**, **Later**, **Which is it for?**, **See them in To match**, **Undo**), now with the receipt. Kept. |
| 11 spend-and-check | Real (`expense_card.dart`: **Change**, **Save**, **See it on Money**). Kept. |
| 12 find-a-leak | Real (`leak_card.dart`: **Recovered**, **Written off**, **Not a leak**, **Assign to**, **Undo**), joined with the Monday card (`money_week_card.dart`: **Get the statement (PDF)**, **Send to my accountant**). Kept as one film. |
| 13 upload-a-statement | **Cut**: the file picker is the phone's and the whole point of the film. |
| 14 low-stock-reorder | The chat's low-stock **Reorder** is already filmed in Food and Gadgets. Replaced by the Stock page route: **Running low > Order them**. |
| 15 add-something-to-count, 16 count-the-shelf | Real (`stock_page_test` 491, 267). Merged into one film. |
| 17 products-page | Real (`products_page_test` 128 to 148; **Correct a count** also on this page). Kept. |
| 18 order-for-a-customer | **Cut**: it is selling, covered by Food and Gadgets. |
| 19 payroll | **HELD**, not a film. |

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
| Cash and expenses | Money, Go to, **Cash and expenses**; or type "spent 12,000 on diesel at Bright Fuel" in the Taskiem chat for the **expense card** (**Change**, **Save**) | `invoice.manage` |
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

## 6. Final film list (16 films, 5 episodes; M5 payroll held)

Names `money-<name>`; 30 to 60 s each. Routes and labels are in `FILMING-NOTES.md`.

| Episode | Films |
| --- | --- |
| M1 Pay the people you owe | `money-send-to-bayo`, `money-pay-in-the-chat`, `money-pay-from-a-message` |
| M2 Pay many, pay bills | `money-pay-the-riders`, `money-pay-a-supplier-bill`, `money-airtime-and-power` |
| M3 Money in, money out | `money-match-in-chat`, `money-take-money-out`, `money-pay-it-back` |
| M4 Where the money went | `money-week-and-a-leak`, `money-spend-and-check`, `money-find-a-payment` |
| M5 Count your stock | `money-see-what-is-low`, `money-goods-came-in`, `money-count-your-stock`, `money-products-and-prices` |

Held: payroll (old film 19). Cut: statement upload, order for a customer, know-the-week, pay-a-bill-by-transfer.

## 7. The founder's nine questions, as answered (16 December)

1. D7 security review: the founder has decided pay films are in scope now. (Still unticked in the docs; the founder's decision is the authority.)
2. Payrolla: **held**. Payroll is not a film; it is a held item in `FILMING-NOTES.md`.
3. Money's place: teach it as the Wallet card's **Money** button (and Today's Money tile).
4. Test or live: **live**. Payments work in the app; nothing says or implies otherwise.
5. System screens: the fingerprint and passkey are drawn by the compose step (`Film.system`, same prompt with its own title and line); the camera, file picker and share sheet are not filmed.
6. Amounts: the PIN films pay at most ₦100,000; a list of people shows the passkey.
7. Daily summary and monthly email settings: still none found in `mobile/lib`. Not mentioned.
8. Story: Ada's Kitchen for all.
9. `film_pay_test.dart`: rebuild, as a copy, on the Wallet and Send route (it is stale: Today > Money, "Next").

## 8. Could not confirm (at 5436991b)

- That any film or test passes; nothing was run.
- Whether the real server produces a Refund due order for a transfer-paid order (film `money-pay-it-back`).
- Whether the phone's real fingerprint and passkey dialogs look like the compose step's drawn prompt (they do not exactly).
- The `All of it` label on Withdraw (not re-read; the film types the amount).
- Whether Tunde (a shift manager) may count the shelf (`table.edit`): films use Ada.
- Daily and monthly money messages as an app setting (none found).
- D7 review and Payrolla registration: the docs show nothing newer than 7 December.

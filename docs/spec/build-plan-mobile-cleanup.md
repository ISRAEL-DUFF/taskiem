# Build plan: the phone app, cleaned up (fewer words, then the money screens)

Status: **building**, decisions answered (5 December 2026). W0, W1 and W2 (with P1–P4 and P6) are built, and W3, W4 and every P task. Written from a review of every screen in `mobile/test/looks/` (418 pictures, light and dark), comparing the app with WhatsApp (the chat side) and OPay (the money side).

## 1. What the review found

The look is consistent and calm. The chat side is close to WhatsApp. The money side is clean but behind OPay. **The main problem is text.** Screens explain themselves in paragraphs. Labels are written as descriptions when they should be names. Rows carry second lines that get cut off.

Measured on `main` (`8f31d953`), in `mobile/lib` (generated files left out):

| What | Count |
| --- | --- |
| Strings of 9 words or more, 60+ characters, in screens (a first count, by a plain search) | **894** (the most are in invoices 36, invoice match 27, Money 25, storefront orders 19, customer 19, settings more 19, bookings 18, trade orders 18) |
| Over the rules' limits (§2), counted by W0's guard, `mobile/test/words_limits_test.dart`: of 8,431 strings and 38,577 words the screens show | **572** in 110 files: 65 over 25 words, 26 notes' lines over 12, 18 notes' titles over 6, 66 rows' lines over 6, 397 labels over 3 words (§7) |
| Strings over 200 characters (whole paragraphs on a screen) | 12+ (the wallet's description 356, contacts privacy 337 and 288, Slack 260, results held 248, invoice match 234…) |
| `TkCallout` (a note box, usually a title and a paragraph) | 208 |
| `TkLines` (several lines of facts) | 39 |
| `description:` (About this page text) | 73 |
| Places in the tests that find a screen's words (`find.text`) | 3,925, so every word change also changes tests |

Unusual labels that a person must stop and decode. Examples:

| Today | Where |
| --- | --- |
| Things we have | Money › Go to, 7 places |
| Asks to link | Chats list |
| Waiting for an answer | Chats list, bottom |
| Told by the payments account | Transaction |
| Bought to sell or make with / Bought to keep | Spending |
| Leaks, Leaks found | Money |
| Where it came from, Running for you, Needs you | Money, Today |
| The fee shows after paying | Confirm |

Not words, but found in the same review (§6):
- A money figure cut with "…" on Today ("Pay Bayo Rice Mills ₦156…"), which the look forbids.
- Transaction rows cut their second line ("Transfer to an…").
- Withdraw and the PIN step are weaker than OPay's.
- Person info is thin, with no Pay button.
- The Money page is a long dashboard.
- Send looks disabled on the Wallet.
- Some text is 11–12 px.

## 2. The rules for words (approved, D1)

1. **A label is a name, not a sentence.** 1–3 words, the word people already use in WhatsApp or a bank app: *Assets*, not *Things we have*; *Link requests*, not *Asks to link*.
2. **One line under a row, at most ~6 words.** If it doesn't fit on a 360 px phone, cut it. Never let it end in "…".
3. **No paragraph on a screen.** A page's explanation goes under ⋮ › About this page, in at most 2 short sentences. Long explanations (privacy, how scrambling works, the law) move to a help page reached by **Learn more**.
4. **A note (`TkCallout`) is a title of up to 6 words, plus at most one line of up to 12 words.** If it needs more, it is a Learn more link.
5. **A button says the action:** *Pay ₦45,000*, *Withdraw*, *Share receipt*. No explanation under it.
6. **An empty state is one line and one button:** *No chats yet* + *New chat*.
7. **Errors say what to do:** *Wrong PIN. 2 tries left.* Not why the system did it.
8. **Same thing, same word, everywhere** (the glossary, §3). Words the web shares (`words.g.dart`, `web/src/lib/things.ts`…) change on both (D2).
9. **Money words follow Nigerian banking:** Balance, Available, Send, Withdraw, Add money, Fee, Reference, Successful, Pending, Failed, Reversed.

## 3. The glossary (approved as a start, D1)

| Now | Proposed |
| --- | --- |
| Things we have | Assets |
| Asks to link | Link requests |
| Waiting for an answer | Pending |
| Needs you | To do |
| Running for you | Automations |
| Leaks / Leaks found | Issues / Issues found |
| Where it came from | Sources |
| Bought to sell or make with | Stock & materials |
| Bought to keep | Equipment |
| Told by the payments account | (drop the row: the reference says it) |
| The fee shows after paying | Fee: shown on receipt (or the fee itself; see P2) |
| Put it in the chat | Send to chat |
| Show who paid | Payer details |
| A usual Thursday, last 4 weeks | Usual Thursday |

The whole list, 86 renames grouped by area, is [mobile-cleanup-renames.md](mobile-cleanup-renames.md) (W0).

## 4. Phases

Each phase is one pull request. It is done only when every task in it is done, and it follows `mobile/CLAUDE.md` "When a screen is done":
- drawn light and dark at 360–390 px, top and bottom, and looked at;
- `calm_test`, `sizes_test`, `targets_test` pass;
- `flutter analyze` is clean and `flutter test` passes;
- the changed pictures in `test/looks/` are written again and looked at;
- the row in `app-screens-to-redesign.md` is marked.

Tests that find words are changed in the same PR, to the new words, never loosened to `textContaining` to dodge a change.

### W0: the rules, the list and a guard (no screen changes) — built 5 December 2026, the renames with the founder

| Task | Done |
| --- | --- |
| List every string a screen shows: file, line, the call and argument it is in (a row's `sub:`, a note's `title:`…), its words, and the limit it is over | `mobile/test/words_limits_test.dart`, with `--dart-define=WORDS_CSV=<file>`: it reads the screens' code (not words made at run time) |
| From that list, the whole rename list (§3), and the strings over the limits grouped by screen | [mobile-cleanup-renames.md](mobile-cleanup-renames.md) (86 renames, how many app and web files hold each); §7 here |
| The founder looks over the rename list (the rules and the start of the list are approved, D1) | **Waiting** |
| The rules in `docs/spec/mobile-app-look.md` ("Words"), in `mobile/CLAUDE.md` (the look's list, the kit's table, "Do not use", "When a screen is done") and in the `mobile-screen` skill | Done |
| The guard: the strings over each limit **may only go down**, as `calm_test` counts typed colours | `words_limits_test`, at today's counts (65, 26, 18, 66, 397); a Learn more page's paragraphs are not counted |
| Kit: Learn more for the long explanations moved off screens | `TkLearnMore`, `openLearnMore`, `TkLearnMoreLink`, `TkPageScreen(learnMore:)` (under ⋮, and at the end of About this page) in `lib/kit/page.dart`; `test/learn_more_test.dart`, drawn light and dark |
| Kit: a row's line on one line | **Moved to the end of W4**: made the default now, it would cut the 66 rows' lines still over the limit. Once they are short, `TkListRow`'s `subLines` becomes 1 |

### W1: the glossary, everywhere at once — built 6 December 2026

One PR that renames every glossary term in the app, the web and both sets of tests (D2), so no screen says the old word beside a screen with the new one. Words generated for the app from the web (`tools/mobilegen` → `lib/chat/words.g.dart`) change at the web's source and are generated again. No layout changes.

**As built:** [the renames](mobile-cleanup-renames.md), in the phone app, the web app, the server's words that reach a screen (the "too many to track" refusal, the moderators' refusal), the public invoice and family pages, the guides in `docs/guide`, and every test that finds them (Flutter, vitest, Playwright, Go). Five words differ from the proposal and four things wait, each said with its reason at the top of the renames. The screenshots in `mobile/test/looks/` that show a renamed word were drawn again and looked at.

### W2: the most-seen screens (chats, Today, wallet, paying) — built 6 December 2026

For each screen: cut paragraphs to the rules, move explanations to About / Learn more, and shorten row subs and callouts.

| Area | Screens | Also fix |
| --- | --- | --- |
| Chats | Chats list, a chat, group chat, person info, group info, archived, new chat, people/contacts (`people_contacts.dart`'s 337- and 288-character privacy paragraphs → Learn more) | The "Asks to link" row as a normal row; drop the "Waiting for an answer" label (or show a Pending chip) |
| Today | `today` | Never cut a money figure ("₦156…"); shorter chart legend |
| Wallet and money | Wallet, Transactions, Transaction, Money, Spending, Assets | Wallet description (356 characters) → About, one line; transaction row's second line ≤ 6 words, never cut |
| Paying | Pay pages, Confirm, Receipt, Withdraw, PIN step, Pay by transfer, pay many | The PIN step's paragraph → one line + Learn more |
| Signing in | Welcome, sign in, second proof, sign-in ways | One line under each title at most |

**As built:** the screens above cut to the rules: labels of one to three words, row lines near six, notes a short title and one line. The long About text of Wallet, Transactions, Spending and Assets, the PIN step's paragraph, and the privacy paragraphs of chats, groups and contacts moved to Learn more pages; person info and group info show them as one Privacy row. "Leak" is "issue" on the Money page, phone and web. The code words are one set everywhere: Send code, Resend code, Email a link, Use SMS instead. Today's To do row puts the step first and the amount on the line under it. With W2 came P1, P2, P3, P4 and P6 (below). Today's chart key was shortened afterwards ("Usual Thursday"; "the last 4 weeks" is in what a screen reader hears). The web took the same code words afterwards (7 December 2026): "Send me a code" and "Send a code" are Send code, "Send a new code" and "Send the code again" Resend code, "Send by SMS instead" Use SMS instead, "Email me a link" Email a link, on sign-in, PIN, change of number, WhatsApp and payroll; the phone's last "Send a code" buttons with them. The new-password note is the phone's: "Every session of yours is signed out."

### W3: business screens — built 6 December 2026

Invoices (36), invoice match (27), storefront orders, customer, bookings, trade orders, purchases, stock, riders, basket, things, price lists, chat link page, team, payroll and payroll run, sizes forms. The same cuts as W2, file by file, highest count first, until every file of W3 in §7 is at none over the limits, or each that is left has its reason written beside it.

**As built:** every W3 file cut to the rules on the phone, and the web's shared labels with it (D2); long descriptions to Learn more (Payroll, Bookings, Payments, How offers work, How matching works, How supplies work, How riders are paid and others). Four strings are left over, each with its reason: a database command (`app/store.dart`), "Issue one with {provider} ({connection})", which must name both, and "Stock item for {item}", which only a screen reader hears. The web's long explanations on its wide pages were left (the rules were written for the phone).

### W4: settings and the school — built 6 December 2026

Settings more (19, the Slack 260 and AI 213 paragraphs), You › account, privacy, fingerprint, PIN settings, saved accounts, group info; the school's results pages, results check (248), results setup and sheets (208), school setup. Help text moves to Learn more pages.

Last: `TkListRow`'s line is one line by default (`subLines: 1`, moved here from W0), and every picture in `test/looks/` is looked at again.

**As built:** every W4 file cut to the rules, phone and web; the Slack, Telegram and AI photo paragraphs behind Learn more; capitals labels in sentence case. One left on purpose: "Classes, terms and fees", the name of a page many lines point to. The names W3 and W4 both used now match: "Short name", "Paid by".

**Done (6 December 2026): `TkListRow`'s one-line default.** A first try cut 75 lines on 29 screens with "…" (and six money figures), so each row was reworded to fit one line first, then the default became `subLines: 1`. The founder chose shorter words over cut ones. What changed, by kind: sentences cut to a few words ("Checked every hour", "Only linked businesses see you", "Only reads", "Weekdays at 09:00"); a list said as its first and how many more ("Jollof rice +1", "PO-12 · 2 bags Rice 50kg +1", `firstAndMore`); short dates ("11/2/26" as a chat list, "12 Nov, 09:00", a stock count's day); a fact moved to the thing's own page (a term's fees once students are in, an address's landmark, a rider's channel, a stock item's levels and supplier, a thing's supplier, who invited a team member, an order's day when it is due to pay, the hours under a Discover result); a class's waiting subjects by name when one, by count when several. Kept at two lines on purpose: Account standing (the moderator's reason, a sentence read whole). `looks()` lists every line cut when run with `--dart-define=CUT_LOG=<file>`.

### P: the screens that fall short of OPay and WhatsApp (after W2, beside W3)

| # | Task | Notes |
| --- | --- | --- |
| P1 | No money figure cut with "…" anywhere (Today's Needs you rows first); a test that looks for "₦…" cut | Look’s rule already says so. **Done (W2):** every `looks()` picture fails if a paragraph with ₦ in it is cut (`test/looks.dart`). |
| P2 | **The fee before paying.** Show the fee on Confirm whenever the payments account quotes one (`quotes_fee`, `fee_quote_kobo`). When it can't, show a range from the provider's published prices (e.g. "Fee: ₦10–₦50"); the receipt shows the exact fee | D3. Server: each provider's fee table, and a fee range (lowest, highest) in the pay-from answer beside `quotes_fee`; web's Confirm the same (D2) **Done (W2):** `api/pay_fees.go` (Paystack ₦10–₦50, Flutterwave ₦10.75–₦53.75, for the founder to check against the providers' current prices), `fee_low_kobo`/`fee_high_kobo` on a payment and on pay-from; phone and web show the quote, else the range, else "On the receipt"; pay many adds them up. |
| P3 | **Amount entry:** Withdraw (and Send, Add money) with a large centred amount, thousands separators as you type (₦50,000), quick amounts (₦1,000 · ₦5,000 · ₦10,000 · All), Available under it; no empty half page | A kit part, `TkAmountField`, used by all three **Done (W2) for Withdraw and Send:** `kit/amount.dart`. Add money has no amount to type (it shows the account to pay into). |
| P4 | **PIN:** its own number pad with dots (as `pin_pad.dart` does for paying), on Set PIN and Change PIN too; no system keyboard, no paragraph | **Done (W2):** `PinEntry` in `pin_pad.dart`, used by Set PIN and Change PIN (enter, again, confirm). |
| P5 | **Person info, as WhatsApp's:** a row of round actions under the name (Message, **Pay**, Search), then Media, links and docs, Mute, then Block and Report; the privacy paragraph → Learn more | Pay opens the existing Send money page for that person **Done (6 December 2026):** round actions under the name (`TkRoundAction`, shared with a business’s contact info): Message, Pay (only for those who may pay), Search; then Media and docs (the group’s parts, now for any chat; the server’s `GET /v1/me/people/{id}/messages?media=1`), Mute, the name, Privacy, Block and Report. Pay opens Send money filled in with the newest account number the person sent, read as the chat’s Pay chip reads it, or empty when there is none: a person has no Taskiem account to pay directly. |
| P6 | **Wallet actions:** Send never looks disabled. If it can't be used yet, tapping it says why in one line, or it is hidden | **Done (W2):** Send is always tappable; without the right to pay it says "Ask an owner to let you send money." |
| P7 | **Money page, shorter:** Today's figure, In/Out, Recent, and a Go to list; the hour chart, sources bar and spending legend move to their own pages (Spending, Sources) | Follows "Simple pages": one figure on top **Done (6 December 2026), phone only:** Money is the net, In and out, Needs attention, Recent and a Go to list. Go to opens In and out (the bars and the period’s fees, invoices paid, issues found, collected on behalf), Sources (the split and By channel) and Spending (a row with the total and the label spent on most, opening the Spending page). Riders and Labels stay. The web’s Money page is wide enough to keep them all. |
| P8 | **Lists load as you scroll** (Transactions, chats) instead of a Show more button, with the tests moved to scroll (`TkLoadMore`'s auto-loading; `mobile/CLAUDE.md` changes) | **Done (6 December 2026):** `TkLoadMore(quiet: true)` loads the next page as the list nears its end (no button; "Loading…" only while it loads; a screen reader still has the action), on Transactions and the paged chat lists (archived, groups, people, You’s archived). The main Chats list has no pages; people search keeps its button (results, not chats). |
| P9 | **No text under 12 px** (Ledger, legends, chart labels); `sizes_test` checks it | **Done (6 December 2026):** every style under 12 px raised to 12 (64 in 41 files: chart axes and keys, chat times, badges, the small capitals labels). The check is in `looks()` (`test/looks.dart`), so every picture fails if words are drawn under 12 px; a face’s one or two initials and icon fonts are marks, not words, and are left out. |

## 5. Decisions (answered by the founder, 5 December 2026)

| # | Question | Answer |
| --- | --- | --- |
| D1 | The rules in §2 and the glossary in §3 | **Approved as written.** W0 makes the full rename list from the inventory for the founder to look over |
| D2 | The web shares many of these words. Change both, or let the app have its own? | **Change both.** W1 changes the web's strings (and its tests) in the same change, so a business owner sees one name on the web and on the phone |
| D3 | When the payments account gives no fee before paying, what does Confirm say? | **A fee range** from the provider's published prices, kept on the server (e.g. "Fee: ₦10–₦50"); the exact fee shows on the receipt. Never "shows after paying" |
| D4 | An emoji button inside the message field? | **No.** The grid button (Taskiem's tools) stays where it is, and a fourth button would crowd the field on a 360 px phone. Emoji come from the phone's keyboard. The composer is not changed by this plan |
| D5 | Wallet services (airtime, data, TV, electricity), as OPay has | **Not in this plan.** A product decision with provider work, to be planned separately |
| D6 | Move the app's strings into one place per area, ready for translation, while cutting them? | **Not now.** Cut first; translation is its own plan |

## 6. Order and size

1. **W0**: built 5 December, apart from the founder looking over the renames.
2. **W1** (one PR, mostly tests): the glossary.
3. **W2 + P1, P2, P3, P4, P6** (the screens people see most).
4. **P5, P7, P9.**
5. **W3**, then **W4**, with **P8**.

Done when:
- `words_limits_test`'s counts are at none, or each string left over a limit has its reason written in §7;
- no screen has a paragraph;
- every P task is done;
- the pictures in `test/looks/` show it, light and dark.

## 7. The strings over the limits, by file (5 December 2026)

From `words_limits_test` (`--dart-define=WORDS_CSV=…` gives each string). After W2 (6 December 2026) the totals are long 56, note line 19, note title 11, row line 49, label 283 (from 65, 26, 18, 66, 397), and the test's ceilings were lowered to them. Of W2's files, 37 strings are left over: mostly four-word labels that read better whole ("Use fingerprint next time", "Who has your number"), and the long paragraphs that are now the Learn more pages themselves. `you_fingerprint.dart` (11) moves to W4 with the other You settings. After W3 and W4 the whole app has 23 strings over (long 6, note line 1, label 16; from 572 at W0), and the test's ceilings are those numbers. The long ones are the Learn more pages' own paragraphs and a database command; the labels are mostly four words that read better whole. The phase is where the file is cleaned: W2 the screens seen most, W3 business screens, W4 settings and the school. A file moves between phases if it fits better with the screens beside it.

| File | Phase | Total | Long | Note line | Note title | Row line | Label |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `school/results_check.dart` | W4 | 22 | 2 |  |  | 6 | 14 |
| `chat/storefront_orders_page.dart` | W3 | 19 | 1 | 1 |  | 3 | 14 |
| `chat/saved_accounts.dart` | W4 | 18 |  | 3 | 3 | 2 | 10 |
| `chat/invoices_page.dart` | W3 | 17 | 6 |  |  | 1 | 10 |
| `chat/payroll_run.dart` | W3 | 17 |  | 3 | 1 | 1 | 12 |
| `school/results_pages.dart` | W4 | 15 | 2 |  |  | 7 | 6 |
| `school/school_setup.dart` | W4 | 15 | 1 |  |  | 3 | 11 |
| `screens/signed_in.dart` | W4 | 14 |  |  |  | 5 | 9 |
| `chat/payroll_team.dart` | W3 | 13 |  | 1 |  | 1 | 11 |
| `school/results_setup.dart` | W4 | 13 | 2 |  |  | 3 | 8 |
| `screens/you.dart` | W2 | 13 |  | 1 |  | 2 | 10 |
| `chat/basket.dart` | W3 | 11 | 1 |  |  | 1 | 9 |
| `chat/invoice_match.dart` | W3 | 11 | 7 |  |  |  | 4 |
| `chat/purchases_page.dart` | W3 | 11 | 2 | 1 |  |  | 8 |
| `chat/riders_page.dart` | W3 | 11 | 3 |  |  | 1 | 7 |
| `chat/things_page.dart` | W2 | 11 | 1 | 1 | 1 | 1 | 7 |
| `screens/you_fingerprint.dart` | W2 | 11 | 1 | 2 |  | 1 | 7 |
| `chat/group_info.dart` | W2 | 9 | 1 |  | 1 | 2 | 5 |
| `chat/money_page.dart` | W2 | 9 | 1 |  | 1 | 1 | 6 |
| `chat/pay_many.dart` | W2 | 9 |  | 2 | 1 |  | 6 |
| `chat/pay_sheet.dart` | W2 | 8 |  |  | 1 |  | 7 |
| `chat/trade_orders_page.dart` | W3 | 8 |  |  |  |  | 8 |
| `screens/you_pin.dart` | W2 | 8 | 1 | 1 |  |  | 6 |
| `chat/chat_link_page.dart` | W3 | 7 |  |  |  | 1 | 6 |
| `chat/money_sheets.dart` | W3 | 7 |  |  |  |  | 7 |
| `chat/payments_page.dart` | W3 | 7 | 1 |  |  | 1 | 5 |
| `chat/payroll_page.dart` | W3 | 7 | 2 | 1 | 1 | 2 | 1 |
| `chat/payroll_settings.dart` | W4 | 7 |  | 2 |  |  | 5 |
| `chat/stock_page.dart` | W3 | 7 | 1 |  | 1 | 1 | 4 |
| `chat/team_pages.dart` | W3 | 7 |  |  |  | 1 | 6 |
| `school/results_sheets.dart` | W4 | 7 | 2 | 1 | 1 | 2 | 1 |
| `screens/settings_more.dart` | W4 | 7 | 5 |  |  | 1 | 1 |
| `chat/bills_page.dart` | W3 | 6 |  |  |  |  | 6 |
| `chat/bookings_page.dart` | W3 | 6 | 1 |  |  |  | 5 |
| `chat/order_sheet.dart` | W3 | 6 |  |  |  |  | 6 |
| `chat/people_contacts.dart` | W2 | 6 | 3 | 1 |  |  | 2 |
| `chat/people_find.dart` | W2 | 6 |  | 1 |  | 3 | 2 |
| `school/students_page.dart` | W4 | 6 |  |  |  | 1 | 5 |
| `chat/discover_settings.dart` | W4 | 5 |  |  |  |  | 5 |
| `chat/price_lists_page.dart` | W3 | 5 | 1 |  |  |  | 4 |
| `chat/saved_import.dart` | W4 | 5 | 1 |  | 1 |  | 3 |
| `chat/stock_items.dart` | W3 | 5 |  |  |  | 1 | 4 |
| `screens/second_proof.dart` | W2 | 5 | 1 | 1 |  |  | 3 |
| `screens/you_account.dart` | W2 | 5 |  |  |  |  | 5 |
| `chat/group_new.dart` | W2 | 4 | 1 |  | 1 |  | 2 |
| `chat/groups.dart` | W2 | 4 | 1 |  |  |  | 3 |
| `chat/payslip.dart` | W3 | 4 |  | 1 | 1 |  | 2 |
| `chat/people_cards.dart` | W2 | 4 |  |  |  |  | 4 |
| `chat/people_chat.dart` | W2 | 4 |  |  |  | 2 | 2 |
| `chat/people_standing.dart` | W2 | 4 |  |  |  | 1 | 3 |
| `chat/treat_line.dart` | W3 | 4 |  |  |  |  | 4 |
| `chat/wallet_page.dart` | W2 | 4 | 1 |  | 1 | 1 | 1 |
| `chat/your_orders.dart` | W2 | 4 | 1 |  |  |  | 3 |
| `screens/forgot_password.dart` | W3 | 4 | 1 |  |  |  | 3 |
| `chat/explore.dart` | W3 | 3 | 1 |  |  |  | 2 |
| `chat/give_task.dart` | W3 | 3 |  |  |  |  | 3 |
| `chat/made_tools.dart` | W3 | 3 | 1 |  |  | 1 | 1 |
| `chat/my_chat_tools.dart` | W2 | 3 |  |  |  |  | 3 |
| `chat/saved_files.dart` | W4 | 3 |  |  |  |  | 3 |
| `chat/saved_kinds.dart` | W4 | 3 |  |  | 1 |  | 2 |
| `chat/scan_start.dart` | W3 | 3 |  | 1 |  | 1 | 1 |
| `chat/tool_sheet.dart` | W3 | 3 |  |  |  |  | 3 |
| `chat/transactions_page.dart` | W2 | 3 | 1 |  |  |  | 2 |
| `chat/withdraw.dart` | W2 | 3 |  |  |  |  | 3 |
| `school/school_chasing.dart` | W4 | 3 |  |  |  |  | 3 |
| `school/school_money.dart` | W4 | 3 |  | 1 |  |  | 2 |
| `school/school_tab.dart` | W4 | 3 |  |  |  |  | 3 |
| `screens/sign_in_way.dart` | W2 | 3 |  |  |  | 2 | 1 |
| `chat/addresses.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/approve.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/book_sheet.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/code_scanner.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/customer_orders.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/deal.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/labels_page.dart` | W4 | 2 | 1 |  | 1 |  |  |
| `chat/my_chat.dart` | W2 | 2 |  |  |  |  | 2 |
| `chat/pages_page.dart` | W3 | 2 |  |  |  | 1 | 1 |
| `chat/pay_confirm.dart` | W2 | 2 |  |  |  |  | 2 |
| `chat/pay_transfer.dart` | W2 | 2 |  |  |  |  | 2 |
| `chat/payroll_schedules.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/people.dart` | W2 | 2 | 1 |  |  |  | 1 |
| `chat/people_place.dart` | W2 | 2 |  |  |  |  | 2 |
| `chat/people_scan.dart` | W2 | 2 |  |  |  |  | 2 |
| `chat/people_settings.dart` | W2 | 2 |  |  |  | 1 | 1 |
| `chat/product_form.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/profile_screen.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/sell_sheet.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/service_form.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/shop.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/sizes_forms.dart` | W3 | 2 |  |  |  |  | 2 |
| `chat/spending.dart` | W2 | 2 | 1 |  |  |  | 1 |
| `chat/supplier_items.dart` | W3 | 2 | 1 |  |  |  | 1 |
| `screens/sign_in.dart` | W2 | 2 |  |  |  |  | 2 |
| `screens/start_something.dart` | W3 | 2 |  |  |  |  | 2 |
| `app/store.dart` | W3 | 1 | 1 |  |  |  |  |
| `chat/conversation.dart` | W2 | 1 |  |  |  |  | 1 |
| `chat/discover.dart` | W3 | 1 |  |  |  |  | 1 |
| `chat/group_media.dart` | W2 | 1 |  |  |  |  | 1 |
| `chat/links_screen.dart` | W3 | 1 |  |  |  |  | 1 |
| `chat/my_chat_their_tools.dart` | W2 | 1 |  |  |  |  | 1 |
| `chat/orders_tab.dart` | W3 | 1 |  |  |  |  | 1 |
| `chat/pay_save.dart` | W2 | 1 |  |  |  |  | 1 |
| `chat/people_search.dart` | W2 | 1 |  |  |  | 1 |  |
| `chat/recipes.dart` | W3 | 1 | 1 |  |  |  |  |
| `chat/save_after.dart` | W3 | 1 |  |  |  |  | 1 |
| `chat/saved_runs.dart` | W4 | 1 |  |  |  |  | 1 |
| `chat/signature_pad.dart` | W3 | 1 |  |  |  |  | 1 |
| `chat/statement_page.dart` | W3 | 1 |  |  |  |  | 1 |
| `school/school_clearance.dart` | W4 | 1 | 1 |  |  |  |  |
| `screens/app_sign_up.dart` | W3 | 1 |  |  |  |  | 1 |
| **All** | | **572** | 65 | 26 | 18 | 66 | 397 |

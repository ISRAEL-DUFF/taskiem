# Build plan: the phone app, cleaned up (fewer words, then the money screens)

Status: **plan**, decisions answered (5 December 2026). Nothing here is built. Written from a review of every screen in `mobile/test/looks/` (418 pictures, light and dark), comparing the app with WhatsApp (the chat side) and OPay (the money side).

## 1. What the review found

The look is consistent and calm. The chat side is close to WhatsApp. The money side is clean but behind OPay. **The main problem is text.** Screens explain themselves in paragraphs. Labels are written as descriptions when they should be names. Rows carry second lines that get cut off.

Measured on `main` (`8f31d953`), in `mobile/lib` (generated files left out):

| What | Count |
| --- | --- |
| Strings of 9 words or more, 60+ characters, in screens | **894** (the most are in invoices 36, invoice match 27, Money 25, storefront orders 19, customer 19, settings more 19, bookings 18, trade orders 18) |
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

W0 builds the full list from the inventory (§4, W0). This table is a start, not the whole list.

## 4. Phases

Each phase is one pull request. It is done only when every task in it is done, and it follows `mobile/CLAUDE.md` "When a screen is done":
- drawn light and dark at 360–390 px, top and bottom, and looked at;
- `calm_test`, `sizes_test`, `targets_test` pass;
- `flutter analyze` is clean and `flutter test` passes;
- the changed pictures in `test/looks/` are written again and looked at;
- the row in `app-screens-to-redesign.md` is marked.

Tests that find words are changed in the same PR, to the new words, never loosened to `textContaining` to dodge a change.

### W0: the rules, the list and a guard (no screen changes)

| Task |
| --- |
| A script (`tools/` or the skill's `scripts/`) that lists every string a screen shows: file, line, words, characters, and the widget it is in (title, sub, callout, description, button). Output: a CSV in the scratchpad, and a summary in this doc |
| From that list, the full glossary (§3) and a list of every string over the limits in §2, grouped by screen |
| Founder looks over the full rename list (the rules and the starting glossary are approved, D1) |
| Add the rules to `docs/spec/mobile-app-look.md` ("Words"), the table and "Do not use" in `mobile/CLAUDE.md`, and a step in the `mobile-screen` skill |
| A guard, `test/words_test.dart`, in the way `calm_test` counts typed colours: the number of strings over the limits **may only go down**. Start at today's count (894). A new screen cannot add any |
| Kit: `TkHelpLink` / `TkPageScreen(learnMore:)`, opening a help page or sheet for the long explanations moved off screens |
| Kit: `TkListRow`'s sub on one line, and the money always whole (it already is for `amountKobo:`, so check `TkMoneyRow` and Today's "Needs you" rows) |

### W1: the glossary, everywhere at once

One PR that renames every glossary term in the app, the web and both sets of tests (D2), so no screen says the old word beside a screen with the new one. Words generated for the app from the web (`tools/mobilegen` → `lib/chat/words.g.dart`) change at the web's source and are generated again. No layout changes.

### W2: the most-seen screens (chats, Today, wallet, paying)

For each screen: cut paragraphs to the rules, move explanations to About / Learn more, and shorten row subs and callouts.

| Area | Screens | Also fix |
| --- | --- | --- |
| Chats | Chats list, a chat, group chat, person info, group info, archived, new chat, people/contacts (`people_contacts.dart`'s 337- and 288-character privacy paragraphs → Learn more) | The "Asks to link" row as a normal row; drop the "Waiting for an answer" label (or show a Pending chip) |
| Today | `today` | Never cut a money figure ("₦156…"); shorter chart legend |
| Wallet and money | Wallet, Transactions, Transaction, Money, Spending, Assets | Wallet description (356 characters) → About, one line; transaction row's second line ≤ 6 words, never cut |
| Paying | Pay pages, Confirm, Receipt, Withdraw, PIN step, Pay by transfer, pay many | The PIN step's paragraph → one line + Learn more |
| Signing in | Welcome, sign in, second proof, sign-in ways | One line under each title at most |

### W3: business screens

Invoices (36), invoice match (27), storefront orders, customer, bookings, trade orders, purchases, stock, riders, basket, things, price lists, chat link page, team, payroll and payroll run, sizes forms. The same cuts as W2, file by file, highest count first, until `words_test`'s count is the number agreed in W0.

### W4: settings and the school

Settings more (19, the Slack 260 and AI 213 paragraphs), You › account, privacy, fingerprint, PIN settings, saved accounts, group info; the school's results pages, results check (248), results setup and sheets (208), school setup. Help text moves to Learn more pages.

### P: the screens that fall short of OPay and WhatsApp (after W2, beside W3)

| # | Task | Notes |
| --- | --- | --- |
| P1 | No money figure cut with "…" anywhere (Today's Needs you rows first); a test that looks for "₦…" cut | Look's rule already says so |
| P2 | **The fee before paying.** Show the fee on Confirm whenever the payments account quotes one (`quotes_fee`, `fee_quote_kobo`). When it can't, show a range from the provider's published prices (e.g. "Fee: ₦10–₦50"); the receipt shows the exact fee | D3. Server: each provider's fee table, and a fee range (lowest, highest) in the pay-from answer beside `quotes_fee`; web's Confirm the same (D2) |
| P3 | **Amount entry:** Withdraw (and Send, Add money) with a large centred amount, thousands separators as you type (₦50,000), quick amounts (₦1,000 · ₦5,000 · ₦10,000 · All), Available under it; no empty half page | A kit part, `TkAmountField`, used by all three |
| P4 | **PIN:** its own number pad with dots (as `pin_pad.dart` does for paying), on Set PIN and Change PIN too; no system keyboard, no paragraph | |
| P5 | **Person info, as WhatsApp's:** a row of round actions under the name (Message, **Pay**, Search), then Media, links and docs, Mute, then Block and Report; the privacy paragraph → Learn more | Pay opens the existing Send money page for that person |
| P6 | **Wallet actions:** Send never looks disabled. If it can't be used yet, tapping it says why in one line, or it is hidden | |
| P7 | **Money page, shorter:** Today's figure, In/Out, Recent, and a Go to list; the hour chart, sources bar and spending legend move to their own pages (Spending, Sources) | Follows "Simple pages": one figure on top |
| P8 | **Lists load as you scroll** (Transactions, chats) instead of a Show more button, with the tests moved to scroll (`TkLoadMore`'s auto-loading; `mobile/CLAUDE.md` changes) | |
| P9 | **No text under 12 px** (Ledger, legends, chart labels); `sizes_test` checks it | |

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

1. **W0** (small, about a day): the rules, the inventory, the guard, the founder's approvals.
2. **W1** (one PR, mostly tests): the glossary.
3. **W2 + P1, P2, P3, P4, P6** (the screens people see most).
4. **P5, P7, P9.**
5. **W3**, then **W4**, with **P8**.

Done when:
- `words_test`'s count is at the target agreed in W0;
- no screen has a paragraph;
- every P task is done;
- the pictures in `test/looks/` show it, light and dark.

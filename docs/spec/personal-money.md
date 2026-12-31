# Money on You: a person's own wallet, transactions, transfers, bills and Smartos

Status: **plan, settled** (5 December 2026; the founder's answers in §10). Replaces the first
draft of 4 December. The founder: "Everything we have implemented also applies
to personal accounts, not just businesses", and "The You section also needs to
show the same wallet and transaction pages, ability to transfer etc." A
person's wallet is opened with their email and BVN (settled, 4 December).

Builds on: [Taskiem for everyone](taskiem-for-everyone.md) (personal accounts,
You), [paying people from the chat](chat-pay-people.md), [Smartos](saved-smart-objects.md),
[bills](bills-airtime.md), [transaction PIN](transaction-pin.md),
[people chatting](people-chatting.md) (share cards), [iswallet's account
numbers](iswallet-account-numbers.md).

## 1. Summary

A person on **You** gets the money side a business owner has, for their own
money:

| On You | What the person sees and does |
| --- | --- |
| **Wallet** (a new tab) | Open a Taskiem wallet (email and BVN). The balance, its own account number to add money (copy, share), **Send**, **Withdraw** to their bank, the last few movements, **Statement** |
| **Transactions** | Every movement, newest first: search, filters (period, in or out, status), totals, a movement's detail with its status, **Share receipt**, export PDF or CSV |
| **Send (transfers)** | The Pay sheet: to a saved account, a Smarto's part, or any account number (name checked); Taskiem wallet to Taskiem wallet free and at once; fee and balance shown; confirmed with fingerprint, PIN or passkey; Cancel, Try again, Change, the receipt |
| **Airtime, data, electricity, TV** | The Pay sheet's second tab and the words, as in a business |
| **Taskiem chat** | "send 20k to @adeyemi", "recharge N500 MTN to @mum", "balance", "my account number", "what's @adeyemi's Opay number?", reminders; the diary of what was paid |
| **Saved things and Smartos** | Group, add, label, main one, ungroup, on the person's own saved things |
| **Settings** | PIN (web too), fingerprint phones, **Your bank account** (where Withdraw sends money), a daily limit of their own |

Nothing of a business is reachable from here, and no business sees any of it.

## 2. What a business has, and what You gets

From a survey of the code (5 December 2026).

| Business feature | Where | On You | Why |
| --- | --- | --- | --- |
| Open the Taskiem wallet (`POST /v1/settings/receive-money`) | `receive_money.go`; app `OpenWalletSheet` | **Yes**, the person's email and BVN; `client_end_user` | §4 |
| Wallet page: balance, account number, Add money, Send, Withdraw, Statement | app `wallet_page.dart`, `withdraw.dart`; web has none (settings only) | **Yes**, app and web | the founder |
| Transactions page, detail, receipt, export | `money_transactions.go`; web `Transactions.tsx`; app `transactions_page.dart` | **Yes** | the founder |
| Pay sheet, one transfer, confirm, cancel, again, Change, choices, receipt, share | `payments*.go`; web `PaySheet.tsx`; app `pay_sheet.dart`, `pay_confirm.dart` | **Yes** | the founder |
| Wallet to wallet (free, at once) | `payments_money.go` `wallet_accounts` | **Yes**, and person wallets join `wallet_accounts` | Free between Taskiem people and businesses |
| Bank lookup, name check | `payments_banks.go`, `/payments/name-check` (owners) | **Yes** (the person is the owner of their money) | |
| Bills (airtime, data, electricity, TV) | `bills_buy.go`, `bills_chat.go`, `airtime_chat.go` | **Yes** | the founder |
| Taskiem chat's money words, diary lines, results | `payments_chat*.go`, `payments_after.go` | **Yes**, in a Taskiem chat on You | |
| Saved things, Smartos | `saved*.go` | **Yes**; Mine is already the person's, Smarto routes added | |
| PIN, fingerprint, passkey to pay | `payments_pin.go`, `payments_fingerprint.go` | **Yes** (gaps fixed: §6) | |
| Receipt PDF and public link | `payments_receipt.go` ("Sent with Taskiem by <business>") | **Yes**, "Sent with Taskiem by <person's name>" | |
| Money received told | digest, Today card | **Yes**: a push "₦20,000 came in from Chidi Okeke" | A person has no digest or Today |
| Withdraw to bank | `receive_money.go` withdraw (owner, two owners over an amount) | **Yes**, to their own saved bank account only | One owner |
| Auto transfers (sweep) | `receive_money_sweep.go` | Later (§10) | |
| Pay several people, pay my list | `payment_batches.go`, `pay_collect.go` | Later (§10) | |
| Money page analysis (spending by label) | `money_reports.go` | Later: a simple "spent this month by what for" on Transactions (§10) | |
| Invoices, leaks, statements upload, matching, fees, cash and expenses, labels, digests | `money*.go`, `matching.go` | **No** | A business's books |
| Payroll, riders, staff pay, stock purchases | `payroll*.go`, `riders_pay.go` | **No** | A business's |
| Staff limits, owner's OK, approvals | `pay_limits`, `approvals.go` | **No**; a limit of their own instead | One person |
| B2B bills from linked suppliers | `bills.go`, `bill_transfer.go` | **No** | Business links |

## 3. Earlier decisions this changes

| Spec, line | Said | Now |
| --- | --- | --- |
| taskiem-for-everyone.md §6 (:150) | "A person with no business sees You only… no `@Taskiem` business conversation" | You has its own Taskiem chat, for the person's own money and saved things; it never acts in a business |
| taskiem-for-everyone.md §15 (:335) | "Paying is only ever through Taskiem's pay links" (paying a business) | Changed with phase 5 (§10.1): also "Pay from my wallet" on an order or invoice; the pay links and the transfer warning stay |
| people-chatting.md decision 8 (:250) | Share cards: "Taskiem moves no money: friends pay you with their own bank app" | Changed with phase 5 (§10.1): a share card can be paid from the wallet; share cards and Mark as paid stay for people without one |
| app `wallet_page.dart` | "Only a business has a wallet … You has no Wallet" | You has a Wallet |
| chat-pay-people.md (:825) | Wallet to wallet only between businesses | Between any Taskiem wallets, a person's included |

## 4. How it is built: a person's money space

Payments, purchases, the money log, managed workflows (pay-person, buy-bill,
withdraw), the wallet's connection and its webhooks all belong to a tenant
today. A copy of each for a person would touch every money table, the workflow
engine and webhook routing. So **a person who opens a wallet is given a money
space**: a tenant of a new kind, `personal`, made for them alone.

- **One owner, for good**: the person. No members, no invitations, no roles to
  give, no switching to it.
- **Never a business**: not in the switcher or `/v1/me/businesses`, Explore,
  Discover, the links search, billing or plans, counts of businesses, Start
  something, operator lists of businesses (shown as "personal" where an
  operator must see it).
- **Only the money areas on**: Money for the money routes; the business areas
  stay off.
- **Saved things stay the person's** (person scope, Mine). Payments and
  purchases in the money space pay the person's own saved things and Smartos,
  as an owner paying Mine today.
- **Its own addresses: `/v1/me/…`**. A person who is also an owner reaches
  You's routes from their business session too, so `/v1/payments` cannot mean
  both. You's money routes are the business handlers mounted under `/v1/me/`
  (§5), each run as the owner of the person's money space, from a personal
  session or a business one.
- **Made when the wallet is opened**, or when You's Taskiem chat or Smartos are
  first used (they need no wallet). A deleted personal account closes the
  wallet (its balance withdrawn first: deletion is refused while money is in
  it) and keeps the money log as the law asks.

## 5. Server routes on You

All under `/v1/me/`, allowed for a personal session (added to `personalAllowed`)
and for the same person in a business session.

| Area | Routes (the business handler they run) |
| --- | --- |
| Wallet | `GET /v1/me/wallet` (none yet: what opening asks; or balance, account number, bank, name, tier and its limits); `POST /v1/me/wallet` `{email, bvn}`; `GET /v1/me/wallet/banks`; `POST /v1/me/wallet/withdraw` `{amount_kobo, pin? \| passkey? \| fingerprint?}` (to the person's one bank account, Your bank account; no `saved_id`); `POST /v1/me/wallet/withdraw/fingerprint` `{amount_kobo, key_id}` (phase 2); `GET /v1/me/wallet/withdrawals/{run}`; `POST /v1/me/wallet/step-up/options` `{operation, target?}` (`money.pay` with `payment:<id>` for a payment, phase 2) |
| Transactions | `GET /v1/me/transactions` (as `/v1/money/entries?movements=true`, its filters and totals), `GET /v1/me/transactions/{id}`, `GET /v1/me/statement?format=pdf\|csv&from&to` |
| Send | `GET/POST /v1/me/payments` (POST takes an `Idempotency-Key`), `GET /v1/me/payments/{id}`, `…/confirm`, `…/fingerprint`, `…/fingerprint/confirm`, `…/cancel`, `…/again`, `…/choices`, `…/change`, `…/receipt`, `…/receipt/pdf`, `…/share`; `GET /v1/me/payments/banks`, `POST /v1/me/payments/name-check`, `POST /v1/me/payments/read`, `GET /v1/me/payments/balance` |
| Bills | `GET /v1/me/bills/billers`, `…/billers/{id}/products`, `POST /v1/me/bills/validate`, `POST /v1/me/bills/purchases` (with an `Idempotency-Key`; confirmed, cancelled and tried again as a payment on You) |
| Taskiem chat | `GET/POST /v1/me/taskiem-chat` (a reply is `{reply, text}`), `POST /v1/me/taskiem-chat/menus/{id}/close`, `GET /v1/me/chat/actions`, `…/{id}/choices`, `POST /v1/me/chat/actions/{id}/run`, and its live stream `GET /v1/me/taskiem-chat/stream` |
| Smartos | `POST /v1/me/saved/group`, `/v1/me/saved/{id}/parts…`, ungroup, label, main (the business's Smarto handlers, for Mine); suggestions `GET /v1/me/saved/suggestions`, `POST /v1/me/saved/suggestions/group`, `…/dismiss`; after paying, `GET/POST /v1/me/payments/{id}/add-to-saved` ([Smartos, phase 4](saved-smart-objects.md#as-built-phase-4-suggestions-6-december-2026)) |
| Settings | `/v1/me/fingerprint…` (now allowed on You); `GET/PUT /v1/me/pay-limit` (the person's own daily limit) |

The wallet's events (deposits, payouts, bills) are routed to the money space by
wallet, as a business's (`taskiem_platform_route_event`).

## 6. Rules

- **Opening**: email and BVN, sent to iswallet once and kept nowhere in
  Taskiem; names from the person's account; a verified phone and a second
  proof on the device first. iswallet's tier is said on the Wallet page: a new
  wallet is TIER_1, ₦50,000 a payment and a day.
- **Confirming** as an owner: fingerprint up to ₦500,000, PIN up to ₦100,000 a
  payment and ₦200,000 a day (one PIN, the same caps across You and every
  business, as today), passkey above. `pinForPay` and the fingerprint routes
  stop refusing a personal session; the web gets the PIN on You.
- **Limits**: the wallet's tier (iswallet's `LIMIT_EXCEEDED` said in plain
  words), and a daily limit of the person's own, if they set one. No owner's
  OK: there is no one else.
- **Any account number** may be paid (the person is the owner of their money),
  after the bank's name check; a saved account the bank never named is asked
  about when its payment is prepared, and a name that shares no word with the
  saved one, or no answer, is said before Pay (a business's too); a first
  payment to an account is said on the card, as today; the transfer warning stays where a chat asks for money.
- **Withdraw** goes only to the person's own bank account (a saved account they
  mark "mine", checked against their BVN name by iswallet when it can).
- **Receipts** say "Sent with Taskiem by <the person's name>"; never the
  balance or the fee.
- **Who sees it**: only the person. The money space is reached only through
  `/v1/me/`, as its owner; a business, an operator's ordinary tools and other
  people never reach it.
- **The Taskiem chat on You** does money, bills, saved things, Smartos,
  questions, shares and reminders. A business command ("record a sale") is
  answered: "That is for a business. Start something to have one." It is the
  help conversation planned in Taskiem for everyone §7 as well.

## 7. Screens

### The app (You)

- **Tabs**: Chats, **Wallet**, Orders, Discover (four, as a business's Chats,
  Today, Wallet, Orders). The Taskiem chat is pinned at the top of Chats, as in
  a business.
- **Wallet tab**: before a wallet, one screen: what it is for, Open my wallet
  (email, BVN, why each is asked). After: the business's `wallet_page.dart` in
  the person's words: the balance, the account number (copy, share), Send,
  Withdraw, Airtime and bills, the latest movements, See all (Transactions),
  Statement.
- **Transactions**: the business's `transactions_page.dart`, its filters
  without the business ones (channel, matched).
- **Send**: the business's Pay sheet (`pay_sheet.dart`), its two tabs
  (people, airtime and bills), confirming as today.
- **Saved things**: Smartos as in a business.
- **Settings**: PIN, Fingerprint, Your bank account, Daily limit.
- The screens are the business's, given a scope (business or You) that picks
  their API addresses and words, not copies. Checked in light and dark, large
  text and 360 px, with their pictures in `test/looks/`.

### The web (You)

- **Nav**: Chats, **Wallet**, Orders, Discover, Settings.
- `/you/wallet` (a Wallet page, which the business's web lacks today; built
  once for both), `/you/wallet/transactions` and `/:id`, `/you/pay`
  (the Pay sheet), `/you/taskiem` (the Taskiem chat), Settings: PIN, fingerprint
  phones, your bank account, daily limit, Smartos in Saved.
- The business's components (`PaySheet.tsx`, `BillBuy.tsx`,
  `Transactions.tsx`, `SmartPay.tsx`) take the same scope.

## 8. Tests

- **Server** (against the stand-in iswallet):
  - opening: email and BVN required, `client_end_user`, `person:<id>`, the account number issued, a second open refused;
  - the money space never listed anywhere a business is (switcher, businesses, Explore, links search, billing);
  - add money (a deposit event) shown in Transactions and told by a push;
  - Send to a saved account, to a raw number, wallet to wallet (person to person, person to business, free);
  - PIN, fingerprint and passkey on You, their caps across You and a business;
  - cancel, again, Change between a Smarto's parts, the receipt with the person's name;
  - each kind of bill, a bill's event routed to the money space;
  - withdraw to their own account only;
  - the Taskiem chat on You: pay, buy, balance, a business command refused;
  - a business session of the same person reaches `/v1/me/wallet`, never another person's;
  - every business route still refused on You.
- **Web end to end**: open, add money, send, buy airtime, a Smarto, the transactions.
- **App against the server**: the same, and the looks.

## 9. Phases

1. **Server, the base**: the money space, `/v1/me/wallet` (open, read,
   withdraw), Transactions and the statement, receipts with the person's name,
   the push for money in, PIN and fingerprint on You, the daily limit.
2. **Server, paying**: Send and bills under `/v1/me/`, person wallets in
   `wallet_accounts`, You's Taskiem chat, Smartos on You.
3. **The app**: the Wallet tab, opening, Transactions, Send, bills, the Taskiem
   chat, Smartos, Settings.
4. **The web**: the same, and the Wallet page for businesses too.
5. **What §10 settles**.

Each phase ends with its tests passing and CI green; 3 and 4 can run side by
side once 2 is in.

## 10. Settled with the founder (5 December 2026)

1. **Paying a business and friends from the wallet: yes, both** (phase 5).
   "Pay from my wallet" on a business's order and invoice, and on a friend's
   share card: wallet to wallet where the other side has a Taskiem wallet,
   otherwise a bank transfer to the friend's bank account. This changes
   people-chatting.md decision 8 ("Taskiem moves no money") and
   taskiem-for-everyone.md §15 ("only through pay links") once phase 5 is
   built; the pay links and share cards stay for people without a wallet.
2. **One "Your bank account"**: Withdraw sends there, and friends' shares are
   paid there when the friend has no wallet. Today's "Your bank account for
   shares" (`person_payout_accounts`) becomes it, its name now checked with the
   bank.
3. **Later, after phase 5**: automatic transfers, paying several people at
   once, spending by what for.

Settled at the same time, for bills ([bills-airtime.md](bills-airtime.md#settled-with-the-founder-5-december-2026)):
staff buy within their limits only, the word is "token", and the token is on
the receipt.

## As built: phase 1 (5 December 2026)

Server only, and the two bills changes settled the same day.

### The money space

- Migration `00970_personal_money.sql`: `tenants.kind` takes `personal`;
  `money_spaces` (one per person: `user_id` → `tenant_id`, both unique,
  and the person's own `pay_limit_kobo`); `money_space_spends` (what left
  by the person's hand, for the daily limit and the PIN's day);
  `money_in_told` (each deposit pushed, once); `receive_money` takes owner
  type `client_end_user` and keeps the wallet's `tier`.
- `api/money_space.go`: `moneySpace(ctx, person, create)` makes it lazily:
  the tenant (no plan, no trial), its workspace and dev and prod
  environments (for the withdrawal workflow), Money on and every other area
  off, named after the person (and renamed with them on every request on
  You, so receipts and statements say their name now). `asYou` runs a
  handler as the owner of the person's money space: the same person,
  sign-in, device and way in, from their own session or a business one;
  never a key, an agent, an end user or a run.
- **Decided differently: no membership.** §4 says one owner; the brief said
  an owner membership. A membership row would put the money space in
  every list of a person's memberships: the switcher, sign-in (a password
  sign-in into one tenant), WhatsApp and Telegram routing, Slack,
  deleting the account, the sole approver, about 18 SQL functions and 120
  queries. Without one, `money_spaces` says whose it is, nothing that
  lists memberships ever sees it, and no session can be moved into it
  (`taskiem_auth_session_move` needs a membership): switching to it is
  refused by construction. The price, for phase 2: handlers that ask
  `memberships` about the caller (payments' owner check,
  `payments_after.go`) must ask the principal instead.
- Never a business: `taskiem_link_findable` already needs `kind =
  'business'`; `taskiem_billing_tenants` leaves it out (no trial, no
  snapshots); `taskiem_ops_tenants` answers `kind`, but as
  built in phase 1 the operators' console did not show it (fixed in
  review, below); `followKindTx` never changes a personal kind.
- A deposit reaches it by its wallet, as a business's does: the wallet's
  connection is `iswallet/taskiem` with the wallet as its account
  (`taskiem_platform_route_event` needed no change).
- Deleting the account is refused (409 `wallet_money`) while the wallet
  holds money or cannot say what it holds; the money log stays. Closing
  the wallet at iswallet is not built (iswallet has no call for it yet).

### Routes (`api/you_wallet.go`), all on the personal allow-list

| Route | What |
| --- | --- |
| `GET /v1/me/wallet` | `{available, wallet, asks, why, withdraw_to, pay_limit_kobo}`; `wallet` null before opening (`asks: [email, bvn]`), else `{balance_kobo, balance_problem?, account_number, bank_name, account_name, account_problem?, tier, limits, opened_at}` |
| `POST /v1/me/wallet` `{email, bvn}` | 201 the same view. 400 `email`, `bvn`, `not_opened`; 409 `phone_needed`, `wallet_open`, `not_available`; 401 second proof on a new device; 502 `provider` (review: `finish`, `name_needed`, 429 `slow_down`, below) |
| `GET /v1/me/wallet/banks` | `{banks: [{code, name}]}`, with Taskiem's own client, before a wallet too |
| `POST /v1/me/wallet/step-up/options` | a passkey challenge for `you.withdraw` |
| `POST /v1/me/wallet/withdraw` `{amount_kobo, pin? \| passkey?}` | 201 `{run_id, request_id, created, amount_kobo, to}`; 200 the same with its Idempotency-Key. 403 `step_up` (`methods`, `pin_limit_kobo`), `pin_wrong`, `pin_locked`, `no_pin`, `pin_limit`; 409 `no_wallet`, `no_number`, `no_bank_account`, `tier_limit`, `over_daily_limit` |
| `GET /v1/me/transactions`, `/{id}` | as `/v1/money/entries?movements=true` and `/{id}`; `channel` and `matched` are dropped |
| `GET /v1/me/statement?format=pdf\|csv&from&to` | as `/v1/money/exports/log`, in the person's name |
| `GET/PUT /v1/me/pay-limit` `{daily_limit_kobo}` | `{daily_limit_kobo, spent_today_kobo}`; PUT 409 `no_wallet` before a wallet |

As built in phase 1 most refusals were `{error, code}` in plain words,
but not all: the 403 for a caller who is not a person, the step-up's
429, a bad passkey's 403 and a too-long Idempotency-Key's 400 had no
`code` (fixed in review, below). `/v1/me/fingerprint…` is on the
personal allow-list (`fingerprint_me.go` needed no change).

### Rules as built

- **Opening**: a verified phone and, on a new device, a second proof first;
  the wallet's names are the person's (first word, the rest); the email
  and BVN go to iswallet once and are in no table and no audit entry; the
  account number is issued in the person's name. A person's wallet does
  not join `wallet_accounts` yet (phase 2).
- **Your bank account**: `PUT /v1/me/payout-account` takes `bank_code`; the
  bank then names the account and that name is kept (`checked: true`).
  Without a code it is kept as typed, unchecked, for share cards only.
  Withdrawals need it checked. Checking it against the BVN's name is not
  built: iswallet has no call for it.
- **Withdraw**: the withdraw-to-bank template made for the person with no
  approval step and no messages to owners (`youWithdrawDefinition`), a
  new version when the account changes. Confirmed with the PIN (₦100,000 a
  time, ₦200,000 a day, counted with PIN payments in every business:
  `taskiem_pin_paid_today` now adds PIN withdrawals on You) or a passkey
  (no cap). The fingerprint does not confirm a withdrawal yet: its routes
  are allowed on You, and confirming with it comes with Send in phase 2.
- **Limits**: TIER_1 is ₦50,000 a time and a day (`walletTiers`); other
  tiers are shown without limits until iswallet says theirs. The person's
  own daily limit counts withdrawals whose runs did not fail; payments and
  bills from the wallet will count in it too (`money_space_spends`).
- **Money in**: `TellMoneyIn` (every 15 seconds, in `RunInvoices`) pushes
  "₦20,000 came in from Chidi Okeke" (or "… came in to your wallet") to
  the person's devices on You, once a deposit, for settled money in of
  the last three days, found by `taskiem_money_in_due`.
- **Receipts**: a receipt is in its tenant's name; a money space's is the
  person's ("Sent with Taskiem by Tolu Ade"). Wired, and tested with a
  payment written into a money space, before Send exists.

### Bills (bills-airtime.md, Settled)

- The web's bill card says Token (`BillToken`, "Token copied."); the chat
  says "Token: …"; the app already did. `plainwords.test.ts` and
  `engine/lang` allow "token" for that alone (Appendix C of
  no-technical-steps.md).
- A paid purchase of prepaid electricity has its `token` and `meter` (and
  `units`, on rails that say them; iswallet does not) on its receipt, and on the PDF and its public link the token in
  groups of four with "Anyone holding this receipt can load this token on
  meter ••5678."

### Tests

`api/you_wallet_test.go`: opening (what it asks, the checks, client_end_user
and person:<id> with the person's names, the number, a second open
refused, the BVN and email kept nowhere, no phone, not available); the
money space never a business (switcher, `/v1/me`, switching, findable,
billing, operators, another person, a key, every business route on You);
money in (routed by the wallet, transactions with who paid masked and
revealed, pushed once, deletion refused, the statement in the person's
name); withdrawing (no bank account, unchecked, the bank's name, the ways,
a wrong PIN, the PIN's caps, the daily limit, once per key, no approval in
its workflow, the PIN's day shared with a business, the tier); the PIN,
fingerprint and a passkey from a business session.
`api/you_receipt_internal_test.go`: a money space's receipt in the
person's name, renamed with them. `TestBuyElectricity`: the token on the
receipt and its PDF.

### Review fixes (5 December 2026)

A review of phase 1 found these; each is fixed, with its test (migration
`00980_personal_money_review.sql`; `00970` is unchanged).

- **A withdrawal's key is its truth.** `money_space_spends` now keeps
  the version and the bank account each withdrawal was checked against
  and shown with. The key is looked up first: asked again with it, the
  answer is the withdrawal it made (200), its own amount and bank
  account, with no limits or PIN asked again; another amount with it is
  refused (409 `key_reused`, "That withdrawal was for ₦10,000 … start a
  new withdrawal"). Two requests with one key at once make one
  withdrawal, of the first one's amount: the run always starts with the
  stored amount and version. A spend whose run the engine refused to
  start is deleted at once (asking again with the key asks afresh); one
  left by a crash between the spend and its run holds the day's limits
  for ten minutes only, then is asked afresh too. Chosen over keeping
  it counted: a withdrawal that never started moved nothing, and a
  retry within the ten minutes still starts the same run.
- **The run pays the account the request read.** Under the money
  space's `receive_money` row lock (which making a new account's version
  also takes) the request checks that the withdrawal workflow is made
  for the account it read and that the version in prod pays it (its
  `withdraw` step's bank and number); otherwise 409
  `bank_account_changed`. The account stays written into the workflow,
  so nobody starting it another way can send the money elsewhere.
- **Your bank account is guarded.** The first account the bank names is
  saved with the session's proof only (nothing is at stake yet). Once
  one was (`person_bank_changes`, kept past removing it), changing or
  removing it needs the PIN or a passkey (`you.bank_account`, from
  `POST /v1/me/wallet/step-up/options {operation}`), is audited in the
  platform's chain (`you.bank_account.change`, `.remove`) and pushed
  ("Your bank account changed to GTBank ••3334 …", always told; the notice
  opens Your bank account) and told by the linked chats and email as every
  account change is (`account.told.bank_changed`, `.bank_removed`), and no
  withdrawal reaches the new account for 24 hours (409
  `bank_account_new`; `withdraw_from` on the account) unless it was the
  first ever. The bank's name is the one in the list of banks for the
  code, never the typed one. With a wallet, an account the bank names in
  a name that shares no word with the wallet's or the person's (any
  order, any case) is refused: "This account is in another name:
  withdrawals go only to an account in your name." (409 `not_your_name`).
  Only "no such account" from the bank is `no_such_account`; any other
  failure is 502 `provider`. Name lookups are 20 a minute and 30 a day a
  person (each server's own count).
- **Withdrawals are told how they ended.** `TellWithdrawals` (with
  `TellMoneyIn`, every 15 seconds) reads each ended run's steps and
  writes the spend's outcome once: paid ("₦5,000 sent to GTBank
  ••6789."), failed, in plain words (iswallet's `LIMIT_EXCEEDED`: "your
  wallet's limit for today is reached"; `INSUFFICIENT_FUNDS`: "your
  wallet does not hold ₦X and the bank's fee on top"; the bank account
  not found; stopped), or unknown (its payment was accepted and nothing
  says how it ended). It is pushed once. Reading the run however it
  ended was chosen over tell steps in the workflow: a run that fails
  before its tell step tells nothing. `GET
  /v1/me/wallet/withdrawals/{run}` follows one: `state` sending,
  checking (parked for an operator), paid, failed or unknown. Before the
  PIN, a withdrawal over the balance is refused (409 `not_enough`, "…
  The bank's fee comes on top": iswallet quotes no fee ahead). A paid
  withdrawal is on Transactions (the payout's entry).
- **One nobody knows the end of is settled** (26 December 2026). A money
  space has no members, so a parked or unknown withdrawal, payment or
  purchase had nobody to settle it. An engineer does, with `taskiem
  payments` ([runbook](../runbooks/stuck-withdrawals.md)): iswallet is
  asked by the payment's key and its answer decides; what someone at
  iswallet told us is taken only when their records do not say. The
  person is told, and both audit chains keep why. Tests:
  `TestStuckWithdrawalIsSettledByISwallet`,
  `TestStuckWithdrawalTheBankNeverConfirmed`, `TestStuckPaymentsOnYou`.
- **Failed and unknown in the limits.** The engine never fails a payment
  that may have reached the bank: it parks it (`needs_reconciliation`).
  A run can still end failed after its payment was accepted (the bank's
  confirmation never came). So the day's limits and the PIN's day
  (`youSpentTodayTx`, `taskiem_pin_paid_today`) now count every
  withdrawal unless its outcome is `failed` (known to have moved
  nothing), as payments count `unknown`.
- **Deleting the account.** Refused (409, `code` `wallet_money`,
  `wallet_sending`, `wallet_unknown`) while the wallet holds money (what
  can be spent, or its whole ledger with what is pending), while a
  withdrawal has not ended, or while the balance cannot be read. In the
  deletion's transaction the money space's tenant is marked `deleted`
  and renamed "Closed personal wallet": `/v1/me` money routes refuse it
  (409 `wallet_closed`; an operator's hold is 423 `on_hold`), nothing is
  told of it, no run starts, and a deposit after is not routed to it
  (`taskiem_platform_route_event` skips a deleted tenant): it is logged
  at error level and counted in `app_event_drops`, as for a wallet no
  one holds. Its money log stays. Moderators closing an account whose
  wallet is not known to be empty raises a money alarm
  (docs/runbooks/money-alarms.md), as real money to a wallet no one
  holds does. Closing the wallet at iswallet is
  still not built.
- **Opening.** A wallet opened without its number is finished by `POST
  /v1/me/wallet` with no body (200): the email and BVN are not asked
  again; GET says `finish: true` (with `asks: []` and `account_number:
  null`), and iswallet's own words are not shown. Tries that reach
  iswallet are 5 an hour and 10 a day a person (429 `slow_down`).
  iswallet's refusals are said in plain words by code (the name on the
  BVN, a BVN it could not check, the email, the phone) and its text is
  never passed on. With no name on the account: 409 `name_needed`, "Add
  your name first". A name change renames the money space; the wallet's
  account name at iswallet is not changed (there is no call for it).
- **Unchecked accounts.** A saved account the bank did not name is 409
  `bank_account_unchecked` ("Check your bank account: choose your bank
  again …"), not `no_bank_account`; the wallet shows it `checked: false`.
- **The daily limit.** Raising it, or taking it away, needs the PIN or a
  passkey (`you.pay_limit`); lowering it needs nothing.
- **Money in.** A kind the person can turn off (`money` under
  `/v1/me/notifications`, on by default). A deposit is marked told when
  its push is queued; with no device, nothing more (no SMS):
  Transactions shows it. A payer's name that cannot be read is left out
  of the push, and one money space that cannot be told does not hold up
  the others. The three days are counted from when the money log
  recorded the deposit settled; its entries are written once per status,
  so a deposit that settles late is told when it settles. A payment of
  theirs that arrived is the same kind; one that failed, came back or is
  not known yet is told whatever they turned off.
- **Receipts** open only the token: an erased meter address no longer
  breaks a receipt, and an erased token is left off.
- **Statement.** On You it is headed with the wallet's account number in
  full, its bank and its name (the PDF under the name; the CSV's first
  rows, a blank row, then the table). The PDF says who money came in from,
  where the bank said, and where each payment went.
- **Nothing to match.** A person's movements are never `to_match` and have
  no `left_kobo`: they are not a business's invoices.
- **Operators** see each tenant's kind ("Personal wallet") in the
  console's list and page, which says suspending a person's wallet holds
  their money.
- **Codes** on every refusal of these routes: `not_you`, `slow_down`,
  `passkey_wrong`, `key_too_long`, `step_up`.
- **Bills**: Hausa, Igbo and Yoruba say "Token" for a prepaid meter's
  token, as English and Pidgin do.

Tests: `api/you_review_test.go` (the key at once and again, stale spends;
outcomes told, followed, counted; the bank account guarded; the daily
limit; opening finished and limited; deletion closing the wallet; money
in turned off, and told whatever); `TestReceiptOpensTheTokenOnly`;
`TestElectricityTokenIsATokenInEveryLanguage`; web
`src/ops/Pages.test.ts`.

## As built: phase 2 (5 December 2026)

Server only: paying, bills, wallet to wallet, the Taskiem chat and
Smartos on You. Migration `00990_personal_money_pay.sql`.

### Send and bills (`api/you_pay.go`)

The business's payment and purchase handlers, mounted under `/v1/me/`
through `asYou`, so `/v1/me/payments` is always the person's own money,
from their own session or a business one, and a business's
`/v1/payments` stays the business's. Every route but `GET
/v1/me/payments` needs the wallet open (409 `no_wallet`); all are on the
personal allow-list.

| Route | What |
| --- | --- |
| `GET /v1/me/payments` | `{payments: [Payment]}`, as `/v1/payments` |
| `POST /v1/me/payments` | as `/v1/payments`: `saved_id` or `payee` (`@name`, `payee_words` for a Smarto's part) of the person's own saved things, or `account_number` and `bank_name` (named by the bank); `amount_kobo`, `purpose`, `purpose_note`, `note`, `send_receipt`, `where`. 201 `{payment}`; with an `Idempotency-Key`, the same request again 200 `{payment}` (the one it made), another request 409 `key_reused`. 400 `payee` for `rider_id`, `staff_id` or `order_reference`; 409 `tier_limit`, `over_daily_limit`, `short`, `name_not_checked`, `which_account`; 400 `no_account` |
| `GET /v1/me/payments/{id}`, `…/choices`, `POST …/change`, `…/cancel`, `…/again`, `GET …/receipt`, `…/receipt/pdf`, `POST …/share` | as the business's. A receipt is "Sent with Taskiem by <the person's name>" and always has its `url` for the person paid |
| `POST /v1/me/payments/{id}/confirm` | `{pin}`, `{passkey}` (from `POST /v1/me/wallet/step-up/options {operation: "money.pay", target: "payment:<id>"}`; 404 for a payment not the person's), `again`, `send_receipt`. 202 `{payment}`; asked again of one the person confirmed, 200 `{payment, already: true}`, nothing sent again. 403 `step_up` (`methods`, `pin_limit_kobo`, `pin_why`), `pin_limit`, `pin_wrong`, `pin_locked`, `no_pin`, `passkey`; 409 `tier_limit`, `over_daily_limit`, `pay_again`, `not_prepared`, `account_changed`; 401 second proof on a device not proved |
| `POST /v1/me/payments/{id}/fingerprint`, `…/fingerprint/confirm` | as the business's, within ₦500,000 a payment (403 `fingerprint_limit`); confirm asked again 200 `already` |
| `GET /v1/me/payments/banks`, `…/balance`; `POST …/name-check`, `…/read` | as the business's, on the person's wallet |
| `GET /v1/me/payments/{id}/add-to-saved`, `POST …/add-to-saved {answer: yes \| no}` | as the business's (Smartos phase 4): once a transfer to a new account is paid and the bank's checked name is one of the person's own saved things or Smartos, `{offer}` to add it there (none for an order, invoice or share paid from the wallet, nor wallet to wallet); yes 201 `{saved, added, check_problem?}`, no 204; 409 `changed` |
| `GET /v1/me/bills/billers`, `…/billers/{id}/products`; `POST /v1/me/bills/validate` | as the business's |
| `POST /v1/me/bills/purchases` | as `/v1/bills/purchases`; `saved_id` and `payee` are the person's own saved things; `Idempotency-Key` as a payment's. Confirmed, cancelled, tried again through `/v1/me/payments/{id}/…` |

- **One owner, no approvals.** The money space's principal is its owner,
  so no owner's OK and no staff limit is ever asked (`confirmCheckTx`
  asks none of an owner). A saved payee is always the person's own
  (Mine): `preparePayment` sets `mine` in a money space, and bills read
  the person's saved things there (`billPayeeOf`). A payment to a saved
  thing is therefore `personal: true` on You; it still has its receipt
  link (on You there is nobody to keep it from).
- **Limits.** `youSpentTodayTx` now counts withdrawals (as phase 1),
  payments and purchases together: confirmed, sending, waiting, paid or
  unknown; failed, refused, cancelled or sent back not. The person's own
  daily limit counts all of it. The wallet's tier (TIER_1: ₦50,000) holds
  for every payment, and for the day for what went by bank (payouts,
  bills, withdrawals). **Decided differently:** a payment wallet to
  wallet is held to the tier's limit a payment but not its day, since
  iswallet's daily limit is for bank payouts only (`docs/integrations/
  iswallet.md`: "Wallet-to-wallet transfers are bound by the
  per-transaction limit only"); it still counts in the person's own
  limit. `youPayFitsTx` checks as a payment or purchase is prepared (so
  the card never offers what cannot go) and again in `confirmCheckTx`
  under the money space's `payments:` lock, which a withdrawal now takes
  too (after `pin-pay:` and `fingerprint-pay:`, the order the payments
  take them), so a payment and a withdrawal at once cannot both fit.
  The PIN's caps are shared with every business as before
  (`taskiem_pin_paid_today`); the fingerprint's too.
- **iswallet's refusals in plain words.** A payment from a money space
  that failed at iswallet with `LIMIT_EXCEEDED` (or
  `INSUFFICIENT_FUNDS`) has its reason in the person's words ("Your
  wallet's limit for today is reached: nothing left your wallet."),
  read from its run's failed step when it ends (`youPayFailedWordsTx`);
  a business's payments are left as they were.
- **Keys.** A payment's or purchase's `Idempotency-Key` is kept on it
  (`payments.request_key`, `request_sum`: a hash of what was asked;
  unique per money space). Looked up first; a request racing another
  with the same key lets its own prepared payment go (`cancelled`,
  "Asked for twice") and answers the first one. Confirming needs no key:
  the payment is its own, and a confirm asked again answers it as it
  stands.
- **Who is told.** A money space has no riders or staff, so nobody is
  told in a chat (`may_tell` false); Share stays; the Send them a receipt tick is a business's only (no bell reminds a person).
  The diary line, and the card a chat payment was prepared on, are in
  the person's Taskiem chat on You; a payment from that chat is not told
  again on WhatsApp, Telegram or Slack (`chatPayResultTx` skips a money
  space).
- **Membership checks.** `payments@1 check` (the run's owner's OK) now
  counts the person whose money space it is as its owner; on You no OK
  is ever asked, so it is a guard only. `payments_after.go`'s membership
  check is about a staff member paid (the payee), which a money space
  never has: left as it is. `factorsOf` reads the person's own row in
  their person scope, as a money space has no members (it answered 404
  for a confirm with no proof).

### Wallet to wallet

- A person's wallet number joins `wallet_accounts` when it is issued
  (`issueAccountNumber` keeps every wallet's now), and a wallet opened in
  phase 1 joins when its person next reads `GET /v1/me/wallet`. It is
  kept only as a key of its bank's code and its number (sha256), read
  only by `taskiem_wallet_for_account` to route a payment typed or saved
  to it: never listed, searched or named.
- Paying any Taskiem wallet's number (a person's or a business's), from
  You or from a business, goes wallet to wallet: free (`fee_quote_kobo`
  0), at once, `route: wallet`.
- **The wallet paid has its own line** (`walletPaidIn`, as the payment
  ends paid): money in (`account_credit`, settled, reference
  `transfer:<the transfer's id>`, the payer by name) in its holder's money
  log, found by `taskiem_wallet_tenant(wallet)` (00990: an active
  tenant's id only, never the asker's). So a person sees it in
  Transactions and is pushed "₦15,000 came in from Tolu Ade"; a business
  paid wallet to wallet by another business now has the line too, where
  before it had none. Built this way, not from iswallet's
  `wallet.transfer.completed`, whose body Taskiem has not seen.

### The Taskiem chat on You (`api/you_chat.go`)

`GET/POST /v1/me/taskiem-chat`, `POST /v1/me/taskiem-chat/menus/{id}/close`,
`GET /v1/me/chat/actions`, `…/{id}/choices`, `POST /v1/me/chat/actions/{id}/run`
and `GET /v1/me/taskiem-chat/stream` (server-sent events, `taskiem` events
only): the business's handlers through `asYou(create)`, so the money space
is made the first time the chat is used, with no wallet. Not built: files
(voice notes, photos) in it.

- Every message is read by `converseYou` and `waYouCommand`, never by a
  business's: `waCommand` hands a chat on You to it, so menus, forms and
  the understanding engine land there too. Its principal holds
  `money.pay` alone, so what is saved in words is the person's own
  (Mine), and nothing is read from or saved to a business.
- It reads: cancel; a save offered; a forwarded account (only where a
  chat app marks a forward, so never on the web or in the app today: see
  Phase 2 review fixes); the menus
  (only `pay.person`, `pay.account`, `saved.add`, `saved.ask`,
  `saved.remind`, `saved.reminders` on You: `mayAct`); questions about
  saved things; a Smarto's pick and a saved thing's pick; the Smarto
  words (group, add, remove, main, label, ungroup), a saved thing by its
  name, save words, reminders; send, transfer, airtime, data,
  electricity and TV; "balance", "my account number" and "add money" (the
  wallet's, or "Open your Taskiem wallet first"); "where is my order?" (Orders on
  You); help and a topic's words (its menu); the language.
- A business's command (a recognised intent of a business, or its
  English words: a sale, stock, invoices, cash in or out, staff,
  invitations, riders, customers, suppliers, the shop, tables, payroll)
  is answered "That is for a business. Start something to have one."
  with a Start something button (`you:start`), which answers with Start
  something's link. Messages: `you.chat.*`, `button.start_something`
  (drafts in Hausa, Igbo, Yoruba and Pidgin).

### Smartos on You

`POST /v1/me/saved/group`, `PUT /v1/me/saved/{id}/parts` (labels and the
main one) and `POST /v1/me/saved/{id}/ungroup` existed for a business
session; they are on the personal allow-list now. Smartos phase 4 added
the suggestions, `GET /v1/me/saved/suggestions`, `POST
/v1/me/saved/suggestions/group {key}` (201 `{saved}`, 409 `changed`) and
`POST /v1/me/saved/suggestions/dismiss {key}` (204), and the offer after
paying, `GET/POST /v1/me/payments/{id}/add-to-saved` (above), all on the
personal allow-list ([Smartos, phase 4](saved-smart-objects.md#as-built-phase-4-suggestions-6-december-2026)).

### The fingerprint confirms a withdrawal

`POST /v1/me/wallet/withdraw/fingerprint {amount_kobo, key_id}` with the
withdrawal's `Idempotency-Key` (400 `key_needed`) answers `{challenge,
expires_in, limit_kobo}`: words bound to that withdrawal (its money space
and key) and its amount, for the phone's key to sign, once, for two
minutes. `POST /v1/me/wallet/withdraw` takes `fingerprint: {key_id,
challenge, signature}` with the same key: 403 `fingerprint_limit` (₦500,000
a time, ₦1,000,000 a day, counted with fingerprint payments in every
business: `taskiem_fingerprint_paid_today` adds withdrawals, 00990),
`fingerprint_expired`, `fingerprint_wrong` (audited); 400 `fingerprint`.
Its `step_up` answer lists `fingerprint` for a person with a phone that
has it on, with `fingerprint_limit_kobo`.

### The stand-in iswallet

`iswallettest` now pays bank accounts (`POST /v1/outflows`, confirmed at
once with `PayoutFeeKobo`, or refused with `RefuseNextPayout(code)`),
moves money between wallets (`POST /v1/transfers`), names accounts by
`Names`, opens wallets at `Tier`, and lists Wema Bank and OPay among its
banks.

### Tests

`api/you_pay_test.go`: `TestYouSend` (before a wallet; to a saved account
of the person's own once per key; a business's payees refused; by PIN,
paid from the wallet; confirmed again; the receipt in the person's name
with its link, its PDF, shared; to an account number, named by the bank;
cancelled; `LIMIT_EXCEEDED` in plain words, tried again; nothing told on
a chat app), `TestYouConfirmAndLimits` (the fingerprint within its cap;
the PIN's cap and its day shared with a business; a purchase and a
withdrawal counted with payments; the own limit as prepared and as
confirmed; the tier a payment and a day; a withdrawal over the tier's
day; a withdrawal by fingerprint, bound to its key and amount, counted in
the fingerprint's day; a business owner's passkey from their business
session; the business's payments its own; another person reaches
nothing), `TestYouWalletToWallet` (person to person, business to person,
person to business: free, at once, both logs, Transactions; another bank
by bank; the number kept hashed), `TestYouBills` (each kind from the API,
to a number and to a saved person, the token on the receipt, once per
key; from words; a pending purchase's event routed to the money space),
`TestYouTaskiemChat` (no wallet; the card, Change, paid, its line; an
account number; balance; the account number; business commands and Start
something; Orders; Smarto words and a question, saved as Mine; the menus;
the stream; nobody else's), `TestYouSmartoRoutes`.

## Phase 2 review fixes (5 December 2026)

A review of phase 2 found these; each is fixed with its test (migration
`01000_personal_money_pay_review.sql`; `00990` is unchanged but for its
down step, below).

- **The Taskiem chat on You keeps its history.** `keepHistory` wrote only
  for a member, and a money space has none, so the person's words, the
  replies and the menus were lost on reload, never streamed, and a menu
  could not be closed. The person whose money space it is counts now
  (`money_spaces`). Test: `TestYouChatKept`.
- **The wallet paid wallet to wallet has its line, durably.** Each
  transfer from a Taskiem wallet to another is kept in the payer's
  `wallet_transfers_in` in the transaction that recorded its step
  (`engine/runtime` `keepWalletTransfer`: any workflow's `pay_wallet` on
  Taskiem's own wallets, so paying people, a list or a business's own
  workflow alike; payroll pays by bank today). A sweep (with
  `TellMoneyIn`, every 15 seconds; and at once when the payment ends)
  writes its line of money in the paid wallet's money log, keyed
  `transfer:<the transfer's id>` (`moneylog.WalletTransferIn`), once, and
  marks it done; what fails waits 15 seconds, doubled each time, up to a
  day. A wallet on hold gets its line (the money reached it:
  `taskiem_wallet_tenant` now answers any tenant not deleted). A closed
  money space gets none: the transfer is logged at error level and
  counted in `app_event_drops` (`iswallet`, `wallet_transfer_in`), as a
  deposit to it is, and marked `dropped`. The money did arrive at
  iswallet; an operator finds it there. Test:
  `TestYouWalletToWalletLineKept`.
- **No transfer counted twice.** iswallet's `wallet.transfer.completed`
  (and any `wallet.credit.posted` it may send for a transfer) stay
  unmapped to the money log; `TestNoTransferEventIsMoney` holds the
  manifest to it, and the manifest says a mapping added later must make
  its entry with `moneylog.WalletTransferIn` (the same key). The sweep
  also writes nothing when the paid wallet's log has the transfer by its
  bare id or as a credit's id.
- **Decided: a business keeps its `account_credit` lines from wallet to
  wallet.** It is real money in. Matching reads it as any credit (a
  business paying an invoice from its wallet is matched); leaks flag it
  only as any unmatched money in after a day, which it is (a business
  never pays its own wallet: `taskiem_wallet_tenant` never answers the
  payer); billing's snapshot counts it once, as a credit on the rail of
  the business paid, beside the payer's payout (metering only: nothing
  is charged per credit; if that ever changes, wallet to wallet is free
  by §10 and its `transfer:` lines are told apart by their reference).
- **No bank after a failed wallet payment on You.** Decided: a money
  space's pay-person workflow (shape 4, `youNoBankAfter`) ends a wallet
  to wallet payment whose transfer failed as failed ("Their Taskiem
  wallet could not be paid just now: nothing left your wallet. Try
  again."), instead of paying the account by bank: that would charge a
  fee the person was not shown (wallet to wallet is quoted free) and
  skip the tier's day (a wallet payment is not checked against it).
  Chosen over checking again and telling the person, which would need a
  second confirmation. Paying twice was never possible: the engine runs
  a step's `on_error` only when the transfer is known not to have moved
  (one that may have is parked for an operator, `needs_reconciliation`),
  so a business's bank fallback stays as it was.
- **A payment's end is told.** A payment or purchase on You that ends
  paid, failed, not known yet, sent back or stopped is pushed (the
  `money` choice of `/v1/me/notifications`) and said in the person's
  Taskiem chat on You, once per end (a payment not known yet is told
  again when it is): `you_payment_ends`, written by a trigger in the
  transaction that changed the payment's status, read by
  `TellYouPayments` (every 15 seconds). Test: `TestYouPaymentEndsTold`.
- **In the person's language.** The chat answers "balance" and "my
  account number" in Pidgin, Hausa, Igbo and Yoruba (the word lists'
  `you` words, `lang.MatchYou`, kept apart from the business's
  phrases), their orders in any language, and refuses only a business's
  intents (`youBusinessIntents`: a sale, stock, invoices, cash in or
  out, debts, the shop, tables, building, staff and the plan), with the
  English business words no intent has (staff, riders, payroll). Test:
  `TestYouChatLanguagesAndHold`.
- **A wallet on hold or closed keeps the chat.** Decided: the chat needs
  no wallet, so `/v1/me/taskiem-chat` and its menus are reached on a
  money space on hold or closed; money asked for (paying, buying,
  balance, account number) is answered "Your Taskiem wallet is on hold:
  nothing can be paid or bought from it for now. Write to Taskiem's
  support to know why." (or "… is closed …"), and paying is not offered
  in the menus. Every other money route still refuses (423 `on_hold`,
  409 `wallet_closed`).
- **Forwarded accounts.** Corrected here rather than built: only a chat
  app marks a message as forwarded (WhatsApp, Telegram, Slack), and
  You's chat is on the web and in the app, so a forward never reaches
  it. Account details typed with send words are read by send.
- **Smaller fixes.** Start something with no link to give says where to
  find it, with no dangling ": ". A request's key reads "@adeyemi" and
  "adeyemi" (and an account number with spaces) as one request. `POST
  /v1/me/wallet/withdraw/fingerprint` refuses before a wallet (409
  `no_wallet`), as its API page said. The API's pages for paying on You
  name `/v1/me/…` and the PIN, the fingerprint and a passkey, without
  `no_provider`. The comment on a payment's diary line says what the
  code does (`where` "" is the Taskiem chat). The fingerprint's day reads
  withdrawals through its own policy (`fingerprint_day`); `00990`'s down
  step keeps a fingerprint withdrawal as a passkey one rather than
  deleting it. A business's prepare and confirm no longer ask the
  database whether they are a money space (the principal says), and
  `GET /v1/me/wallet` keeps the wallet's number only while it is not
  kept, at most once an hour.
- **Tests** (`api/you_review2_test.go`): the chat's history and stream
  and another person's; the line kept, swept once, on hold and dropped;
  ends told and pushes off; no bank after a failed wallet payment;
  `INSUFFICIENT_FUNDS` in plain words; a payment and a withdrawal, and
  two confirms, at once against the person's own limit; one key raced;
  a payment's key for a bill (409 `key_reused`); the banks, a name
  checked, a message read; an allowed action run; the languages and a
  wallet on hold. `TestYouConfirmAndLimits` now requires 404 for
  another person's cancel.

## As built: phase 3 (5 December 2026)

The app (`mobile/`): You's money, on the business's own screens. No server
change was needed.

### How the screens are shared: `auth.you`

- `mobile/lib/app/you_money.dart`: `auth.you` is the signed-in person seen
  as the one owner of their own money (`YouMoney`, an `Auth` over the same
  session, store and sign-out; its `me` has the owner's money permissions
  `money.pay`, `run.start`, `invoice.read`, `pii.reveal`, and no business
  area on). Its transport (`YouTransport`) sends each business money call
  to its `/v1/me/` address (`youRoutes`: `/v1/payments…`,
  `/v1/bills/{billers,validate,purchases}`, `/v1/money/entries…` as
  `/v1/me/transactions…`, `/v1/money/exports/log` as `/v1/me/statement`,
  `/v1/taskiem-chat…`, the live stream as `/v1/me/taskiem-chat/stream`,
  `/v1/chat/actions…`, `/v1/saved/{group,parts,ungroup,reveal}`), and a
  step-up for `money.pay`, `you.withdraw`, `you.bank_account` or
  `you.pay_limit` to `/v1/me/wallet/step-up/options`. Anything else of a
  business is refused on the phone (403 `not_on_you`, "That is for a
  business. Start something to have one."), so nothing of a business is
  ever asked from You. A test holds every rewritten address to the
  generated client's `/v1/me/` paths.
- **Decided differently:** the brief said to parameterise the API base in
  each screen. One rewriting transport was chosen instead: the business's
  Pay sheet, payment card and its PIN → fingerprint → passkey chooser
  (`PayConfirm`, `payByFingerprint`, `passkeyProof`), Transactions and its
  detail and export, bills, the Taskiem chat, a payment's Change and the
  Smarto sheet work on You unchanged, given `auth.you`; business behaviour
  is untouched (`auth.isYou` is false there). `auth.isYou` decides the few
  differences: the Transactions filters without the account and matched,
  no matching on a movement, "With Taskiem" on a shared receipt, `mine` on
  every payment, the person's own saved things for Change and Save as, a
  photo or voice note in the Taskiem chat said to be not read yet.
- `go run ./tools/mobilegen` with every `/v1/me/` money operation in
  `mobile/api.txt` (wallet, banks, step-up, withdraw and its fingerprint,
  withdrawals, transactions, statement, pay limit, payments, bills, the
  Taskiem chat, its actions and stream).

### Screens

- **Tabs**: Chats, **Wallet**, Orders, Discover (`youTabWallet`); the
  pushes of money (`/you/wallet`) open the Wallet tab, or the page over a
  business. The **Taskiem chat** row is pinned at the top of Chats.
- **Wallet** (`chat/you_wallet.dart` `YouWalletPage`, from GET
  `/v1/me/wallet`): before a wallet, what it is for, the starting limits,
  what opening asks with the server's `why` for each, Open my wallet (the
  business's `OpenWalletSheet` given `auth.you`: "Your email", "Your BVN",
  POST `/v1/me/wallet`, refusals in the server's words). A wallet whose
  number did not come is finished with Finish (POST with no body). After:
  the business's `TkBalanceCard` (the eye shared with a business's wallet on
  this phone), the number with Copy and Share, Add money, Send, Withdraw,
  Bills; on hold or closed a callout and no action; the latest eight
  movements (`txRow`) with See all; Your bank account, Daily limit, the
  wallet's limits in the server's words, Statement (the business's export
  sheet, PDF or CSV and the period).
- **Transactions**: the business's page and detail on `auth.you`.
- **Withdraw**: the business's `WithdrawPage` given `you:` (the person's
  account, Change opening Your bank account, the tier's words and "the
  bank's fee comes on top" in place of the approvers); with no checked
  account, Your bank account first. `YouWithdrawConfirmPage` asks with no
  proof, then the way the server's `step_up` lists: the fingerprint on this
  phone within `fingerprint_limit_kobo` (`withdrawFingerprintProof`, POST
  `/v1/me/wallet/withdraw/fingerprint` with the same key), else the PIN
  sheet (with the passkey from it), else a passkey; one Idempotency-Key for
  the withdrawal, reused by Try again; then it is followed every three
  seconds (GET `/v1/me/wallet/withdrawals/{run}`) until paid, failed or not
  known, with the server's words. Refusals are titled by their code
  (`youRefusalTitle`: tier_limit, over_daily_limit, pin_limit,
  fingerprint_limit, not_enough, no_wallet, wallet_closed, on_hold,
  key_reused, the bank account's) over the server's own words.
- **Send**: Wallet › Send is the business's `walletSend` on `auth.you`
  (the Pay sheet with the actions `/v1/me/chat/actions` lists: a saved
  account, a Smarto's part with Change, any number after the bank's name
  check), confirmed by `PayConfirm` (the step-up target `payment:<id>`).
  A payment is asked with `youCreatePayment` and a `RequestKey`: the same
  request again (a retry after the network failed) takes the same key; a
  changed one, or one after it was made, a new key.
- **Bills**: the business's `buyBills` on `auth.you`, `youCreateBillPurchase`
  with its key. A paid prepaid meter's page says under the token that the
  receipt shows it (for a business too).
- **Taskiem chat** (`chat/you_taskiem.dart`): the business's
  `TaskiemScreen` over a `ChatsData` and `ChatLive` on `auth.you`; its
  history, sending, menus and their close, and its stream at `/v1/me/`; the
  `you:start` button opens Start something.
- **Smartos**: the Saved page on Mine already used `/v1/me/saved/group`,
  `…/parts`, `…/ungroup`; tested on You.
- **Settings**: "Your bank account" (was "for shares") in a new "Your
  wallet" section, with Daily limit; PIN and Fingerprint say they send and
  withdraw; Money coming in was already in Notifications. Your bank account
  (`PayoutAccountPage`) chooses the bank from `/v1/me/wallet/banks` and
  lets the bank name it (shown in the accent); where Taskiem has no banks it
  is typed as before. A change asks the PIN or a passkey as the server's
  `methods` say (`youProved`). Daily limit (`YouPayLimitPage`): the limit
  and what left today, a new one, Take the limit away (sent as `null`
  directly: the generated body drops nulls); raising asks the PIN or
  passkey.
- **Never a business**: `businessesOnly` leaves a `personal` tenant out of
  the switcher and Your businesses, should one ever be listed.

### Tests

`mobile/test/you_money_test.dart` (23): the addresses and the refusal of a
business's; the person's permissions; the route; the tabs and the pinned
chat; before a wallet and opening (and refused); the wallet; See all and its
filters; finishing the number; on hold; withdraw by PIN followed until
paid, one key; refused by the tier with Try again on the same key; no bank
account first; Your bank account by passkey; the daily limit; Send with a
retry on one key and the PIN; airtime with its key; the Taskiem chat and
Start something; Smartos on You; the refusal titles in plain words; large
text and what can be pressed. Each checks that only `/v1/me/` was asked.
Pictures: `you-wallet-before`, `you-wallet`, `you-withdraw-confirm`,
`you-pay-limit`, `you-bank-account`, `you-taskiem` (new); `you`,
`you-chats`, `you-settings`, `discover-tab` and `bill-token` drawn again.

### Left

- The app against the real server (T1): `test/server/` has no payments
  scenario yet, and its server (`web/e2e/serve.sh`) was not run here; a You
  money scenario is left for when that harness pays.
- Files (photos, voice notes) in the Taskiem chat on You: not built on the
  server; the app says so.
- The new pages are checked for large text and pressing in their own test,
  not in `sizes_test`/`targets_test`, whose screens are the web-matched
  parity set.

## As built: phase 4 (5 December 2026)

The web (`web/`): You's money on the business's own pages, and a Wallet
page for businesses. No server change was needed.

### How the pages are shared: the session's money

- `web/src/lib/youMoney.ts`, as the app's `you_money.dart`: while the
  session is the person's own (You: `me.personal`, or no business and not
  the gate; set by `auth.tsx` as `/v1/me` is read, cleared on signing
  out), `api.ts` sends each business money call to its `/v1/me/` address
  (`YOU_ROUTES`: `/v1/payments…`, `/v1/bills/{billers,validate,purchases}`,
  `/v1/money/entries…` as `/v1/me/transactions…`, `/v1/money/exports/log`
  as `/v1/me/statement`, `/v1/taskiem-chat…`, `/v1/chat/stream`,
  `/v1/chat/actions…`, `/v1/saved…` as the person's own), a passkey for
  `money.pay`, `you.withdraw`, `you.bank_account` or `you.pay_limit` to
  `/v1/me/wallet/step-up/options`, and refuses a business's own money
  things (invoices, batches, payroll, receive money, the Taskiem chat's
  files, link chats…) before asking (403 `not_on_you`, "That is for a
  business. Start something to have one."). `getBlob` and links
  (`apiHref`: a receipt's PDF, the statement) and page links (`pageLink`:
  a payment, Transactions, the Taskiem chat) follow the same switch. A
  business's session is untouched: nothing is rewritten there.
- **Idempotency-Keys.** On You every `POST /v1/me/payments` and `POST
  /v1/me/bills/purchases` is sent with a key by the transport: the same
  request again (a retry after the network failed) takes the same key; once
  the server answered, the next is a new one. A business's payments are
  sent as before, with no key of the web's. A withdrawal has its own key
  (below).
- `YouMoneyAuth` (`auth.tsx`): inside it the person is the one owner of
  their money (`roles: owner`, `money.pay`, `run.start`, `invoice.read`,
  `pii.reveal`, `saved.manage`; no business area on), so the business's
  Pay sheet, payment page, Transactions and bill sheet work unchanged.
- **Decided differently**, as in the app: the brief said to parameterise
  the API base in each component; one rewriting layer (with `youMoneyOn()`
  for the few differences) was chosen instead, so business behaviour stays
  as it was. The differences: Transactions without the account and matched
  filters, money in "Received" (nothing to match), no "What it paid for";
  Send money without Pay several people or the roles' limits; confirming
  says "Pay ₦X" (PIN or passkey); the Taskiem chat on You loads nothing of
  a business's (linked businesses, price lists, stock, made tools, pages),
  saves to Mine, says photos and voice notes are not read yet, and its
  `you:start` button opens Start something.
- **Never a business**: `businessesOnly` leaves a `personal` tenant out of
  `/v1/me`'s businesses (the switcher, You's lists, the phone way in),
  should the server ever list one.

### Pages

- **Tabs**: Chats, **Wallet**, Orders, Discover, Settings (they fit 360 px).
  The Taskiem chat is the first row of Chats.
- **Wallet** (`pages/Wallet.tsx` `YouWalletPage`, `/you/wallet`): before a
  wallet, what it is for, the starting limits, the email and BVN with the
  server's `why` for each, Open my wallet (refusals titled by their code);
  a wallet whose number did not come, Finish (POST with no body). Open:
  the balance on pine with the number, bank and name; Add money (the
  number to copy or share), Send, Withdraw, Airtime and bills; the latest
  eight movements with See all; Your wallet (its limits in the server's
  words, Your bank account, Daily limit); Statement (two days, PDF or
  CSV). On hold or closed: said, and no actions.
- **Withdraw** (`/you/wallet/withdraw`): with no checked bank account, Your
  bank account first; else to it (Change), the amount checked against the
  balance ("the bank's fee comes on top"), a note while a changed account
  waits its 24 hours. Asked with no proof; on `step_up` the PIN (with what
  it confirms now) or the passkey, as `methods` say (`useYouProof`; the web
  has no fingerprint). One key per withdrawal, a new one when the amount
  changes; Try again (offered when nothing is known to have reached
  Taskiem, or for a 429 or 5xx) sends the same one. Then it is followed
  every three seconds until sent, not sent or not known, in the server's
  words.
- **Transactions** (`/you/wallet/transactions`, `/:id`): the business's
  pages. A movement's receipt is on its payment's page (Send money): the
  money log does not link a movement to its payment.
- **Send money** (`/you/pay`, `/you/payments/:id`): the business's Pay
  people page and payment page (Pay someone, Pay an account number,
  Airtime, data and bills), confirmed by `usePayConfirm` (PIN or passkey).
- **Taskiem chat** (`/you/taskiem`): the business's `TaskiemPane` with
  `you`, its own live stream (`TaskiemLiveProvider` on
  `/v1/me/taskiem-chat/stream`, `taskiem` events only), menus and their
  close, allowed actions.
- **Smartos**: Settings › Your saved things already grouped Mine through
  `/v1/me/saved/…`; unchanged.
- **Settings**: Your wallet (Your bank account, Daily limit), Your PIN (set
  with a code to the phone: You's session asks no passkey for it), the
  fingerprint's phones, Money coming in (was there). **Your bank account**
  (`/you/settings/payout`) now chooses the bank from `/v1/me/wallet/banks`
  and lets the bank name the account (typed as before where Taskiem has no
  banks), and asks the PIN or a passkey to change or remove one the bank
  named. **Daily limit** (`/you/settings/limit`): the limit and what left
  today, a new one, Take the limit away (raising and taking away ask the
  PIN or passkey).
- In a business's session, `/you/wallet…`, `/you/pay`, `/you/payments/…` and
  `/you/taskiem` (a tapped push) say the money is on You, with Open it on
  You (`MoneyOnYou`).
- **The business's Wallet page** (`/money/wallet`, `BusinessWalletPage`, a
  tab of Money): its Taskiem wallet (receive money with Taskiem) on the same
  parts: the balance and number, Add money, Send (Pay people), Withdraw
  (Payments settings, under its approvals as before), Airtime and bills,
  the latest movements, Statement; without a wallet, Turn it on for an
  owner.

### Tests

`src/lib/youMoney.test.ts` (the addresses, the refusals, the step-up, the
switch in `api()` and `getBlob`, one key per request and a retry on it,
none for a business, the wallet's states and words, the refusal titles);
`plainwords.test.ts` has `Wallet.tsx` and `youMoney.ts`.
`e2e/accessibility.spec.ts`: `/money/wallet` with the business pages, and
"money on You" at 360, 390 and 1280 px in both themes with the server
stood in for (the wallet before, to finish, open, on hold; withdrawing by
PIN, refused by the tier, Try again on the same key; Your bank account,
the daily limit, Settings, Transactions and a movement, Send money and a
payment, Chats and the Taskiem chat with Start something), holding the
pages to asking only `/v1/me/`. `e2e/you-money.spec.ts` against the real
server and the stand-in iswallet: a person in with their phone opens the
wallet (email and BVN), reads the statement, saves Your bank account
(named by the bank), sets a PIN by a code, withdraws with it (a wrong PIN
first) until sent on one key, buys airtime with its key and the PIN, sets
and takes away a daily limit, and asks the Taskiem chat for the balance
and a business's words.

### Left

- A withdrawal's bank narration is "Withdrawal <its key>" (the
  withdraw-to-bank template), so a movement on Transactions reads so; the
  web's key is short (`wd-…`) for it. Wording it otherwise is a server
  change, left.
- Adding money for real (a deposit event to the money space) is not in the
  web's end-to-end run: the stand-in iswallet's events are not posted to
  the e2e server.

## As built: phase 5 (server) (5 December 2026)

§10.1 and §10.2 on the server: paying a business's order or invoice, and a
friend's share card, from the person's own wallet. Migration
`01010_personal_money_pays.sql`; code in `api/you_pays.go`. The app and the
web come next, on these routes.

### The route: `POST /v1/me/payments` with what is paid

**Decided:** no new route. `POST /v1/me/payments` (its key, its handler
chain, its answers) takes, instead of a payee, exactly one of:

| Body | What is paid |
| --- | --- |
| `{order: {business_id, reference}}` | One of the person's own orders (the one `GET /v1/me/orders/{business}/{reference}/pay` is for), through its door (`customer.pay`, audited): what it asks now (`AskedKobo`: the deposit or the total, or an open later step) |
| `{invoice: {chat_id, invoice_id}}` | An invoice the business sent the person (`chat_id`: their chat with it, as `GET /v1/me/chats/{id}/invoices/{invoice}/transfer`), through its door: what is due |
| `{share: {chat_id \| group_id, message_id}}` | A share card sent to the person: in a people chat (`chat_id`, their own copy) or a group (`group_id`) |

Optional with it: `amount_kobo` (what the person saw: 409 `amount_changed`
when it is not what is due now, "It is ₦4,500 now: look again before you
pay."), `where`, `from`, and the `Idempotency-Key` header (as any payment on
You: the same request again 200 with the payment it made; another request
with it 409 `key_reused`). A payee with it (`saved_id`, `payee`,
`account_number`, `bank_name`, `mine`) is 400 `payee`; two of them 400
`pays`. `amount_kobo` is now required only with a payee.

201 `{payment}`: a payment on You like any other, with `pays: {kind: order
| invoice | share, title, business_id?, reference, chat_id?, group_id?,
settled}` (`reference`: the order's reference, the invoice's id, or the
share card's message id; `title`: "Order MA-7KQ2 from Mama's Kitchen",
"Invoice INV-0012 from Mama's Kitchen", "Your share: The cake" (or "Your
share" when the card says nothing); `settled`: once paid, see below). Its
`purpose` is `other` and `purpose_note` the same words as `title` (cut to
80), so the receipt, the payment's page and its line in Transactions say
"Order MA-7KQ2 from Mama's Kitchen" or "Your share: The cake", never
"Other" (the follow-up of 5 December; before it, the note was "Order
MA-7KQ2" or "Share: The cake" and the web showed "Other: Share: …").

### Where it goes

- **The other side's Taskiem wallet, wallet to wallet** (free, at once,
  `route: wallet`, `fee_quote_kobo: 0`): the business's (its
  `receive_money` number, the business active), or the friend's (their
  money space's, active). Paid as a payment to that number is: the bank's
  name check, `taskiem_wallet_for_account`. Where that number is not one
  this wallet pays wallet to wallet (another mode), the prepared payment is
  cancelled and it goes as if they had none.
- **Else by bank**: an order or invoice to **its own one-time account
  number**, the one its pay link would give (`TransferRequested` for an
  order waiting for its payment, `IssueFor(transfer)` for an invoice; an
  open one is used again), so the business's matching counts the money
  exactly when its provider tells of it, as for any payment into it; a
  share to the friend's **"Your bank account"** (`person_payout_accounts`),
  only once the bank named it (`checked`), **never the account typed on the
  card**.
- **Else refused**: 409 `no_account` ("They have no Taskiem wallet or
  account number to pay into from your wallet. Pay on their pay page
  instead.") or `no_way` for a share ("They have no Taskiem wallet or bank
  account to be paid into from yours. Pay them from your bank app with the
  account on the card."). The pay link and the share card stay as they were.
- The friend's account number is never shown: the payment masks it
  (`account: ••5566`) as every payment does; the bank's name and the name
  the bank gave are the payment's, as for any account paid.

### Refusals (`{error, code}`)

| Code | When |
| --- | --- |
| 404 `not_found` | Not the person's to pay: another's order or invoice, a chat or group not theirs, a card not in it |
| 409 `already_paid` | Nothing is due: the order's or invoice's asked part was paid, the share card is marked paid, or a payment of it from a wallet was paid |
| 409 `being_paid` | Another payment of it from a Taskiem wallet (anyone's) is on its way: one at a time |
| 409 `closed` | The order is cancelled, declined, expired, completed or refunded; the invoice void |
| 409 `not_payable` | The order is paid in shares (pay from the basket), waits for a new price, is paid outside the app, is paid once accepted, or asks nothing now |
| 409 `other_currency` | An invoice not in naira (a guard: customer invoices are in naira only, 00197) |
| 409 `amount_changed` | `amount_kobo` given and not what is due now |
| 409 `no_account`, `no_way` | Nowhere to pay it from a wallet (above) |
| 409 `own_share`, `not_a_share`, `not_accepted`, `blocked`; 403 `not_your_share` | A share card the person sent; a message that is not one; a chat still a request; a chat they blocked; a group's share naming someone else |
| 409 `earlier`, `area_off`; 403 `blocked` | The order doors' own |
| 409 `no_wallet`, `wallet_closed`; 423 `on_hold` | As every payment on You |

### Confirming, and the safeguards

Confirmed as any payment on You (`POST /v1/me/payments/{id}/confirm` with
the PIN or a passkey from `POST /v1/me/wallet/step-up/options {operation:
money.pay, target: payment:<id>}`, or `…/fingerprint` and
`…/fingerprint/confirm`): the tier, the PIN's caps shared through
`taskiem_pin_paid_today` and the `pin-pay:` lock, the fingerprint's caps,
the person's own daily limit (one total, `youSpentTodayTx`), a proved
device, Cancel, Try again, the receipt, `you_payment_ends` pushed and said.
Then, for a payment that pays something:

- **Checked again as it is confirmed** (`youPaysFresh`, after a confirm
  asked again is answered `already`): what is due and where it goes are read
  again without asking for a new account number. When the amount changed,
  the account number expired, its wallet route changed, or it is no longer
  the person's, it is **cancelled with why** and refused 409 `changed`
  ("It is ₦5,000 now, not ₦4,500: nothing was sent. Start again to pay
  it."); `already_paid` and `closed` the same way.
- **One at a time, whoever pays** (`you_pays_one_live`): at most one
  payment per target is on its way (`sending`, `waiting_ok`, `unknown`) or
  paid. The claim that sends it writes its state in the same statement
  (a trigger on `payments`), so two confirms at once, or two members paying
  one group share, cannot both go: the second is 409 `being_paid` (or
  `already_paid`). A payment that failed, was cancelled, refused or sent
  back frees its target.
- **No "paid this before"** (`again`): another order of the same amount to
  the same business is not a payment again; the target's own rule holds.
- **Try again** (`POST /v1/me/payments/{id}/again`) prepares it again from
  what it pays now (what is due, where it goes), never from the account it
  went to.

### Paid: settled once

`you_pays.settled_at` and `outcome`, done as the payment ends paid
(`Finish`), as the business's line is written, and by a sweep with the
money pushes (`SettleYouPays`, every 15 seconds; tried again later and
later, up to a day):

- **Wallet to wallet, an order or invoice: `counted`.** The business's line
  of money in (`transfer:<the transfer's id>`, written by the transfers'
  sweep, `walletTransferIn`) is counted towards the order
  (`Orders.CountPayment`, `exact`, by `system:iswallet/taskiem`, "paid from
  the customer's Taskiem wallet") or invoice (`Invoices.CountPayment`) **in
  the same transaction that writes it**, and marked matched
  (`matching.MatchedTx`): matching never counts it again, and it is never
  an unmatched credit that leaks flag. The order's paid flow runs, or the
  invoice's run is told. While such a payment's end is being recorded, its
  transfer's line waits (at most two minutes, `youPaysHold`) so that it is
  written with its count. An order or invoice that can no longer take it
  (paid meanwhile by its pay link, cancelled) leaves the line in the
  business's To match (`not_counted`), as any payment it cannot take; what
  an invoice did not take (paid in part meanwhile) waits there too.
- **By bank, an order or invoice: `by_bank`.** Nothing more here: the money
  is in the account number given for it, and the business's matching counts
  it exactly when its provider tells of it.
- **A share: `marked`.** The card is marked paid as either side's Mark as
  paid does, by the payer (`splitPaidTx`, both copies; a group's
  `paid_by`), and a line goes in the chat or group from the payer, in their
  language, as a reply to the card ("Paid ₦3,000 from my Taskiem
  wallet.", `you.pays.share_line`): the friend is pushed as for any
  message, and, wallet to wallet, told the money came in. A card gone (or
  the payer no longer in the group) is `not_marked`; the payment stands.

The payment is in the person's Transactions; wallet to wallet, the
business's line is in its Transactions and matched to the order or invoice.

### "Pay from my wallet" shown: `pay_from_wallet`

True where the thing can be paid now and **the viewer's own wallet** is
open (its number issued), not on hold or closed. Limits are not checked
here (they are as it is prepared and confirmed), and whether the other side
has a wallet is never said.

| Where | Field |
| --- | --- |
| `GET /v1/me/orders` rows, `GET /v1/me/orders/{business}/{reference}` | `pay_from_wallet` (with `pay`) |
| `GET /v1/me/chats/{id}/orders` rows (`DoorOrder`) | `pay_from_wallet` (with `pay`) |
| `GET /v1/me/orders/{business}/{reference}/pay`, `GET /v1/me/chats/{id}/orders/{reference}/pay` | `pay_from_wallet` beside the link |
| `GET`/`POST /v1/me/chats/{id}/invoices/{invoice}/transfer` (`CustomerTransfer`) | `pay_from_wallet`: something due, in naira |
| `GET /v1/me/chats/{id}/messages`: an order, pay link or invoice card (`CustomerCard`, the person's side only) | `pay_from_wallet` |
| `GET /v1/me/people/{id}/messages`, `GET /v1/me/groups/{id}/messages`: a share card (`PeopleCard`) sent to the reader, not paid, theirs (a group's naming them or no one) | `pay_from_wallet` (absent otherwise) |

Not set on the live connection's messages (`/v1/me/live`) or a card opened
alone: the clients read it from the lists.

### The Taskiem chat on You

"pay my share", "pay my share to Ada" (or "@ada", a word of their name as
the person sees it), "pay order MA-7KQ2" (or its last characters), "pay my
order …": the share card (the newest one sent to the person, not paid, in
a chat or group, in the last 60 days) or the order is found and its payment
prepared as the payment card with Check and pay (`pay_ready`), refused in
the same plain words. Read before the saved things' and the send words, so "@ada" here is the friend (`lang.MatchYouPay`, the
word lists' `you_pay`, with drafts in Pidgin, Hausa, Igbo and Yoruba); on
hold or closed, answered with how the wallet stands.

### Decided where the spec was silent

- One route, not a new one: the app's and the web's Pay sheet and payment
  card already speak `POST /v1/me/payments` and its key.
- An order pays what it asks now (its deposit, or an open later step), as
  its pay link does; an invoice what is due. Paying more or less is not
  offered.
- A share is paid to the friend's checked "Your bank account", never to the
  account typed on the card, which Taskiem never checked: the money goes
  only where the bank named the friend.
- A share card in a request or a blocked chat is not paid from a wallet.
- A business with a Taskiem wallet is paid wallet to wallet even when its
  order would have had a card page: free and at once, and counted with its
  line.

### Tests

`api/you_pay5_test.go`: `TestYouPayOrderAndInvoice` (offered in each list
and with the pay link; another amount, two things, a payee with it; another
person's order, no wallet; by bank to the order's own account number once
per key, the key reused, settled `by_bank`, the business's provider then
counting it once; paid again refused, no longer offered; an invoice by bank,
its account expiring between preparing and confirming cancelling it, then
paid; the business opening its wallet: wallet to wallet, free, the line
counted towards the order and matched, matching again counting nothing, a
second payment of it refused; in Transactions; an invoice wallet to wallet
paid once; a cancelled order; two confirms at once, one paid; on hold; the
sweep finding nothing left), `TestYouPayShare` (offered to the reader not
the sender; the sender refused; wallet to wallet, marked paid on both
sides, the line in the chat, paid again refused, the friend's money log; by
bank to the friend's checked account and not the card's; neither refused,
the card unchanged; another's chat; "pay my share to ada", and to nobody),
`TestYouPayGroupShare` (offered, the sender refused, paid wallet to wallet,
marked with whose mark, the line in the group, another member finding it
paid), `TestYouPayOrderWords` ("pay order …", paid, then paid already, an
unknown order); `api/you_pays_internal_test.go` (another currency, names,
one thing). `TestOrdersOnYou` now lists `pay_from_wallet`.

### Left

- `pay_from_wallet` on the live connection's messages.
- The order placed in the app (`POST /v1/me/chats/{id}/orders`) answers
  before the business has it (its inbox), so its `pay_from_wallet` is
  false there: the clients follow the pay link's, once Pay asks for it.
- An order paid by its pay link while a wallet payment of it is on its way
  is paid twice (the second is left in the business's To match to send
  back), as two pay links paid at once would be. (Phase 5 review fixes: the
  app's and web's Pay from my wallet and the pay link's `wallet_paying` make
  it less likely.)

## Phase 5 review fixes (server) (5 December 2026)

The review of phase 5's server, fixed. Migration
`01020_personal_money_pays_review.sql`; code in `api/you_pays.go` (and the
places below); tests in `api/you_pay5_review_test.go`.

### What is paid of an order or an invoice: the part asked now

**Changed:** `you_pays.target` (and so `you_pays_one_live`) was
`order:<business>:<reference>`, `invoice:<business>:<invoice>`: once one
payment of it from a wallet was paid, nothing more of it could ever be paid
from a wallet (409 `already_paid`), though the lists still offered it (an
order's later step after its deposit, more due on an invoice). It is now
`order:<business>:<reference>:<left>` and
`invoice:<business>:<invoice>:<due>`: what is left on it as it is read.
Once its business counts a payment of it, what is left changes, and the
next part is another target. Until then (paid by bank, the business's
provider not yet telling of it; or wallet to wallet in the moment before
its line is counted) the payment still holds it: 409 `already_paid` in
plain words ("A payment of this from a Taskiem wallet went through: it shows
as paid once they count it."). A payment the business could not take
(`not_counted`, left in its To match) holds that part until the business
matches it by hand; this is said here, not built further. The index did not
change; no rows needed moving (phase 5 was not released).

### Shares by bank: the friend's own account, not one just changed

- A share goes by bank only to a "Your bank account" the bank named whose
  name shares a word with the friend's Taskiem name (`namesMeet`, the
  words folded: case and tone marks let go, `lang.Fold`); otherwise 409
  `no_way`, the same words as having no account.
- Not while the friend's account was changed less than 24 hours ago (as
  their own withdrawals wait, phase 1's rule): 409 `bank_account_new`,
  "Their bank account was changed lately: pay them another way, or try
  again after 6 Dec, 14:05."
- **Decided:** saving "Your bank account" without a wallet still keeps an
  account in another name (no `not_your_name`): with no wallet it is only
  shown on share cards for friends paying by their own bank app, and a
  person may want to be paid back into a family account. What matters is
  enforced where money moves from a wallet: a share is never paid by bank
  to it. With a wallet, `not_your_name` holds as before.
- `nameWords` folds tone marks for every name check (withdrawals too):
  "ADEBAYO OLA" and "Adébáyọ̀ Ọlá" now meet.

### A friend who cannot be paid

A share from a wallet is refused, 409 `cannot_pay` ("They can't be paid from
your wallet right now. Pay them another way."), when the friend blocked the
payer, their account is suspended or closed by Taskiem's moderators (or
deleted), or their own money space is held. One answer for all, never which
(`taskiem_you_pays_friend_ok`, a yes or no in the payer's own scope).

### A share sent back

A share marked paid by a wallet payment that the bank then sends back
(`reversed`) is unmarked once (`you_pays.undone_at`), on both copies (a
group's: only the payer's own mark), and a line goes in the chat from the
payer, in their language: "The ₦3,000 I paid from my Taskiem wallet was sent
back by the bank: this share is not paid yet." (`you.pays.share_back`). The
sweep (`SettleYouPays`) does it; Try again does it first, so the card can be
paid again at once. (The sweep's reading of the money spaces due was broken
by a scan of two columns from one: fixed; it only showed once rows were due.)

### Paid before, after a share or an order

`paidAgainTx` again counts payments that paid an order, invoice or share as
earlier payments: another payment of the same amount to the same account
(the friend's wallet's own number, say) is asked about (`pay_again`) as any
other. A payment that pays an order, invoice or share is still never asked
about itself (its target's own rule holds).

### A payment claimed and left with no run

The server stopping between claiming a payment (`sending`) and starting its
run left it, and so its target, `live` for good: every payer was refused
`being_paid`. Business payments have no such sweep; this one is the money
spaces' only. `FreeStuckYouPays` (with the money pushes, every 15 seconds)
looks, ten minutes after the claim (`you_pays.live_at`), at each such
payment once (`claim_checked_at`): one whose run started but was not
recorded (its `trigger_receipts` row) is given its run (it then waits for
its payer's OK, as any); one with no run is cancelled ("It was not sent:
nothing left your wallet. Try again."), which frees its target.
`being_paid` now says "A payment of this from a Taskiem wallet is on its
way, or waiting for the bank to check it. Wait for it to end before you
pay."

### The doors' looks, limited

Preparing a payment of an order or an invoice, and checking it again as it
is confirmed, each look through the order's or chat's door (audited in the
business's chain), take from the same allowance as the order's own pages
(`orderLookAllowed`, 30 then one every 2 seconds): 429 `slow_down`. Checking
again as it is confirmed now runs only once the PIN, passkey or fingerprint
was checked (it used to run before): a confirm that proves nothing never
looks through a door nor cancels the payment.

### The business's wallet that cannot be prepared

Where preparing the payment to the business's (or a friend's) Taskiem
wallet number is refused for the account's sake (the bank names no
account, the bank fails), it is prepared again as if they had no wallet
(the order's or invoice's own account number, the friend's bank account),
where there is one; else the first refusal is answered. A refusal for the
payer's sake (their wallet, its hold, limits, balance) is answered as it is.

### "Pay from my wallet" offered only when it can be paid now

`pay_from_wallet` is now false wherever a payment of the thing from a
Taskiem wallet (anyone's) is on its way or paid and not yet counted
(`taskiem_you_pays_busy` on its target), on every list (Orders on You, the
chat's orders), the pay links, the invoice's transfer, and the cards:

- **Cards in a chat with a business are read live**, not from the copy as
  sent: an order or pay link card from the person's order as Orders on You
  has it (Pay, what is left), an invoice card from the invoice as the
  business has it (`taskiem_you_invoices_payable`: sent to the person,
  payable in naira, something due, not being paid). A paid or closed
  order's card, or a paid invoice's, no longer offers it.
- **Share cards** likewise not while one is on its way.
- **The order's pay links** (`GET /v1/me/orders/{business}/{reference}/pay`,
  `GET /v1/me/chats/{id}/orders/{reference}/pay`) also answer
  `wallet_paying: true` while one is on its way or paid and not counted,
  for the app and the web to say "A payment from a wallet is on its way"
  beside the link (a new field, additive). The public pay page itself says
  nothing yet: the business's page is not the person's.

This is what made "paid twice by the pay link" likely (phase 5 server,
Left): the pay link stays open to anyone holding it, so it can still happen
when someone pays the link meanwhile; the second payment waits in the
business's To match, as before.

### The Taskiem chat on You

- "pay my share to <name>": both the name said and the friend's name are
  folded (`lang.Fold`): "adebayo", "Adébáyọ̀" and "OLA" find "Adébáyọ̀
  Ọlá".
- "pay my share" skips the share cards of chats the person blocked, and, in
  a group, cards naming someone else (a basket paid by one sends one card
  per member, each mentioning and naming its member): the newest card that
  is the person's own.
- "pay order 2" where more than one order ends with 2 asks which ("More than
  one of your orders ends with 2: say its whole number, like "pay order
  MA-7KQ2"."), never picks one; a whole reference still wins.
- Every refusal of paying from the wallet is now in the message catalogue
  (`you.pays.*`, English reviewed; Pidgin, Hausa, Igbo and Yoruba drafts,
  marked unreviewed), said in the person's language in the chat (within
  `wa.pay.not` where the payment was not prepared). The API keeps answering
  English `error` words with the same codes. Igbo and Yoruba
  `you.pays.share_line` now say the wallet as the other strings do ("obere
  akpa", "àpamọ́wọ́").

### Confirming: the bank too

Checking again as it is confirmed compares the bank (its code in the
payments account's list, as preparing it read it) as well as the account
number: the same number at another bank is another account (409 `changed`).

### Money in, wallet to wallet: the payer's account

The paid wallet's line (`moneylog.WalletTransferIn`) now carries the
payer's wallet's own account number as its payer account (sealed, as every
payer's account), beside the payer's name. **Not built:** refunds. A refund
of a wallet to wallet payment would need: the payer's wallet found from that
account (`taskiem_wallet_for_account`), a payment from the paid side's wallet
to it (wallet to wallet, free) linked to the line it refunds, the refund's
own line on both sides, the order's or invoice's count undone (as the
business's refunds do), and the payer told.

### Privacy: what preparing shows (decided)

**Decided by the founder:** as built. Preparing a payment shows whom it
goes to: the payee's name as the bank gives it and the account's last four
digits (`account: ••5566`), as every payment on You. The person paying must
see who they pay before they confirm; this is what tells them a share is
going to the friend they mean, and a business's payment to that business.
A refusal that says there is no way to pay a friend (`no_way`,
`cannot_pay`) says neither whether they have a wallet nor anything of their
account.

### Refusals added

| Code | When |
| --- | --- |
| 409 `bank_account_new` | A share by bank to an account the friend changed less than 24 hours ago |
| 409 `cannot_pay` | A share to a friend who blocked the person, is suspended, closed or deleted, or whose wallet is held |
| 429 `slow_down` | Too many looks at orders or invoices through their doors |
| 409 `already_paid` | Also: a payment of it from a wallet was paid and is not yet counted |
| (chat only) `which_order` | "pay order …" matching the end of more than one order |

`refused` (a door's own refusal, with its status) and 400 `share` are now in
the OpenAPI document too.

### Tests

`api/you_pay5_review_test.go`: `TestYouPayReviewSteps` (an order's deposit
then its rest from the wallet, each counted; an invoice part paid by hand,
its rest from the wallet, the hand's part undone and the more due paid from
the wallet; order and invoice cards in the chat offered, not while a
payment is on its way (lists, both pay links with `wallet_paying`), the
second payment refused `being_paid`; a payment claimed with no run given
back after ten minutes, once, the card offered again; a paid invoice's card
not offered; the business's wallet number the bank does not name paid by
the order's account number instead; the looks limited, 429), 
`TestYouPayReviewShares` (a just-changed bank account refused, then paid a
day later; an account in another name refused `no_way`; a friend who
blocked, one suspended and one whose wallet is held refused in the same
words; a share paid, the same amount to the friend's wallet number then
asked about as paid before, the share sent back: unmarked on both sides,
the line, undone once, Try again paying it), `TestYouPayReviewShareWords`
("pay my share to" a tone-marked name, either way; Yoruba, Hausa and Igbo
words, and a refusal in each language), `TestYouPayReviewBasketShares` (a
group basket paid by one: each member's "pay my share" finds their own
card).

### Left

- The public pay page saying a wallet payment is on its way.
- Refunds of wallet to wallet payments (above).
- A payment left `not_counted` holds its part of the order or invoice until
  the business matches it.

## As built: phase 5 (app) (5 December 2026)

"Pay from my wallet" in the phone app (`mobile/`), on the server's
`pay_from_wallet` and `POST /v1/me/payments` with what is paid. No server
change; the generated client already had `pays`, `pay_from_wallet` and the
`order`/`invoice`/`share` request fields.

### Where the button is

| Where | What it pays | Amount sent |
| --- | --- | --- |
| The person's order page (`YourOrderPage`), from `GET /v1/me/orders/{business}/{reference}` (the row's flag kept by `rowOf`) | Green words "Pay from my wallet" beside the pay link's `Pay ₦…` button and Chat about this | `due_kobo` |
| A business chat's **pay link** card (`DoorCard`, `GET /v1/me/chats/{id}/messages`) | "Pay from my wallet" beside Pay: the order (`business_id` from the chat, the card's reference) | the card's "₦… due" |
| A business chat's **invoice** card, something due | beside Pay: `{invoice: {chat_id, invoice_id}}` | the card's "₦… due" |
| A business chat's **order** card waiting for its payment (`awaiting_payment`) | over its View order foot | none (the order's own ask) |
| An invoice's **transfer** (Pay › by transfer, `CustomerTransfer.pay_from_wallet`) | under the account number while something is due (open, part paid, expired, no number) | `due_kobo` |
| The chat's orders (`GET /v1/me/chats/{id}/orders`, Pay on a row) | where the row says `pay_from_wallet`, Pay asks "Pay from my wallet" or "Pay on the pay page" (a row has no room for two buttons) | `due_kobo` |
| A **share card** sent to the person in a people chat or a group (`PeopleCardView`) | "Pay from my wallet" (the card's filled button) over Copy number and Mark as paid | the card's amount |

Shown only when the server says so; the pay link, the transfer, Copy number
and Mark as paid always stay. The share card's words say the wallet when it
is offered ("Pay from your Taskiem wallet, or by your bank app and mark it
paid."), and no longer that Taskiem moves no money.

**Live updates:** the live connection's copies carry no `pay_from_wallet`, so
a people chat or group keeps what its last read of the messages said, by
message (`WalletKnown`, `chat/pay_from_wallet.dart`); a share card heard
live that no read has said of yet reads the messages again. The business
chat polls its messages, which carry the flag.

**Decided:** the pay-link responses' own `pay_from_wallet` is not used:
every place that opens a pay link already shows the wallet beside it from
its list or detail.

### The flow

`payFromWallet(context, auth, WalletPays…, amountKobo:)` opens
`WalletPayPage` (a page of its own, as every payment): "You are paying ₦…,
Order MK-1042 from Mama's Kitchen, From your Taskiem wallet", prepares the
payment (`youCreatePayment`, `from: card`, the amount the person saw, one
`RequestKey`: Try again is the same request with the same key), then is
the prepared payment's `PaymentSheet` (the Pay sheet's own confirm:
fingerprint, PIN sheet, passkey for `payment:<id>`; Cancel; the receipt;
Try again). Its details say **For** the server's `pays.title` in place of
the label, and the "After paying" ticks are left out (Taskiem tells the
business or marks the share). Wallet to wallet shows "Taskiem wallet ·
arrives at once, no fee", by bank the fee: otherwise the same. Once the
page closes, paid or not, what it paid is read again: the order page, the
chat's messages (the invoice paid, the share card marked paid with the
line the server posts), the chat's orders.

### Refusals

As it is prepared: titled by code (`youPaysTitle`: already_paid "Paid
already", being_paid "Being paid now", closed "No longer open", not_payable
"Not paid from a wallet", other_currency, amount_changed "The amount
changed", no_account/no_way "Not payable from your wallet", own_share,
not_a_share, not_accepted "Accept the chat first", blocked, not_your_share,
not_found, earlier, area_off; the wallet's own and the limits by
`youRefusalTitle`), over the server's words. Final ones (the same request
would be refused again) give Back; the network, a limit, `being_paid`,
Try again with the same key. As it is confirmed (`PayConfirm`): a payment
that `pays` something refused `changed`, `already_paid` or `closed` is
titled the same ("It changed: nothing was sent") and read again (the
server cancelled it).

### Tests

`mobile/test/you_pay_wallet_test.dart` (15): the titles and request bodies;
the order page with and without the flag; the order paid wallet to wallet
with the PIN and read again as paid (only `/v1/me/` asked); refused as
prepared (network, then `being_paid`, Try again on one key, then
`amount_changed` with Back, the pay link kept); refused `changed` as
confirmed; the business chat's invoice paid by bank and its pay link
refused `no_account` (Pay kept); no flag, no button; the invoice's
transfer; the chat's orders' choice; a share card paid with its line in the
chat (not on one I sent); a share refused `no_way` (Copy number and Mark as
paid kept); a group's share by `group_id`, kept over a live update; a share
card heard live read again; large text and what can be pressed. Pictures
(light and dark, looked at): `you-order-wallet`, `you-chat-wallet-cards`,
`you-share-wallet`, `you-pay-wallet-confirm`, `you-pay-wallet-refused`.

**Follow-up (5 December):** the **Orders tab**'s rows show it too: under a
row whose order says `pay_from_wallet` (and Pay, not an earlier order),
"Pay from my wallet" in green words beside the face, under the words (the
row itself opens the order, where Pay is; so a second button needs no
choice sheet here). It pays `due_kobo` as the order page does, then the
list is read again in place (`_refresh`). Pictured `you-orders-wallet`
(light and dark); `you_pay_wallet_test.dart` has it offered on one order of
three, paid with the PIN and read again, none where nothing is offered, and
large text. The payment's confirm says **For** with the server's title
only (no Label line), now "Your share: the cake" for a share; the
payments list and "Confirm it again"'s "What for" read `purpose_note`, now the same
words.

### Left

- `pay_from_wallet` on the live connection (server): the app reads again
  in its place.

## As built: phase 5 (web) (5 December 2026)

The web (`web/`): "Pay from my wallet" on the phase 5 server's routes. No
server change was needed.

### Where the button shows

Only where the answer says `pay_from_wallet: true` (`showWalletPay`), beside
the actions already there, which stay:

- **Orders** (`/you/orders`) rows and **an order's page**
  (`/you/orders/{business}/{reference}`), beside Pay (`OrderPay`); after
  Pay asks for the pay link, the link's own `pay_from_wallet` is followed.
- **A chat with a business** (`/you/chats/{id}`): an order card (from the
  chat's orders, `PayButton`), a pay link card (its order, `{order}` by the
  chat's business), an invoice card (`CustomerInvoiceCard`, the
  `…/transfer` answer's flag, else the card's), beside Pay, the account
  number shown and "Pay on their page"; and the chat's **Your orders** and
  **Pay** sheets, where it opens in place (no sheet over a sheet).
- **A friend's share card** in a people chat and a group (`PeopleCardView`'s
  `wallet`), beside Copy number and Mark as paid; the card's line then says
  "Pay from your Taskiem wallet, or with your bank app and then mark it
  paid." The live connection carries no flag: the last known value is kept
  while the card is the same share, not paid (`keepWalletPay` in
  `threadWithLive` and `groupThreadWithLive`); the lists' reads set it.

### The flow (`pages/WalletPay.tsx`, `lib/walletPay.ts`)

- Pressed: `POST /v1/me/payments` with `{order | invoice | share}`, the
  amount the page shows as `amount_kobo` (when it shows one) and `from:
  card`, with one Idempotency-Key per payment (`wp-…`). Try again (offered
  when nothing is known to have reached Taskiem, a 429 or a 5xx) sends the
  same key; once the server answered, the next press is a new key.
- Then the business's own parts, as every payment on You: `PayCheck` (with
  "From your wallet" and the payment's `pays.title` above it),
  `usePayConfirm` (the PIN or a passkey for `payment:<id>`), Cancel (the
  payment cancelled), `Sent` followed until it ends, with its receipt and
  See the payment. On Done what it paid is read again (the order, the
  chat's messages and orders, the invoice's transfer): paid, and the
  share's line in the chat.
- **Held by You's frame** (`WalletPayHost` in `You.tsx`), not by the
  button: a chat or list read again while the sheet is open (the card now
  paid, so no longer offered) never takes it away. Found by the real-server
  run: the chat's poll unmounted the button and its sheet mid-payment.
- **Refusals**, titled by their code with the server's sentence under it
  (`walletPayTitle`, and `refusalTitle` for the wallet's own and the
  limits): already_paid "Paid already", being_paid "Being paid now", closed
  "This is closed", not_payable "Pay it another way", amount_changed "The
  amount changed", changed "It changed", no_account "Pay on their pay page",
  no_way "Pay from your bank app", own_share, not_a_share, not_accepted,
  blocked, not_your_share, not_found, earlier, area_off, other_currency. On
  amount_changed, changed, already_paid, closed and being_paid, Look again
  reads it again (and a payment refused `changed` as it is confirmed can no
  longer be confirmed). The pay link, transfer and share card's own actions
  stay throughout.
- `usePayConfirm` now returns its error, and on You titles a refusal by
  its code (`PayRefusal`); a business's session shows it as before.
- `Payment.pays` and `pay_from_wallet` on the person's orders, chat orders,
  cards, share cards and an invoice's transfer are typed by hand (the web's
  types are not generated).

### Tests

`src/lib/walletPay.test.ts` (offered only on true; the request bodies; the
key kept for Try again and new after an answer, through the transport; the
refusal titles; the last known offer kept live); `plainwords.test.ts` has
`WalletPay.tsx` and `walletPay.ts`. `e2e/accessibility.spec.ts` "paying
from the wallet" at 360, 390 and 1280 px in both themes with the server
stood in for: Orders offering it on one order of two, Try again on the same
key, the check, the PIN, paid and read again; an order's page refused
amount_changed with its pay link kept; a business chat's pay link, order and
invoice cards, an invoice refused `changed` as it was confirmed; a friend's
share card paid, marked, with the line. `e2e/you-money.spec.ts` against the
real server and the stand-in iswallet: Tolu pays Kemi's share card from his
wallet into hers with his PIN, on one key; the card is marked on both sides,
the line is in the chat and her wallet holds it.

### Left

- Paying an order from the wallet is not in the real-server run: a business
  with a published shop, an accepted order and a Taskiem wallet of its own
  takes more of the harness than this run builds; the server's Go tests and
  the stood-in run cover it.
- Done in the follow-up (5 December): the shop sheet is given the chat's
  business id (`ShopSheet businessId`, `orderWalletPays`), so its Pay after
  an order is placed (paid at order) offers "Pay from my wallet" beside
  "Open the pay page" once the pay link says `pay_from_wallet` (the placed
  order's own answer cannot: the business has not taken it yet). No server
  change for it. Its "Order sent" step is padded as the sheet's other
  bodies. "What for" (`purposeWords`) says what a payment from the wallet
  pays (`pays.title`: "Your share: the cake", "Order MA-7KQ2 from Mama's
  Kitchen"), never "Other: …", on its check, its page and its line in the
  payments list; the server's `purpose_note` says the same for the
  receipt. Tests: `walletPay.test.ts`, `payments.test.ts`, and the
  accessibility run's shop sheet and share check.

## Phase 3–5 review fixes (app and web) (5 December 2026)

The review of PR 261's app and web, fixed on the same routes (the server's
part is "Phase 5 review fixes (server)" above). Each with its test.

### Withdraw

- **One key per withdrawal, whatever happens.** App: the key is kept by
  Withdraw (`openYouWithdraw`, a `RequestKey` with the prefix `wd`, keyed
  by the amount and the account), not by Confirm, so going back from
  Confirm and pressing Withdraw again sends the same key; a new one for
  another amount, or once one was made. Confirm cannot be left while it is
  asked (`PopScope(canPop: !busy)`). A network failure (or a 5xx) is "Not
  known yet: it may have reached Taskiem", never "Not sent": it is asked
  again every three seconds with its key and no proof (one made is
  answered as it stands and followed; asked for a proof, it did not reach
  Taskiem), and "Ask again" does the same now. Web: one key per amount in
  this tab's `sessionStorage` (`withdrawKey`, read and written in
  try/catch, with the page's own copy when storage is blocked), dropped
  once Taskiem answered for it (`withdrawKeyDone`), so leaving
  `/you/wallet/withdraw` mid-request and coming back is the same
  withdrawal.
- **The fingerprint falls to the PIN.** App: closed, locked or unavailable
  on the phone (or gone), the PIN sheet opens with the passkey offered and
  why under the pad (`PinAsk.note`, three lines when it needs them), as a
  payment's confirm does.
- **Over the PIN's limit** (`pin_limit_kobo` in `step_up`): straight to the
  passkey; with no passkey, "Over what your PIN can send" first, with what
  it can still confirm today.
- **24 hours after a bank account change** (`withdraw_from`): app, a note
  "Your bank account changed: withdrawals reach it from today, 15:30" and
  Continue off until then (a timer draws it again); web, Withdraw turns on
  when it passes (a timer, not the next render). App: Change that leaves an
  account the bank has not named (or none) shows "Add your bank account
  first", not the old one.

### The wallet

- App: the Wallet tab is read again each time it is shown, and when a push
  or link opens it while it is shown (`YouHome._showTab`); a payment made
  elsewhere shows once the tab is shown.
- On hold or closed (app and web): no movements, See all or Statement (the
  server refuses them: 423, 409) and no second message under the callout;
  the web's closed notice no longer says its movements stay.
- App: without its account number (to finish) Send, Withdraw and Bills are
  off, as the web's; the button says **Finish**, as the server's words do.
- App: the You transport's `offline` is the person's own transport's, so
  screens on `auth.you` say when the phone is offline.
- Refusal titles (app `youRefusalTitle`, web `refusalTitle`/`walletPayTitle`)
  for every code of the person's money and of paying from the wallet,
  `bank_account_new` included; `no_bank_account` is "Add your bank account
  first".

### Pay from my wallet

- **Cards from what is due now.** App: a business chat's pay link and order
  cards are decided and paid from the chat's orders (`pay_from_wallet`,
  `due_kobo`), an invoice card from its transfer, read as the button is
  pressed and after paying; a part-paid invoice pays what is left, and a
  card paid meanwhile says so and loses the button (the server's flag, now
  live, decides it first).
- **amount_changed** (app and web): what is due now is read (the order's
  page, the invoice's transfer; or the refusal's `due_kobo` if it ever
  carries one) and offered as "Pay ₦X": prepared again at it, another
  request with a new key, only once the person presses it.
- **One press, one page** (app): a second press while a payment page is
  open or opening opens nothing (`walletPayOpen`, cleared as the page
  goes); a payment prepared after the person went back is cancelled (the
  payment's page already cancels one left unpaid).
- **A sheet is not closed mid-confirm** (web): while a confirm is on its
  way, the sheet it is in (its own, or the Orders, Pay or shop sheet it sits
  in) ignores ✕, Esc, the veil, a pull and Back (`useSheetHold` in
  `kit.tsx`), so the answer is shown.
- Web: `api.ts`'s automatic key on You is kept after a 429 or 5xx, as
  `walletPay.ts` does; a new one after any other answer.

### Tests

App: `you_money_test.dart` (the number to finish with actions off and
Finish; on hold and closed without movements or statement; the tab read
again; back mid-withdraw and the network failing, one key; another amount a
new key; the fingerprint closed and locked, the PIN instead; over the PIN,
the passkey or said; the 24 hours' wait; Change to an unchecked account;
every title), `you_pay_wallet_test.dart` (a part-paid invoice paying what is
left; cards paid meanwhile; amount_changed with "Pay ₦5,000" on a new key;
a double tap; going back while it is got ready). Web: `youMoney.test.ts`
(the key kept after 429/5xx; the withdrawal's key per amount, across
storage blocked; every title), `walletPay.test.ts` (what is due now, the
new amount); `e2e/accessibility.spec.ts` (on hold and closed; leaving
mid-withdraw and coming back on one key; amount_changed paid at the new
amount on a new key; the sheet closed mid-confirm staying with its answer),
at 360, 390 and 1280 px in both themes. Pictures looked at in light and
dark; no golden changed.

### Left

- The app's business chat reads the orders and the invoice's transfer as
  the button is pressed, not ahead of showing it: before a press, the card
  follows the server's (live) `pay_from_wallet`.

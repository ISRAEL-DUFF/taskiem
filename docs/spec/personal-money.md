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
| taskiem-for-everyone.md §15 (:335) | "Paying is only ever through Taskiem's pay links" (paying a business) | Unchanged for paying a business until §10's decision; the transfer warning stays |
| people-chatting.md decision 8 (:250) | Share cards: "Taskiem moves no money: friends pay you with their own bank app" | Unchanged until §10's decision |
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
| Wallet | `GET /v1/me/wallet` (none yet: what opening asks; or balance, account number, bank, name, tier and its limits); `POST /v1/me/wallet` `{email, bvn}`; `GET /v1/me/wallet/banks`; `POST /v1/me/wallet/withdraw` `{amount_kobo, saved_id?}` |
| Transactions | `GET /v1/me/transactions` (as `/v1/money/entries?movements=true`, its filters and totals), `GET /v1/me/transactions/{id}`, `GET /v1/me/statement?format=pdf\|csv&from&to` |
| Send | `GET/POST /v1/me/payments`, `GET /v1/me/payments/{id}`, `…/confirm`, `…/fingerprint`, `…/fingerprint/confirm`, `…/cancel`, `…/again`, `…/choices`, `…/change`, `…/receipt`, `…/receipt/pdf`, `…/share`; `GET /v1/me/payments/banks`, `POST /v1/me/payments/name-check`, `POST /v1/me/payments/read`, `GET /v1/me/payments/balance` |
| Bills | `GET /v1/me/bills/billers`, `…/billers/{id}/products`, `POST /v1/me/bills/validate`, `POST /v1/me/bills/purchases` |
| Taskiem chat | `GET/POST /v1/me/taskiem-chat`, its replies, menus, actions, and its live stream |
| Smartos | `POST /v1/me/saved/group`, `/v1/me/saved/{id}/parts…`, ungroup, label, main (the business's Smarto handlers, for Mine) |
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
  after the bank's name check; a first payment to an account is said on the
  card, as today; the transfer warning stays where a chat asks for money.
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

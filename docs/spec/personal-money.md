# Money on a personal account: a wallet, paying, bills and Smartos on You

Status: **plan, settled** (4 December 2026). The founder: "Everything we have
implemented also applies to personal accounts, not just businesses." A
person's wallet is opened with their email and BVN, as a business's is.

Builds on: [Taskiem for everyone](taskiem-for-everyone.md) (personal accounts,
You, §18's workflows workspace), [paying people from the chat](chat-pay-people.md),
[Smartos](saved-smart-objects.md), [bills](bills-airtime.md), [iswallet's
account numbers](iswallet-account-numbers.md) (`create_wallet`).

## 1. Summary

A person with no business can do on **You** what an owner does in a business:

- open **a Taskiem wallet of their own** (email and BVN), see its balance,
  add money to it (its own account number), and see what came in and went out;
- **pay people** from it: the Pay sheet, and "send 20k to @adeyemi for baby
  snacks" in **their Taskiem chat**, with the card, Change, PIN, fingerprint or
  passkey, the diary line, Try again;
- **buy airtime, data, electricity and TV** from it, in words or from the Pay
  sheet, with the token kept;
- keep **Smartos**: group their saved things under one name, labels, the main
  one, and every request taking the part it needs.

Everything is the person's own: their own saved things (Mine), their own money,
their own chat. Nothing here is seen by a business they work in, and nothing of
a business is reachable from here.

## 2. Where we are

| What | In a business | On a personal account today |
| --- | --- | --- |
| Saved things, Mine | Yes | Yes (`/v1/me/saved`) |
| Smartos (group, add, main, label, ungroup) | Yes | Refused: the group routes are not personal routes |
| A wallet | `receive_money`, owner `tenant:<id>` | None |
| Paying people, the Pay sheet | Yes | None |
| Bills | Yes | None |
| The Taskiem chat | Yes, with every command | None (§7 of Taskiem for everyone planned a help conversation) |

## 3. The decision: a person's money space

Payments, purchases, managed workflows, the wallet's connection, limits and the
Taskiem chat all live in a tenant today: the managed workflows run in one, the
connection's credentials and webhooks are routed to one, the money log is kept
per one. Rather than give each of them a second, person-scoped owner, **a
person who opens a wallet is given a money space**: a tenant of a new kind,
`personal`, made for them alone, with them as its only owner and every area off.

- It is **never a business**: not in the switcher or `/v1/me/businesses`, not
  in Explore, Discover or the links search (`taskiem_link_findable` already
  needs `kind = 'business'`), not billed, no plan or trial, no members ever
  (invitations refused), not counted where businesses are counted, never
  started by Start something.
- A **personal session reaches it without switching**: on You, the money routes
  (§5) run in the person's money space as its owner. The person never sees a
  second account; the app and the web keep one You.
- It is made **when the wallet is opened** (or when a money route needs it
  first: the Taskiem chat and Smartos need no wallet) and kept for good; a
  deleted personal account deletes it with its money log kept as the law asks
  (the business rule for a deleted tenant).
- **Saved things stay the person's own** (person scope), as Mine: payments and
  purchases in the money space take the person's own saved things and Smartos,
  recorded `personal`, exactly as an owner paying from Mine today.

The other way, a person-scoped copy of each table, would touch every money
table, the workflow engine and webhook routing for no gain to the person.

## 4. The wallet

- **Open**: `POST /v1/me/wallet` `{email, bvn}`: makes the money space if
  needed, then iswallet's `create_wallet` with `owner_type: client_end_user`,
  `owner_ref: person:<user id>`, the person's names (from their account), the
  email and BVN (sent to iswallet once, kept nowhere in Taskiem, as for a
  business), and issues its permanent account number. The same Taskiem
  platform connection as a business's (`receive_money`, its mode).
- **What iswallet sends** (deposits, payouts, bills) is routed to the money
  space as to a business (`taskiem_platform_route_event` by wallet).
- **Tier**: a new wallet is iswallet's TIER_1 (₦50,000 per payment and per
  day): said on the wallet page, and iswallet's `LIMIT_EXCEEDED` said in plain
  words.
- `GET /v1/me/wallet`: none yet (what opening asks), or the balance, account
  number, bank and name; the money in and out as a business's Wallet page.

## 5. Routes on You

A personal session may call, run in its money space:

| Area | Routes |
| --- | --- |
| Wallet | `GET/POST /v1/me/wallet`, the business wallet's own read routes (balance, transactions) |
| Paying | `/v1/payments…` (prepare, confirm, cancel, again, choices, change, receipt), `/v1/pay/banks`, account checks |
| Bills | `/v1/bills/…` |
| The Taskiem chat | `/v1/taskiem-chat…` (messages, replies, menus) and its live stream |
| Smartos | `/v1/me/saved/group`, `…/parts…`, `…/ungroup`, label and main (the business's Smarto routes, for Mine) |
| PIN and passkey for paying | as an owner's |

Anything else a business route does stays refused on You (`personal_only`).

## 6. Rules

- **Who**: only the person. A money space has one member, its owner, for good.
- **Confirming**: PIN, fingerprint or passkey, as an owner. No owner's OK (there
  is no one else); per-payment and daily limits are the wallet's tier's, and the
  person may set lower ones of their own (the owner's own limit setting).
- **The Taskiem chat on You** has paying, bills, Smartos, saved-thing questions,
  shares and reminders; business commands (sales, stock, invoices, staff,
  orders of a business) answer that they are for a business, with **Start
  something**. It is the help conversation of Taskiem for everyone §7 too.
- **Diary and receipts** as a business's: the person's Taskiem chat is where a
  payment made on You is recorded.
- **Security**: as payments today (sealed numbers, masked, passkey to reveal).
  A personal session's money routes are refused to a session whose second proof
  is missing, as a member's money routes are.

## 7. Clients

- **App**: You gets **Wallet** (open it, balance, Add money, money in and out),
  **Pay** (the Pay sheet: people and bills), and **Taskiem** (the chat) with the
  same cards as in a business; Saved on You groups and shows Smartos.
- **Web**: the same on the person's side (`/me`).

## 8. Tests

Server: a personal account opens a wallet against the stand-in iswallet (email
and BVN required, `client_end_user`, `person:` reference), the money space is
hidden everywhere a business is listed, a payment and each kind of bill from
words and from the sheet, Change between a Smarto's parts, a deposit and a
bill's event routed to it, business routes still refused. Web end to end and
the app against the server: open, add money, pay, buy airtime, a Smarto.

## 9. Phases

1. Server: the money space, the wallet, the routes on You, the Taskiem chat on
   You, Smartos on You, tests.
2. Web and app: You's Wallet, Pay and Taskiem, Saved's Smartos.
3. The request to iswallet: a person's wallet (`client_end_user`) added.

# Pay together: one bill, shared by a group

Date: 1 January 2027 · Status: **plan; the founder settled Q1, Q2, Q3 and Q5 on 2 January 2027, iswallet's answers awaited** (§3). **Phases 1 and 2 are built, behind a switch and with test wallets only** (§15, §16) · Drawings: [`pay-together/`](pay-together/)

Builds on: [people chatting](people-chatting.md) and [groups and ordering together](people-chatting-5b.md), [money on You](personal-money.md), [bills](bills-airtime.md), [receiving money with Taskiem](iswallet-account-numbers.md) (decision [0052](../decisions/0052-taskiem-as-a-collection-rail.md)), [the app's look](mobile-app-look.md).

## 1. What it is

People who live in one building pay for things together: light, water, the pump, the security man. Today one person collects. They knock on doors, nobody is sure who has paid, and nobody sees where the money went.

**Pay together** is a card in the group chat. Someone says what it is for and how much. Each flat sees its share and pays it from a Taskiem wallet. Everyone sees who has paid. When all have paid, the light is bought and the token drops in the group, or the money goes to the plumber once two people agree. Next month the card comes back by itself.

It is the sister of **Order together**, and looks like it. The difference is who is paid, and that the money has to wait somewhere until it is complete.

It is for any group with a shared bill: tenants, an estate street, a family, old students, an office, aso-ebi. The building is the story we tell first.

**Not in this plan:** a purse that keeps money from month to month (§14), lending, savings, Ajo, rent.

## 2. The drawings

One building, Unity House, eight flats, from asking to next month. Light is ₦42,000: ₦5,250 for each of 8 flats, ₦6,000 when Flat 6 is left out.

![The first time in a group: a building or people, how many flats, the group's wallet, each member picks their flat](pay-together/pay-together-0-first.webp)

The first question was changed the same day to "Who pays a share?" (§10): this drawing shows the older words.
![Ask the building: the menu, the sheet, who pays, the card](pay-together/pay-together-1-ask.webp)
![Everyone pays: confirm, who has paid, a private reminder, the token](pay-together/pay-together-2-pay.webp)
![After: a repair, not complete, next month, the record](pay-together/pay-together-3-after.webp)

Numbered S1 to S12 below, left to right, top to bottom.

The screens of phase 5 (B1 to B8) are in [its plan](pay-together-bank-transfer.md).

## 3. To settle before building

### 3.1 The founder's

**Q1, Q2, Q3 and Q5 are settled, as drawn** (the founder, 2 January 2027). Q4 and Q6 are still proposals: building goes by them unless they are changed.

| # | Question | Answer |
| --- | --- | --- |
| Q1 | Does everyone in the group see **the names** of those who have not paid? | **Yes.** Seeing it ends the argument. Reminders stay private, and no message in the group ever names who is late |
| Q2 | Does a share belong to a **flat** or a **person**? | **A flat** (called a *unit* in the code). Two people in Flat 3 owe one share, and either can pay it. A group that is not a building uses one unit per person and never sees the word |
| Q3 | Who says the **second yes** when money goes to a person? | **Any other member whose unit has paid.** The group can name its people later (§14) |
| Q4 | Who may **ask** the group? | *Proposed:* **any member**, unless an admin sets "Only admins may ask" |
| Q5 | What if it is **not complete** by the day? | The one who asked chooses (S10). **If they choose nothing within 7 days, the money goes back by itself** |
| Q6 | Does Taskiem charge for it? | *Proposed:* **no**, at first. The electricity provider's own fee comes out of the total, and is shown |

### 3.2 iswallet's

Asked in [our letter](../integrations/iswallet-questions-2027-01-02-pay-together.md); answered in [a draft of 2 January](../integrations/iswallet-answers-2027-01-02-pay-together.md), not final yet. **No real money is collected until Compliance has answered W1 and W2.** Building and testing can go on.

| # | Question | Answer |
| --- | --- | --- |
| W1 | May a **group** have its own wallet, and of which `owner_type`? | **Open, for Compliance.** The software allows it. Their own rule is that other people's money goes in `client_end_user_business`, kept apart at the bank partner |
| W2 | **Whose money** is it while it waits, and how long may it wait? | **Open, for Compliance.** The software sets no longest time and no largest balance |
| W3 | When the person whose details are on it **leaves**? | An email and BVN can be replaced, by iswallet's staff. What a bank partner already opened may keep the first person's |
| W4 | What **tier** does it start on? | `TIER_1`. How it is raised: **open, for Compliance**. We set no `initial_tier` and ask for no higher tier on a group's wallet until they say |
| W5 | The electricity **fee** | None today: the wallet pays exactly the bill. There is no `fee_kobo` on the plan; they will not charge before there is |
| W6 | Is electricity **ready** for real customers? | **Open, for their Operations** |
| W7 | Does a payment carry the **token**? | **No.** The field is there and empty for every real purchase. No units either, and they cannot say whether the electricity company sends an SMS |

**Email and BVN: settled.** Any wallet opens with only `owner_type`, `owner_ref` and `currency`. What it can do then depends on its type:

| With no details on it | `client_end_user`, `client_end_business` | `client_end_user_business` |
| --- | --- | --- |
| Receive, and send back to wallets | Yes | Yes |
| Pay a bill or a payout | Yes | **Needs `business_name` and an email** |
| An account number (phase 5) | Needs an email (and a BVN for a business) | Needs an email and a BVN |

**We build for `client_end_user_business`**, their rule for other people's money, with the type in one setting. So starting a group's first bill needs a name the group confirms ([as payers see it](pay-together-bank-transfer.md)) and the asker's email, and **nobody's BVN**. A BVN is asked for only for bank transfer, and perhaps for a higher tier.

**What the answers change in the build:**

- **`owner_ref` is `taskiem:group:<group id>`.** It must be unique among all of iswallet's clients.
- **The name and email go in when the wallet is made.** Adding them later is done by iswallet's staff, by hand; there is no call for us yet. Ask for one.
- **A bill or a payout may answer `SUBACCOUNT_SYNCING`** just after a share lands. It is tried again shortly, never shown as failed.
- **A refused bill comes as HTTP 400 `INTERNAL_ERROR`**, with the real code only in its message, until they fix it. Read the limits, `KYC_REQUIRED` and `SUBACCOUNT_SYNCING` from the message as a stopgap, in one place.
- **iswallet does not refuse a transfer into a frozen or closed wallet.** Taskiem checks the payer's wallet before it gives money back.
- **A purchase `pending` over an hour** is neither failed nor paid. Staff are alarmed and ask iswallet.

**The limit that bites.** A new wallet is `TIER_1`: **₦50,000 in one payment, and in a day**. Payouts use up the day, and we plan as if bills do. So each ₦6,000 comes in freely, but a ₦60,000 light bill **could not be bought** from a new group wallet. The next tier is ₦500,000 and ₦1,000,000 for a business's type, ₦200,000 and ₦300,000 for a person's. Compliance has yet to confirm these figures.

A transfer does not use up the day, but it **is checked against it**. That bites twice: a group that has just paid out ₦50,000 may be unable to give another bill's money back until tomorrow, and a person who has sent ₦48,000 from their own wallet today may be unable to pay a ₦6,000 share from it. Both are said plainly, and the first is queued.

Two rules follow:

- **The limit is checked as it is asked**, before anyone pays: "This group can pay up to ₦50,000 at once for now." Nobody's money is collected for a bill that cannot be paid.
- Two bills completing on one day can pass the day's limit. The second waits for tomorrow, says so on its card, and goes by itself.

**Prepaid light waits for the token.** A building that pays ₦42,000 and gets no token is worse off than before Taskiem. So the first bills are the ones that need none: **repairs, water, security, and postpaid light**. Prepaid is offered when a real purchase has shown its token in Taskiem. §11 is in that order.

### 3.3 If W1 is refused

**Agree now, pay together at the end.** Each person confirms their share with their PIN, and their money stays in their own wallet. When all have agreed, every share is taken at once and the bill is paid within the minute. Nothing waits anywhere.

It is second best: someone's wallet may be empty by then, and "paid" means only "promised". It still needs one wallet for the last minute: iswallet suggests Taskiem's own operating account, which they have yet to test, and whether that is allowed is for Compliance too. It is not all-or-nothing: if the fifth share fails, the first four go back. The card, the units, the page and the reminders are the same, so phase 2's work is not lost.

## 4. What is already there, and what is new

| Needed | There today | To do |
| --- | --- | --- |
| A card in a group that follows its thing live | Baskets: `api/people_baskets*.go`, `mobile/lib/chat/basket.dart`, the live event `basket` | The same pattern for `together` |
| Paying from a wallet, with PIN, limits and a receipt | `you_pays` (`api/you_pays.go`): order, invoice, share, app | A fifth kind, `together` |
| "Your share" in a group | The `split` card | Stays as it is. One payment marks the **whole** card paid, so it cannot collect from eight |
| Buying electricity, the meter checked, the token kept | `prepareBill`, the managed `buy-bill` workflow (`api/bills_buy.go`) | Started by the group's completion, not by a person's PIN |
| Paying a bank account, the name checked | Payments, `pay_bank`, `resolve_account` | Two yeses before it goes |
| A place for the group's money | Money spaces: a tenant of kind `personal` for one person | A tenant of kind `group` |
| Giving money back | Wallet to wallet `transfer`, free and final | One for each share, asked for once |
| Flats | Nothing | Units (§6) |
| Every month | Nothing for groups | Series (§6) |
| Water | No water biller | A person or business paid by bank |

## 5. How it works

### 5.1 Where the money is

Each group that pays together gets **a money space of its own**: a tenant of kind `group`, as a person's is `personal` ([money on You §4](personal-money.md)). It has one wallet, `owner_ref` `taskiem:group:<group id>`. Nobody is a member of it, it is in no switcher, and no one can send from it by hand. Money leaves it only in two ways, each written by the server:

1. to the meter or account the card names;
2. back to the person who paid.

There is no withdraw.

It is opened the first time the group asks for anything. The one asking confirms the name banks will see and gives their email, sent to iswallet and kept nowhere else. **Nobody's BVN is asked for** (§3.2). They are told in plain words that they open it for the group, and that it is not their money.

Several bills can collect at once in one wallet. Each has **its own ledger** (`together_moves`), and nothing may spend what belongs to another. The rule, checked on every move and daily with the other records ([0087](../decisions/0087-records-checked-every-day.md)):

> what came in for a bill − what it paid out − what it gave back ≥ 0, and all bills' sums together = the wallet's balance.

### 5.2 The states

```mermaid
stateDiagram-v2
  [*] --> collecting: asked
  collecting --> complete: the last share lands
  collecting --> short: the day passes
  collecting --> returning: cancelled
  short --> collecting: more days, or the gap shared
  short --> complete: pay with what came in
  short --> returning: give it back, or 7 days of silence
  complete --> waiting_yes: to a person
  complete --> sending: to a meter
  waiting_yes --> sending: the second yes
  waiting_yes --> returning: no, or 7 days of silence
  sending --> done: bought or paid
  sending --> stuck: refused
  stuck --> sending: try again
  stuck --> returning: give it back
  returning --> returned: every share is back
  done --> [*]
  returned --> [*]
```

A move between states is one statement on the locked row. The last share landing and `complete` are the same transaction, so two last payments at once complete it once.

### 5.3 Asking (S1 to S4)

- **From the group's menu**, under Order together. Not from words: Taskiem does not read a group's chat.
- **What for:** Light, Water, Repair, Security, Something else. Light asks for the company and meter and checks it, as Bills does. All the others ask for a name and a bank account, checked with the bank, or someone in the group with a wallet. A photo of the bill or quote can be added.
- **How much:** the whole amount, in whole naira. For light it includes the provider's fee, so what the group agrees to is all it pays.
- **Who pays:** every unit ticked, each with its amount. Untick one and the rest share it. "Different amounts" lets each be typed, and they must add up to the whole. Equal shares are in whole naira; what is left over goes ₦1 each to the first units, so the sum is always exact.
- **Pay by:** a day, a week from now at first.
- **Every month:** off at first.
- **Asked once.** After the first share is paid, the amount, the payee and the meter **cannot change**. Cancel gives everything back, and a new card is asked.

### 5.4 Paying (S5, S6)

- `POST /v1/me/payments` with `pays: {together: {id, unit_id}}`. Then all of a payment on You's own rules hold: PIN, fingerprint or passkey, the person's limits, the proved device, holds, Try again, the receipt.
- **Target** `together:<id>:<unit>`: one payment on its way or paid for a unit, whoever pays. Two flatmates at once: the second is told it is being paid.
- **Checked again as it is confirmed:** still collecting, the same amount, the unit not paid. Otherwise it is cancelled with why, and nothing is sent.
- **Any member can pay for any unit** ("Paid by Ngozi Eze").
- **Landed too late** (cancelled, or paid another way meanwhile): it goes back by itself, and the person is told.
- Each payment is a small line in the group: "Musa Bello paid for Flat 1". No push for these but to the one who asked.
- **No wallet:** S5 offers to open one, or to [pay by bank transfer](pay-together-bank-transfer.md) (phase 5).

### 5.5 Reminding (S7)

- **By itself:** the day before, and on the morning of the day. **By hand:** Remind, by the one who asked or an admin, at most once a day.
- It goes to the people of a unit that has not paid, **in their own Taskiem chat** and as a push. Never in the group.
- "I can't pay yet" tells only the one who asked, and stops that unit's reminders for this bill.

### 5.6 Complete: to a meter (S8)

It is bought at once, with no second yes, because the money can only become light on the meter everyone saw. The amount bought is the whole less the fee. The token is on the card, with Copy, for the members (once iswallet returns it, W7); it is sealed in the database as in Bills.

Shown while it goes: "Buying the light". iswallet settles a waiting purchase within 30 minutes. Refused, and the money returned to the group's wallet: the state is `stuck`, with Try again and Give the money back.

### 5.7 Complete: to a person (S9)

- The one who asked says "Agree and send" with their PIN, and so does one other member whose unit has paid. **Two different people, and two different units.**
- The card shows the **bank's** name for the account, not a typed one. When it is the asker's own name or wallet, it says "This goes to Musa Bello, who asked", and the asker's yes does not count: two others must agree.
- A No is shown with its name. It stays open for others until Q5's 7 days.
- Above the wallet's limit, see §3.2.

### 5.8 Not complete (S10)

| Choice | What happens |
| --- | --- |
| 2 more days | Collecting again, and the units that have not paid are told. At most three times |
| Buy less light now | Light only: the amount becomes what has come in. Who has not paid stays shown |
| Share the gap | Each unit that paid is asked for its part. **Each must pay it themselves**; nothing is taken from a yes given earlier |
| Give it back | Each payment returns to the wallet **it came from**, in full |

The group sees what was chosen, and by whom.

### 5.9 Every month (S11), and the record (S12)

- On its day each month a new card is made from the last one: the same payee, amount and units. A unit left out last month **is asked about again** ("Flat 6 was left out last month"), not silently left out. The asker can change it until the first share is paid.
- It asks; it never takes. Nobody is charged without confirming. (Paying by itself can come with repeated payments, [PR 345](https://github.com/ISRAEL-DUFF/taskiem/pull/345).)
- It stops when the one who set it leaves, and an admin is asked to take it over.
- **Paid together**, from the group's info page: every bill by month, its total, the reader's own part, the receipt, and a PDF. It is what a landlord or a new caretaker asks for.
- Members see bills asked **since they joined**, as with messages.

## 6. Data

Migrations `02660` and `02670`. Row-level security as baskets have it (`taskiem_basket_reach`): the group's members now, and whoever paid a share of it after leaving.

| Table | Holds |
| --- | --- |
| `group_units` | `id, group_id, label, position, removed_at`. Made the first time a group says "We are a building"; otherwise one is made for each member |
| `group_unit_people` | `unit_id, person_id`. A person may be in several (someone who rents two flats) |
| `group_money_spaces` | `group_id` (key), `tenant_id` (unique), `opened_by, created_at`. Beside `receive_money`, which holds the wallet |
| `togethers` | `id, group_id, tenant_id, asker_id, message_id, what, title, total_kobo, fee_kobo, split, payee_kind (bill, bank, wallet), payee_sealed, payee_name, due_on, state, state_since, series_id, payment_id, photo_id` |
| `together_shares` | `id, together_id, unit_id, amount_kobo, state (asked, paid, returning, returned, left_out), payment_id, paid_by, paid_at`. Unique on `(together_id, unit_id, round)`; `round` 2 is a shared gap |
| `together_moves` | The ledger: `together_id, direction (in, out, back), amount_kobo, payment_id, share_id, at`. Insert only |
| `together_yeses` | `together_id, person_id, unit_id, yes, at`. One per person |
| `together_series` | `id, group_id, day_of_month, asker_id, template, stopped_at, next_on` |

Changed: `tenants.kind` also `group` (**read every `kind <> 'personal'`**: consoles, counts, the switcher, Discover, closing and locking accounts must leave `group` out too, or they will show groups as businesses); `you_pays.kind` also `together`, with outcome `kept`; `group_messages.card_type` also `together`; push kind `together`.

## 7. Server

New file family `api/together*.go`. The OpenAPI document first, then the generated clients.

| Route (all under `/v1/me/groups/{id}`) | Does |
| --- | --- |
| `GET`/`PUT /units` | The group's units and who is in each. An admin changes them; a member may put themselves in one |
| `GET`/`POST /money` | Whether the group's wallet is open and its limits; open it |
| `POST /togethers` | Ask. `Idempotency-Key`. Checks the meter or account again, and the limit |
| `GET /togethers?cursor=` | The record (S12), newest first; `GET /togethers.pdf` |
| `GET /togethers/{t}` | One, as the reader sees it, with what they can do (`can: [pay, remind, yes, choose, cancel]`) |
| `POST /togethers/{t}/remind` · `/cant` | S7 |
| `POST /togethers/{t}/yes` `{yes, pin \| passkey \| fingerprint}` | S9 |
| `POST /togethers/{t}/choose` `{more_days \| less \| share_gap \| give_back}` | S10 |
| `POST /togethers/{t}/cancel` · `/again` | Before anything is sent; after `stuck` |
| `PUT`/`DELETE /togethers/series/{s}` | S11 |

- **The live connection** gets `together {together: Together}`, as `basket`.
- **A sweep** beside `SettleYouPays` moves what is due: days passed, sends, returns, reminders, the month's cards. Each row is claimed, tried later and later, and alarmed when stuck for an hour.
- **The Taskiem chat on You:** "pay my light share", "who has not paid for light in Unity House", read with the word lists (English, Pidgin, Hausa, Igbo, Yoruba).

### 7.1 Paid once, returned once

These are the parts that lose real money if wrong. They are built and tested first.

- Every send has a key made from what it is: `together-buy:<id>:<attempt>`, `together-back:<share>`. `attempt` goes up **only** after a clear refusal.
- **A lost answer is never sent again.** It is looked up (`find_request`, `get_bill_payment`, `get_payout`) until iswallet says what became of it, as payments do today.
- A return checks the ledger with the bill locked. What was spent cannot be returned.
- **The payer's wallet is checked before a return**: iswallet would accept money into a frozen or closed one. A return that cannot land stays in the ledger as owed, the person is told, and support sees it. It is never given to the group or to Taskiem.
- A hold on payments ([0085](../decisions/0085-payments-out-on-hold.md)) stops sends and returns alike, and the card says it is waiting.

## 8. Safety

| What could go wrong | What stops it |
| --- | --- |
| A stranger makes a group and asks for money | The transfer warning shows when the asker is not in the payer's contacts, as for share cards. A group younger than a day, or one joined by link, says so on S5 |
| The asker names their own account as the plumber's | §5.7: the bank's name is shown, and two **others** must agree |
| The meter is the asker's own flat's | The name and address on the meter are on the card before anyone pays |
| The payee is changed after people paid | It cannot be (§5.3) |
| A removed member still sees money matters | They see only bills they paid into, and nothing newer |
| The group is closed by Taskiem's moderators | Collecting stops. What came in goes back |
| The group is deleted, or its last member leaves | What came in goes back by itself (§15). Phase 2 may warn first: "₦30,000 is still here" |
| The person whose BVN is on it, if anyone's is, deletes their account | Refused until the wallet is moved (W3) or empty |
| The wrong light is bought | It cannot be undone. S2 and S5 show the meter's name, and the plan says so to support |

Kept from others: phone numbers, balances, and why someone cannot pay. Audited: opening the wallet, asking, each yes, each choice, each send and return.

## 9. Who is told what

| When | Who | How |
| --- | --- | --- |
| Asked, or the month's card | Everyone whose unit pays | Push, and the card |
| The day before, the day | Units not paid | Their Taskiem chat, and push |
| A share paid | The asker | Push ("5 of 7 flats have paid") |
| Complete, bought or sent | Everyone | Push, the card, the token |
| A yes is needed | Members who can give it | Push, and the card, which asks them there |
| Not complete | The asker, then an admin after 2 days | Push |
| Money back | Each payer | Push, and their Transactions |

Pushes never carry the token or a meter's number.

## 10. The app and the web

Build with the `mobile-screen` skill, from the kit, in light and dark, with pictures kept in `mobile/test/looks/`. The phone and the web together, as stage 5b did.

| Screen | Phone | Notes |
| --- | --- | --- |
| S1 | `group_chat.dart`, the + menu | One row under Order together |
| S2, S3 | New `together_ask.dart` | The meter part is Bills' own (`bills.dart`); the account part is the Pay sheet's |
| S4, S8, S9, S11 | New `together_card.dart`, a paper slip in `cards.dart` | More than 8 units: the first 7 faces and "+13". One component for every state |
| S5 | `pay_from_wallet.dart` | The Confirm page as it is, with the "kept apart" line |
| S6, S10 | New `together_page.dart` | The Order together page's layout |
| S7 | A message with a link, in the Taskiem chat | The link opens the bill in its group |
| S12 | From `group_info.dart` | `TkPageScreen` with sections |
| Web | `GroupChat.tsx`, new `Together.tsx`, `lib/together.ts` | |

**First time in a group:** before S2, one sheet asks **"Who pays a share?"** (the founder, 2 January 2027; it was "Are you a building?", which left out a market, a class or a family). **Each person**: everyone is their own share. **Each flat, shop or house**: pick what you call them, type how many, and each member picks theirs. Nothing is picked beforehand: two in one flat would owe two shares where the wrong one was left on. Every word after follows the group's own: "7 shops have paid", "Which shop is yours?", "Ask 7 people". Then the group's wallet is opened (§5.1). The others pick their flat from a card in the group; a flat someone is in already can be picked too, by who lives there with them. Nobody has to pick before the first bill: a flat nobody picked still has its share, and anyone can pay it. Drawn on 2 January 2027 (the first picture in §2).

## 11. Phases

Each is merged by itself behind a switch (`together`, off), and is useful or safe alone.

| Phase | Builds | Done when |
| --- | --- | --- |
| **0. Answers** | Q4 and Q6, Compliance on W1, W2 and W4, a lawyer's word on W2, and the decision written (the next free number in `docs/decisions/`) | The decision is accepted. **Phases 1 to 3 may be built before it, in test mode only** |
| **1. The group's money** ([built](#15-as-built-phase-1)) | Kind `group`, the wallet, the ledger, in and back and nothing else | In the sandbox: open, pay in from three wallets, give back. Killed at every step, no kobo is lost or doubled |
| **2. A repair** ([built](#16-as-built-phase-2)) | Units, S1 to S7, S9 and S10: bank and wallet payees, the quote's photo, two yeses, reminders, phone and web | Seven test people in one group pay one real repair, the asker alone cannot pay themselves, and a second bill left short goes back whole |
| **3. Light** | The meter's part of S2 and S8. Postpaid first. **Prepaid only when W7 is a yes** | Postpaid: one real bill paid. Prepaid: seven people buy one real token, and it is read on the card |
| **4. Every month** | Series, the record, the PDF (S11, S12), the chat's words | Two months run by themselves, with a unit left out and back |
| **5. Without a wallet** | A share paid by bank transfer, to a number made for that one payment; then a link for a flat that is not on Taskiem. **In full: [its own plan](pay-together-bank-transfer.md)** | Two people pay from two real banks, one sends too little, one bill goes back to both, and every kobo agrees |
| **6. A group pays a business's invoice** | The bill is an invoice from a business on Taskiem: a caterer, a bus, a school, an aso-ebi seller. Its amount and payee are the invoice's own, the money goes to that business's wallet, and the invoice is marked paid. To be written in full before it is built | One group pays one real invoice, the business sees it paid once, and a bill left short leaves the invoice as it was |

Phase 5's first step (keeping who paid) needs nothing else built, and can start now.

The film needs phases 2 to 4. Every screen in it will then be the real app.

## 12. Tests

- **Money** (`api/together_money_test.go`), against the iswallet test fake: two people pay one unit at once; the last two shares land at once; the answer is lost on a buy, a payout and a return; refused, then tried again; paid after cancel; a hold in the middle; the day's limit reached; a fee larger than expected; a closed wallet on return. After every test the ledger's rule (§5.1) is checked.
- **Who may** : each route by a member, a removed member, an admin, a stranger; the asker giving both yeses; two people of one unit; row-level security read as every role.
- **Shares:** 8 and 7 of ₦42,000, 3 of ₦10,000, one unit, 256 units, a unit with two people, a person in two units.
- **Time:** the day passing in Lagos time, the 31st in a short month, 7 days of silence.
- **Screens:** `test/looks/` for each state of the card in both themes, large text, a building of 24 flats, a long name, a total in millions; the web's end-to-end run of S1 to S8.
- **Words:** every string in the five languages.

## 13. Landlords with several buildings

One group for each building, each with its own money. A fourth group for what the compound shares (the gate, security) has a unit for each building, or for every flat. The landlord or caretaker is a member of each, and sees each one's record. Nothing extra is built for this in phases 1 to 5.

A landlord who wants it as a **business** (rent, invoices, staff, their own `/name`) has Taskiem for business already, and that stays the answer for it.

## 14. Later

- **The purse:** money a building keeps, for the day the pump spoils. The ledger and wallet of phase 1 are its base. It needs W2 answered for money that stays, people named to approve, and a monthly statement.
- **Named approvers** and "three yeses above ₦100,000".
- **Paying by itself** each month, on repeated payments.
- **Meters that run low** reminding the group, where a meter can say so.
- **Order together for a building:** the water tanker, each flat its litres. It works today with a seller who has a shop on Taskiem.

## 15. As built: phase 1

The group's wallet, its ledger, a share paid in from a member's own wallet, and money back. No screens: the routes are there for phase 2's. **Off unless `TASKIEM_TOGETHER=true`, and with test wallets only**: with live ones it stays off whatever the switch says, until Compliance answers W1 and W2 and the code is changed to allow it (`togetherOn`, `api/together_money.go`).

- **Where.** `api/together_money.go` (the wallet), `togethers.go` (a bill, its shares, its end), `together_pay.go` (a share in), `together_back.go` (money back); migration 02660; the managed workflow `pay-group`; the tests `api/together_money_test.go`.
- **Routes.** `GET`/`POST /money`, `POST /togethers`, `GET /togethers/{t}`, `POST /togethers/{t}/cancel`, and `together: {group_id, id, unit_id}` on `POST /v1/me/payments`. The list, units, reminders, yeses and choices are phase 2.
- **Units.** Each member is a unit by themselves, made when they are first asked. The tables hold real flats already.
- **The ledger** is `together_moves`, which is only ever added to. The database itself refuses to take more out of a bill than came into it. Money owed back leaves the bill's ledger in the transaction that decides it, so from then on it is nobody's to spend, and `together_backs` says where each return stands.
- **Two people paying one share at once:** the second is refused before any money moves, as for an order. If two ever landed all the same, the second goes back.
- **Too late.** A payment confirmed before a bill was cancelled, and landing after, goes back by itself.
- **The group is gone, or closed by moderators:** its open bills end by themselves, and everything goes back. This replaces "refused while money is in it" (§8): leaving a group is never blocked, and nobody's money depends on someone staying. Once the group is gone its bills can no longer be opened; each person still has the payment and the return in their own wallet.
- **A return that cannot go** because of a limit, a hold, or too little there waits, and is tried again by itself, at most an hour apart. After a day a person at Taskiem is told (`group_back`, [money alarms](../runbooks/money-alarms.md#money-a-group-owes-back)). One whose payer's wallet is closed, or that the bank never answered for in three days, is told at once and not sent again.
- **Why a return waits** is never shown to the group. Its payer sees only that it is on its way, or that support has it.
- **Limits.** A bill above what the group's wallet can move at once is refused when it is asked (₦50,000 on TIER_1), as it could be neither paid out nor given back. A share is held to the payer's limit for the day as iswallet holds it: against what left by bank that day.
- **Turning it off** stops opening, asking and paying. Money already in still goes back.

Not in phase 1: telling people (pushes, the card in the chat), the seven days (Q5), and reading the group's wallet against its ledger every day. That last one is to be built before real money is.

## 16. As built: phase 2

A repair, water, security, an event, a trip or a gift paid together, on the server, the phone and the web. **Still off unless `TASKIEM_TOGETHER=true`, and with test wallets only** (§15).

- **Where.** Server: `api/togethers.go`, `together_units.go`, `together_yes.go`, `together_out.go`, `together_tell.go`; migration 02670. Phone: `mobile/lib/chat/together.dart` (the words and the sharing), `together_card.dart`, `together_ask.dart`, `together_page.dart`. Web: `web/src/lib/together.ts`, `web/src/pages/Together.tsx`. Tests: `api/together_repair_test.go`, `mobile/test/together_test.dart`, `web/src/lib/together.test.ts`, `web/e2e/together.spec.ts`.
- **The amount** is what the payee gets. To a bank, ₦100 is added for sending it, and what the bank does not take goes back to those who paid. To someone's Taskiem wallet nothing is added.
- **Who pays a share** is asked once: each person, or each flat, shop or house (§10). What they are called is read from their names (`unitsCalled`, and `togetherPlace` on the phone and the web): "flat", "shop", "room", "house" or "unit" where more than half start with it, else "place".
- **What for:** water, repair, security, event, trip, gift, something else. Where flats, shops or houses share, water and repair come first; among people, event, trip and gift do.
- **Flats.** Saved once the group's wallet is open, so the app keeps the answers until then. Any member may open the wallet and say how many flats, the first time. After that only an admin changes them. In a group that is not a building each person is one share and the word is never shown.
- **The two yeses.** Who asked, and one other whose flat has paid. When the money goes to the one who asked, two others from two flats. Each yes is proved with the PIN or a passkey, made for that bill alone. A no needs no proof, and can be changed until the money is sent.
- **Not complete.** Two more days (three times at most), share what is missing between those who paid (each pays it themselves), or give it back. Seven days of silence gives it back.
- **The photo** of the quote is sent to the group first, as a photo, and the bill points at it.
- **Reminders** are private: a message with a link in the person's own Taskiem chat, and a push. "I can't pay yet" is seen by who asked and by that person, and no one else.
- **Not as planned.** A yes is asked on the card and by a push, not in Waiting for you.

**Before real money:** Compliance's answer on W1 and W2, a run on iswallet's real sandbox, the group's wallet read against its ledger every day, and the decision record. **Run on 2 January 2027,** in seven browsers against the real server with the tests' stand-in bank: seven people paid one ₦35,000 repair, the asker alone could not send it, a second person's yes sent it, and each got back ₦14.29 of the bank's fee. A second group's bill, cancelled after one had paid, went back whole. The same with real people on iswallet's sandbox is still to do.

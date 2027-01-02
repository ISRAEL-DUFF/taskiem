# Pay together: one bill, shared by a group

Date: 1 January 2027 · Status: **plan; the founder settled Q1, Q2, Q3 and Q5 on 2 January 2027, iswallet's answers awaited** (§3); nothing here is built · Drawings: [`pay-together/`](pay-together/)

Builds on: [people chatting](people-chatting.md) and [groups and ordering together](people-chatting-5b.md), [money on You](personal-money.md), [bills](bills-airtime.md), [receiving money with Taskiem](iswallet-account-numbers.md) (decision [0052](../decisions/0052-taskiem-as-a-collection-rail.md)), [the app's look](mobile-app-look.md).

## 1. What it is

People who live in one building pay for things together: light, water, the pump, the security man. Today one person collects. They knock on doors, nobody is sure who has paid, and nobody sees where the money went.

**Pay together** is a card in the group chat. Someone says what it is for and how much. Each flat sees its share and pays it from a Taskiem wallet. Everyone sees who has paid. When all have paid, the light is bought and the token drops in the group, or the money goes to the plumber once two people agree. Next month the card comes back by itself.

It is the sister of **Order together**, and looks like it. The difference is who is paid, and that the money has to wait somewhere until it is complete.

It is for any group with a shared bill: tenants, an estate street, a family, old students, an office, aso-ebi. The building is the story we tell first.

**Not in this plan:** a purse that keeps money from month to month (§14), lending, savings, Ajo, rent.

## 2. The drawings

One building, Unity House, eight flats, from asking to next month. Light is ₦42,000: ₦5,250 for each of 8 flats, ₦6,000 when Flat 6 is left out.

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

Written out for sending in [the letter to iswallet](../integrations/iswallet-questions-2027-01-02-pay-together.md) (not sent yet). iswallet is the founder's own group's company, so these can be asked directly. **W1 to W3 decide the shape of phase 1: no real money is collected before they are answered.**

| # | Question | Why it matters |
| --- | --- | --- |
| W1 | May a **group** have its own wallet, and which `owner_type`? **With no account number, may it be opened with nobody's email or BVN** (see below)? | The money must not sit in anyone's own wallet. `client_end_user_business` exists for "other people's money" and is held apart at the bank, but asks for a business's director |
| W2 | In law, **whose money** is it while it waits, and how long may it wait? Is a limit on amount or days needed? | It decides the words on S5 and the 7 days of Q5. A lawyer confirms it with iswallet's compliance |
| W3 | When the person whose identity opened it **leaves the building**, how is it moved to another? | Buildings change caretakers |
| W4 | What **tier** does the group's wallet start on? | See the limit below |
| W5 | How much will the electricity **fee** be, and will it be on the plan (`fee_kobo`)? | None is charged today; one is coming ([21 December](../integrations/iswallet-answers-2026-12-21-bills.md) §3). The ₦100 drawn is an example. Without it the exact light bought is not known before paying |
| W6 | Is electricity ready for real customers, and its **float** funded and watched? | Airtime and data work. Electricity must be confirmed on a real meter before this ships |
| W7 | Does a payment now carry the **token**? | On 21 December it did not: "please don't promise customers an on-screen token". **S8 cannot ship without it** |

**Is an email and BVN needed at all?** Not settled, and never tried. iswallet's letters tie them to **issuing an account number**, which the group's wallet does not need until phase 5:

- [27 October](../integrations/iswallet-answers-2026-10-27-account-numbers.md) §4 lists both under "what must be set before this call succeeds", and the call is issuing the number: an email for every wallet, a director's BVN for the two business types.
- [12 October](../integrations/iswallet-answers-2026-10-12-pgdock.md) §1 shows a business wallet made with only `owner_type`, `owner_ref`, currency and `client_id`.
- But [5 December](../integrations/iswallet-answers-2026-12-05-bills.md) answer 11 says email is needed "to create the wallet **and** issue" a number, and that `TIER_2` needs a BVN. And `KYC_REQUIRED` is among the refusals of a payout, without saying when.

So: if W1's answer is yes, nobody is asked for anything to start a group's first bill. Someone's details are asked for only when the group needs a higher limit, or a number to pay into by bank.

**The limit that bites.** A new wallet is `TIER_1`: **₦50,000 in one payment, and in a day**. Bills count towards it, as payouts do; wallet to wallet is held to the one-payment limit only. So each ₦6,000 comes in freely, but a ₦60,000 light bill **could not be bought** from a new group wallet. The next tier is ₦200,000 in one payment and ₦300,000 a day for a person's type of wallet, and ₦500,000 and ₦1,000,000 for a business's type ([iswallet's answers §0.3](../integrations/iswallet-answers-2026-10-05.md)).

Two rules follow, whatever iswallet answers:

- **The limit is checked as it is asked**, before anyone pays: "This group can pay up to ₦50,000 at once for now." Nobody's money is collected for a bill that cannot be paid.
- Two bills completing on one day can pass the day's limit. The second waits for tomorrow, says so on its card, and goes by itself.

### 3.3 If W1 is refused

**Agree now, pay together at the end.** Each person confirms their share with their PIN, and their money stays in their own wallet. When all have agreed, every share is taken at once and the bill is paid within the minute. Nothing waits anywhere.

It is second best: someone's wallet may be empty by then, and "paid" means only "promised". It still needs one wallet for the last minute. The card, the units, the page and the reminders are the same, so phase 2's work is not lost.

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

Each group that pays together gets **a money space of its own**: a tenant of kind `group`, as a person's is `personal` ([money on You §4](personal-money.md)). It has one wallet, `owner_ref` `group:<group id>`. Nobody is a member of it, it is in no switcher, and no one can send from it by hand. Money leaves it only in two ways, each written by the server:

1. to the meter or account the card names;
2. back to the person who paid.

There is no withdraw.

It is opened the first time the group asks for anything. *If iswallet allows it (W1), this asks nobody for an email or BVN.* If it does not, the one asking gives theirs once, sent to iswallet and kept nowhere, as for a person's wallet, and is told in plain words that they open it for the group, and that it is not their money.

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

Migrations from `02640` (PR 345 takes `02580` to `02630`; take the next free number when building). Row-level security as baskets have it (`taskiem_basket_reach`): the group's members now, and whoever paid a share of it after leaving.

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
- A return that cannot land (the payer's wallet is closed) stays in the ledger as owed, the person is told, and support sees it. It is never given to the group or to Taskiem.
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
| The group is deleted, or its last member leaves | Refused while money is in it: "₦30,000 is still here. Give it back first" |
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
| A yes is needed | Members who can give it | Push, and Waiting for you |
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
| S7 | `menu_card.dart` in the Taskiem chat | |
| S12 | From `group_info.dart` | `TkPageScreen` with sections |
| Web | `GroupChat.tsx`, new `Together.tsx`, `lib/together.ts` | |

**First time in a group:** before S2, one sheet asks "Are you a building?" Yes: type how many flats, and each member picks theirs. No: everyone is their own share. Not drawn yet; draw it at the start of phase 2.

## 11. Phases

Each is merged by itself behind a switch (`together`, off), and is useful or safe alone.

| Phase | Builds | Done when |
| --- | --- | --- |
| **0. Answers** | Q4 and Q6, W1 to W7, a lawyer's word on W2, and the decision written (the next free number in `docs/decisions/`) | The decision is accepted; electricity has bought a real token on a real meter |
| **1. The group's money** | Kind `group`, the wallet, the ledger, in and back and nothing else | In the sandbox: open, pay in from three wallets, give back. Killed at every step, no kobo is lost or doubled |
| **2. Light** | Units, S1 to S8, S10, reminders, phone and web | Seven test people in one group buy one real token, and a second bill left short goes back whole |
| **3. People** | Bank and wallet payees, the quote's photo, two yeses (S9) | A repair is paid, and the asker alone cannot pay themselves |
| **4. Every month** | Series, the record, the PDF (S11, S12), the chat's words | Two months run by themselves, with a unit left out and back |
| **5. Without a wallet** | A share paid by bank transfer, to a number made for that one payment; then a link for a flat that is not on Taskiem. **In full: [its own plan](pay-together-bank-transfer.md)** | Two people pay from two real banks, one sends too little, one bill goes back to both, and every kobo agrees |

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

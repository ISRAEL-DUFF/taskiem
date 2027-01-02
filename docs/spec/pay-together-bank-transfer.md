# Pay together, without a wallet: a share paid by bank transfer

Date: 2 January 2027 · Status: **plan, to build**; nothing here is built · This is phase 5 of [Pay together](pay-together.md), in full

Read [Pay together](pay-together.md) first: the group's wallet, its ledger, the states and the units (flats) are there, and everything here stands on them. Phases 1 and 2 of it are built before this.

## 1. Why it matters

Pay together only works if **everyone** in the building can pay. One flat that will not open a wallet leaves the bill incomplete, and the light is not bought for anyone. Most people already have a bank app and trust it.

So any share can be paid by an ordinary bank transfer. The person gets an account number made for that one payment, sends the money from their own bank, and the card in the group ticks their flat like any other.

Two kinds of people need it:

| Who | How they pay | Step |
| --- | --- | --- |
| In the group, with no Taskiem wallet, or with an empty one | "Pay by bank transfer" on the card | 5A |
| Not on Taskiem at all (an older tenant, one who just moved in) | A private link, sent to them on WhatsApp or by SMS, which opens in any browser | 5B |

## 2. The drawings

![Choosing bank transfer, the number, looking for the money, the card in the group](pay-together/pay-together-4-bank.webp)
![Sent too little, money going back, a link for a flat that is not on Taskiem, and the page it opens](pay-together/pay-together-5-bank.webp)

Numbered B1 to B8, left to right, top to bottom. The story goes on from the plan: light is ₦42,000, 7 flats, ₦6,000 each.

## 3. The four hard parts

Giving out an account number is the easy part: Taskiem does it for invoices, orders and apps already. These four are what decide whether people trust it.

1. **The bank keeps a fee.** iswallet's bank partner takes **1.4%, at most ₦2,000**, from money that comes in. Someone who sends ₦6,000 puts only ₦5,916 in the group's wallet. Seven of those and the light cannot be bought. → §5
2. **People send the wrong amount, twice, or late.** The number does not refuse any of it. → §6
3. **Money must be able to go back**, to someone Taskiem may know nothing about but a bank account. → §7
4. **"I have paid" and nothing shows.** It is the moment a person decides never to use it again. → §8

## 4. The rules

- **R1. One number, one payment, one flat.** Each number is made for one share of one bill. So money that comes in always says which flat it is for, whoever sent it and whatever they wrote.
- **R2. What counts is what landed**, never what was sent.
- **R3. Money is counted once.** Each transfer is one line, known by the bank's own id for it, whether it is heard by the webhook, read back later, or both.
- **R4. Every kobo has an owner.** It is counted to a share, going back to who sent it, or kept for that flat's next share. Nothing is left without a name.
- **R5. It only goes back to where it came from**, or to a Taskiem wallet in the same person's name.
- **R6. Nobody is told "paid" before it landed,** and nobody is told "not paid" while it may be on its way.
- **R7. The group never learns how someone paid**, from which bank, or that they sent too little. Only the one who asked sees a part payment, because they must decide on the day.
- **R8. It costs the one who chooses it**, and says so before they choose. The wallet stays free.

## 5. The amount to send, and the fee

### 5.1 The sum

The share must be whole **after** the fee. For a share of `S` naira, the amount to send is the smallest whole naira `A` where `A − fee(A) ≥ S`, and `fee(A) = min(1.4% of A, ₦2,000)`.

| Share | Send | Fee | Lands |
| --- | --- | --- | --- |
| ₦84 | ₦86 | ₦1.21 | ₦84.79 |
| ₦5,250 | ₦5,325 | ₦74.55 | ₦5,250.45 |
| ₦6,000 | ₦6,086 | ₦85.21 | ₦6,000.79 |
| ₦50,000 | ₦50,710 | ₦709.94 | ₦50,000.06 |
| ₦150,000 | ₦152,000 | ₦2,000 (the most) | ₦150,000 |

- One function, `engine/together/fee.go` `ToSend(share, rate, cap)`, in kobo and whole numbers only, never a float. It **rounds the fee up** to the kobo. Tested for every whole naira share from ₦1 to ₦200,000: what lands is enough, and one naira less would not be.
- iswallet passes on the fee its bank partner reports; it computes none. So §5.1 is our estimate, and §5.2 is for when it is wrong.
- The rate and the most are settings (`TASKIEM_ISWALLET_COLLECT_FEE_BPS=140`, `TASKIEM_ISWALLET_COLLECT_FEE_MAX_KOBO=200000`), not numbers in the code.
- The page shows "The bank's fee ₦86": what the person pays above their share, rounded to what they see leave their bank.
- The few kobo left over (₦0.79 here) are that flat's, kept for its next share (§6.3).

### 5.2 When the fee is not what we expected

The person did what the page asked, so **their share is paid** if they sent at least `A`, even when the bank kept more. The gap is written as `fee_gap` on the bill:

- light: that much less light is bought, and the card says so;
- a person to be paid: it waits, staff are alarmed at once (`together_fee`), and Taskiem covers the gap or the group is asked.

One such gap is enough to raise the alarm, because the setting is then wrong for everyone. New numbers are stopped until it is corrected.

### 5.3 What the group's wallet needs first

The group's wallet is opened with a name and an email, and no BVN ([plan §3.2](pay-together.md)). **A number cannot be made like that**: for a business type, iswallet refuses with `KYC_REQUIRED` until a BVN is on it, one-time numbers included.

So the first time a group turns on bank transfer, **the one who asked for the bill** is asked for what is missing, once, and never the person trying to pay. Until then B1 offers the wallet only. **There is no call for it yet:** details are added to an open wallet only by iswallet's staff, or together with a request for a higher tier. We need a call of our own, or groups must be asked for a BVN at the start, which we do not want. It is asked for.

## 6. What can arrive, and what happens

### 6.1 The cases

"Lands" is after the fee. The bill and the share are read with both rows locked.

| # | What arrives | The share | The money | What they are told |
| --- | --- | --- | --- | --- |
| C1 | Enough, while the bill collects | Paid | Counted | "₦6,000 is in for Flat 4" |
| C2 | Too little (they sent ₦6,000) | **Part paid**: ₦5,916 in, ₦84 left | Counted | B5. Only the ₦84 is asked for |
| C3 | Too much | Paid | The share is counted. The rest goes back if it is more than ₦500, else it is kept for the flat (§6.3) | "You sent ₦4,000 more. It is going back" |
| C4 | A second transfer to the same number, share already paid | No change | All of it goes back | "This came twice. ₦6,000 is going back" |
| C5 | The share was paid another way meanwhile (a flatmate's wallet) | No change | Goes back | "Flat 4 was already paid" |
| C6 | After the number's time, bill still collecting | As C1 to C3 | Counted | As C1 |
| C7 | The day has passed, the asker has not chosen yet | As C1 to C3 | Counted, and if it was the last one the bill completes | As C1 |
| C8 | The bill is bought, sent, cancelled or going back | No change | Goes back | "The light was bought before this came" |
| C9 | The bank takes it back, **before** the bill is paid | Not paid again | Taken off the ledger | The payer: "Your bank took it back". The asker: "Flat 4 is not paid" |
| C10 | The bank takes it back, **after** the bill is paid | `owes` | The bill is short, staff are alarmed, and sends from that group's wallet stop until it is settled | The payer is asked to pay it again. The group is not told who |
| C11 | The bank partner refused it and returned it itself (`wallet.credit.rejected`) | No change | It never landed | "Your bank has it back. Try again, or use another bank" |
| C12 | iswallet does not say what landed (`amount_credited` is missing) | No change yet | Not counted at the larger figure. Read back until it says; alarm after an hour | "We have seen your money. Checking the amount" |

C10 stops sends because one wallet serves all the group's bills: money the bank pulled out may be another bill's.

### 6.2 Part paid

- A share has `in_kobo` beside `amount_kobo`. It is paid when `in_kobo ≥ amount_kobo`.
- What is left can be paid by a new number (made for what is left, with its own fee), from a wallet, or by anyone else in the group.
- In the group it still shows **not paid**, with no word about the part. The payer and the asker see the part (R7).
- On the day, if the only gaps left are of ₦200 or less for each flat and the bill is **light**, it is bought with what is in. ₦84 must not leave a building in the dark. The card says "₦41,916 came in, and bought light".
- "Buy with what came in" and "Give it back" (S10) both count the parts.

### 6.3 Kept for the flat

Too small to send back, so it is kept and **taken off that flat's next share**: "₦14 from last time is off". It belongs to the unit, is in the ledger, and shows on the record (S12). It is never spent on another flat's share. When a group closes its money, each unit's goes back with the rest, or to a wallet its people name.

### 6.4 Two at once

- **Bisi has a number open, and a flatmate taps Pay from the wallet.** They are told "Bisi has an account number for this, made 5 minutes ago". If Bisi pressed "I have sent it" in the last 30 minutes, it asks twice: "Bisi says they have sent it. Pay anyway?" It does not stop them. What comes second goes back (C5).
- **The last share lands as the asker presses "Give it back".** The bill's row is locked. Whoever is first wins, and the other is told what happened.
- **The day ends while money is on its way.** If anyone pressed "I have sent it" in the last 2 hours, the bill waits up to 2 hours before it says "Not everyone has paid".

## 7. Money going back

### 7.1 Where to

Asked only when it is needed, never before paying. In this order:

1. **The bank account it came from**, when iswallet names it: `payer` on the event, `counterparty` in the wallet's transactions (name, account number, bank and its code). **It cannot promise to**, and does not know which banks leave it out. Taskiem shows the bank and the last four digits.
2. **A Taskiem wallet in the same person's name**, when they have one or open one now. The name on the wallet must match the payer's name at the bank (`samePerson` in `api/ops_returns.go`: two names the same). It is free, and the whole amount lands.
3. **Another bank account they type**, only if iswallet did not name the first one. The bank's name for it must match the payer's name in the same way.
4. **Staff**, when iswallet gives neither the account nor the name. Two of them, as [decision 0086](../decisions/0086-money-sent-back.md) has it.

B6 gives them **24 hours to choose**. Choosing nothing sends it to 1. Someone paying by link is not asked: it goes to 1, and their page says so.

### 7.2 How much

| To | They get | Fee |
| --- | --- | --- |
| A Taskiem wallet | All that landed: ₦6,000.79 | None |
| A bank | What landed, less the bank's fee for sending: about ₦5,900 | Read from iswallet before it is shown (`GET /v1/fees`); ₦100 is only the drawing's |

- The first 1.4% cannot be given back: the bank kept it. B2 says "less the banks' fees" **before** they pay.
- If the fee is less than we set aside, the rest is kept for the flat (§6.3).
- If what landed does not cover the fee, it is kept for the flat.

### 7.3 Sending it

One row in `together_backs` for each amount going back. It is the same table and sweep that returns shares to wallets in phase 1, with a second way, `bank`.

```mermaid
stateDiagram-v2
  [*] --> asking: to a bank, and they can choose
  [*] --> due: to a wallet, or nobody to ask
  asking --> due: chosen, or 24 hours
  asking --> needs_account: iswallet named none
  needs_account --> due: a checked account or wallet
  needs_account --> staff: 7 days of silence
  due --> sending
  sending --> sent: the bank has it
  sending --> due: on hold, or the day's limit
  sent --> paid: confirmed
  sent --> needs_account: refused or bounced
  staff --> due: two of them agree
  paid --> [*]
```

- **Key:** `together-back:<back id>:<attempt>`. `attempt` goes up only after iswallet clearly says it failed. A lost answer is looked up (`find_request`, `get_payout`), never sent again. Copy `sendReturn` in `api/ops_returns.go`, which does exactly this.
- **Checked right before each send:** holds ([0085](../decisions/0085-payments-out-on-hold.md)), the frozen accounts list (`numberFrozen`), and the ledger with the bill locked.
- **The day's limit.** A return to a bank **is a payout, and uses the wallet's day limit** (₦50,000 on a new wallet). Returns to wallets do not use it up, but are refused once it is used up. So wallets go first, then banks, oldest first, and what does not fit goes the next day. The person is told the day: "It will be in your bank by Tuesday". A group with one bill of ₦50,000 back to seven banks fits in one day; two bills do not.
- **Bounced:** the money is in the group's wallet again. It is never tried again at the same account by itself.

## 8. "I have sent it"

The press proves nothing and counts nothing. It changes what the person sees, and makes Taskiem look harder.

| When | What Taskiem does | What they see |
| --- | --- | --- |
| At once | Reads the wallet's credits back now (`lookback.ReadBack`), then at 15 s, 45 s, 2 min, 5 min and 15 min | B3. "Most arrive within a minute" |
| It lands | Counts it, moves the card for everyone | B3 turns into the paid slip |
| 10 minutes | Nothing new | "Some banks take longer. You can close this. We will tell you" |
| 30 minutes | "It has been 30 minutes" opens | Four questions: which bank, whose name is on the account, what time, and the receipt's picture or session id |
| They send those | A support case (`about: money`) with the number, its reference, the amount and the time | "We are asking the bank. You will hear from us today" |
| Found | Counted by §6.1, as of now | Push |

- **Only the webhook or the read-back counts money.** Never the press, the receipt, or staff by hand.
- iswallet can hold money it cannot place ("parked"), which Taskiem **cannot see** with its key. The support case gives staff the exact words and reference to send to iswallet.
- Read-backs are limited: once every 10 seconds for a wallet, whoever presses.
- Lost webhooks are found without any press too: the look-back reads every wallet every 15 minutes, 48 hours back.

## 9. The link for a flat that is not on Taskiem (5B)

- On "See everyone", a flat with nobody on Taskiem has **Send a link** (B7). Any member can send it. Taskiem writes the words; the member sends them from their own WhatsApp or SMS. **Taskiem messages nobody who did not ask it to.**
- The page (B8) is `taskiem.ng/share/<code>`, works with no app, no sign-in and little data, and is drawn by the server like `/o/…` (`engine/publicweb`).
- **It shows:** what it is for, the name payers see (§11.2), the flat, the amount, what it buys and for which meter, who asked (first name, first letter, flat), the day, and the number.
- **It never shows:** the group, its members, who has or has not paid, or the token.
- The number is made when they press "Show the account number", not when the page opens, because WhatsApp opens every link to draw its preview.
- After paying it is their receipt, and says if money is coming back. It works for 30 days after the bill ends.
- Opening Taskiem from it: "Join Unity House on Taskiem", under the receipt, asking an admin as group links do. Only after they have paid.
- The code is 128 random bits, kept as a hash. One live link for a share; "Make a new link" ends the old one. Not for search engines, 30 openings a minute for each address, 5 numbers an hour for each share.

**Scams.** This is a page on Taskiem's own address that asks for money, so it is the part a thief would want.

| Rule | Why |
| --- | --- |
| Links only for bills paid **to a meter** at first. To a person: after the founder agrees (Q8) | A meter cannot run away with money |
| Only in a group at least 3 days old, where 2 flats have already paid this bill | A thief's empty group has no link |
| At most 5 links live for one bill | A building has a few such flats, not fifty |
| "This is not right" on the page goes to the moderators, and two different reports stop the links and the numbers of that group until someone looks | |
| The meter's own name is on the page, as the electricity company says it | |

## 10. On the screens

| Screen | Rules |
| --- | --- |
| B1 choose | Opens from "Pay my ₦6,000" when they have no wallet, and from "Pay by bank transfer" on S5. Both prices are shown. The last one they used is picked. If the group's numbers are off (§5.2), only the wallet shows |
| B2 the number | The amount is **above** the number, with its own Copy, because forgetting the fee is the commonest mistake. Copy gives `6086`, with no sign or comma. The name is the one the **bank** gives for the number, so it matches what their bank app shows. "Send this to who is paying" shares the same as words. Coming back to it shows the same number while it is open |
| B3 looking | Lives on its own: closing it loses nothing. The card in the group says "Looking for your ₦6,086" to them alone. No spinner |
| B4 the group | "Bisi Cole paid for Flat 4". By link: "Flat 8 is paid" |
| B5 too little | Never red, never "failed". Their money is in, and only the rest is asked for |
| B6 going back | A slip in the Taskiem chat. Stays until it has landed: "On its way to GTBank ••4521", then "It is back" |
| B7, B8 | §9 |

- Every state also in dark, in large text, and in the five languages. The wording is taught to the Taskiem chat: "account number for my light share", "I have paid for the light", "where is my light money".
- No network on B2: the number stays readable, kept on the phone while it is open.
- A phone that reads screens says the number digit by digit.
- Built on the phone with the `mobile-screen` skill, from `biz_app_pay.dart` (an app's own number) and `pay_transfer.dart`; on the web in `Together.tsx`; B8 in `engine/publicweb/share.go`.

## 11. The data

One migration, at the next free number when it is built.

### 11.1 Tables

```sql
-- A fifth owner of an account number Taskiem gave. Read the constraint as it is
-- then: PR 345 may have changed it.
ALTER TABLE customer_invoice_accounts ADD COLUMN together_share_id uuid REFERENCES together_shares(id),
  DROP CONSTRAINT customer_invoice_accounts_one_owner,
  ADD CONSTRAINT customer_invoice_accounts_one_owner
    CHECK (num_nonnulls(invoice_id, order_id, customer_link_id, app_payment_id, together_share_id) = 1),
  ADD CONSTRAINT customer_invoice_accounts_share_seq UNIQUE (together_share_id, kind, seq);

ALTER TABLE together_shares ADD COLUMN in_kobo bigint NOT NULL DEFAULT 0 CHECK (in_kobo >= 0);

-- Who asked for a number, and who says they sent to it.
CREATE TABLE together_numbers (
  account_id   uuid PRIMARY KEY REFERENCES customer_invoice_accounts(id),
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  share_id     uuid NOT NULL REFERENCES together_shares(id),
  person_id    uuid REFERENCES users(id) ON DELETE SET NULL,  -- NULL: by the link
  link_id      uuid,
  net_kobo     bigint NOT NULL CHECK (net_kobo > 0),          -- what must land
  sent_at      timestamptz,                                   -- "I have sent it"
  looks        int NOT NULL DEFAULT 0,
  look_next_at timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

-- Each transfer that landed, once.
CREATE TABLE together_ins (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL REFERENCES togethers(id),
  share_id    uuid NOT NULL REFERENCES together_shares(id),
  account_id  uuid NOT NULL REFERENCES customer_invoice_accounts(id),
  entry_id    uuid NOT NULL UNIQUE,                           -- its line in the money log
  sent_kobo   bigint NOT NULL CHECK (sent_kobo > 0),
  fee_kobo    bigint NOT NULL CHECK (fee_kobo >= 0),
  net_kobo    bigint NOT NULL CHECK (net_kobo > 0),
  counted_kobo bigint NOT NULL CHECK (counted_kobo >= 0),
  back_kobo   bigint NOT NULL CHECK (back_kobo >= 0),
  kept_kobo   bigint NOT NULL CHECK (kept_kobo >= 0),
  what        text NOT NULL CHECK (what IN ('paid', 'part', 'extra', 'twice', 'late')),
  undone_at   timestamptz,                                    -- the bank took it back
  created_at  timestamptz NOT NULL DEFAULT now(),
  CHECK (net_kobo = sent_kobo - fee_kobo),
  CHECK (counted_kobo + back_kobo + kept_kobo = net_kobo)     -- R4
);

-- What is kept for a flat's next share. Insert only; the sum is what it has.
CREATE TABLE together_kept (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id uuid NOT NULL REFERENCES tenants(id), unit_id uuid NOT NULL REFERENCES group_units(id),
  amount_kobo bigint NOT NULL CHECK (amount_kobo <> 0), in_id uuid, share_id uuid, back_id uuid,
  at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE together_links (
  id uuid PRIMARY KEY, tenant_id uuid NOT NULL REFERENCES tenants(id),
  share_id uuid NOT NULL REFERENCES together_shares(id),
  code_hash bytea NOT NULL UNIQUE, made_by uuid REFERENCES users(id) ON DELETE SET NULL,
  opened_at timestamptz, ended_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX together_links_live ON together_links (share_id) WHERE ended_at IS NULL;
```

`together_backs` (made in phase 1) gains `how` (`wallet`, `bank`), `in_id`, `to_sealed`, `to_bank`, `to_last4`, `choose_by`, `fee_kobo`, `payout_ref`, and the states of §7.3. `money_alarms.kind` gains `together_fee`, `together_short`, `together_back`.

**The rule of [§5.1](pay-together.md) becomes:** counted − spent, over all bills, + going back and not yet gone + kept for flats = the wallet's balance. It is checked in each test and every day with the records ([0087](../decisions/0087-records-checked-every-day.md)).

Access: as the other `together_` tables. A payer's name and account are read only by the server. A member never reads another's `together_ins`.

### 11.2 The name payers see

A group's name is **sealed**, and the server must not write it in the open. So when the group's wallet is opened, the one opening it is asked: "What should people's banks show?", with the group's name filled in. What they confirm is kept in `group_money_spaces.payer_name` and goes to iswallet, for example `UNITY HOUSE LIGHT`. The group is told. The tenant's own name is only "A group".

## 12. In the code

What to copy, and the traps found in reading it:

| Part | Where | Do |
| --- | --- | --- |
| Making the number | `engine/invoicing/accounts.go` `IssueForApp` | Add `IssueForShare`: the same lock, reuse of an open one, limits, and **the row written before iswallet is asked**. Key `together:<share>` `transfer:<seq>`. Its life is 24 hours (iswallet's most), or to the end of the bill's day, and at least 30 minutes |
| ⚠ The name on it | `ask()` in the same file | It sets the **tenant's** name on every number. Give it the payer name of §11.2 instead |
| Money landing | `engine/matching/matching.go` `exact` | Add `together_share_id` to its query and a `TogetherPaid` hook, as `AppPaid`. ⚠ Without it, the money falls to "unmatched" and nobody hears |
| ⚠ Which amount | The same | The `AmountKobo` matching hands on is what was **sent** (`moneylog.CountableKobo`), and the fee is not handed on at all. In `TogetherPaid` read the line's `fee_kobo` by its id: what landed is the sent amount less the fee. With no fee on the line, do not count it yet (C12) |
| ⚠ Who paid | `connectors/iswallet/manifest.yaml` `payment.received`; `schemas/capabilities-v1.json`; `engine/moneylog` `FromEvent` and `FromCredit` | **Today a one-time number's payment drops the payer's name, account and bank**, though iswallet may send them. Only permanent numbers keep them. ⚠ **The webhook names them under `payer`, not `counterparty`** as our manifest reads for permanent numbers, so those lose the payer too when the webhook is first (the read-back finds the line there and adds nothing to it). Read either name, in both events; see one real event to be sure. Carry all four with the bank's **code**, add the bank and its code to `moneylog.Entry`, sealed. This is done **first**: without it nothing can go back |
| The checker | `accounts.go` `check()` and `checkTenant` | Add the new owner, so a rail that can be asked works too |
| A bank's code from its name | `links.BankCode`, `s.opsBankCode` | Only when the credit carried no `bank_code`. As `lookDeposit`. Two banks with one name find none: then it is `needs_account` |
| Undone | `engine/matching/reversals.go` | C9 and C10 hang here |
| Look harder | `lookback.ReadBack` | ⚠ Its "missed payments" alert goes to a business's owners. A group has none: send it to staff |
| Running | The sweep of `api/together*.go` | Looks due, backs due, choices over, numbers closed when a share is paid |
| The stand-in | `connectors/iswallet/iswallettest` | `CreditFrom` with a one-time reference, a fee, no counterparty, a reversal, a bounced payout |

### 12.1 Routes

Under `/v1/me/groups/{id}/togethers/{t}`, but for the link's:

| Route | Does |
| --- | --- |
| `POST /shares/{s}/number` | The number: `{number_id, account_number, bank_name, account_name, send_kobo, share_kobo, fee_kobo, open_until}`. The open one again if there is one. `409` with `paid`, `closed`, `numbers_off`, `too_many` |
| `POST /shares/{s}/number/{n}/sent` | "I have sent it". Answers where it is: `looking`, `part`, `paid`, `going_back` |
| `POST /shares/{s}/number/{n}/help` `{bank, name, at, session_id?, photo_id?}` | The support case |
| `POST /backs/{b}/to` `{came_from \| wallet \| bank}` | B6 |
| `POST /shares/{s}/link`, `DELETE …/link` | Make one, end it |
| `GET /share/{code}`, `POST …/number`, `…/sent`, `…/report` | The public page, at the site's root |

`Together` gains, for the reader alone: `my_number`, `my_in_kobo`, `my_backs`; for the asker: each share's `in_kobo`. The live event is the same `together`.

## 13. Building it

In this order. Each is its own pull request, behind the switch `together_bank`, off.

| Step | What | Done when |
| --- | --- | --- |
| **5A-1** | Who paid, kept: the connector, the schema, the money log | A one-time number's credit keeps name, account and bank, by webhook and by read-back, as one line. Invoices, orders and apps are unchanged |
| **5A-2** | `ToSend`, `IssueForShare`, the name, the routes, the numbers' limits | In the sandbox a number opens on the group's wallet and is the same when asked again |
| **5A-3** | Counting: C1 to C12, part paid, kept | Every case has a test, and the rule of §11.1 holds after each |
| **5A-4** | Going back to a bank | Killed at every step: paid once. The day's limit, a hold, a bounce and a lost answer each end well |
| **5A-5** | B1 to B6 on the phone and the web, the chat's words | Looked at in both themes beside the drawings |
| **5A-6** | "It has been 30 minutes", the support case, the alarms and a runbook | Someone who did not build it finds a lost payment with the runbook alone |
| **5A-7** | **A real one:** two people, two banks, real money. One sends ₦6,000 and forgets the fee. One bill is cancelled and goes back to both banks | All of it seen in the two bank apps, and the figures agree to the kobo |
| **5B** | The link, its page, its limits | The same, from a phone that never had Taskiem |

5A-1 needs nothing else built, and helps invoices and orders as well. It can start now.

## 14. Tests that must exist

- **The sum:** every share from ₦1 to ₦200,000; at the ₦2,000 most; another rate.
- **Once:** the same credit by webhook, by read-back, by both together, and ten times at once.
- **Races, each run 200 times:** two last shares; a bank credit and a wallet payment for one flat; a credit and "Give it back"; two people pressing for a number.
- **Lost answers:** making a number, sending back, and the server stopped between any two steps.
- **The rule after everything:** a test that makes 500 random stories (pay, overpay, pay twice, cancel, take back, return) and checks the sum of every kobo after each step.
- **Who sees what:** a member, the asker, an admin, a removed member and a stranger each read every route and the live event. No one but the payer gets a bank name.
- **The page:** a WhatsApp preview makes no number; an ended link; a wrong code; reports stop it.

## 15. Watching it

| Measure | Alarm |
| --- | --- |
| Seconds from "I have sent it" to counted | Half take over 2 minutes, for 15 minutes |
| Money landed and not counted, sent back or kept | Any, after 15 minutes |
| Money going back | Any not landed after 24 hours |
| The fee against §5 | Any difference |
| Shares part paid | Over 1 in 10 in a week: B2 is not clear enough, change it |
| Numbers made and never paid | Seen each week. It says where people give up |

## 16. To settle

**The founder's.** Building goes by the proposal unless it is changed.

| # | Question | Proposed |
| --- | --- | --- |
| Q7 | Who pays the bank's 1.4%? | **The one who pays by bank.** It is shown before they choose, and the wallet is free |
| Q8 | May a link (5B) ask for money that goes to a **person**, not a meter? | **Not at first.** Meters only, until we have seen it used |
| Q9 | Build 5B with 5A, or after? | **After 5A has run for two weeks** |

**iswallet's**, from [their draft of 2 January](../integrations/iswallet-answers-2027-01-02-pay-together.md), question 10:

| # | Question | Answer, and what we do |
| --- | --- | --- |
| W8 | Does every credit name the payer's account and bank? | **No promise.** When it does not, we ask the payer for an account before their money goes back (§7.1, 3). Operations will look at real credits |
| W9 | What does a payout to a bank cost? | `GET /v1/fees` says. There is no call to return a credit: a return is a payout. The 1.4% is never given back |
| W10 | Does a one-time number refuse a wrong amount, a late or a second payment? | iswallet takes them all. One bank partner refuses a wrong amount and returns it (C11). For Flutterwave it is not known. All of §6.1 stays |
| W11 | How often is landed money taken back? | No figures. It is taken **even if the wallet goes below zero**, so C10 is real, and sends stop on it |
| W12 | May the number show a name we choose? | Yes, but the partner may change it. B2 always shows the name that came back |
| W13 | What do they need to find a payment we cannot see? | The wallet, the number, the amount, the time, the payer's bank and name, and the session id. §8's questions ask for the payer's name too |
| W14 | A call of our own to add a BVN and email to an open wallet | **To ask for** (§5.3) |

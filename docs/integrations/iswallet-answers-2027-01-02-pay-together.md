# Pay together: iswallet's answers, 2 January 2027 (draft)

**From:** iswallet Engineering · **Re:** [our questions of 2 January 2027](iswallet-questions-2027-01-02-pay-together.md)

**This is iswallet's draft**, given to us by the founder before it was sent. Lines marked [CONFIRM] are not answers yet. Put the final letter here when it comes. What it settles is in [the plan](../spec/pay-together.md) §3.2.

Kept verbatim, as received.

---

# A wallet for a group, and electricity: answers to Taskiem

**From:** iswallet Engineering · **To:** Taskiem · **In reply to:** your questions of 2 January 2027
**Status:** **DRAFT — not sent.** Written from the code as it stands on 2 January 2027
(branch `claude/fervent-goodall-dswhjo`). It says what the API does. It does not say what
is deployed in production, and it does not speak for Compliance.

Lines marked **[CONFIRM]** need a person at iswallet to check before this is sent: a
production fact, a commercial decision, or a Compliance answer. Nothing marked that way
should be read as an answer yet.

---

## The short version

| # | Question | Answer today |
| --- | --- | --- |
| 1 | May a group have its own wallet? | **Not yet.** The API can create one. Whether we may hold money this way is for Compliance, and they have not answered. **[CONFIRM — Compliance]** |
| 2 | Which `owner_type`, whose details? | **Not yet.** The facts about each type are below. The choice follows from question 4. |
| 4 | Whose money is it while it waits? | **For Compliance.** Engineering cannot answer this. **[CONFIRM — Compliance]** |
| 6 | Does a payment carry the prepaid token? | **No.** The field exists. No real purchase fills it yet. |

So of your four blocking questions, one is a firm "no, not yet" from Engineering (6) and
three wait on Compliance (1, 2, 4). Please do not collect real money on the strength of
this letter.

Two things in our earlier letters were wrong, and we correct them here:

- **Answer 11 of 5 December** said email is needed to create a wallet. It is not. Email is
  needed to issue an **account number**. A wallet can be created with no email and no BVN.
- **The 5 December letter** said the bill events carry four fields and no token. Both
  events now carry the whole payment object, including `fulfillment_token`. The field is
  there; it is empty for real purchases (question 6).

---

## The group's wallet

### 1. May a group of people have its own wallet?

**Technically yes. Whether it is allowed: not answered.**

The API does not check that the owner is a registered business or a single person. It
checks `owner_type`, `owner_ref` and `currency`. So nothing in the software stops it.

That is not permission. Holding several people's money for days, in the name of something
that is not a legal person, is a question about our licence and our bank partner's terms.
**[CONFIRM — Compliance]**

### 2. Which `owner_type`, and whose details?

**To create any wallet you need only this:** `owner_type`, `owner_ref`, `currency`, and the
`Idempotency-Key` header. No email, no BVN, no name, for every owner type.

There is **no field for a group's name.** The name fields are `first_name`, `last_name`
and `business_name`.

What each type can do **with no email and no BVN on it**:

| | `client_end_user` | `client_end_business` | `client_end_user_business` |
| --- | --- | --- | --- |
| Where the money is held | Pooled with ours | Pooled with ours | Kept apart at the bank partner |
| Receive a transfer | Yes | Yes | Yes |
| Send a transfer back | Yes | Yes | Yes |
| Pay a bill | Yes | Yes | **No**, until it has `business_name` and an email |
| Make a payout | Yes | Yes | **No** — `422 KYC_REQUIRED` until it has `business_name` and an email |
| Get an account number | No — needs email | No — needs email and BVN | No — needs email and BVN |
| Limits at `TIER_1` | ₦50,000 a payment, ₦50,000 a day | the same | the same |

So, to your three bullets:

- **Can you open it with only `owner_type`, `owner_ref` and a name?** Yes for the first two
  (there is nowhere to put the name unless you use `business_name`). For
  `client_end_user_business` the wallet opens, but it cannot pay anything until it has a
  `business_name` and an email.
- **When does a payout answer `KYC_REQUIRED`?** Only for `client_end_user_business`, when
  `business_name` or an email is missing. For the other two types a payout is not checked
  for identity at all.
- **Can you add one member's email and BVN later?** Not with a plain call. The call you
  have, `POST /v1/wallets/{id}/kyc`, only works together with a request for a higher tier.
  A plain change of details is an operator action on our side
  (`PUT /v1/admin/wallets/{id}/kyc-profile`). Tell us if you need a call of your own for
  it.

**Which type it should be is not an engineering choice.** Our own rule is that a wallet
holding *other people's* money is `client_end_user_business`, so that the money is kept
apart at the bank partner and not mixed with ours. A group's wallet holds other people's
money. But that type was built for a registered business, and a sub-account is opened at
the bank partner in its name. Whether a building's tenants can be given one, and under
what name, is part of question 4. **[CONFIRM — Compliance]**

**If it is `client_end_user_business`,** your question about the sweep:

- A transfer into it is credited on our ledger **at once**. You will see the balance.
- The matching move at the bank partner (our pool to the group's sub-account) is queued at
  the same moment and normally runs within seconds.
- **A share can be returned before that move completes.** A transfer back is never held.
- **A bill or a payout before it completes** waits up to 10 seconds for the move to
  finish. If it has not, the call is refused with `SUBACCOUNT_SYNCING`. Try again shortly.
- If the wallet has no `business_name` and email, that move cannot run at all, and bills
  and payouts are refused until it has them.

**One member's details: are they enough?** The software would accept them. Whether one
member may stand for the others is question 4. We do not need the other members' details
for the software to work. **[CONFIRM — Compliance]**

**Use an `owner_ref` nobody else could choose.** It must be unique across *all* our
clients, not only yours. `group:<your id>` could collide with another client's.
Something like `taskiem:group:<your id>` is safer.

### 3. If a member moves out, can the wallet pass to another member?

- **The details can be replaced.** A new email and BVN overwrite the old ones. Today that
  is an operator action on our side (see 2).
- **The `owner_ref` and `owner_type` cannot be changed.** There is no call for it.
- **If an account number or a sub-account was already opened at the bank partner, it keeps
  the first person's details.** We found nothing that updates it. **[CONFIRM — Engineering
  to test]**
- **A second wallet and a transfer of the balance is allowed by the software**, but it
  needs a different `owner_ref` (for example `…:<your id>:2`), because one `owner_ref` and
  currency can have only one wallet. The transfer itself is an ordinary one: both wallets
  under your client, no fee.

### 4. Whose money is it while it waits?

**For Compliance. We have nothing to add from Engineering**, except the facts they will
need:

- In the two pooled types, the money sits in our main account at the bank partner,
  together with other customers' money, and only our ledger says whose it is.
- In `client_end_user_business`, it sits in a sub-account of its own at the bank partner.
- The software sets **no longest time and no largest balance** for money to stay in a
  wallet. Only what leaves in one payment, and in a day, is limited (question 5).
- The software does **nothing** when the person whose details are on a wallet dies or has
  another account frozen. A wallet can be frozen only by us, by hand. Note also that a
  transfer *into* a frozen or closed wallet is not refused today.

**[CONFIRM — Compliance, all four of your points]**

### 5. Which tier, and how is it raised?

The limits today, for money going **out**, in NGN:

| | `TIER_1` | `TIER_2` | `TIER_3` |
| --- | --- | --- | --- |
| `client_end_user`: one payment / one day | ₦50,000 / ₦50,000 | ₦200,000 / ₦300,000 | ₦1,000,000 / ₦5,000,000 |
| the two business types: one payment / one day | ₦50,000 / ₦50,000 | ₦500,000 / ₦1,000,000 | ₦5,000,000 / ₦10,000,000 |

These are marked in our own records as not yet confirmed by Compliance. **[CONFIRM —
Compliance to ratify the numbers]**

- **Can a group's wallet start higher? What does `TIER_2` need?** **[CONFIRM — Compliance.]**
  We are not answering this from the software, because what the API accepts today and what
  our policy requires are not yet the same thing. Please do not set `initial_tier`, or ask
  for a higher tier, on a group's wallet until we confirm.
- **Transfers in** are not limited.
- **A transfer back** is checked against the one-payment limit **and** against the day's
  limit. It does not add to the day's total. So at `TIER_1` a single return above ₦50,000
  is refused, and returns of ordinary shares are not.
- **A bill** is checked the same way. At `TIER_1`, a bill above ₦50,000 is refused. Our
  letter of 5 December said bills count toward the day's total like payouts. Please plan
  as if they do; today only payouts add to it, and we expect to correct that.
- **The exact error code.** For a payout or a transfer: HTTP 422 with
  `EXCEEDS_SINGLE_TXN_LIMIT`, `EXCEEDS_DAILY_LIMIT`, or `CLIENT_LIMIT_EXCEEDED` (a limit
  on your whole client). `LIMIT_EXCEEDED` is never sent.
  **For a bill it is wrong today:** HTTP 400 with code `INTERNAL_ERROR`, and the real
  code only inside the message text. The same happens when a bill is refused for missing
  details or `SUBACCOUNT_SYNCING`. That is our fault to fix. Please do not build on it.
  **[CONFIRM — Engineering to fix and give a date]**

---

## Electricity

### 6. Does a payment now carry the prepaid token?

**No, not yet.**

- `fulfillment_token` **is** on `GET /v1/bills/payments/{id}` and on
  `wallet.bill.completed`, inside the `payment` object. The field is built.
- **No real purchase fills it.** We still have not seen where Flutterwave puts the token
  in a real response, so we do not read it. Our second supplier's token is read only when
  we ask it again about a payment, and we never ask again about one it already called
  delivered.
- **Units:** there is no field. We do not read or store them.
- **SMS:** we send the supplier the meter number and no phone number. We cannot tell you
  whether the electricity company sends an SMS, or to whom.

Please keep not promising a token on screen. **[CONFIRM — Engineering: date for the first
real prepaid purchase, which is what unblocks this]**

### 7. What will the provider's fee be, and where will you read it?

- **Today the wallet is debited exactly the bill amount.** Nothing is added.
- **There is no fee on the plan yet.** No `fee_kobo`, and no call that quotes one. We
  promised it on the plan listing; it is not built.
- How much, from when, and how much notice: **[CONFIRM — commercial]**

We agree it has to be on the plan before people pay. We will not start charging it before
it is there.

### 8. Is it ready for real customers?

What only our operations people can tell you: **[CONFIRM — Operations, each point]**

- whether a real prepaid meter has been bought for in production, and the units loaded;
- whether the balances are funded, and who you call when one runs low;
- the least and the most one payment may be, for each company.

What the software says:

- **Companies.** With our second supplier: EKEDC, AEDC, PHED, IBEDC, EEDC. With
  Flutterwave: whatever its own list returns that day. Use `GET /v1/bills/billers` for the
  live list, not this letter.
- **Least and most.** We hold no such figures per company and enforce none. Our only rules
  are the wallet's limits (question 5) and a whole number of naira.
- **The meter can be checked first** with `POST /v1/bills/validate`.
- **The balance.** Flutterwave bills and Flutterwave payouts draw on the same balance. Our
  low-balance alarm is checked once a night, not live.

### 9. Does `failed` now always mean refunded?

**In the current code, yes: the refund is posted first, and only then is the payment
marked `failed`, and only then is the event sent.** Every way a payment can fail goes
through that one path. The fix is from 6 December.

Before you rely on it:

- **Is it live in production?** **[CONFIRM — Operations]**
- **Payments that failed before the fix** may still read `failed` with no refund. We have
  a tool that finds and refunds them. Whether it has been run: **[CONFIRM — Operations]**
- **The rule is about `failed`. It is not about `pending`.** We know of a rare case where
  a payment can stay `pending` and not move. If a payment has been `pending` for more
  than an hour, tell us; do not treat it as failed and do not treat it as paid.
- On 2 January we also fixed a case where one failure could send `wallet.bill.failed`
  twice. The money was always returned once. Use `bill_payment_id` so a second event for
  the same payment changes nothing on your side.

---

## Later: paying without a wallet

### 10. Can a share be paid by bank transfer, and given back?

**It can be paid. Giving it back by itself is not certain, for the reason in the first
point.**

- **A one-time number needs an email on the wallet** (and a BVN too, for the two business
  types). So the answer to question 2 decides this: a group's wallet with no details
  cannot have one.
- **Does every credit name the payer?** **No, we cannot promise it.** We pass on what the
  bank partner gives us: on `wallet.credit.posted` as
  `payer: { name, bank_name, bank_code, account_number }`, and in transactions as
  `counterparty`. Each of those is left out when the partner did not send it. We do not
  know which banks leave them out. **[CONFIRM — Operations: check real credits]** You
  must plan for a share that cannot be returned without asking the person for their
  account.
- **Is there a call to return a credit?** No. You would send a payout
  (`POST /v1/outflows`). It needs a bank **code**, which you have only if the credit
  carried one. `POST /v1/name-enquiry` confirms the account first. `GET /v1/fees` tells
  you what the payout costs the wallet.
- **The fee on the credit** is what the bank partner reports on that credit, not a figure
  we compute. Unless we have set your client to absorb it, the wallet is credited the
  amount less that fee. **[CONFIRM — Operations: Taskiem's setting]**
  **None of it is returned** when the money is sent back, and the payout back has its own
  cost. The rate and the rounding are the partner's: **[CONFIRM — Operations: 1.4% to at
  most ₦2,000, and the rounding]**
- **More, less, late, or twice.** Our software credits whatever arrives. It does not
  compare it with the `amount` of the number, it does not stop after 30 minutes, and a
  second payment is credited a second time. One of our bank partners refuses a wrong
  amount itself and returns it to the sender, which you see as `wallet.credit.rejected`.
  For Flutterwave we do not know. **[CONFIRM — Operations]**
- **`account_name`.** Yes, you may send one. The bank partner may change it or add to it;
  what we return is the name the partner gave back.
- **Money taken back after it landed** (`wallet.credit.reversed`). It is taken out of the
  wallet even if that makes the balance negative; nothing is held back against it. We
  have no figures on how often or how late. **[CONFIRM — Operations]** For a group this
  matters: if a share is taken back after the bill was paid, the wallet is short.
- **A payment you cannot see.** Ask us, with: the wallet id, the account number, the
  amount, the time, the payer's bank and name, and the bank's session or reference number
  from the payer's receipt.

---

## If question 1 is "no"

**Collecting every share at once is easier for the software**, because no money waits. It
does not remove the question of whose wallet holds it for that minute; it only makes the
minute short. **[CONFIRM — Compliance]**

What we can say:

- **Our "spend from several wallets" call does not fit.** It spends from several wallets
  of **one** owner, not from many people.
- **Your own operating account** is the natural candidate for the minute. We have not yet
  checked that a user's wallet may transfer into it, or that a bill can be paid from it.
  **[CONFIRM — Engineering to test]**
- Done as separate calls, it is not all-or-nothing: if the fifth share fails, you return
  the first four. That is the same work as returning an incomplete bill.

---

## What we owe you after this letter

1. Compliance's answers to 1, 2, 4 and the tier questions in 5.
2. The bill error codes fixed (5), with a date.
3. The first real prepaid purchase, and then the token and the units (6).
4. The fee on the plan, before any fee is charged (7).
5. Operations' answers on production (8, 9) and on real credits (10).
6. A test of the operating account as the holder for the second way.

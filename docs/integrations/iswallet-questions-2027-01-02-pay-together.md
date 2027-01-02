# A wallet for a group, and electricity: questions from Taskiem

**From:** Taskiem · **To:** iswallet Engineering, with Compliance for questions 1 to 4 · **Date:** 2 January 2027

Status: **answered in draft** ([iswallet's answers](iswallet-answers-2027-01-02-pay-together.md)); the final letter is awaited. What it settles is in [the plan](../spec/pay-together.md) §3.2.

---

## The short version

We want to let a group of people pay one bill together: eight flats in a building buying light for one meter. Each pays a share from their own Taskiem wallet. When all have paid, the bill is paid. If it is not complete, everyone gets their money back.

So money from several people must wait in one place for a few days. We ask for three things:

1. **May a group have a wallet of its own, and what do you need to open it?** (1 to 5)
2. **Is prepaid electricity ready for real customers, with the token in the API?** (6 to 9)
3. **Can a share paid by bank transfer be given back?** (10, needed later)

**Questions 1, 2, 4 and 6 stop us.** We will not collect real money before they are answered. A short "yes", "no" or "not yet" to each is enough to start.

## What we would do

| Step | Call | Notes |
| --- | --- | --- |
| The group's first bill opens its wallet | `POST /v1/wallets` | `owner_ref` is `group:<our id>`, NGN, one for each group |
| A member pays their share | `POST /v1/transfers` | From their `client_end_user` wallet to the group's. Same client |
| All have paid, light | `POST /v1/bills/payments` | From the group's wallet |
| All have paid, a plumber | `POST /v1/outflows` | From the group's wallet, after two members agree |
| Not complete | `POST /v1/transfers` | Each share back to the wallet it came from, in full |

- Nobody can withdraw from the group's wallet. Money leaves it only for the bill the members saw, or back to who paid.
- We keep our own record of whose money is in it, for every bill, and check its sum against your balance every day.
- We expect money to wait from a few minutes to about two weeks. A bill left incomplete goes back by itself 7 days after its last day.
- Typical amounts: ₦20,000 to ₦200,000 for a bill, shared by 4 to 30 people.

---

## The group's wallet

**1. May a group of people have its own wallet on iswallet?**
It is not a company and has no registration: tenants of one building, a family, a street.

**2. Which `owner_type` should it be, and whose details do you need?**
Your guide of 27 October offers three. None fits exactly:

| `owner_type` | Fits | Does not fit |
| --- | --- | --- |
| `client_end_user_business` | It holds other people's money, kept apart at your bank partner | It asks for a business and its director |
| `client_end_user` | One person's email and BVN are enough | The money is not that person's |
| `client_end_business` | | It is for a business's own money, pooled |

**The group's wallet needs no account number.** Members pay in from their own wallets. So:
- **Can we open it with no email and no BVN**, with only `owner_type`, `owner_ref` and the group's name? Your letter of 27 October asks for them before an account number is issued. Your answer 11 of 5 December says email is needed to create the wallet too. Which is right when there is no number?
- Can such a wallet receive a transfer, pay a bill, make a payout and send a transfer back? When does a payout answer `KYC_REQUIRED`?
- If we later want `TIER_2`, or a one-time number on it (question 10), can we add one member's email and BVN then? With which call and fields?

If you do need someone's details from the start, we would use **one member's email and BVN**. Is that enough? That member may also have a `client_end_user` wallet of their own. Do you need the other members' details? We can send their names, and each one who pays from a wallet gave their email and BVN when it was opened.

If it is `client_end_user_business`: does a wallet-to-wallet transfer land in the segregated account at once, or after a sweep? Can a bill be paid, or a share returned, before the sweep?

**3. If a member's details are on it and they move out, can it pass to another member?**
Same wallet, same `owner_ref`, a new person's email and BVN. If not, we would open a second wallet and move the balance by transfer. Is that allowed, since `owner_ref` and currency allow only one?

**4. Whose money is it while it waits?**
We would like Compliance's view, which our lawyer will read too:
- May it be held this way under your licence and your bank partner's terms?
- Is there a longest time, or a largest amount, it may be held?
- Must anything be said to the members before they pay?
- If the member who opened it dies, or their account is frozen, what happens to the others' money?

**5. Which tier does it start on, and how is it raised?**
At `TIER_1` it can pay ₦50,000 at once and in a day. Many buildings' bills are larger.
- Can a group's wallet start higher, as money comes into it only from other wallets of ours?
- If not, what does `TIER_2` need? Can we ask for it through the API? (Still open from our question 9 of 4 December.)
- We take it from your answers of 5 October that transfers in and back do not use the daily limit, only the one-payment limit. Tell us if a group's wallet would differ.
- What is the exact error code when a bill passes a limit? (Also still open. We read `LIMIT_EXCEEDED`, `EXCEEDS_SINGLE_TXN_LIMIT` and `EXCEEDS_DAILY_LIMIT` as the same.)

---

## Electricity

**6. Does a payment now carry the prepaid token?**
On 21 December you asked us not to promise a token on screen until you confirm where Flutterwave puts it. For a group this is the whole point: one person's phone may get the SMS, and eight flats need the light.
- Is `fulfillment_token` on `GET /v1/bills/payments/{id}` and on `wallet.bill.completed` yet? If not, when?
- Are the units there too, and under what name?
- Does the electricity company also send an SMS, and to which number?

**7. What will the provider's fee be, and where will we read it?**
Today none is charged. When it starts, we need it **before** people pay, because each person's share is worked out from the total. Please put it on the plan, as `fee_kobo` or any name you choose. How long before it goes live will you tell us?

**8. Is it ready for real customers?**
- Has a real prepaid meter been bought for in production, and the units loaded?
- Is the Flutterwave balance that bills and payouts share funded and watched? Who do we call when it runs low?
- Which electricity companies work today, and what are the least and the most one payment may be for each?

**9. Does `failed` now always mean refunded?**
Your letter of 5 December described a payment marked failed with no refund, and later said it was fixed. Please confirm the fix is live in production. We give people their shares back on the strength of that one word.

---

## Later: paying without a wallet

Not needed for the first release, but we are planning it now, and the first answer shapes it.

**10. Can a share be paid by bank transfer, and given back?**
We would give the person a one-time number on the group's wallet (`type: "dynamic"`). If the bill is not complete, their money must go back to the account it came from.
- Does **every** credit name the payer's account number, name and bank (or bank code), on `wallet.credit.posted` and in the wallet's transactions? If not, which banks leave it out? **This decides whether money can go back by itself.**
- Is there a call to return a credit to its sender? If not, we would send a payout. What does one cost the wallet?
- Is the fee on these 1.4%, at most ₦2,000, and how is it rounded? Is any of it given back when the money is returned?
- What happens when someone sends more or less than the `amount` of the number, or sends twice?
- May `account_name` be a name we choose, such as "UNITY HOUSE LIGHT"?
- How often does a bank take back money that already landed (`wallet.credit.reversed`), and how long after?
- When a person has paid and we see no credit, who do we ask, and what do you need from us?

---

## If question 1 is "no"

We have a second way: everyone agrees first and their money stays in their own wallets. When all have agreed, we take every share at once and pay the bill within a minute. It still needs one wallet for that minute. **Would that be easier for you, and whose wallet could it be?**

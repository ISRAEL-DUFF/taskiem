# 0087: Every day's records are checked against the payment companies'

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

Taskiem learns of money from notices, and reads payments into account numbers back every 15 minutes. Neither says when a payment left a wallet that Taskiem did not ask for, when Taskiem holds one that never happened, or when a plan was paid with the wrong amount.

## Decision

1. **Once a day**, yesterday, every Taskiem wallet against iswallet and Taskiem's own plans against Paystack.
2. **Payment by payment, not by balance.** Paired by the company's id, else by amount and time. A sum that is off says nothing about where to look.
3. **It corrects nothing**, but for reading back what came in, which the look-back does anyway. A record is never changed to fit.
4. **Two looks, then one alarm for the day.** What is only late does not wake anyone, and a bad day at a company is one alarm, not one for every wallet.
5. **Finance sees amounts, times and payment ids**, and the business. A person's own wallet is not named, and no payer is.

## Alternatives considered

- **Compare balances.** Rejected: a business's money log starts when it joined, and a balance hides two mistakes that cancel out.
- **Check all the time.** Rejected: most of what differs within the hour is only on its way.

## Consequences

- Two payments of one amount close together may be paired the wrong way round. The day still adds up.
- A business's own connection to a payment company is not checked: its records there are its own.
- iswallet is asked for one list for every wallet each night.

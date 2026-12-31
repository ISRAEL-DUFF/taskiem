# 0093: Two people send a business its payment back, and it is asked for once

Date: 2026-12-29 · Status: Accepted (within the admin platform plan; the owner is still to confirm the refund policy in 1 to 3) · Amends: [0027](0027-operator-console.md)

## Context

A business can pay Taskiem twice, pay a cancelled invoice, or pay a wrong amount. Until now that raised an alarm at best, and someone refunded it on the payment company's dashboard, with nothing in Taskiem to say that it went or to stop a second person doing it again.

## Decision

1. **Support or Finance ask, and another in Finance or an Owner approves.** An Owner who is alone waits a day, as for anything that cannot be undone.
2. **Only what is owed back goes back**: what the payment brought, less what an invoice used of it and less every refund that did not fail. The database counts it, with the payment locked. A plan that was used, or that someone regrets, is not refunded this way.
3. **It goes the same day it is approved**, to where it came from.
4. **The payment company is asked once.** That it is about to be asked is saved first. When the answer is lost, Taskiem looks for the refund by its own name for it. When the company does not know it, a person says how it ended; Taskiem never asks again by itself.
5. **A refund made by hand is written down by two people too**, so the sum in 2 stays right.
6. **More than the invoice asks for may count as paid**, by one person in Finance: the business gets the plan it paid for, and only the rest goes back.

## Alternatives considered

- **Refunding a second payment by itself, with nobody asked.** Quicker, but a mistake in counting would send Taskiem's money out unseen. It can come later, once this has run for some time.
- **Keeping it as credit for the next invoice.** The business did not choose to pay ahead. Finance can still agree that with it.
- **Asking again after a lost answer.** Flutterwave has no way to say that two requests are the same one, so a business could get its money twice.

## Consequences

- Flutterwave sends back a part of a payment only when that is allowed on its dashboard.
- Refunds come out of Taskiem's balance at the payment company. One that is empty refuses them; the alarm says so.

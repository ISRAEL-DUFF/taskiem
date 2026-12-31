# 0080 — Staff raise a limit until a date, and never charge anyone

Date: 2026-12-27 · Status: Accepted · Amends: [0017](0017-plans-and-billing.md) (comps and plan changes were the CLI's and the owner's alone), [0027](0027-operator-console.md) (the console showed plans and limits, and changed neither)

## Context

A shop reaches its month's orders two days before a festival. A business needs another week to decide. Until now both needed an engineer with a command line, and a limit raised that way stayed raised until somebody remembered.

## Decision

1. **A limit is raised until a date, always.** What it was is kept with the raise (`limit_raises`), and a job puts it back. The raise is written where every limit is read (`tenant_limits`), so nothing else had to learn about raises.
2. **One person may raise a little:** at most twice what the business has without the raise, for at most 31 days. More, longer, or no limit takes a second person: an Engineer or an Owner. Counted from the limit without the raise, so it cannot be climbed in steps.
3. **A raise never holds a business back.** It ends when the plan allows as much, and when an operator or its partner sets the limit for good. A smaller raise never replaces a bigger one.
4. **Lowering takes one person.** Ending a raise early returns the business to what it has anyway.
5. **A trial gets 14 more days in all.**
6. **A plan given free ends, and the business goes back to what it had:** the plan it chose, its plan free with no end, or nothing if it had cancelled. What it had paid for, or its trial, is never cut short. Before, a comp that ended was billed at the price of the plan it was given.
7. **Nothing staff do here charges a card or issues an invoice.** A plan is changed from the next invoice, and the owners are emailed.

## Alternatives considered

- **A raise kept apart and added when limits are read.** Rejected: limits are read by the engine, by SQL functions that claim tasks and by partners' caps; one missed reader would ignore the raise.
- **Permanent changes from the console.** Rejected: a business that always needs more needs a bigger plan. The CLI still sets one for good.

## Consequences

- An upgrade of plan with money taken at once stays the owner's own, on the Billing page.
- A limit goes back up to a minute after its day ends, and other processes see it within their limits cache (about a minute more).

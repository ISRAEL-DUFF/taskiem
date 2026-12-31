# 0092: Staff cancel an invoice of Taskiem's only for something in its place

Date: 2026-12-29 · Status: Accepted (within the admin platform plan; finance signs off on the invoices) · Amends: [0027](0027-operator-console.md)

## Context

Finance must close a month from the console. Invoices could be read only on each business's own page, a wrong one could not be corrected, and none said who issued it. The role that answers the console's other lists is kept from reading any amount of money, on purpose.

## Decision

1. **A database role of its own reads plans and invoices** (`taskiem_revenue`). No login is a member of it, its functions answer staff only, and it cannot read who an invoice is addressed to, a card or a payment's details.
2. **An invoice is never changed or deleted.** An unpaid one can be cancelled; a paid one is corrected by a credit note.
3. **Cancelling one that is owed says what follows**: a new invoice for the same time, or the end of the plan. An unpaid plan with no invoice could never be paid.
4. **One person in Finance does it.** No money moves, the business owes less or the same for longer, and it is told.
5. **Each invoice keeps who it was from** when it was issued. Finance gives the name, address and tax number in the console; nothing is made up while they are missing.

## Alternatives considered

- **Letting the existing role read amounts.** It answers dozens of functions, and one mistake in any would show what businesses pay.
- **Changing an invoice in place.** The business and its accountant may have it already, and two papers with one number would differ.

## Consequences

- Until Finance gives the company's details, invoices are not proper tax invoices. The console says so.

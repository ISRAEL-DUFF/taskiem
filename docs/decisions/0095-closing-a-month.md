# 0095: A month's VAT is shown by issued and by paid, and closing a month keeps its figures

Date: 2026-12-29 · Status: Accepted (within the admin platform plan; which of the two Taskiem's VAT return goes by is its accountant's to say) · Amends: [0027](0027-operator-console.md)

## Context

Finance closes each month and gives an accountant what Taskiem invoiced, was paid and charged as VAT. An invoice may be paid, cancelled or given back in a later month than the one it was issued in.

## Decision

1. **Two counts, side by side.** Invoiced goes by the day an invoice was issued, Paid by the day it was paid. Both take off the credit notes of the month. Taskiem does not say which is right for its VAT return.
2. **What happens later counts later.** An invoice cancelled in a later month is taken off in that month (`invoices.voided_at`), so a month that is over keeps its figures. Those cancelled before this was kept are taken off in their own month.
3. **An invoice nobody owes is not counted.** One for a plan a business only began to pay counts once it is paid, on that day.
4. **Money is counted apart**, by payment company and currency, before its fees. A refund counts in the month it is known to have gone.
5. **Closing keeps the figures, and stops nothing.** One person in Finance closes a month that is over, with a note. If a figure is different later, the page says so, and the month can be closed again. Every closing is kept.
6. **Files name the business and nothing more of it**: no email address, card or bank account. Each download is in the record.

## Alternatives considered

- **Refusing changes to a closed month.** A payment that comes in must be recorded whatever Finance has closed. The figures barely can change, and saying so is enough.
- **Two people to close.** It moves no money and undoes nothing.

## Consequences

- An invoice that is never paid stays in Invoiced until it is cancelled. Bad debt is the accountant's to treat.
- What the payment company keeps is not here: take it from its own statement.

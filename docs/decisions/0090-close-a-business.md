# 0090: A closed business is removed after 30 days, but for its books

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md) · Finishes: [0033](0033-data-tables-on-xenibase.md), item 7

## Context

A business that ended stayed on Taskiem for ever: suspended at most, with its customers' names and numbers. An owner could not delete their account while they owned one. Decision 0033 promised that its data tables go when it does, and nothing did that.

## Decision

1. **An Owner agrees, and it stops at once**, as when it is suspended. That can be undone for 30 days, so a lone Owner does it at once too ([0082](0082-one-owner-acts-alone.md)). Those who run it are told that day, and a week before the end.
2. **Not while money is in it**: a wallet with money, one that does not answer, a payment that has not ended. It is looked at again on the day, and its data waits as long as that is so. Nor while it has businesses under it, or a lawful request about someone in it is open.
3. **After 30 days its rows are deleted from every table but the kept ones**, its data tables' project is deleted, and every key of its is destroyed. There is no copy.
4. **Its books stay**: money in and out, invoices, receipts, bills, orders and purchases, which the law has a business keep; Taskiem's own record of it; and its messages in a chat with another business, which has them too. The people in them were sealed under keys that are destroyed, so no customer's name or number in them can be read again.
5. **Each table says which it is.** One role, `taskiem_closing`, which no login is a member of, may delete from the tables that go. [`closing_kept.tsv`](../../engine/db/closing_kept.tsv) lists the others with a reason. A test fails for a new table that is in neither.

## Alternatives considered

- **Removing everything, books too.** A tax office may ask the owner for six years of them, and Taskiem for its own invoices.
- **Destroying the keys only.** What is not a person's (products, prices, pages, workflows, table rows) is not sealed under them.
- **Letting an owner close it alone, in the app.** Worth having later. Someone who took over their phone could then close it, so it needs the same wait.

## Consequences

- An owner whose business was closed and removed can delete their own account.
- The address of its page stays taken, so that nobody can stand where its customers knew it.
- Runs archived earlier stay in the archive as long as its bucket keeps them ([operations](../operations.md)); the personal data in them is unreadable with the keys gone.
- Files in a storage project of the business's own stay there: Taskiem only loses its way in.

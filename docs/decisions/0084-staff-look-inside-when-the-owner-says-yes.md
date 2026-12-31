# 0084: Staff look inside a business only when its owner says yes

Date: 2026-12-28 · Status: Accepted (agreed by the founder) · Amends: [0079](0079-what-staff-see-of-a-business.md) (never contents), [0027](0027-operator-console.md)

## Context

What staff see of a business says that something went wrong and of what kind (0079). It answers most questions. Some it cannot: "the address on this order is right, so why was it refused?" Staff then asked for pictures of the screen, which show more than the question needs and leave no record.

## Decision

1. **The owner says yes, first and each time**, in the app, on the web, or on WhatsApp or Telegram. A member who is not an owner cannot, nor can an API key.
2. **One part, one person, 24 hours**: orders, customer messages, invoices and payments, or workflow runs; for whoever asked; read only.
3. **A reason the owner reads as it is written.**
4. **Every page is checked against the yes as it is opened**, and written in the business's own log in the same transaction. The owner sees what was opened, and ends it at any time.
5. **Some things stay hidden even then**: passwords, PINs, codes and keys, and full account and card numbers.
6. **A school is never opened.** Children's names are in its messages, invoices and runs, and hiding them all reliably cannot be promised.
7. **No exception for an urgent case.** Staff call the owner.
8. **The database holds it**: only an owner's answer opens one, for a day at most, and a look needs an open one.

## Alternatives considered

- **Logging in as the business.** Rejected in 0079: staff could act as someone else.
- **One yes for the whole business.** Rejected: a question about one order would open every customer's messages.
- **A way in without the owner, reported afterwards.** Rejected: the promise would be worth nothing on the day it matters. What the law requires has its own path (lawful requests).
- **Hiding pupils' names in a school instead of refusing.** Rejected: a name typed in a message is a word like any other.

## Consequences

- An owner who cannot be reached means a question that waits.
- Hiding what is secret in free text goes by its shape (a run of ten digits, "PIN is"), so an account number typed in an unusual way could be seen, and a ten-digit order number is hidden.
- Photos and voice notes cannot be opened: the business describes them.

# 0094: Some of a paid invoice is given back as credit by one person, or as money by two with a credit note

Date: 2026-12-29 · Status: Accepted (within the admin platform plan; how much may be given back, and when, is the owner's refund policy, still to be confirmed) · Amends: [0027](0027-operator-console.md), [0093](0093-sending-payments-back.md)

## Context

An invoice that was paid is never changed. Yet a business can be charged for extra use it should not pay for, or be owed something for days Taskiem was down. 0093 sends back only what was never owed. The accountant needs a paper for anything taken off an invoice, since VAT was charged on it.

## Decision

1. **As credit, one person in Finance.** It comes off the business's next invoice, before that one's VAT. The VAT follows by itself, no money moves, and no paper is needed.
2. **As money, two people**, as in 0093: Support or Finance ask, another in Finance or an Owner approves. It has a **credit note** with a number of its own (`TKM-CN-2026-000001`, with no gap) and the invoice's rate of VAT, sent to the owners as a PDF.
3. **Never more than was paid.** What an invoice has left, before VAT, is the same sum for both ways; one line of it, such as extra use, never more than that line. All the notes of an invoice together have exactly its VAT.
4. **A credit note is written once.** The app may add one, and nobody may change or delete it. One given by mistake is not taken back here: the business is asked for the money.
5. **The money of a note is a refund of the payment that paid the invoice**, so all of 0093 holds for it. When it does not go, it is owed, with an alarm, until it is sent again.
6. **An invoice that is not paid gets no credit.** It is cancelled for another, and lines for extra use can be left out of that one.
7. **Staff remind a business once a day at most**, Taskiem's own reminders counted. They see what each email was about and to how many addresses it went, never which.

## Alternatives considered

- **Credit notes for credit too.** The next invoice would then have to show the credit after its VAT, or the VAT would come off twice.
- **Two people for credit as well.** Credit cannot leave Taskiem, is in the record with a reason, and the owners are told.
- **Ending the plan when all of its invoice is given back.** Someone who was let down by a bad week still wants their plan. Ending it is its own step.

## Consequences

- Credit waits for the next invoice: up to a year for a business that pays by the year.
- A plan whose invoice was given back in full still counts as paid when it is moved up, and its unused days count towards the new one.

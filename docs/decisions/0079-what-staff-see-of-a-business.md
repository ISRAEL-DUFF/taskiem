# 0079 — Staff see how a business is doing, never what is in it

Date: 2026-12-27 · Status: Accepted (agreed by the founder on 2026-12-28) · Amended by: [0084](0084-staff-look-inside-when-the-owner-says-yes.md) (contents, when the owner says yes) · Amends: [0027](0027-operator-console.md) (point 6: the console showed a tenant's plan, limits and usage only)

## Context

A person writes to Support: "my customers can't order", "my withdrawal has not come". With only a plan and usage counts on the page, staff had to ask an engineer to read the database, which shows far more than the question needs and leaves no record of what was looked at.

## Decision

1. **States, dates, counts, sums, kinds of error, public addresses and owners' names.** That is what a business's page in the console shows, for selling, money, schools, automation, channels and team.
2. **Never contents.** Not a message, an order, a customer invoice, a run's data or a workflow; not the name of a customer, a member who is not an owner, or a pupil; not a secret, a card or an account number. A test puts such names in a business and fails if the page holds one.
3. **Children are counted, never named.**
4. **A person's own money space is not a business.** It is not listed or found, and its page shows its status alone. (Phase 4: Finance also see, on the person's account, whether the wallet has a number, and how many withdrawals wait or failed.)
5. **What Taskiem bills a business** is for Owners, Support and Finance.
6. **Part of a name, or the whole of anything else.** A page address, website, WhatsApp number or wallet account number finds a business only when it is typed whole, so nobody can browse by them.
7. **The same figures as the business's own.** Sales, orders and wallet money come from the code behind its own pages. They are read in that business's own scope. Only the search reads across businesses, through one definer function.
8. **Every look is recorded** in the platform audit chain, and the privacy notice says that staff can look.

## Alternatives considered

- **Logging in as the business.** Rejected: staff would see everything and could act as someone else, and the business's own log would name the wrong person.
- **Asking the owner's permission each time.** Rejected for these figures: someone who cannot sign in cannot give it. It stays right for anything that shows contents, which the console does not do.
- **A reason before each page.** Rejected for a business, whose page names only its owners. Finding a person asks for one.

## Consequences

- A question about one order still needs the owner to read it out, or send a picture.
- New cards follow the same rule: say how many, since when and what kind, and stop there.

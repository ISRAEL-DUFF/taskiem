# 0081 — Finding a person takes their whole number, and a reason

Date: 2026-12-28 · Status: Accepted (from the approved plan) · Follows: [0079](0079-what-staff-see-of-a-business.md)

## Context

"The code does not come" is the commonest thing people write. Answering it needs the person's account: which number it has, when a code went out and by what way, whether it is locked. A person is not a business: an account shows someone's name, number and where they work.

## Decision

1. **The whole of a phone number, an email or an id.** Never a name, and never part of anything.
2. **Masked until a reason is given.** A search shows enough to know it is the right account. Opening asks why, and the reason is on the platform's record with who and when.
3. **Sixty searches an hour for each staff member,** so numbers cannot be tried one after another.
4. **What was typed is not kept.** It travels in the body of a request, never in an address, and the record holds only the account it found.
5. **How they sign in, never what they sign in with.** Kinds, times and locks; no code, password, PIN, key, internet address or device name.
6. **Their money and chats stay theirs.** The page says that a money space exists and its status.
7. **Support, Finance, Moderators and Owners.** Engineers find businesses, not people.

## Alternatives considered

- **Search by name.** Rejected: it lets staff look up someone they know.
- **A reason before each search.** Rejected: a mistyped number would ask again, and the masked result gives little away.

## Consequences

- Someone who wrote with another number than the one on their account is not found: staff ask which number they sign in with.
- Signing someone out everywhere, helping them recover an account and closing one are later steps, each with a passkey.

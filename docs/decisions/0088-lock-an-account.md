# 0088: One of the staff can lock someone's account; two unlock it

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

A phone is stolen, or someone tricks a person out of a sign-in code. Until now staff could do nothing while the thief used the account: there was no way to sign it out, and a code to the stolen phone signed it in again.

## Decision

1. **One person locks, at once.** Support, a Moderator or an Owner, with a reason and a passkey. Locking the wrong account costs its owner some hours; not locking the right one can cost them their money.
2. **Two people unlock**: who asks, and an Owner. A lone Owner does it at once ([0082](0082-one-owner-acts-alone.md)).
3. **The database refuses, not each way of signing in.** A trigger refuses a session, a new password or a new email for a locked account, and the functions that read a session, an API key or a linked chat find nothing. A way of signing in added later is covered without knowing of locks.
4. **Payments out of their own wallet go on hold with it** ([0085](0085-payments-out-on-hold.md)). Those of a business they own do only when whoever locks it says so, since others work there.
5. **Nothing is lost.** Passkeys, password, PIN and linked chats stay as they were, and work again after unlocking. Replacing them is recovery, not unlocking.
6. **The person is told** on every contact they had, with where to write. Their businesses' logs say that they were locked and by whom, and not why: the reason is about a person.
7. **Staff can remove a payment PIN and fingerprint keys**, and never set one.

## Alternatives considered

- **Only ending the sessions.** Whoever holds the phone signs in again within a minute.
- **A new user status.** Every query that asks for `active` would treat a locked owner as gone: their orders, messages and duties would stop, and some of it could not be undone.
- **Holding every business they own.** One stolen phone would stop the salaries of twenty people.

## Consequences

- Someone who persuades staff can lock a stranger out for some hours. Every lock has a name and a reason on it, the person is told, and Home counts those that stand.
- Automations the person made for a business go on, since they belong to the business. API keys they made stop until the account is unlocked.
- On WhatsApp and Telegram a locked person gets one answer, that the account is locked, and nothing else.

# 0089: An account is recovered by two people, after 72 hours

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

Someone who loses their phone and has no email or passkey on their account could never come back to it. Letting staff change a number would fix that, and would give a thief who tells a good story the account and its money.

## Decision

1. **Two proofs, and two people**: who asks, and an Owner. A lone Owner does it alone ([0082](0082-one-owner-acts-alone.md)), and at once: the wait below is longer than theirs. The kinds of proof are written down, never a document.
2. **The account is locked first** ([0088](0088-lock-an-account.md)), so that a thief gains nothing while it is decided.
3. **Every contact the account had is told, and any of them can stop it for 72 hours**, with a link that needs no sign-in. They are told again a day before the end.
4. **The new number says yes** from a link sent to it. Without it, nothing happens.
5. **Everything that signed in or paid before ends with it**: sessions, passkeys, password, authenticator, PIN, fingerprints, chat apps, phones, and API keys made since 30 days before the lock.
6. **Payments out wait 72 hours more**, while money still comes in.
7. **A recovery that was stopped can be tried again with only the confirmed email able to stop it**, since the thief may be who holds the phone. It is refused without a confirmed email, and for a first try.
8. **Staff stop one alone, and never set a password, a PIN or a passkey.**

## Alternatives considered

- **Moving the number at once, and telling the person after.** By then the money is gone.
- **Asking the old contacts to agree.** Someone who lost their phone would never get back in.
- **Ending every API key.** A business's website and programs would stop because an owner lost a phone. A thief had the account only since shortly before the lock.

## Consequences

- Getting back in takes three days, and paying out six. Someone who still has an email or a passkey does not need it.
- A thief with the stolen phone can stop the first try. That costs a day, not the account.
- The old number's owner reads a notice about an account that is not theirs, when the number was given to someone else. It names nobody.

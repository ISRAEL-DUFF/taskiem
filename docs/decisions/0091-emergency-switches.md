# 0091: One person switches a thing off for everyone, and two switch it back on

Date: 2026-12-29 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md) · Beside: [0085](0085-payments-out-on-hold.md)

## Context

When a provider charges twice, a model answers nonsense or a flood of false accounts comes in, the only way to stop it for everyone was to change the server's settings and deploy. That takes an engineer at a computer, and stops more than is meant.

## Decision

1. **Four things can be switched off** in the console: new accounts, publishing, AI, and one connected service at a time. Payments out keep their own holds.
2. **One Engineer or Owner switches off the first three at once.** A connected service takes two, as it stops businesses' work in the middle. Anything back on takes two. An only Owner does each at once ([0082](0082-one-owner-acts-alone.md)): all of it can be undone.
3. **A connected service is stopped where calls leave**, in the egress guard, so that no part of Taskiem can go round it. The worker asks before that, so that a step waits rather than spends its tries.
4. **Steps wait a day at most, and payments not at all.** A payment that leaves by itself hours later is worse than one that failed and says so.
5. **What was off stays off when the database cannot say.** A process that never had an answer takes it that all is on: a switch must not be a new way for everything to stop.

## Alternatives considered

- **Failing the steps at once.** An hour's pause would leave thousands of runs for businesses to start again by hand.
- **Refusing what the service sends.** Senders give up after some tries, and money that came in would go unrecorded.
- **Writing to every business.** It takes hours, and it would often be over by then. The status page is for that.

## Consequences

- A business sees a step that waits, but not why, unless it reads the status page.
- A new part that calls a service uses the egress guard with the purpose `connector:<id>`, and is stopped with the others.

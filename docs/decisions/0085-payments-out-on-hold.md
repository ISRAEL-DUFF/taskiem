# 0085: Payments out can be stopped while money in is recorded

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

When an account is taken over, or iswallet starts to misbehave, someone must stop money leaving within a minute. The only stop there was, suspending a business, also refuses the messages that say a customer paid. The money then arrives and is not recorded, and nothing could stop everyone's payments at once.

## Decision

1. **A hold of its own**, on a business, a person, or everyone; for Taskiem wallets, or for all payments.
2. **Asked at the last moment.** Every step that sends money asks right before it writes that it will send, in the same transaction, so it does not matter what started it. Starting a payment by hand asks too, only so that nobody approves one that will not go.
3. **One person puts it on, two take it off** ([0082](0082-one-owner-acts-alone.md) for a lone Owner).
4. **A payment that is stopped fails, and is not kept for later.** When the hold ends, days may have passed and the reason to pay may be gone. Whoever wants it sends it again.
5. **One already sent is left alone.** If its answer was lost it may have been paid: it is looked up, and never failed or sent again while the hold stands.
6. **Those whose money it is are told**, without the reason, which the business reads in its audit log. A person has no such log and is told to write to support.

## Alternatives considered

- **Letting money be recorded for a suspended business.** Rejected: a suspension is meant to stop all work, and would come to mean two things.
- **Queueing what is stopped and sending it at the end.** Rejected: hundreds of old payments would leave in one minute, some already paid another way.
- **Turning off Taskiem's key at iswallet.** It stops money in being read as well, and only for wallets.
- **Refusing only at the buttons.** Rejected: schedules, workflows and chats would go on paying.

## Consequences

- A new payment company must say which of its actions send money. A test over every connector fails when one named like a payment says nothing (`connectors/builtin/payouts_test.go`).
- A plain web request or a program in a business's own workflow is not recognised as a payment.
- A weekly sweep that falls under a hold is skipped until its next day.

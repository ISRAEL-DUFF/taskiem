# 0082 — One Owner acts alone, and waits a day for what cannot be undone

Date: 2026-12-28 · Status: Accepted (agreed by the founder) · Amends: [0078](0078-staff-roles-and-two-people.md) (points 4 to 6), [0069](0069-people-chatting-with-people.md) (point 11: a second operator approves a lawful request)

## Context

Taskiem has one Owner. Under 0078 the console refused what takes two people until a second Owner was added from the server's command line. The founder is the only Owner for now, and wants the console to do everything without the command line.

## Decision

1. **An Owner with nobody to approve for them acts alone**, with a passkey and a reason.
2. **What can be undone happens at once.** What cannot (settling a payment, sending money or a paid invoice back, deleting an account, publishing the terms or the privacy notice, answering an authority) waits 24 hours and then goes through by itself. Closing a business and replacing its owner are done at once too: each has a longer wait of its own, in which it can be undone or stopped ([0090](0090-close-a-business.md)). The Owner can stop it until then. Anyone whose role approves it may do so sooner.
3. **They are emailed straight away**, each time.
4. **New staff approve nothing in their first 24 hours**, nor for 24 hours after being given a role they did not have.
5. **Two people again by itself**, once a second Owner has signed in and is past their first day.
6. **Nobody makes themselves alone quickly.** An Owner turned off, or whose passkey was reset, counts for 24 hours more, and is told. A new Owner turns no other Owner off in their first 24 hours.
7. **The database holds it**: who is alone, the day's wait, the first day.

## Why this is safe enough

0078 feared a stolen session and one tricked passkey prompt. With one Owner that is still the risk, and two people cannot answer it. Time does: whatever would hurt for good leaves a day in which the real Owner has an email and can stop it, and an account someone adds with a stolen passkey can neither approve nor turn the Owner off for a day.

## Alternatives considered

- **Require a second Owner.** Rejected: there is nobody to be one yet, and a pretend one is worse than none.
- **No wait.** Rejected: one stolen passkey would settle payments and delete accounts at once.
- **A wait for everything.** Rejected: inviting a colleague would take a day, and it can be undone in a minute.

## Consequences

- Without email set up, nobody is told; Requests still shows what waits.
- Each new kind of request says whether it can be undone (`forGood` in `api/ops_requests.go`).

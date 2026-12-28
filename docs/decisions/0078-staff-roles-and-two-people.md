# 0078 — Staff have roles, and what is hard to undo takes two of them

Date: 2026-12-27 · Status: Accepted (agreed by the founder on 2026-12-28) · Amended by: [0082](0082-one-owner-acts-alone.md) (one Owner) · Amends: [0027](0027-operator-console.md) (points 2 and 4: accounts "made by the CLI only", a session of one hour, and the alternative "let the console manage operators")

## Context

Support and finance people join Taskiem in the next six months. Every operator could do everything the console does: suspend a business, read a reported chat, answer a lawful request, read the audit chain. Decision 0027 kept accounts in the CLI so that a stolen operator session could not make another operator. That also means someone with database access must be found to add a person, or to turn one off the day they leave.

## Decision

1. **Seven roles**: Owner, Support, Finance, Moderator, Engineer, Content, Read-only. A person has one or more, kept on their account (migration 01930), and may do what any of them allows. Owners may do everything.
2. **Closed by default, in one table.** Every console route names the permission it needs (`api/ops_roles.go`), and a permission names its roles (`engine/ops/roles.go`). A route that names none is Owners' only, and a test fails until it names one. The roles are read with the session on every request, so a change holds from the next click. A refusal is recorded.
3. **Lawful requests are Owners' only**, and still take two.
4. **Two people for what is hard to undo.** One table keeps every such request: what is asked, by whom, why, and who agreed (migration 01940). Nobody approves their own. It lapses after 7 days. The change is made in the same transaction as the approval, by the code that would have made it directly. Lawful requests keep the flow they have.
5. **Owners manage staff in the console.** Inviting someone and changing roles need a second Owner, and nobody changes their own. Turning someone off takes one Owner and ends their sessions at once: making things safer never waits. Nobody turns themselves off, and the database takes one such change at a time, so the console always leaves an Owner.
6. **The CLI stays** for the first Owner, for a lost passkey, and for when no second Owner can be reached. It needs database access, and it is recorded.
7. **A session lasts four hours** (at most eight). Every change still asks for the passkey.

## Why this is as safe as before

0027 refused staff management in the console because a stolen session and one tricked passkey prompt would be enough to make an operator. Now they are not: a second Owner, with their own passkey, has to agree to a request that names who, which roles and why. The enrolment link goes to the invited person's email, not to either Owner.

## Alternatives considered

- **Permissions chosen person by person.** Rejected: nobody can say what forty ticks mean, and nobody reviews them.
- **Roles checked in the database.** Rejected as the first line: the application has one database role for the CLI, the console and tenants. The rules that would hurt most if the API were wrong are in the database: nobody approves their own request or decides about themselves, only an Owner approves a change to the staff, and an Owner always remains.
- **One Owner is enough to invite.** Rejected: that is the attack 0027 was about.

## Consequences

- Two Owners are needed before the console can invite anyone.
- Everyone who had an account becomes an Owner, and is given less by hand.
- Rolling back past migration 01930 gives everyone active full access again, and going forward once more makes each an Owner: give them their roles again.
- A new page is invisible to staff until someone gives it to a role.

## Amendment, 2026-12-28

There is one Owner for now, and daily work must not need the server's command line. [0082](0082-one-owner-acts-alone.md) says what one Owner does alone; "two Owners are needed before the console can invite anyone" no longer holds.

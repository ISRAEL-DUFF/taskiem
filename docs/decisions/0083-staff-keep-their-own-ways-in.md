# 0083: Staff keep their own ways in, and the console locks when unused

Date: 2026-12-28 · Status: Accepted (agreed by the founder) · Amends: [0027](0027-operator-console.md) (accounts and lost devices from the CLI only)

## Context

A lost passkey, a spare one and the reviewer list needed someone at the server's command line. The founder is the only Owner and wants none of it there. A session lasted four hours whether or not anyone was at the desk.

## Decision

1. **Everyone keeps their own passkeys** in the console: they add a spare and remove one, never the last.
2. **An Owner replaces someone's lost passkey**, alone and at once: it only closes doors, and the new link goes to the person's email.
3. **An Owner has recovery codes**: ten, one use each, for the day every passkey is gone. Nobody else has them: an Owner brings them back.
4. **An Owner who is alone is shown a link that could not be emailed.** One who is not alone never is: with it, one could be two.
5. **The console locks after 30 minutes without use**, on the server, and the passkey opens it. What was being written stays on the page, hidden.
6. **Every change to an account is emailed** to its person, and a used recovery code to every Owner.

## Alternatives considered

- **Recovery by email link.** Rejected: whoever reads an Owner's mail would be that Owner.
- **A wait before a recovery code works.** Rejected: a code is as hard to get as a passkey, and a lone Owner locked out in an incident cannot wait a day.
- **Signing out instead of locking.** Rejected: half-written work is lost, and people respond by keeping the session busy.
- **Clearing the page while locked.** Rejected for the same reason. Someone at an unlocked computer with the browser's own tools could read what the page held; they can do nothing with it, and locking the computer is the answer to that.

## Consequences

- The first Owner, and one with neither a passkey nor a code, still need the server.
- Without email, nobody is told of a change to their account; it is in the platform audit.

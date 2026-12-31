# 0098: Holidays and the lowest app version are set in the console

Date: 2026-12-29 · Status: Accepted (within the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

Whether a payout is late, and when support answers, depend on public holidays. The government announces Eid only days before, and the only way to say so was a server setting. The lowest version of the phone app that is served was a server setting too, and nobody could see how many phones a change would shut out.

## Decision

1. **Holidays that can be worked out are worked out**: fixed dates, Easter, and the working day given for one on a weekend. Finance gives the rest, alone: a wrong day only delays a warning, and it can be taken off. Support is closed on all of them.
2. **The app says which version it is with every request**, and it is kept on the phone's session, when it signs in and at most once an hour after. Staff see counts, never whose phone runs what.
3. **Raising the lowest version takes two people**, since it stops people working until they update. It can be raised only to a version that some phone of every kind in use already runs: that is the proof that it is in both stores. Both people read how many phones would have to update.
4. **Lowering it takes one person**, at once: it only lets people back in.
5. What the console sets stands over the server's settings.

## Consequences

- A phone that stopped at "Update Taskiem" sends nothing more, so it leaves the counts after 30 days.
- The version is what the app says. Someone could send a false one: it changes a count, and shuts nobody out without two people.
- A support case that is open when a holiday is added keeps the time its person was told.

# 0099: Partners, and what comes from the website, are looked after in the console

Date: 2026-12-29 · Status: Accepted (within the admin platform plan) · Amends: [0027](0027-operator-console.md), [0015](0015-embedding-tenancy.md)

## Context

A business was made a partner, limited and switched off by a command on the server. Switching one off deleted its limits, so the businesses under it lost their shared cap at the moment there was a reason to be careful. One app of a partner could not be stopped without stopping all. And who joined the waiting list or wrote from Taskiem's website could be read only by signing in to Taskiem's own business.

## Decision

1. **Making or changing a partner takes two Owners; switching one off takes one, at once.** What it had is kept: its caps still hold for the businesses under it, and it is what it gets back.
2. **An app is switched off by itself, over what its partner sets.** The partner may still change it, and what it asks for is what the app has once Taskiem lifts the stop.
3. **The businesses under a partner that is off are not stopped.** They did nothing wrong, and each can be suspended.
4. **How fast staff decide is for Owners only**, and is measured in the hours support is open.
5. **The console reads Taskiem's own tables through that business's own connection**, and knows the business only by the website it proved. The mark that someone was followed up is the console's: staff never write in a business's tables, not even Taskiem's.

## Consequences

- `taskiem tenants partner` still works on the server; what it switches off keeps no limits.
- Home does not count new messages: that would call the tables' store each time. Taskiem's business is told of each one as any business is of a form.
- Photos have no time of decision, so there are no times for them.

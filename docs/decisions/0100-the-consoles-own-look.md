# 0100: The operator console has its own look, within the brand

Date: 2026-12-30 · Status: Accepted · Amends: [0027](0027-operator-console.md)

## Context

The console was built from the business app's parts, one page at a time. With some 50 pages its menu was a long grey list, every box on Home weighed the same, and little of Taskiem's brand showed. Staff will have it open all day.

## Decision

1. **A frame of its own:** a pine menu with lime for the page on screen, groups that fold, and a way to jump to a page by its name.
2. **One main thing on a page.** Home leads with one large figure and its days, beside what needs someone. Other figures are smaller, and pressing one shows it large. What is broken or stopped comes first in what needs someone, and is never folded away.
3. **Titles in Inter Tight**, the website's face, and one soft shadow under cards in the light theme. The font is `@fontsource-variable/inter-tight`, under the same licence (OFL-1.1) as the Inter already bundled. The business app keeps its own rules.
4. **All of it in one stylesheet, under one class** (`.ops-ui`), loaded only with the console. The pages keep the shared parts, so a page gets the look without styles of its own.

## Consequences

- A business never loads the console's font or styles.
- A change to a shared part must be looked at in the console too.
- How to build a page is in [building screens](../brand/screens.md#the-operator-console).

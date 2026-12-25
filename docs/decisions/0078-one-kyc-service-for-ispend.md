# 0078 — One KYC service for ISPEND, in its own repository, on Taskiem's workflows and Xenibase

Date: 2026-12-25 · Status: **Accepted (25 December 2026)** (settled by the founder; phases 1 to 3 built in `ispendin/ispend-identity`; nothing in Taskiem changed yet) · Plan: [One KYC platform](../spec/kyc-platform.md) · Amends: [0052](0052-taskiem-as-a-collection-rail.md), point 4 as built · Follows: [0018](0018-pgdock-integration-principles.md)

## Context

Taskiem, iswallet and Payrolla each met identity on their own. Taskiem passes a BVN to iswallet once and keeps nothing; its "verified business" is an operator reading a legal name; nobody has a verified identity. iswallet holds the only real KYC, per wallet. Payrolla's API shows none. A person proves who they are three times and nothing is screened against a sanctions list.

On 25 December 2026 the founder asked for a robust KYC platform across all three products and settled the three questions the [design](../spec/kyc-platform.md) put to him.

## Decision

1. **One service, ISPEND Identity, in a repository of its own** (`ispendin/ispend-identity`). It owns subjects, checks, levels, consent, sessions, review and events. It is not a role of the Taskiem binary and has no Taskiem database login. The founder: "I prefer a new repo and service, but that this KYC service uses the workflow system that Taskiem already provides. It will also use Xenibase and its services as much as possible."
2. **It is a customer of Taskiem.** Every live check is a run of a `wd/v1` workflow in the service's own business in Taskiem, started by a signed webhook and answered on that webhook's reply. The workflows call Prembly, Youverify and Dojah through Taskiem's connectors and fall over from one to the next. Taskiem gives it nothing another customer could not have ([0018](0018-pgdock-integration-principles.md)).
3. **It is a customer of Xenibase**: its database, a private bucket for evidence it encrypts first, staff sign-in with an authenticator code, and scheduled jobs.
4. **A verified BVN or NIN is kept, sealed.** With it a keyed fingerprint, by which the same person is recognised across products, and the last four digits. The number is released only to a product holding the `numbers:release` scope, with the person's own consent to that, each release in the audit log. This reverses, for the identity service, the promise of [0052](0052-taskiem-as-a-collection-rail.md) as built ("The BVN is kept nowhere"). **Taskiem's own database still keeps none**, and its guides, screens and that decision's wording are changed before the first live verification, not before.
5. **A level is computed, never typed in**, from passed and unexpired checks under a versioned policy held as data: `P0` to `P3` for a person, `B0` to `B3` for a business. Each product maps levels to what it allows; the service sets no limit on money. The rules are a draft for compliance to ratify.
6. **Verify once, reuse with consent.** A second product verifying a number the first verified is the same person: the two records become one. What the second product may rely on of the first's checks waits for the person's consent, recorded with the wording shown. Two records of one product with one number are for a reviewer.
7. **Answers, not documents.** A product is told a level, outcomes, reason codes and, where allowed, verified facts. Selfies, document pictures and providers' answers are opened only by a reviewer, each opening audited.
8. **Built first: people, faces and review, then businesses and screening** (the design's phases 1 to 3), before any product moves onto it.

## Alternatives considered

| Option | Why not |
| --- | --- |
| A role of the Taskiem binary, with its own database login | The design's first recommendation: it would reuse Taskiem's vault and audit chain directly. The founder chose separate ownership and a real dogfood of Taskiem and Xenibase over that reuse |
| A feature inside Taskiem's API | iswallet and Payrolla would depend on Taskiem's tenancy and sign-in, and identity data would sit beside every Taskiem feature |
| Keep only a fingerprint of the number | A product that must send the BVN to a bank would ask the person again each time. The founder chose that the person types it once |
| Keep nothing, as Taskiem does today | One person could not be recognised across products and a borrowed identity could not be caught |
| Buy a KYC orchestration service | It would still need the model, levels, consent and events, and adds a foreign processor for the most sensitive data the company holds |

## Consequences

- **Taskiem is unchanged by this decision.** Wallet opening, the business badge and field agents work as before. Moving them is the design's phase 4, with iswallet's and Payrolla's teams.
- Building on Taskiem as an outside customer found thirteen gaps, recorded in the service's `docs/findings.md`. The ones that are Taskiem's to weigh: an `http` step cannot sign its body; a webhook's signature carries no time; a run has no output field; reading a late answer needs `pii.reveal` over the whole business; sealed values of category `other` cannot be erased by key; the three identity connectors answer "not found" in two different ways and there is no identity capability; `taskiem dev` does not retry a deploy when a missing connection appears.
- The same for Xenibase, also there: no statement of encryption at rest, no secrets store for customers, stored files outside backups, and no way for a third party to run it locally.
- The level rules, the retention period (five years by default in the service), the controller of the identity store, the consent wording and an impact assessment wait on compliance and counsel ([design, §14.2](../spec/kyc-platform.md#142-for-compliance-and-counsel)).
- No real provider and no real Xenibase project has been called by the service yet: it is tested against a real Taskiem with stand-in providers, and against a stand-in for Xenibase.

## Provenance

The founder's instruction and three answers of 25 December 2026 in the working session; the survey of what Taskiem, iswallet and Payrolla did before, in the [design](../spec/kyc-platform.md) §1; Xenibase's published API at its release 4.2.4.

## Amendment, 25 December 2026: after a review of the build

The service was reviewed after it was built (its `docs/status.md`, "Reviewed"). Nothing in the decision changes; three of its points are now held more exactly than first built:

- **Point 6, reliance waits on consent.** It now holds for facts and for businesses too: a product is shown only the facts its own checks verified, and a business counts its people only at the level the declaring product knows them at, until the person agrees. A consent is always one product's leave to rely on the others' checks, and the hosted page's wording now says so; it had promised the reverse.
- **Point 6, one person recognised across products.** Two records are not joined, and a reviewer looks, when any product knows both, when they hold different numbers of another kind, or when the number's former holder was erased.
- **Point 5, levels.** A face match and a liveness check count only as a pair on one picture, and once a register has confirmed who a subject is, every later number or document must be that same person's.

The findings for Taskiem grew to fifteen: the Termii connector takes a phone without its plus while the rest of Taskiem writes one with it, and Prembly's "blocked or watch-listed" answer reads as "no record" unless a caller knows to look at `blocked`.

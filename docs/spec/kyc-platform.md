# One KYC platform for Taskiem, iswallet and Payrolla

Status: **Design; §14.1 settled by the founder, 25 December 2026
([decision 0078](../decisions/0078-one-kyc-service-for-ispend.md)); phases 1
to 3 built in the repository `ispendin/ispend-identity`** (see
[As built](#as-built)). Nothing in Taskiem itself has changed. The founder asked for a robust KYC platform that serves
every ISPEND product. This page is the design, what it changes in
decisions already made, and the questions for compliance, counsel and the
product teams (§14). Where §11 and the sections before it disagree, §11
is what the founder settled.

## 1. Why

Today each product meets identity on its own, and thinly:

| Product | What happens today |
| --- | --- |
| Taskiem | A BVN is typed, passed to iswallet once and [kept nowhere](../decisions/0052-taskiem-as-a-collection-rail.md). A business is "verified" by an operator reading a legal name and an optional CAC number that no register is asked about. A field agent's ID is a tick. No person has a verified identity. |
| iswallet | Holds the only real KYC: per wallet, behind its licensed partners, with three tiers. Its upgrade path for a person is [not yet confirmed](../integrations/iswallet-answers-2026-12-05-bills.md). |
| Payrolla | Its API shows no KYC. A company's RC number is passed through sign-up unverified. |

So a person who opens a wallet from Taskiem, is then paid through
Payrolla, and later sells on a storefront proves who they are three
times, to three stores of differing quality, and none can tell the others
what it learned. Nothing screens anyone against sanctions lists. Nothing
notices one BVN behind five accounts.

Taskiem already has the hard parts a KYC service needs: per-person sealed
data with erasure by key, an append-only audit chain, connectors for
Prembly, Youverify, Dojah and Mono, signed outbound events with retries,
and an operator console. The platform is built on those.

## 2. What it is, in one paragraph

**ISPEND Identity** is one service that answers one question for any
product: *who is this, how sure are we, and is that enough for what they
want to do?* A product names a person or a business by its own reference
and the level it needs. The platform collects what is missing (once),
checks it with outside providers, has a person review what a machine
cannot settle, and answers with a **level** and the **verified facts** the
product is allowed to see. When anything changes, it tells every product
that relies on that identity. The products never see each other's data and
never read the platform's database.

## 3. Principles

1. **Verify once, reuse with consent.** A check that passed for one
   product counts for another only after the person agrees to share it
   with that product. Consent is a row, dated, worded, and revocable.
2. **Answers, not documents.** A product gets a level and yes/no or
   verified facts ("the name on the BVN is ADA OBI", "born 1990-04-12",
   "over 18"). It does not get the selfie, the ID image or the raw
   provider answer. Those stay inside and are opened only by a reviewer,
   audited.
3. **Public surface only.** The products talk to the platform over an
   authenticated, documented HTTP API and signed events, as
   [decision 0018](../decisions/0018-pgdock-integration-principles.md)
   requires between sister products. No shared tables, no private
   endpoints. Taskiem's own screens use the same API a sister product
   does.
4. **Providers are replaceable.** No product knows which provider
   answered. Checks go to the first healthy provider that can do them and
   fall over to the next.
5. **Every decision can be explained.** Each level a subject holds traces
   to the checks behind it, the policy version that counted them, and the
   person or rule that decided.
6. **The least data, for a stated time.** Identity numbers are held as
   keyed fingerprints where a fingerprint is enough (§9). Everything
   personal is sealed under the subject's own key. Retention is a rule
   per kind of record, not "for ever".
7. **Fail closed.** No provider, no answer: the level stays where it was
   and the product is told "pending", never "passed".

## 4. The model

```text
client (a product) ──< subject link >── subject (a person or a business)
                                           │
              consent ─────────────────────┤
                                           ├──< check >── evidence (sealed)
                                           ├──< level (per policy version)
session (one sitting to reach a level) ────┤
case (a person must decide) ───────────────┤
business ──< party (director, owner) >── person subject
event ──> delivery to each relying client
```

| Thing | What it is |
| --- | --- |
| **Client** | A product allowed to call the platform: `taskiem`, `iswallet`, `payrolla`. One credential per client per mode (live, test), with scopes, an events address and its own signing secret. Made by an operator on the command line; there is no self sign-up. |
| **Subject** | One real person or one registered business, once, across all products. A subject is not a Taskiem user or an iswallet wallet; those *link* to it. |
| **Link** | "Client X knows this subject as `ref`." Taskiem's ref is `tsk_user_<id>` for a person (the id Payrolla already receives as an employee's `external_ref`) and `tsk_tenant_<id>` for a business; iswallet's is its `owner_ref`; Payrolla's its company or user id. |
| **Check** | One fact tested once: see §5. It has a kind, a status (`pending`, `passed`, `failed`, `inconclusive`, `expired`, `superseded`), the provider and its reference, reason codes, what it cost, when it expires, and sealed evidence. Checks are never edited; a new one supersedes. |
| **Level** | What the passed, unexpired checks add up to under the current policy (§6). Computed, never typed in. |
| **Session** | One sitting in which a subject tries to reach a level for a client. It lists what is still needed and is where answers are submitted. Expires after 24 hours. |
| **Case** | A question for a human reviewer, with a queue, an owner, a due time and an outcome (§8). |
| **Party** | A person tied to a business: director, shareholder at or above 25%, signatory. Each is a person subject with their own checks. |
| **Consent** | The person's agreement that client X may rely on their verification, with the wording shown, the time and the channel. |
| **Event** | Something a relying client is told (§7.3). |

**Matching.** Two products meet the same person when the same BVN or NIN
is verified: the platform keeps a keyed fingerprint of each verified
number (HMAC under a platform key held in the KMS), and a number can
belong to one subject only. A second subject presenting a number that is
already owned is never merged silently: it opens a `duplicate` case (the
commonest sign of a mule account or a borrowed identity). A phone number
or an email never joins two subjects by itself.

## 5. Checks

| Kind | Tests | Providers able today |
| --- | --- | --- |
| `phone` | The person holds this number (one-time code) | Taskiem's own sender |
| `bvn` | The BVN exists; its name and date of birth match what was declared | Prembly, Youverify, Dojah |
| `nin` | The same, for the NIN | Prembly, Youverify, Dojah |
| `document` | Passport, driver's licence or voter's card is real and matches | Prembly, Youverify |
| `face_match` | The selfie is the face on the BVN, NIN or document | Prembly, Youverify |
| `liveness` | The selfie was taken live, of a present person | Prembly (still image); a capture SDK later |
| `address` | The person lives there: a field visit or a utility bill reviewed | Youverify (agent visit); manual |
| `bank_account` | An account is in the subject's name | Prembly, Youverify, iswallet name enquiry |
| `screening` | Not on sanctions lists; politically exposed or adverse media noted | Youverify |
| `business_registry` | The RC or BN number exists, is active, and the name matches | Prembly, Youverify |
| `business_parties` | The directors and owners on the register are the parties declared, and each is verified | Derived from the above |
| `business_address`, `business_document` | Operating address; certificate, status report, licence | Manual review |

**Name matching** is its own small, tested piece: Nigerian names are
compared ignoring case, accents, order, titles, hyphen and spacing, with
initials and a missing middle name tolerated. A full match passes, a
clear miss fails, and the band between opens a case rather than guessing.
Date of birth must match exactly.

**Provider routing.** Each check kind has an ordered list of providers
(configuration, not code). A provider that times out, is out of credit or
errors is skipped for a cooling-off period and the next is tried; a
*definite* "no such BVN" is an answer and is not retried elsewhere. Every
call carries an idempotency key, so a retry never pays twice. Answers
that arrive later (Prembly's and Youverify's webhooks) complete the
pending check. The differing shapes the connectors return today (Dojah
fails where the other two say `found: false`) are normalised in one
adapter per provider, with recorded fixtures as tests.

## 6. Levels

Levels are the platform's own, so that a change in one product's tiers is
a mapping change and not a migration. The figures and exact rule for each
are **for compliance to ratify** (§14.2); the shape below follows the
Central Bank's three-tier KYC as iswallet already applies it.

| Person | Needs | Maps to |
| --- | --- | --- |
| `P0` | Nothing verified | Browsing, chatting |
| `P1` | `phone` + (`bvn` or `nin`) matching name and date of birth + `screening` clear | iswallet TIER_1; a Payrolla employee paid to a named account |
| `P2` | `P1` + `face_match` and `liveness` + a second number or a `document` | iswallet TIER_2; a Taskiem field agent; a business owner or director |
| `P3` | `P2` + `address` + review of anything flagged | iswallet TIER_3 |

| Business | Needs | Maps to |
| --- | --- | --- |
| `B0` | Nothing verified | A new Taskiem business |
| `B1` | `business_registry` + one director at `P2` + `screening` of the business | Taskiem's "verified business" badge and pay-at-order; a Payrolla company going live; an iswallet business wallet at TIER_1 |
| `B2` | `B1` + every director and 25% owner at `P1` or above and screened + `business_address` | iswallet business TIER_2 |
| `B3` | `B2` + `business_document` reviewed + source of funds noted + senior sign-off | iswallet business TIER_3 |

The policy is data with a version. A new version re-computes every
subject and announces only those whose level changed. A level falls when
a check behind it expires (a document's expiry date; screening older than
its period; any check a reviewer revokes), and the relying products are
told before it does (30 and 7 days ahead for expiry).

Unincorporated traders (a market seller with no RC number) are person
subjects: their "business" is `P2` plus the trading name. That is how
Taskiem's storefront badge reaches the many sellers who will never have a
CAC record.

## 7. The surface

### 7.1 Who calls, and how

Each client holds a secret per mode. Every request is signed
(`ISPEND-Signature: t=<unix>,v1=<hex HMAC-SHA256>` over the time, method,
path and body, five minutes' tolerance: the scheme iswallet and Payrolla
already use toward Taskiem) and carries an `Idempotency-Key` on writes.
Scopes are narrow: `subjects:write`, `sessions:write`, `levels:read`,
`facts:read`, `numbers:release` (§9), `events:manage`. A client sees only
subjects it has a link to *and* consent for. Test mode has its own
subjects and a simulator in place of providers, with magic values
(a BVN that passes, one that mismatches, one that is watch-listed), so
the three teams can integrate without spending provider credit.

### 7.2 Calls

| Call | Does |
| --- | --- |
| `PUT /identity/v1/subjects/{ref}` | Say who the client believes this is (kind, declared name, date of birth, phone). Creates or finds the subject and the link. |
| `GET /identity/v1/subjects/{ref}` | The level, per-check status with reason codes, expiry dates, and the facts consented to. Cheap and cacheable; this is the call a product makes before moving money. |
| `POST /identity/v1/subjects/{ref}/sessions` | Start a sitting toward a level. Answers with what is still needed and a one-time link to the hosted flow. |
| `POST /identity/v1/sessions/{id}/submissions` | Submit one item (a BVN, a selfie, a document) for products that draw their own screens. |
| `GET /identity/v1/sessions/{id}` | Progress. |
| `POST /identity/v1/subjects/{ref}/consents`, `DELETE …` | Record or withdraw the person's consent. |
| `PUT /identity/v1/businesses/{ref}/parties` | Declare directors and owners. |
| `POST /identity/v1/subjects/{ref}/numbers/release` | Hand a verified BVN or NIN to a client that must pass it to a bank (§9). Needs its own scope and consent, and is audited by name. |
| `GET /identity/v1/events`, `POST /identity/v1/events/{id}/redeliver` | Replay, 30 days. |

**The hosted flow** is one phone-first page the platform serves, in
Taskiem's calm look with the calling product's name on it: consent, the
number, the selfie with a liveness prompt, the document, done. All three
products open the same page (in a web view on a phone), so capture,
wording and fraud controls are built once. Taskiem's WhatsApp and app
chat hand over to this link; a BVN is never typed into a chat.

### 7.3 Events

`subject.level_changed`, `check.completed`, `session.completed`,
`session.expired`, `case.opened`, `case.decided`, `subject.screening_hit`,
`subject.expiring`, `consent.withdrawn`, `subject.erased`. Signed like
Taskiem's partner webhooks, sent from an outbox written in the same
transaction as the change, retried ten times over about a day, listed and
replayable. An event names the subject by the *receiving* client's ref
and carries no personal data: the client reads the subject to learn more.

### 7.4 What each product changes

| Product | Change |
| --- | --- |
| Taskiem | Opening a wallet starts a session to `P1` instead of asking for a BVN in a form; the BVN goes to iswallet by release (§9). The business badge and pay-at-order read `B1` in place of the operator's by-eye check. Field agents need `P2`. `receive_money.tier` and the hard-coded TIER_1 limits are replaced by the level. A "Verify" page for the person and for the business. |
| iswallet | Accepts a platform reference in place of raw identity fields when making a wallet and when raising a tier, and listens for `subject.level_changed` to lower or freeze. Its bank partners still receive what they require. This needs iswallet's agreement and work on its side (§14.3). |
| Payrolla | Company sign-up asks for `B1`; approvers are `P1`; the RC number is the verified one. Employees' pay accounts can be name-checked by `bank_account`. |

## 8. Review

Cases open for: a name match in the grey band; a face match below the
pass mark; a number already owned by another subject; a screening hit;
provider answers that disagree; a document or address that only a person
can read; anything a product flags.

Reviewers are a new kind of operator with their own permissions
(`identity.review`, `identity.review.screening`, `identity.policy`,
`identity.admin`), working in the operator console: a queue ordered by
due time, the evidence beside the declared details, the history of the
subject, and four outcomes (approve, reject, ask for more, escalate).
Every opening of evidence and every decision is written to the platform
audit chain with the reviewer's name and reason. A screening hit, and any
`B3`, needs a second reviewer (the first cannot be the second). Target
times are set per queue and breaches alert.

## 9. Data

**What is kept, and how.**

| Data | Kept as |
| --- | --- |
| BVN, NIN, document numbers | A keyed fingerprint for matching and the last four digits for display. Whether the number itself is also kept sealed is question §14.1 B. |
| Verified name, date of birth, gender, address | Sealed under the subject's key |
| Selfies, document images | Encrypted one by one (a fresh key per file, wrapped by the KMS), in a store only the platform's own database login can reach. Never in a business's Xenibase storage, never public, never sent to a product. |
| Raw provider answers | Sealed, for reviewers and disputes only |
| Checks, levels, cases, consents, events | Plain rows holding ids, statuses and codes, no personal values |

Subjects are sealed under a platform-owned key hierarchy of their own,
separate from every Taskiem business's keys, because a subject belongs to
no business. The platform's tables are reachable by a new database login
(`taskiem_identity`) and by nothing else: Taskiem's ordinary application
login gets no access, so a fault in any Taskiem feature cannot read
identity data. The platform can run against a database of its own.

**This amends a standing promise.** Taskiem's guides, screens and
[decision 0052](../decisions/0052-taskiem-as-a-collection-rail.md) say a
BVN "is kept nowhere". With this platform, ISPEND keeps a record that a
BVN was verified, whose it is, and (under option B2 below) the number
itself. Every place that makes the old promise must be reworded before
the first live verification, and the privacy notice must say what is kept,
why, for how long and who sees it.

**Retention and erasure.** KYC records are kept while the subject has a
relationship with any product, and for a fixed period after the last one
ends (five years is the usual legal minimum for customer-identification
records; counsel to confirm the period and the lawful basis, §14.2).
Within that period an erasure request removes what is not required
(selfies beyond the evidential one, declared details, links from products
the person has left) and marks the rest restricted; at the end the
subject's key is destroyed, which erases everything at once. Selfie and
document images of *failed* attempts are deleted after 90 days.

**Residency.** Nigeria, as the rest of Taskiem. Provider calls leave the
country only as far as each provider's own processing; the providers'
data-processing terms are a counsel item.

## 10. Abuse and fraud

- Tries are counted per subject, per client and per device: five failed
  number checks a day, then a wait; provider spend per client has a daily
  ceiling that alerts.
- One number, one subject (§4). One face seen under many names is caught
  later by comparing a new selfie against recent ones (phase 4).
- A session link is single-use, tied to the device that opened it, and
  dies in 24 hours.
- Uploaded files are scanned, re-encoded and stripped of metadata, as
  Taskiem's media already is.
- A reviewer cannot decide a case about themselves or a business they
  belong to.
- The client secret signs requests and is never a bearer token in a URL;
  events are signed; both rotate with an overlap.
- Screening repeats on a period (and when lists change, if the provider
  offers that), not only at sign-up.

## 11. Where it lives

**Settled by the founder, 25 December 2026: a new repository and a
service of its own, built on Taskiem's workflows and on Xenibase.** "This
KYC service uses the workflow system that Taskiem already provides. It
will also use Xenibase and its services as much as possible", so that it
is a dogfood of both.

1. **Its own repository and deployment.** The service owns the model of
   §4, the API of §7, the level policy, consent and the reviewer's
   screens. It is not a role of the Taskiem binary and has no Taskiem
   database login (§9's `taskiem_identity` login is therefore not made).
2. **Taskiem runs the work.** The service is a Taskiem customer like any
   other: one business in Taskiem holding the platform's own Prembly,
   Youverify and Dojah connections. Each check is a workflow run (the
   provider step, fail-over to the next provider, the wait for a
   provider's later answer, the hand-off to a reviewer), started and read
   over Taskiem's public API and signed webhooks. Durable retries,
   exactly-once provider calls and run history come from Taskiem and are
   not rebuilt.
3. **Xenibase holds the data.** The service's database and its private
   file storage (selfies, document images) are a Xenibase project's.
   Evidence files are still encrypted one by one before they are stored
   (§9), because Taskiem's own media layer does not encrypt and a private
   bucket alone is too little for identity documents.
4. **Sealing is the service's own.** Taskiem's vault seals inside
   Taskiem; the service keeps the same design (a key per subject, wrapped
   by a key in a KMS, erasure by destroying the key) in its own code.
   Provider answers pass through Taskiem's run history sealed by the
   connectors' declared personal fields, and are kept there only as long
   as the run's retention.
5. **Whatever Taskiem or Xenibase lacks is a finding**, fixed in that
   product through its public surface and recorded, never worked around
   with a private path ([decision 0018](../decisions/0018-pgdock-integration-principles.md)).

| Option | Why not |
| --- | --- |
| A role of the Taskiem binary | Was the draft's recommendation: it reuses the vault and audit chain directly. The founder chose separate ownership and a real dogfood of the two platforms over that reuse. |
| A feature inside Taskiem's API | iswallet and Payrolla would depend on Taskiem's tenancy and sign-in, and identity data would sit beside every Taskiem feature. |
| Buy a KYC orchestration service | Still needs the model, levels, consent and events; adds a foreign processor for the most sensitive data the company holds. |

## 12. Phases

| Phase | Delivers |
| --- | --- |
| **1. Core, people** | Clients and signed requests; subjects, links, consent; `phone`, `bvn`, `nin` with name matching; provider routing over Prembly, Youverify and Dojah with a test-mode simulator; levels `P0`–`P1`; sessions by API; events with outbox and replay; audit; operator commands to make clients. |
| **2. Faces and review** | Hosted flow; selfie, `face_match`, `liveness`, `document`; the evidence store; cases and the reviewer console; `P2`; duplicates. |
| **3. Businesses and screening** | `business_registry`, parties, `B1`–`B2`; `screening` with second-reviewer sign-off; periodic re-screening and expiry. |
| **4. Adoption** | Taskiem's wallet opening, badge and agents on the platform; number release to iswallet; Payrolla company sign-up; `P3`, `B3`, `address`; repeat-face detection; reports for compliance (counts, turnaround, hits, provider cost and pass rates). |

Each phase ships with tests against recorded provider answers, the
OpenAPI entries, a guide page, and its rows in the
[threat model](../security/threat-model.md).

## 13. What this does not do

- It does not hold money, set transaction limits or monitor transactions.
  It says who someone is; each product decides what that level may do.
- It does not make ISPEND a licensed identity provider or replace the
  checks iswallet's bank partners must do themselves.
- It is not offered to Taskiem's customers as a product for *their*
  customers in these phases. The connectors and the
  `kyc-bvn-check` template stay as they are for that.

## 14. Open questions

### 14.1 Settled by the founder, 25 December 2026

- **A. Where it lives:** a new repository and service, on Taskiem's
  workflows and Xenibase (§11).
- **B. What is kept of a BVN or NIN:** the keyed fingerprint, the last
  four digits, the verified facts, **and the number itself, sealed**,
  released only by §7.2's release call to a client holding
  `numbers:release` with the person's consent, each release audited by
  name. The person types it once across all products. The "kept nowhere"
  promise is reworded everywhere before the first live verification (§9).
- **C. What is built first:** phases 1 to 3 (§12): people, faces and
  review, then businesses and screening, before any product moves onto
  it.

### 14.2 For compliance and counsel

1. The rule and figures for each level, and their mapping to iswallet's
   tiers (whose business limits still carry an "open: confirm with
   compliance" note).
2. Which ISPEND entity is the controller of the identity store, what the
   three products are to it, and the lawful basis for sharing between
   them; a data-protection impact assessment; the named data-protection
   officer.
3. The retention period after a relationship ends, and what an erasure
   request may remove inside it.
4. Which sanctions and politically-exposed lists must be screened, how
   often, and what is reported to whom on a confirmed hit.
5. Data-processing terms with Prembly, Youverify and Dojah, and platform
   (not per-business) accounts with each.
6. Whether ISPEND's own verification can stand in for a bank partner's,
   or only sits in front of it.

### 14.3 For the product teams

1. iswallet: accepting a platform reference when making a wallet and
   raising a tier; the still-unconfirmed upgrade path for a person; what
   its bank partners must receive in the raw.
2. Payrolla: where in company sign-up and approver set-up a session
   starts; whether employees are subjects at all.
3. Both: an address to receive events, and who holds the client secret.

## As built

Phases 1 to 3 are built in `ispendin/ispend-identity`, 25 December 2026.
That repository's `docs/status.md` is the record of what is built, what is
not verified and what is not built; its `docs/api.md` is the API the three
products call; its `docs/findings.md` is what building on Taskiem and
Xenibase found. Where it differs from the sections above:

| Above | As built |
| --- | --- |
| §4, §7.1: a request signed with `ISPEND-Signature` over time, method, path and body | As written. The key id travels in `ISPEND-Key` |
| §7.2: paths under `/identity/v1` | As written, except: submissions are `POST /identity/v1/subjects/{ref}/submissions` (with or without a session); parties are `PUT /identity/v1/subjects/{ref}/parties`; consent is withdrawn at `DELETE …/consents/{purpose}`; unlinking is `DELETE /identity/v1/subjects/{ref}` |
| §5: `business_parties` as a check | Not a check. A level's rule counts the declared parties' own levels; the register's list of directors is kept as evidence and not yet compared with them |
| §5: liveness by a capture SDK later | A single still picture, by Prembly. Weak against a picture of a picture |
| §6: `P1` needs phone, a number and screening | As written. Screening starts by itself once a number is verified, and again 30 days before its year ends |
| §8: reviewers are a new kind of Taskiem operator, in Taskiem's operator console | Reviewers sign in to the service's own console through Xenibase's auth with an authenticator code; their roles (`review`, `review.screening`, `admin`) are the service's own. A reviewer is not yet barred from a case about themselves |
| §9: a `taskiem_identity` database login | Not made (§11): the service has its own Xenibase database |
| §9: selfies in "a store only the platform's own database login can reach" | A private Xenibase bucket holding ciphertext under random names |
| §10: tries counted per device; session link tied to a device | Tries are counted per subject and kind (five failures a day). A session link is not tied to a device |
| §11.2: the hand-off to a reviewer as a workflow step | Review is in the service, because a Taskiem approval cannot be decided by an API key and shows the subject opened |
| §12 phase 3: repeat-face detection in phase 4 | Not built |

Test mode is a simulator inside the service; Taskiem carries out live
checks only.

**Checked by:** the service's own tests; `taskiem validate` and
`taskiem test` on its seven workflows; and an end-to-end run
(`tools/e2e/run.sh` there) in which a Taskiem built from this repository
runs those workflows against stand-ins that replay this repository's
recorded Prembly and Youverify answers, with the service verifying people
through it in live mode, fail-over from Prembly to Youverify included. No
real provider and no real Xenibase project has been called.

# Trust and safety for storefronts

Storefronts are public pages made by businesses Taskiem has often never met, so what goes on them is checked, people can report them, and Taskiem can take them down ([storefronts spec 7](spec/storefronts.md#7-trust-and-safety), decision 0036, 13). This is Phase 5, S8.

## Verification

| Level | How | Unlocks |
| --- | --- | --- |
| **Phone verified** | An owner or admin has linked WhatsApp or Telegram, or the owner agreed to a [field agent](agents.md) from their number | Publishing a page |
| **Business verified** | The owner asks (`POST /v1/storefront/verification`: legal name, address, a CAC number if any) and a person at Taskiem checks it | The **Verified business** badge; payment when customers order (`payment: at_order`); more than 50 orders and bookings a day; a first publish without waiting |
| **Agent onboarded** | A field agent recorded their visit: a photo of the place and where it is | Counts as business verified |

Each verification is a record (who, how, when) in `tenant_verifications` and in the audit chain. `GET /v1/storefront/trust` shows them, with what waits for Taskiem.

## The checks

Every way of publishing (the web app, chat, a field agent, a settings change that republishes) goes through the same checks, and so does every catalogue item as it is copied from its table:

1. **A word list** catches the obvious first: "double your money", "verify your account", weapons, drugs, counterfeit and the like, after undoing look-alike characters (`d0uble`, `p1stol`). Some words block; others (loans, "first copy", tramadol) only flag, since they are often innocent.
2. **Prices:** ₦0, or above ₦10,000,000, is flagged.
3. **A model** through Taskiem's AI layer (`TASKIEM_AI_MODERATION_MODEL` when set, else the building model) judges the words against a written policy (below), in the five languages. A piece of text is checked once per organisation: the verdict is kept by its digest. The pieces not yet judged go to the model together, at most 40 to a request so that no answer is cut short, and no database transaction waits on its answer. If no model is configured, or it fails, the words and prices still apply, for a first publish too, and what it did not judge is asked again next time; the review queue's `model_skipped` says when a held page was not judged by the model.

Each answers **allowed**, **flagged** (a person looks) or **blocked** (refused), with a category and a reason.

| | First publish | A later change | A catalogue item |
| --- | --- | --- | --- |
| Blocked | Refused, with what and why | Refused; the page stays as it was | Left off the page |
| Flagged | Waits for review | Goes live, and waits for a look | Shown, and waits for a look |
| Business not verified | Waits for review | — | — |

A page **waiting for review** (`in_review`) is not served. Photos are not judged by the model yet (the AI layer reads text only): a reviewer sees them, and approving a page approves its photos.

### What is not allowed

Weapons and ammunition; illegal drugs, and prescription drugs sold without a pharmacy; counterfeit and replica branded goods; investment, "doubling", money-flipping, forex-signal and crypto schemes; loans, savings or payments that need a licence the business does not hold; adult and sexual services; asking for passwords, PINs, OTPs, BVN or card and bank details; pretending to be a bank, fintech, telco, government agency or well-known brand.

## Reports

Every page's footer has **Report this page**: a reason (a scam, pretending to be someone else, selling something not allowed, offensive, something else), an optional message and an optional phone or email. It works without JavaScript and has a honeypot. An IPv6 address counts by its /64, which one subscriber holds whole, so one person cannot pose as several reporters. The contact is sealed by the public host; an operator reveals it only to ask the reporter more, and that is audited. Hosted forms' **Report this form** reaches the same list.

**Reports wait for a person.** They never suspend a page by themselves, whatever their number: a page comes down only when an operator suspends it, with a reason the owner is told ([decision 0036](decisions/0036-storefronts.md), amended 22 December 2026). Every report lands under **Reports** in the [operator console](operator-console.md), with how many different addresses reported the same page. The operator on call watches that list and aims to look at each report within four hours ([needs-people SR1](needs-people.md#storefront-reports)). They dismiss a report, mark it acted on, or suspend the page; suspending marks the page's open reports acted on.

So that the list cannot be flooded:

- **One address, one page, once.** While an address has an open report on a page it cannot leave another, nor within 30 days of its last one.
- **One address** leaves at most 10 reports a day across all pages and forms, and 5 at once then one a minute on each server.
- **One page** holds at most 30 open reports; more are not taken until a person has handled some. Each server also takes at most 10 at once for one page, then one every six minutes.
- **A full page is itself a sign.** Thirty addresses can fill a page's thirty places, and the reports that come after are not taken. They are counted for the page (`page_report_drops`: how many, and when the last was; nothing of the report or its sender), and Reports says at the top which pages are full and how many reports each has left out (`pages_at_cap` in `GET /v1/ops/reports`; each report also says `site_at_cap` and `dropped_on_site`). Look at a full page first. If its reports look made to fill it, dismiss them, and the page takes reports again; the count starts again when it next takes one. The business cannot read the count.

A report that is not taken is answered as one that is, so a sender cannot tell.

**Listings in Discover** ([taskiem-for-everyone §10](spec/taskiem-for-everyone.md#10-discover-finding-businesses)) are reported the same way, by people signed in to the Taskiem app (`POST /v1/discover/{business}/report`): a report of the kind `discover` in the same list, three a day from one person for one listing. Three different people with open reports in 30 days hide the listing until a moderator looks; dismissing the reports shows it again. Operators take a listing out of Discover, with a reason the owner is told, and put it back (`POST /v1/ops/discover/{tenant}/{remove,restore}`); a listing taken out stays out whatever the business's switch says.

## Suspension

A suspended page answers "This page is unavailable" on every address, and its forms take nothing. The owner is told on WhatsApp or Telegram, and **appeals** by replying `APPEAL` and their message (or `POST /v1/storefront/appeal`). A suspended page cannot be published, closed or reopened until it is restored.

## Paused orders

Orders and bookings pause, and the forms say "not taking orders online right now", when:

- the month's orders or bookings reach the plan's `storefront_orders_monthly` or `storefront_bookings_monthly`;
- or a business not yet verified has taken 50 orders and bookings today (Lagos time).

What counts is what the business took: an order or booking that was paid, or that someone at the business (or its workflow) accepted. One that is still waiting, was declined, lapsed, or was cancelled unpaid is not counted, so orders a stranger sends and nobody takes up neither pause the forms nor use up the month.

The owner is told once; the pause lifts by itself when the month or day turns, the plan changes, or the business is verified. The scheduler checks every few minutes, so a busy page can go a little over.

## The review queue (operators)

The [operator console](operator-console.md) lists what waits, oldest first, with the page, its catalogue and photos, what the checks found, whether the business is verified, its agent and its open reports. Every decision needs the operator's passkey, is in the platform chain and the business's, and the owner is told.

| Kind | Approve | Reject (a note is required) |
| --- | --- | --- |
| `first_publish` | The page goes live | It returns to a draft with the note |
| `edit`, `catalogue` | Nothing changes | The page is suspended with the note |
| `appeal` | A suspended page is restored, its open reports dismissed | It stays as it is |
| `business` | The business is verified | Not verified, with the note |

A decision can also reject single photos (`reject_photos`). Operators suspend and restore pages by hand too (`POST /v1/ops/storefronts/{tenant}/{suspend,restore}`), and dismiss or act on reports; that is how a reported page is suspended. Reviews of the kind `reports`, which the old count of reports made, are no longer made: those still waiting were closed on 22 December 2026 and their reports left open under Reports. At pilot scale one person in operations staffs the queue part-time, aiming at a decision within 4 working hours.

## API

| Endpoint | |
| --- | --- |
| `GET /v1/storefront/trust` | Verification, reviews, and why the page is held, suspended or paused |
| `POST /v1/storefront/verification` | Ask Taskiem to verify the business |
| `POST /v1/storefront/appeal` | Appeal a suspension or a turned-down page |
| `GET /v1/ops/storefront-reviews`, `GET /v1/ops/storefront-reviews/{id}`, `GET /v1/ops/storefront-reviews/{id}/image?src=`, `POST /v1/ops/storefront-reviews/{id}/{approve,reject}` | The review queue (the image route shows the business's own stored photos to the console) |
| `GET /v1/ops/reports`, `POST /v1/ops/reports/{id}/{dismiss,action,contact}` | Reports, and the pages that are full or have left reports out (`pages_at_cap`) |
| `POST /v1/ops/storefronts/{tenant}/{suspend,restore}` | Suspension, always by a person. Suspending marks the page's open reports acted on |
| `POST /v1/ops/discover/{tenant}/{remove,restore}` | A listing in Discover taken out or put back |

## Plans

The **Shop** and **Shop Plus** plans (prices are placeholders until decision B1) set the storefront's limits ([billing](billing.md)):

| | Shop | Shop Plus | Starter and above |
| --- | --- | --- | --- |
| Products and services shown (`storefront_items`) | 50 | 500 | 2,000 |
| Orders and bookings a month | 300 each (fair use) | 1,500 each | No limit |
| SMS to customers a month (`sms_monthly`) | 100 | 500 | 1,000 |
| Websites that may embed the pages (`embed_sites`) | 1 | 3 | 10 (the default) |
| Payment when customers order | No | Yes (with a verified business) | Yes |

Beyond `sms_monthly`, texts to customers are not sent (an email, if the customer gave one, still is) and the step's output says `sms_over_allowance`; verification codes always go. Beyond `storefront_items`, a publish is refused and the copied catalogue stops at the limit. Top-ups are not built yet.

## Not yet

- The model judging photos (the AI layer reads text only); photos are reviewed by people.
- Business verification through ID providers (Dojah, Prembly, Youverify) with automatic checks: a person checks for now.
- Proof-of-work and phone codes on orders for a page under attack.
- SMS top-ups.

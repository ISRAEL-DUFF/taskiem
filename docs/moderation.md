# Trust and safety for storefronts

Storefronts are public pages made by businesses Taskiem has often never met, so what goes on them is checked, people can report them, and Taskiem can take them down ([storefronts spec 7](spec/storefronts.md#7-trust-and-safety), decision 0036, 13). This is Phase 5, S8.

## Verification

| Level | How | Unlocks |
| --- | --- | --- |
| **Phone verified** | An owner or admin has linked WhatsApp or Telegram, or the owner agreed to a [field agent](agents.md) from their number | Publishing a page |
| **Business verified** | The owner asks (`POST /v1/storefront/verification`: legal name, address, a CAC number if any) and a person at Taskiem checks it | The **Verified business** badge; payment when customers order (`payment: at_order`); more than 50 orders and bookings a day; a first publish without waiting |
| **Agent onboarded** | A field agent recorded their visit: a photo of the place and where it is | Counts as business verified |

Taskiem can **take the badge away** (`POST /v1/ops/tenants/{id}/verification/remove`, with a reason the owner is told). The business and field agent levels go; a proved phone stays proved. What the badge allowed ends with it, on the published page too: a form paid when ordering is paid after the business accepts, an order's commitment fee is dropped, ticket and class forms (only ever paid at once) are turned off, and the page is back to 50 orders and bookings a day. The page itself stays up, and changes the owner has not published stay unpublished. The record moves to `tenant_verifications_removed` with who took it away, when and why. The owner can ask to be checked again.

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

**A business app's words** (its name, its lines, its commands: [business apps](spec/business-apps.md)) go through the same word list and model when it is published. Blocked: refused, with what and why. Flagged: the version waits for a person, and the one before goes on answering. Words already live are not judged again. What an app answers later comes from the company's system and is checked by its own rules ([app/v1](contracts/app-v1.md#the-answer)).

### What is not allowed

Weapons and ammunition; illegal drugs, and prescription drugs sold without a pharmacy; counterfeit and replica branded goods; investment, "doubling", money-flipping, forex-signal and crypto schemes; loans, savings or payments that need a licence the business does not hold; adult and sexual services; asking for passwords, PINs, OTPs, BVN or card and bank details; pretending to be a bank, fintech, telco, government agency or well-known brand.

## Reports

Every page's footer has **Report this page**: a reason (a scam, pretending to be someone else, selling something not allowed, offensive, something else), an optional message and an optional phone or email. It works without JavaScript, has a honeypot, and takes three a day from one address for one page. An IPv6 address counts by its /64, which one subscriber holds whole, so one person cannot pose as several reporters. The contact is sealed by the public host; an operator reveals it only to ask the reporter more, and that is audited. Hosted forms' **Report this form** reaches the same list.

When **three different people** have open reports on a page in the last 30 days, it is **suspended pending review** within a few minutes, and the owner is told.

Three such reports, on a business's page or its forms together, also take it out of Explore's sections, Featured, Recently viewed and the market until they are dismissed or acted on (`taskiem_page_reported`, migration 01904). Fewer change nothing: one person cannot take a business out. Staff still cannot feature a business while any report on it is open.

**Listings in Discover** ([taskiem-for-everyone §10](spec/taskiem-for-everyone.md#10-discover-finding-businesses)) are reported the same way, by people signed in to the Taskiem app (`POST /v1/discover/{business}/report`): a report of the kind `discover` in the same list, three a day from one person for one listing. Three different people with open reports in 30 days hide the listing until a moderator looks; dismissing the reports shows it again. Operators take a listing out of Discover, with a reason the owner is told, and put it back (`POST /v1/ops/discover/{tenant}/{remove,restore}`); a listing taken out stays out whatever the business's switch says.

## Suspension

A suspended page answers "This page is unavailable" on every address, and its forms take nothing. The owner is told in the app, and on the WhatsApp or Telegram they linked, and **appeals** by replying `APPEAL` and their message (or `POST /v1/storefront/appeal`). A suspended page cannot be published, closed or reopened until it is restored.

Restored by hand, a page's open reports are dismissed, and a review still waiting on the suspension (reports or an appeal) is approved with it, so the automatic check does not suspend it again for the same reports.

**A hosted form** is stopped by a person only, never by reports alone (`POST /v1/ops/forms/{id}/suspend`, with a reason the owner is told). Its address answers that there is no such form, it takes no answers, and the business cannot reopen it, sell with it, or bring it back by publishing its workflow again; the owner sees the reason on the Forms page and is told how to write to Taskiem. Its open reports are marked acted on. Restoring it (`/restore`) puts it back as it was (open, paused or closed; closed if its workflow is no longer live) and dismisses its open reports. Operators find a form by its address, or on its business's page in the console; a form only a business's own members open is not listed.

## Paused orders

Orders and bookings pause, and the forms say "not taking orders online right now", when:

- the month's orders or bookings reach the plan's `storefront_orders_monthly` or `storefront_bookings_monthly`;
- or a business not yet verified has taken 50 orders and bookings today (Lagos time).

The owner is told once; the pause lifts by itself when the month or day turns, the plan changes, or the business is verified. The scheduler checks every few minutes, so a busy page can go a little over.

## The review queue (operators)

The [operator console](operator-console.md) lists what waits, oldest first, with the page, its catalogue and photos, what the checks found, whether the business is verified, its agent and its open reports. Every decision needs the operator's passkey, is in the platform chain and the business's, and the owner is told.

| Kind | Approve | Reject (a note is required) |
| --- | --- | --- |
| `first_publish` | The page goes live | It returns to a draft with the note |
| `edit`, `catalogue` | Nothing changes | The page is suspended with the note |
| `reports` | The page is restored, the reports dismissed | It stays suspended, the reports marked acted on |
| `appeal` | A suspended page is restored | It stays as it is |
| `business` | The business is verified | Not verified, with the note |

Reported `ratings` come as a review too: approving shows them again except those named in `remove`, rejecting removes them all.

A decision can also reject single photos (`reject_photos`), and every new photo is on [one page](operator-console.md#review-queues). Items can be taken by one of the staff and noted on. Operators suspend and restore pages by hand too (`POST /v1/ops/storefronts/{tenant}/{suspend,restore}`), and dismiss or act on reports. At pilot scale one person in operations staffs the queue part-time, aiming at a decision within 4 working hours.

## API

| Endpoint | |
| --- | --- |
| `GET /v1/storefront/trust` | Verification, reviews, and why the page is held, suspended or paused (`orders_paused` is `unpaid` when the plan has been [unpaid too long](billing.md#an-unpaid-plan)) |
| `POST /v1/storefront/verification` | Ask Taskiem to verify the business |
| `POST /v1/storefront/appeal` | Appeal a suspension or a turned-down page |
| `GET /v1/ops/storefront-reviews`, `GET /v1/ops/storefront-reviews/{id}`, `GET /v1/ops/storefront-reviews/{id}/image?src=`, `POST /v1/ops/storefront-reviews/{id}/{approve,reject}` | The review queue (the image route shows the business's own stored photos to the console) |
| `GET /v1/ops/photos`, `POST /v1/ops/photos/{id}/{reject,restore}`, `POST /v1/ops/photos/seen` | Photos: taken down, allowed again, or looked at |
| `GET /v1/ops/review-work/{kind}/{id}`, `POST …/{take,leave,note}`, `POST /v1/ops/review-note/{id}/remove` | Who handles an item of a queue, and staff's notes |
| `GET /v1/ops/reports`, `POST /v1/ops/reports/{id}/{dismiss,action,contact}` | Reports |
| `POST /v1/ops/storefronts/{tenant}/{suspend,restore}` | Suspension by hand |
| `GET /v1/ops/forms?q=`, `POST /v1/ops/forms/{id}/{suspend,restore}` | Hosted forms: found by address, id or business; stopped and restored |
| `POST /v1/ops/tenants/{id}/verification/remove` | Take the Verified badge away |
| `POST /v1/ops/discover/{tenant}/{remove,restore}` | A listing in Discover taken out or put back; `GET /v1/ops/discover/{tenant}` says why it is not shown |
| `GET /v1/ops/apps`, `POST /v1/ops/apps/{tenant}/{approve,refuse,stop,resume}` | Business apps ([decision 0101](decisions/0101-business-apps.md)): the versions that wait for a person at Taskiem, and stopping an app that harms people. A report of an app is in Reports, of kind `app` |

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

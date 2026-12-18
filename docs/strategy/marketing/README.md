# Marketing kit

Date: 2026-10-26, updated 2026-11-30 · For the team: marketing, sales, QA, product, and investors

Four documents in the relay brand ([brand](../../brand/README.md)), written from the repository on 26 October 2026 and brought up to date on 30 November 2026: Taskiem as one system that runs a business from the chat, customers in the app (decision 0068), the phone app, paying and getting paid, payroll, business links, riders, schools, storefronts, saved things, made tools and pages. Each fact in them comes from the specs, decisions and code, and each figure from outside is sourced.

| Document | For | File |
| --- | --- | --- |
| Positioning brief | Everyone who writes or talks about Taskiem: who it is for, the problem, three pillars, proof points, messaging by audience, voice, and claims to hold back | [taskiem-positioning-brief.pdf](taskiem-positioning-brief.pdf) (one A4 page) |
| What is Taskiem? | Beginners: marketing, QA, product managers, new joiners. What Taskiem is, every feature with an example, how it helps SMEs and fintechs, what is live, notes for each team, FAQ | [what-is-taskiem.docx](what-is-taskiem.docx) (Word, 34 pages) |
| Onboarding businesses | Operators, field agents, partner success and support: the three ways to bring a business on (field agent, self-serve sign-up, `taskiem bootstrap`), what to set up first, each step, a visit script, the first week, verification, a staging rehearsal, troubleshooting and a quick reference. Written 28 October 2026 from [agents](../../agents.md), [onboarding](../../onboarding.md), [the staging runbook](../../runbooks/staging.md), [moderation](../../moderation.md) and [WhatsApp](../../whatsapp.md); where they disagree, the docs win | [onboarding-businesses.docx](onboarding-businesses.docx) (Word, 28 pages) |
| Investor presentation | Fundraising: problem, market, every feature area, trust, partners, business model, edge, progress, team and the ask, with speaker notes in the editable version | [taskiem-pitch-deck.pdf](taskiem-pitch-deck.pdf) (23 slides) |

## Business cards and staff ID cards

The [card maker](https://claude.ai/artifact/8cR1TFT5U9RiVB6RpwiruJ) makes both cards for one person, with a PDF download; `make-cards.mjs` makes them for a whole list. Both use one design, `cards/card-maker.html`: see [cards](cards/README.md).

## Social media calendar

`social/taskiem-social-calendar.xlsx` is a year of posts (52 weeks, 208 posts, four a week) that shows every built feature of Taskiem: the chat, workflows and all 107 templates, the 48 services, orders, invoices, getting paid and paying out, stock, riders, schools, business links, staff, reports, trust and the partner side. Each post has its hook, caption, call to action, hashtags, a visual brief in the brand and the doc it was checked against. `social/taskiem-social-calendar.csv` has the same rows for a scheduler.

- **Start here** sets the start date (the Calendar's dates follow it).
- **Claim check** marks 49 posts "Hold until …" (shaded amber): each says something not true yet, such as Taskiem's WhatsApp number, the AI describe-it, the wallet, the app in stores, people chats, or storefronts switched on. Post them only when the condition is met.
- **Coverage** lists all 606 rows of the feature list with the posts that show each one. Container steps are left out until they run in production.
- **Upcoming** holds five e-commerce posts. E-commerce is planned, not built ([spec](../../spec/ecommerce.md)), so they are not on the calendar.

### Profile and cover pictures

Drawn in the relay brand by `social/images/make-images.mjs` from the brand's files. The images are not kept in the repo: run `node docs/strategy/marketing/social/images/make-images.mjs docs/strategy/marketing/social/images` from the repo root to make them (needs Playwright with Chromium). It writes:

| File | Where it goes |
| --- | --- |
| `profile-1080.png`, `profile-400.png` | The profile picture everywhere: Instagram, Facebook, LinkedIn, X, TikTok, YouTube, the WhatsApp Channel. The mark sits inside the round crop |
| `facebook-cover-1640x624.png` | Facebook page cover. Words stay in the middle, which phones keep |
| `x-header-1500x500.png` | X header. The bottom-left is left clear for the profile picture |
| `linkedin-cover-2256x382.png` | LinkedIn page cover (twice LinkedIn's 1128 × 191). The left is left clear for the logo |
| `youtube-banner-2560x1440.png` | YouTube banner. Everything sits in the centre that every screen shows |

The covers show a real chat command (`remind my customers who owe me`) and the weekly reminder workflow, both built. They don't show describing a workflow in your own words, which waits for AI1. Instagram and TikTok have no cover.

### The introductory post

`social/intro/` holds the first post to pin on every page: the words for Instagram and Facebook, LinkedIn, X and the WhatsApp Channel, and `make-intro.mjs`, which draws its six-slide carousel, single image and story ([intro/README.md](social/intro/README.md)).

## One-page guides

`guides/` holds two A4 one-pagers to print or share, as PDFs, drawn by `make-guides.mjs` (run it from the repo root; it also writes PNG previews, which are not kept):

- **For businesses** (`taskiem-guide-for-businesses.pdf`): opening a business on the website, WhatsApp or Telegram; inviting the team; adding dispatch riders, finding them in Explore and paying them.
- **For dispatch riders** (`taskiem-guide-for-riders.pdf`): being added by a business or signing up as a delivery business; a delivery step by step; payment at the door; saying when they're working; getting paid.

Both follow [the rider guide](../../guide/your-riders.md), [Start from WhatsApp](../../guide/start-from-chat.md) and [the rider plan](../../spec/chat-riders.md). Before handing them out: riders, the business page and stock turn on with storefronts (claims register S2, S5); the WhatsApp parts need Taskiem's WhatsApp number (W1, W2); and riders signing up as their own business follows decision 0065, still marked Proposed.

## Editing them

The editable originals are Claude artifacts owned by the founder's account: the [pitch deck](https://claude.ai/artifact/1BccFeT6bA8771ELKzSrVF) (downloads as .pptx or PDF, with speaker notes) and the [positioning brief](https://claude.ai/artifact/VkLbjT1r236nHn5VNtnUvy). The guide and the onboarding playbook are edited in Word. When one changes, replace its file here.

## Before using them outside the team

- **Fill the deck's placeholders.** The team slide, the ask and the closing contacts have `[brackets]`.
- **Check the claims register.** The documents follow [the website's claims register](../website.md#claims-register). The deck's cover and notes say "Hosted in Nigeria", which needs the Nigerian region (P4-C1) before it is said in public.
- **Recheck figures as the product grows.** Counts are as of 30 November 2026: 105 templates and 48 services on the website's count (52 connector folders with Taskiem's own). Production is not deployed yet (staging is), so the documents say "built", never "live with customers". Market figures: 39.6 million MSMEs and about 46% of GDP (SMEDAN/NBS National MSME Survey, 2020 data); 95%+ of Nigerian internet users on WhatsApp (Statista, Q3 2024).
- **Taskiem is a working name**, pending the trademark search ([decision 0006](../../decisions/0006-working-name.md)).

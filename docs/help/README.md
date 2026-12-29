# The help manual: how each feature is written

The help manual explains every feature of Taskiem and how to do and set up everything in it, on the web, on the phone and in chat. An AI reads it to teach people who ask for help, and its pages are published for people to read themselves.

**It is for everybody who uses Taskiem**, not only business owners:

| Who (`for:`) | For example |
| --- | --- |
| `owner` | Runs a business, a school or an online shop |
| `staff` | Cashier, shift manager, bursar, teacher, rider, sales person, the person at the gate |
| `customer` | Orders, books, pays or fills in a form, with or without a Taskiem account |
| `family` | A parent or guardian: fees, receipts, results |
| `person` | Uses Taskiem for themselves: the You side, chats, groups, a wallet |

Taskiem's own team and partners' developers have their own guides, so what only they see stays out, and is never published here.

This page is the method. **Follow it for every feature, in order, and leave nothing out.** If a step turns out to be wrong or missing, change this page first, note it under [Changes to this method](#changes-to-this-method), then carry on. Never quietly skip a step.

## The rules that matter most

1. **The product is the truth.** Write what the code and the screens do today. The specs in `docs/spec/`, the [owner guides](../guide/index.md) and the atlas are leads to check, never sources to copy: they can be out of date.
2. **Nothing is left out in silence.** Every screen, setting and action is either on a page or listed in the [coverage list](#1-list-everything-first) as not for users, with the reason.
3. **Never guess.** Something you could not confirm is not written as fact. It goes in the coverage list as **Waiting**, with what it waits for.
4. **Exact words.** Buttons, tabs and settings are named as the screen names them, in bold.
5. **One feature at a time.** A page is finished, checked and tested before the next one starts.

## Where things live

| Path | What it holds |
| --- | --- |
| `docs/help/README.md` | This method |
| `docs/help/coverage/<area>.md` | Everything in an area, and which page explains it |
| `docs/help/coverage.mjs` | The command that finds what has no row |
| `docs/help/pages.mjs` | The command that holds the pages to this method, and lists those out of date (`make help-stale`) |
| `docs/help/problems.md` | Faults in the product found while writing, for the founder to decide on |
| `docs/help/<area>/<feature>.md` | One page per feature |
| `docs/help/questions/<area>.jsonl` | The questions the AI is tested with |

An area is a part of Taskiem as people know it. Each has one list: `settings`, `chat`, `team`, `orders`, `shop`, `stock`, `desk`, `linked`, `money`, `paying`, `invoices`, `payroll`, `schools`, `voice`, `building`, `you`, `people`, and `not-for-users` for what nobody outside Taskiem's own team or its partners sees.

## 1. List everything first

Before any page in an area is written, list what the area holds in `coverage/<area>.md`. Sweep every source below. Do not list from memory or from an existing guide.

| Look for | Where |
| --- | --- |
| Web pages, sheets and dialogs | The command below, and the menu in `web/src/App.tsx` and `web/src/lib/navGroups.ts` |
| Phone pages, tabs and sheets | The command below, and the tabs in `mobile/lib/main.dart` |
| Switches and choices | `TkSwitch`, `showTkPick`, `pickOneOf` on the phone; checkboxes, selects and `Field` on the web |
| Everything that can be changed | Every `post`, `put`, `patch` and `delete` in `api/openapi/openapi.yaml` |
| What can be done in chat | `api/chat_actions.go`, and the word lists it is held to |
| Who may do it | `engine/access/access.go`, and any check on a role in the handler itself |
| Which part it belongs to | `api/areas.go` |
| Notifications and messages sent | `engine/push/push.go`, and what the feature sends by WhatsApp, Telegram, SMS or email |
| Limits, starting values, refusals | The handler and its migration in `engine/db/migrations/` |

A command finds what can be found by how the code is written, and says what has no row yet:

```sh
node docs/help/coverage.mjs            # what is missing or wrong; fails if anything is
node docs/help/coverage.mjs list bills # everything found with "bills" in it, and where it is
node docs/help/coverage.mjs summary    # how many rows of each status, by area
```

Each thing it finds has a key: `route:/orders` (a web address), `web:pages/OrderQueue#OrderCard` (a part of a web page with something to fill in or choose), `phone:chat/orders_tab#OrdersTab`, `api:PUT /v1/order-settings`, `chat:sales.sell`, `bell:`, `push:`, `whatsapp:`, `public:`, `role:` and `area:`. Every key must be on a row.

**The keys are only where to look.** Read the code behind each one: a settings page is one key and may hold twenty settings, and each of them gets a row of its own. What the command does not look for (the phone menu by USSD, a limit in a handler, a sheet of an unusual kind) is found by reading, and its row names the file.

One row for each thing a person can see, do, set, be told or be stopped by:

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Let go of an order after | Setting | Orders settings | Orders settings | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Loaded` `phone:chat/orders_settings#OrdersSettingsPage` `api:PUT /v1/order-settings` |

- **Thing** is what a person would call it: the words on the screen for a setting, the task for an action ("Refund part of an order"). Never a name from the code.
- **Web**, **Phone** and **Chat** say where it is, by the names on the screen (a page, then its tab or section), or **No** when it is not there. **?** is not allowed: look.
- **Page** is the help page that will explain it. A page is one feature, small enough to answer one kind of question; an area has as many as it needs.
- **Found at** is every key the row answers for. The same thing on the web, on the phone and in the server is one row with all its keys. A key may be on many rows.

**Kind** is one of: Screen, Action, Setting, Message, Limit. **Status** is one of:

- **To do**: found, not written yet.
- **Written**: on its page, not checked yet.
- **Done**: passed the [checklist](#4-the-checklist).
- **Waiting**: cannot be finished yet, with what it waits for.
- **Not for users**: with the reason (an operator's tool, internal). Something a person would want to do but no screen or chat offers ("Correct a student's name") is **not** this: it is **To do**, with **No** in all three places, and its page says that it cannot be done and what to do instead.

The list is complete when `node docs/help/coverage.mjs` passes and every part it names has been read for what is inside it.

### Is it turned on?

Some features are in the code but show only where Taskiem's own servers are set up for them. The manual must not teach what a person cannot open. Each of these is off, or unavailable, until it is set up:

| Feature | Set up by |
| --- | --- |
| Shops, order forms, bookings and forms on public pages; a business's own web address | `TASKIEM_PUBLIC_*` ([public host](../public-host.md)) |
| The wallet, and receiving money through Taskiem | `TASKIEM_ISWALLET*` |
| Plans and paying for Taskiem | `TASKIEM_BILLING` ([billing](../billing.md)) |
| Voice notes and speaking to Taskiem | `TASKIEM_TRANSCRIBE_*` ([languages](../languages.md)) |
| Languages besides English | `TASKIEM_LANGUAGES` |
| Building with AI, and reading photos with AI | `TASKIEM_AI_*` ([AI](../ai.md)) |
| Signing up in WhatsApp, Telegram or Slack | `TASKIEM_CHAT_SIGNUP` |
| WhatsApp, Telegram, text messages and email | `TASKIEM_WHATSAPP_*`, `TASKIEM_TELEGRAM_*`, `TASKIEM_SMS_*`, `TASKIEM_SMTP_URL` |
| Notifications on the phone app | `TASKIEM_FCM_*` |
| Starting a workflow from an email | `TASKIEM_MAIL_ENABLED` |

Which of them are on for customers today is the founder's to say, area by area, before its pages are written. A page about one says in "Who can use it" that it may not be on yet.

## 2. Write the feature's page

For each feature, in this order:

1. **Read the code** for it on every surface: the web page, the phone page, the chat action, and the server's handler behind them.
2. **Use it.** Run it and do each task yourself on the demo world (`web/e2e/demo/`), or for the phone, look at its screens in `mobile/test/looks/` and drive it in a test. Write down the words on the screen.
3. **Compare the surfaces.** Note what one has and another does not.
4. **Fill in the template** below, every heading.
5. **Update the coverage list.** Anything new you found gets a row. A fault in the product goes in [problems](problems.md): the page says what happens today, never what should.

### The template

Keep every heading, in this order. When one does not apply, write why in a line ("There is nothing to set up."), so a gap is never mistaken for something forgotten.

````markdown
---
id: orders/orders-settings
title: Orders settings
area: orders
also_called: [order stages, kitchen steps, branches, closing time]
for: [owner, staff]        # owner, staff, customer, family, person
who_can_see: [owner, admin]     # roles, as engine/access/access.go gives them
who_can_change: [owner, admin]
needs: [orders]            # parts that must be on, connections, a plan
on: [web, phone]           # web, phone, chat
sources: [web/src/pages/OrderSettings.tsx, mobile/lib/chat/orders_settings.dart]
verified: 0000000          # the commit it was last checked against
---

# Orders settings

## What it is
Two or three sentences: what it does and why someone would want it.

## When to use it
The situations a person is in, in their own words.

## Words you will see
Each term on the screen and what it means.

## Where to find it
- **Web:** the menu path, then the page.
- **Phone:** the tab, then each tap.
- **Chat:** what to type or tap.

## Who can use it
Which roles see it, which can change it, what must be turned on first, and
what someone without access sees.

## How to
### Rename a stage
One task to a heading, named as a person would ask for it.
**On the web**
1. …
**On the phone**
1. …
**In chat**
1. …
**What happens next:** what the screen says, who is told, what else changes.
**To undo it:** how, or that it cannot be undone.

## Every setting
### Let go of an order after
- **What it does:** …
- **Choices:** …
- **Starts as:** …
- **When you change it:** what changes, from when, and for which orders.
- **Who can change it:** …
- **Where:** web, phone, or both.

## Messages it sends
Who gets what, when, by which channel, and how to turn it off.

## If something goes wrong
What the person sees, why, and what to do. Include every refusal the server
can give and "I can't see it".

## What it does not do
Limits, and what works only on the web or only on the phone.

## Questions people ask
Real wordings, each with a short answer.

## Related
Links to other pages, each with why.
````

## 3. How to write it

- **Plain words**, for someone who is not technical and may be new to Taskiem: a trader, a parent, a rider, a customer who has no account. Never the words in [Appendix C](../spec/no-technical-steps.md#appendix-c-words-an-owner-never-sees), except on a page about the technical parts, which explains each one it uses.
- **Each kind of person has their own steps.** Where a feature has two sides (a shop refunds, a customer is refunded), each side is told in its own words, under its own heading or on its own page. Never tell a customer to open a page only the business has.
- **Safe for anyone to read.** The pages are public: no way around a check, nothing about how fraud or abuse is caught, no address or detail of Taskiem's own servers.
- **Each section stands alone.** The AI may be given only one section, so it must name the feature and make sense by itself. Never "as above" or "the same as before".
- **Web and phone steps are apart**, always, even when they are nearly the same. If something cannot be done on one of them, say so and say where it can be.
- **One action to a step**, with the exact name of what to press and what the person sees after.
- **Say what cannot be undone, costs money or messages customers** before the step that does it, not after.
- **Real examples** from Nigerian businesses, in naira. Never real people's details.
- **No pictures as the only explanation.** The AI and a screen reader need the words.
- **No promises.** Nothing planned, nothing "coming soon".

## 4. The checklist

A page is **Done** only when every line is true. Copy the list into the pull request and tick it there.

- [ ] Every row for this feature in the coverage list is on the page, or marked with a reason.
- [ ] Every heading of the template is there and filled in.
- [ ] Every task was done on the web by following the written steps exactly.
- [ ] Every phone step was checked against the phone's current screens.
- [ ] Every chat command was checked against the chat's list of actions.
- [ ] Every setting has what it does, its choices, its starting value and what changing it does.
- [ ] Starting values and limits were read from the code, not from the screen alone.
- [ ] Who can see it and who can change it were checked in the server's code, not only in what the screen hides.
- [ ] Every refusal the server can give is under "If something goes wrong".
- [ ] Every button and label is spelled as it is on the screen.
- [ ] `sources` lists every file read, and `verified` is the commit checked.
- [ ] The test questions are written, and the AI answered them correctly from the page alone.
- [ ] It serves everyone in its `for:`, each with their own steps.
- [ ] It is safe for anyone to read, and shows on the help site only if its feature is on for customers.
- [ ] `make docs-check` passes.

If a line cannot be ticked, the page is **Waiting**, not Done.

## 5. Test it with questions

Write at least ten questions for each feature in `questions/<area>.jsonl`, in the words people use, spelling mistakes and Pidgin included. Cover:

- what it is, and what one setting means;
- how to do a task on the web, and the same task on the phone;
- someone whose role does not allow it;
- a part that is turned off;
- something that went wrong;
- something it cannot do, where the right answer is that it cannot;
- something the manual does not cover, where the right answer is "I don't know" and where to get help.

Each question is one line: `{"id", "page", "for", "on", "ask", "must"}`, where `must` lists the facts its answer must contain. Give the AI the manual and nothing else. A wrong answer is a fault in the page until shown otherwise: fix the page, then ask again.

## 6. Keep it true

- **A change to a feature changes its page** in the same pull request: a new button name, setting, role or limit.
- A page whose `sources` have changed since its `verified` commit is **out of date** until it is read again. `make help-stale` lists those pages. Read what changed, correct the page, then set its `verified` to the new commit.
- `node docs/help/pages.mjs` fails when a page leaves out a heading, a surface or its ten questions.
- A new screen, setting or action with no row makes `node docs/help/coverage.mjs` fail.
- A question the AI could not answer becomes a row in the coverage list.

## What the AI is held to

This is what the manual is written for. The AI itself is built later.

- It answers only from the manual, and says so when the answer is not there.
- It knows the person's role, whether they are on the web or the phone, and which parts their business has on, and answers for those.
- It explains; it does not act for the person or see their records because of the manual.
- It never asks for a PIN, a password or a code.

## The order of work

1. The coverage list for every area.
2. **Orders**, written completely and tested, as the model for the rest. This method is corrected from what it teaches.
3. The other areas, one at a time, in an order agreed with the founder.

**Screens that are changing.** The phone's screens are being fixed and the web is to be moved to the phone's look. What a feature does, its settings and its rules can be written now. Its steps are written from today's screens, and `make help-stale` says which pages to read again when a screen changes.

## Decided

| Question | Answer |
| --- | --- |
| Whom is the help for? | Everybody (28 December 2026). |
| Are the pages published for people to read? | Yes, on a help site of its own, made to be a pleasure to read (28 December 2026). Never on the docs site, which the founder means to retire. A page appears when it is **Done** and its feature is on for customers. This method and the lists stay internal. |
| What does the help site look like? | The app's own screens on 3D phones, with the taps played, in dark pine, lime and white. No drawings or cartoons (28 December 2026). The approved sample is [website/help-sample](../../website/help-sample/README.md). |

## Still to decide

| Question | Until it is decided |
| --- | --- |
| Which of the features under [Is it turned on?](#is-it-turned-on) are on for customers today? | Every one is listed. Asked for each area before its pages are written. |
| Which languages, besides English? | English only. Test questions include Pidgin. |

## Changes to this method

| Date | Change |
| --- | --- |
| 28 December 2026 | First version. |
| 28 December 2026 | A command finds what has no row; the lists gained **Found at**, and the areas are named. |
| 28 December 2026 | The help is for everybody, and its pages are published on a help site of their own, not the docs site. |
| 28 December 2026 | The help site's look is decided, and its sample is kept in `website/help-sample`. |
| 29 December 2026 | Steps are written from today's screens instead of waiting for them to settle; `make help-stale` lists the pages to read again. |
| 29 December 2026 | A command holds each page to the template. The shape of a test question is set. |
| 29 December 2026 | The command also checks that every setting says all six things. A restriction that a fault lets people get round is not explained on the page, only in [problems.md](problems.md). |

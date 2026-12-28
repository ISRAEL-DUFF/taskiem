# The help manual: how each feature is written

The help manual explains every feature of Taskiem and how to do and set up everything in it, on the web, on the phone and in chat. An AI reads it to teach people who ask for help.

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
| `docs/help/<area>/<feature>.md` | One page per feature |
| `docs/help/questions/<area>.jsonl` | The questions the AI is tested with |

An area is a part of the business as people know it: getting started, home, chat, selling, stock, money, invoices, paying people, payroll, schools, team, linked businesses, voice, building (workflows, forms, tables, pages), settings, and the You side.

## 1. List everything first

Before any page in an area is written, list what the area holds in `coverage/<area>.md`. Sweep every source below. Do not list from memory or from an existing guide.

| Look for | Where |
| --- | --- |
| Web pages, sheets and dialogs | The first two commands below, and the menu in `web/src/App.tsx` and `web/src/lib/navGroups.ts` |
| Phone pages, tabs and sheets | The third command below, and the tabs in `mobile/lib/main.dart` |
| Switches and choices | `TkSwitch`, `showTkPick`, `pickOneOf` on the phone; checkboxes, selects and `Field` on the web |
| Everything that can be changed | Every `post`, `put`, `patch` and `delete` in `api/openapi/openapi.yaml` |
| What can be done in chat | `api/chat_actions.go`, and the word lists it is held to |
| Who may do it | `engine/access/access.go`, and any check on a role in the handler itself |
| Which part it belongs to | `api/areas.go` |
| Notifications and messages sent | `engine/push/push.go`, and what the feature sends by WhatsApp, Telegram, SMS or email |
| Limits, starting values, refusals | The handler and its migration in `engine/db/migrations/` |

```sh
grep -oE 'path="[^"]+"' web/src/App.tsx | sort -u
grep -rnE '<(Modal|Sheet)\b' web/src
grep -rnE 'class \w+(Page|Screen|Sheet|Tab) ' mobile/lib
```

These find most screens, not all: a page with routes of its own (`/you/wallet/*`), or a sheet opened by a function, is found by reading the code.

One row for each thing found:

| Thing | Kind | Web | Phone | Chat | Page | Status |
| --- | --- | --- | --- | --- | --- | --- |
| Let go of an order after | Setting | Orders settings | Orders settings | No | `selling/orders-settings.md` | To do |

**Kind** is one of: screen, action, setting, message, limit. **Status** is one of:

- **To do**: found, not written yet.
- **Written**: on its page, not checked yet.
- **Done**: passed the [checklist](#4-the-checklist).
- **Waiting**: cannot be finished yet, with what it waits for.
- **Not for users**: with the reason (an operator's tool, not turned on yet, internal).

The list is complete when every result of every sweep has a row. If the same thing is found twice, both places go on its one row.

## 2. Write the feature's page

For each feature, in this order:

1. **Read the code** for it on every surface: the web page, the phone page, the chat action, and the server's handler behind them.
2. **Use it.** Run it and do each task yourself on the demo world (`web/e2e/demo/`), or for the phone, look at its screens in `mobile/test/looks/` and drive it in a test. Write down the words on the screen.
3. **Compare the surfaces.** Note what one has and another does not.
4. **Fill in the template** below, every heading.
5. **Update the coverage list.** Anything new you found gets a row.

### The template

Keep every heading, in this order. When one does not apply, write why in a line ("There is nothing to set up."), so a gap is never mistaken for something forgotten.

````markdown
---
id: selling/orders-settings
title: Orders settings
area: selling
also_called: [order stages, kitchen steps, branches, closing time]
for: [business]            # business, person (the You side), customer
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

- **Plain words**, for someone who sells for a living and is not technical. Never the words in [Appendix C](../spec/no-technical-steps.md#appendix-c-words-an-owner-never-sees), except on a page about the technical parts, which explains each one it uses.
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

Each question names the page and the facts its answer must contain. Give the AI the manual and nothing else. A wrong answer is a fault in the page until shown otherwise: fix the page, then ask again.

## 6. Keep it true

- **A change to a feature changes its page** in the same pull request: a new button name, setting, role or limit.
- A page whose `sources` have changed since its `verified` commit is **out of date** until it is read again. A command to list those pages, as `make atlas-stale` does for the atlas, is built with the first area.
- A question the AI could not answer becomes a row in the coverage list.

## What the AI is held to

This is what the manual is written for. The AI itself is built later.

- It answers only from the manual, and says so when the answer is not there.
- It knows the person's role, whether they are on the web or the phone, and which parts their business has on, and answers for those.
- It explains; it does not act for the person or see their records because of the manual.
- It never asks for a PIN, a password or a code.

## The order of work

1. The coverage list for every area.
2. **Selling: Orders**, written completely and tested, as the model for the rest. This method is corrected from what it teaches.
3. The other areas, one at a time, in an order agreed with the founder.

**Screens that are changing.** The phone's screens are being fixed and the web is to be moved to the phone's look. What a feature does, its settings and its rules can be written now. Its steps are written once that area's screens are settled; until then they are left out and their rows are **Waiting**.

## Still to decide

| Question | Until it is decided |
| --- | --- |
| Is the help for businesses only, or also for their customers and people on the You side? | Businesses first. `for:` on each page says whom it serves, so the others can be added without rewriting. |
| Are the pages also published for people to read? | Not published: they are on the docs site's internal list. |
| Which languages, besides English? | English only. Test questions include Pidgin. |

## Changes to this method

| Date | Change |
| --- | --- |
| 28 December 2026 | First version. |

# The web dashboard, redesigned for the desktop

Asked for by the founder, 29 December 2026: the dashboard should be as
beautiful as the phone app, modern, and **designed for a desktop**, not the
old pages in new colours. This is the plan, waiting for the founder's yes.
Phase 0 is built; nothing after it is. Each phase is recorded here as it
lands.

## What is wrong today

- Pages are one narrow column (1,240 px at most) with empty space beside it.
- Opening an invoice, an order or a payment leaves the list, and going back
  starts it again. Working through ten of them is twenty page loads.
- There is no top bar: search is an icon on Home and Chat only, and each
  "new" button is on its own page.
- Orders, Money and Stock are long pages to scroll, not a day at a glance.

## What stays

- **The look** is the phone app's open look
  ([mobile-app-look.md](mobile-app-look.md)): white or near-black pages, the
  pine hero, DM Sans titles, letters on pale colours, thin lines, no cards.
- **What each page can do**, its words and its address. Old links work.
- **The phone layout**: under 861 px wide the pages keep one column, a tab
  bar and the drawer.
- **The chat and the workflow builder** already fill the window. They take
  the colours and keep their layouts.
- **The server.** Every figure below comes from a call a page makes today.

## The three widths

| Window | Layout |
|---|---|
| Up to 860 px | The phone's: one column, tab bar |
| 861 to 1359 px | Side menu, top bar, wider pages; a row opens its own page |
| 1360 px and up | All of it: lists with the open one beside them, the orders board |

## The designs

### The frame (every page)

```text
┌────────────┬──────────────────────────────────────────────────┐
│ ▣ Ada's  ⌄ │  ⌕ Search orders, customers, money…  Ctrl K   + New   🔔 │
│            ├──────────────────────────────────────────────────┤
│ Home       │                                                  │
│ Chat       │   the page, using the whole width                │
│ Orders     │                                                  │
│ Money  …   │                                                  │
│ ada  ⎋     │                                                  │
└────────────┴──────────────────────────────────────────────────┘
```

The top bar stays while the page scrolls. **New** opens a short menu: an
invoice, a sale, a task, a payment, only what the person may do. The bell
moves up from the side menu.

### Home

```text
┌ pine: Good morning, Ada · ₦2,430,600 today · the day's line ┐ │ Needs you  3
└─────────────────────────────────────────────────────────────┘ │  Approve ₦450,000
 Orders now: To accept 1 · Preparing 0 · Ready 0 · On the way 0  │  Match ₦37,500
 ─────────────────────────────┬──────────────────────────────── │  Order from R•••
 Money in, last 7 days (bars) │ Owed to you ₦212,000            │ Finish setting up
                              │  who is late first              │ Activity
```

What needs an answer has its own column on the right, always in view.

### Orders: a board

```text
 Orders   [Board | List]   Place ⌄  Paid  Pay on delivery …
 To accept 1    │ Preparing 4   │ Ready 2       │ On the way 1  ┃ P-DA5JSQ
 ┌────────────┐ │ ┌───────────┐ │               │               ┃ Rivers Foods
 │Rivers Foods│ │ │…          │ │               │               ┃ 40 × Jollof …
 │₦260,000    │ │ └───────────┘ │               │               ┃ ₦260,000
 │Accept      │ │               │               │               ┃ Accept  Decline
 └────────────┘ │               │               │               ┃
```

A column for each stage the business uses, by its own names. Each order has
its next step as one button, and opens beside the board. **List** is today's
queue, with ticking many and the keys; the page remembers which was chosen.
An order here is the one place a card is right: it is a thing that moves.

### Invoices and Transactions: the list, and the open one beside it

```text
 Invoices            + New ┃ INV-0002 · Lagos Business Hub      ⤢  ✕
 Owed ₦212,000 · 1 late    ┃ pine: Still due ₦68,500 · overdue
 All  Sent  Overdue  Paid  ┃ What it is for …
 ● M•••    ₦47,500  Sent   ┃ Payments …
 ● L•••    ₦68,500  Late ◀ ┃ Send again   Void
 ● R•••    ₦96,000  Sent   ┃
```

The list stays where it was; the address changes, so a link and Back work.
With nothing open, the right side shows who owes, the latest first.
Transactions is the same, its list a table: what, account, time, status,
amount. **A new invoice** has the form on the left and, on the right, the
invoice as the customer will see it, changing as you type.

### Money

The period's net and its bars across the page. Under it two columns: what
came in by kind and from where on the left; what to look at (not matched,
leaks, the last payout, fees) on the right. The channels' table is full
width at the foot.

### Stock

Today's sales with **Record a sale**, and what is low beside it. Under them,
what is counted as a table that can be searched: item, left, reorder at,
cost, sold as. A row opens its history and its actions beside the table.

## The phases

| Phase | What is built | Pages |
|---|---|---|
| **0. The look** (built) | Colours, type, rows, faces, the pine hero, light and dark | All |
| **1. The frame** | Side menu, top bar, search with Ctrl K, New, full width; the parts later phases share: list with detail, board, table, right column | All |
| **2. Home and Orders** | The designs above | Home, Orders, one order, orders from linked businesses |
| **3. Money** | The designs above; the 13 Money tabs in four named groups | Money and its tabs, Invoices, Debtors, Bills, Pay people, Wallet |
| **4. Selling** | Stock; bookings as a week; the storefront's editor with its preview always beside it | Stock, Storefront, Bookings, Riders, Deliveries, Suppliers, Price lists |
| **5. People and work** | Tasks in columns; an approval with its facts beside it; staff with the open person beside the list | Tasks, Approvals, Staff, Members, Payroll, Schools |
| **6. Build, Settings and You** | Settings with a menu of its own; lists with detail for activity and tables | Workflows, Activity, Tables, Templates, Connections, Settings, the You side |
| **7. The last pass** | Every page looked at once more, the guide finished | All |

Phases 1 and 2 set the pattern for the rest, so **the founder looks at
pictures of them before phase 3 starts**.

## When a phase is done

1. Each of its pages is looked at in light and dark, at 1440, 1920, 1280 and
   390 px, with a day's real-looking data (`web/e2e/demo`), and empty.
2. Nothing scrolls sideways, at 360 px too.
3. Type check, lint and all unit tests pass.
4. The browser tests for its pages pass, with new ones at 1440 px for the new
   layouts. A test changes only where the design did, and never to hide a
   fault.
5. The accessibility checks pass in both themes, and the board and the lists
   with detail work by keyboard alone.
6. The screen guide ([docs/brand/screens.md](../brand/screens.md)) says the
   new way, and the work is pushed.

## Risks

- **The browser tests open at 1280 px**, so they see the middle layout. Lists
  with detail and the board need their own tests at 1440 px.
- **The board reads one page for each stage.** It shows the oldest 50 of each,
  with the true count, and reads again as the queue does now. On a day of
  3,000 orders the list is still the faster tool.
- **The frame changes every page at once**, so phase 1 runs all the browser
  tests, not only its own.

## Phase 0: the look (29 December 2026)

`web/src/open.css`, loaded after `styles.css` by the dashboard alone, so what
partners embed does not change. Type check and unit tests pass. The browser
tests and the accessibility checks have not been run on it yet: they are
phase 1's first step.

# The web dashboard, redesigned for the desktop

Asked for by the founder, 29 December 2026: the dashboard should be as
beautiful as the phone app, modern, and **designed for a desktop**, not the
old pages in new colours. This is the plan; the founder said yes to phase 1 the same day, and to phase 2 after it.
All of its phases, 0 to 7, are built. Each phase is recorded here as it lands.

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
│ ▣ Ada's  ⌄ │  ⌕ Search everything               Ctrl K   + New   🔔 │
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
| **1. The frame** (built) | Side menu, top bar, search with Ctrl K, New, full width; a list with the open one beside it, first on Transactions | All |
| **2. Home and Orders** (built) | The designs above | Home, Orders, one order, orders from linked businesses |
| **3. Money** (built) | The designs above; the 13 Money tabs in four named groups | Money and its tabs, Invoices, Debtors, Bills, Pay people, Wallet |
| **4. Selling** (built) | Stock; bookings as a week; the storefront's editor with its preview always beside it | Stock, Storefront, Bookings, Riders, Deliveries, Suppliers, Price lists |
| **5. People and work** (built) | Tasks in columns; an approval with its facts beside it; staff with the open person beside the list | Tasks, Approvals, Staff, Members, Payroll, Schools |
| **6. Build, Settings and You** (built) | Settings with a menu of its own; lists with detail for activity and tables | Workflows, Activity, Tables, Templates, Connections, Settings, the You side |
| **7. The last pass** (built) | Every page looked at once more, the guide finished | All |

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
partners embed does not change.

**The chat and the signed-out pages keep their look on a phone.** The phone
app copies them picture by picture (`web/e2e/parity.spec.ts`), and the first
version of this phase changed them. The open look is now on everywhere but
there (`web/src/lib/look.ts`); on a computer they have it too.

## Phase 1: the frame (29 December 2026)

`web/src/frame.tsx`, `frame.css` and `lib/frame.ts`.

- **The bar**, over every page from 861 px wide but the chat and the builder:
  search, New and the bell (moved from the side menu).
- **Search** opens over the page: its button, Ctrl K, or ⌘K on a Mac. Arrows
  go down what was found and Enter opens the first. An action found is done
  over the page. `/search` stays, for a phone and for links.
- **New**: an invoice, a sale, a payment, a task, only what the person may do.
  A sale, a payment and a task open their form on their page.
- **Full width**: a page takes the window, 1,680 px at most.
- **A list with the open one beside it** (`Split`), from 1,360 px wide. Built
  on **Transactions**, brought forward from phase 3, so that it is proven on a
  real page: the list keeps its place, its filters and what was read; the
  address changes; Back and a link work; Esc closes.
- **The board, the table and the right column are not in this phase.** Each is
  built with the first page that has it (Orders and Home in phase 2, Stock in
  phase 4), where it can be tried with real data and the browser tests.

Tests: `web/e2e/desktop-frame.spec.ts` (at 1440 px, by keyboard, axe in both
themes) and `web/src/lib/frame.test.ts`.

## Phase 2: Home and Orders (29 December 2026)

`web/src/pages/OrderBoard.tsx`, `lib/orderBoard.ts` and `desk.css`; Home, one
order and the two full lists changed where they were.

- **Home** as drawn, from 1,360 px wide: orders now, the last 7 days' money
  and who owes in the middle, what needs an answer on the right, always in
  view. Narrower computers have the same in two columns.
- **Orders** as drawn: the board, or the list, whichever was chosen last. An
  order opens beside the board and is accepted or declined there. **Waiting
  for the customer** is a column only while something waits; **Done** and
  **Cancelled** are links to the list, with their counts.
- **All customer orders** and **All linked orders** keep their place with the
  open order beside them, as Transactions does.
- **One order** on a page of its own has two columns from 1,100 px.
- **The phone is as it was**, and asks the server for nothing more.

Tests: `web/e2e/desktop-orders.spec.ts` (at 1440 px, by keyboard, empty, axe in
both themes) and `web/src/lib/orderBoard.test.ts`. The first test of
`order-queue.spec.ts` now chooses **List** before it starts.

## Phase 3: Money (29 December 2026)

`web/src/pages/Money.tsx`, `Invoices.tsx`, `InvoicePreview.tsx`,
`Transactions.tsx`, `Bills.tsx`, `Payments.tsx`, `MoneyPayouts.tsx`,
`WhoOwes.tsx`, `Wallet.tsx`, `Movements.tsx` and `desk.css`.

- **The tabs** (12, and the business's own pages placed under Money) are in four
  named groups: Your money, Owed and lost, Add by
  hand, Set up. A phone keeps them in one line.
- **Money** as drawn. The period and its words are on one line; the bars are
  taller; what to look at stands on the right.
- **Invoices** as drawn, with who owes on the right while none is open. The
  filters used most are one press away, the rest under **Other…**. One invoice
  on a page of its own has two columns from 1,100 px.
- **A new invoice** as drawn: what the customer will see, changing as it is
  typed, in the words of the invoice's own page.
- **Transactions** is a table from 1,100 px. When one opens, the table keeps
  its place and gives up the account.
- **Debtors, Bills, Pay people and Paid to your bank** have the open one
  beside the list too. While none is open, Bills has how bills are paid and
  Pay people has what staff may pay.
- **Wallet, Fees, Cash and expenses, Leaks, To match and both settings pages**
  are in two columns.
- **Not built: the button that opens the one beside on its whole page (⤢).** A
  narrower window has that page already.
- **The phone is as it was**, and every address still works.

Tests: `web/e2e/desktop-money.spec.ts` (at 1440 px, by keyboard, empty, axe in
both themes) and `web/src/lib/frame.test.ts`.

## Phase 4: Selling (29 December 2026)

`web/src/pages/StorefrontStock.tsx`, `BookingWeek.tsx`,
`StorefrontBookings.tsx`, `Storefront.tsx`, `Look.tsx`, `StorefrontFronts.tsx`,
`StorefrontRiders.tsx`, `Dispatch.tsx`, `StorefrontSuppliers.tsx`,
`PriceLists.tsx`, `lib/bookingWeek.ts`, the shared parts in `frame.tsx`
(`TabGroups`, `RowTable`, `SectionIndex`, `Face`) and `desk.css`.

- **The Storefront's tabs** are in three named groups: Your page, Customers,
  Goods. A phone keeps them in one line, in the old order.
- **Stock** as drawn. What is counted is a table from 1,100 px, searched by
  item, what it is sold as, category or supplier. A row opens the item: its
  actions, facts and history, beside the table from 1,360 px and as a page of
  its own under that (`/storefront/stock?item=…`).
- **Bookings** are a week from 1,100 px, moved through a week at a time, with
  the open booking (Move, Cancel) beside it. The list is one press away, and
  the one chosen is remembered.
- **The storefront's editor** keeps the preview, Save draft and Publish in view
  beside every part of the page; from 1,360 px the parts are listed on the
  left. The Look has its preview beside it too, and one front has its settings
  beside its items and forms.
- **Riders, suppliers and price lists** are tables with the open one beside
  them from 1,360 px; **deliveries** are a table from 1,100 px, with the order
  beside it from 1,360 px.
- Mended on the way: Fronts said only "not found" before the storefront was
  made, and an order a rider completed showed the rider's id as who decided it.
- **The phone is as it was**, and every address still works.

Tests: `web/e2e/desktop-selling.spec.ts` (at 1440 px, by keyboard, axe in both
themes), `web/src/lib/bookingWeek.test.ts` and `stock.test.ts`.

## Phase 5: People and work (29 December 2026)

`web/src/pages/Tasks.tsx`, `TaskBoard.tsx`, `Approvals.tsx`, `Staff.tsx`,
`StaffPerson.tsx`, `Members.tsx`, `Payroll*.tsx`, `Payslip.tsx`,
`Schools.tsx`, `School*.tsx`, `lib/tasks.ts`, `lib/team.ts` and `desk.css`.

- **Tasks** stand in columns: Late, Today, Later, Can't and Done. Late and
  Can't show only when they hold something. A card has its next step; from
  1,360 px the rest is in the open task beside the columns
  (`/tasks?task=…`), and narrower on the card itself.
- **Approvals**: one stands whole, with its facts beside what is asked.
  Several are a list with the one being decided beside it, from 1,360 px; one
  is always open, so nobody has to choose before they can decide.
- **Staff** is a table that says who is in, who is late and when each came,
  with the open person beside it from 1,360 px. While nobody is open, Today
  and those waiting to join stand there.
- **Members** are tables (people, roles, keys) with the page's parts listed on
  the left from 1,360 px. What a role may do opens in its row.
- **Payroll**: each payroll as a table beside this month; one payroll with its
  people on the left and the next step, the bonuses and those left out on the
  right, so Approve is on the first screen; the team with the open person
  beside them; tax and pension as a table for each month; a payslip with its
  breakdown beside it.
- **Schools**: tabs in three named groups (The school, Students, Fees); the
  students with the open one beside them; the term's money with a bar for each
  way it was paid and each age of what is owed; receipts and clearance as
  tables; a class's scores beside what is left to check, approve and upload.
- Mended on the way: an override's page could show an id for who gave it, and
  the initials on a report card's set-up could not be read in dark.
- **The phone is as it was**, and every address still works.

Tests: `web/e2e/desktop-people.spec.ts` (at 1440 px, by keyboard, axe in both
themes), and `tasks`, `team`, `schoolClearance` and `frame` in `web/src/lib`.

## Phase 6: Build, Settings and You (29 December 2026)

`web/src/lib/settingsMenu.ts`, `App.tsx`, `pages/Settings.tsx`, `Keys.tsx`,
`Audit.tsx`, `Runs.tsx`, `Run.tsx`, `Tables.tsx`, `Workflows.tsx`,
`Dashboard.tsx`, `Templates.tsx`, `Catalogue.tsx`, `Alerts.tsx`,
`Policies.tsx`, `Account.tsx`, `Start.tsx`, `You.tsx`, `PersonChats.tsx`,
`Wallet.tsx`, `YouOrders.tsx` and `desk.css`.

- **Settings has a menu of its own** from 1,100 px, in four groups (Your
  business, Customers, Every day, Technical). It has the pages that were
  reached only from the foot of another one, as Voice and Discover. The side
  menu then has one row for all of it.
- **Activity** is a table of runs under their days, with the open run and its
  steps beside it from 1,360 px. Its canvas is a page of its own
  (`/runs/:id?view=canvas`), with the run's facts beside the steps.
- **Tables**: the list as a table; in one, a row opens beside the others
  from 1,360 px (`/tables/:id?row=…`), with Edit and Delete; narrower, that
  address marks the row. While none is open, adding many
  rows and the columns stand there.
- **Workflows**, the workflows on the **Dashboard** and the **audit log** are
  tables from 1,100 px. The dashboard has what fails beside the runs.
- **Templates**, the **connector catalogue**, **Account** and a person's own
  settings list their parts at the left from 1,360 px. A template has its
  steps beside what it asks for.
- **Approval policies** are in two columns from 1,100 px, **Alerts** and
  **Get started** from 1,360 px.
- **You**, a person's own side, has the same frame as a business: its five
  tabs are a menu at the left from 861 px. The chats stay listed beside the
  open one from 1,360 px, and the wallet is in two columns; an order and
  Discover are from 1,100 px.
- **The phone is as it was**, but for one repeated word: an order still to pay
  on You says so once. Every address still works.

Tests: `web/e2e/desktop-build.spec.ts` (at 1440 px, by keyboard, axe in both
themes), `web/e2e/menu.spec.ts` (Settings' one row), and
`web/src/lib/settingsMenu.test.ts`.

## Phase 7: the last pass (29 December 2026)

Every page of the dashboard was looked at again at 1440 px, with a day's data,
and those that no phase had drawn were drawn: `pages/Things.tsx`,
`Forms.tsx`, `MadeDaily.tsx`, `TradeOrders.tsx`, `PayBatch.tsx`,
`PayCollect.tsx`, `Desk.tsx`, `DeskAgents.tsx`, `DeskProfit.tsx`, `Voice.tsx`
and `desk.css`.

- **Things we have** is a table by label from 1,100 px, with the open one
  beside it from 1,360 px; what happened to it stands beside its facts on a
  page of its own.
- **A form's answers** are a table from 1,360 px, with what was answered beside
  it. Narrower they open over the list, as before. `?answer=` names the open one
  at every width.
- **Orders settings** are in two columns; **To make today** is two across; the
  cards of **Forms** stand apart.
- **Your business in Explore** has what is changed at the left and how others
  see it at the right.
- **An order to a supplier, a list to pay and a batch** have what they are at
  the left, and the total with what to do at the right.
- **The order desk** is a table with the open order beside it from 1,360 px
  (`?order=`); narrower it opens over the list, as before. The forms, codes and
  blocked numbers under it are in two columns.
- **Agents** has the riders at the left, the cash and stock on its way at the
  right. **Profit** has its money at the right, and a table from 1,100 px for
  each product, sales person, area, agent, source and code.
- **Voice** has the open one beside the list, which says at once what was done
  with it; on a page of its own, what to do with it is at the right.
- **One place's own page** (`/orders/settings/places/:id`) has what is saved at
  the left and how it runs at the right.
- **The line that asks for a passkey** has its buttons beside its words, not
  under them, over every page.

Faults found on the way and fixed: the menu lit Desk as well while Agents or
Profit was open; the microphone's name for a screen reader was not the word on
it while it records; "Paying later" had no picture when empty.

Tests: `web/e2e/desktop-last.spec.ts` (at 1440 px, by keyboard, axe in both
themes).

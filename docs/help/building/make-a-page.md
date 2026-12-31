---
id: building/make-a-page
title: Make a page
area: building
also_called: [new page, create a page, build a screen, page starter, ready-made page, tickets desk, expenses page, leave page, stock count sheet, deliveries board, waiting list, service log, show as a page, describe it, make from a file, make your first page, pin as a page, draft page]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Pages.tsx, web/src/pages/PageStarters.tsx, web/src/pages/PageEditor.tsx, web/src/pages/Tables.tsx, web/src/pages/MadeToolSheet.tsx, web/src/lib/pages.ts, web/src/lib/pages_g5.ts, web/src/ui.tsx, mobile/lib/chat/pages_page.dart, mobile/lib/chat/page_starters.dart, mobile/lib/chat/today_tab.dart, api/pages.go, api/pages_starters.go, api/pages_describe.go, api/pages_versions.go, api/limits.go, engine/pages/fromtable.go, engine/pages/starters.go, engine/pages/make.go, engine/pages/pages.go, engine/ai/builder/pages.go, engine/runtime/limits.go, engine/access/access.go, deploy/plans.yaml, engine/pages/starters/tickets-desk.json, engine/pages/starters/expenses-month.json, engine/pages/starters/leave.json, engine/pages/starters/stock-count.json, engine/pages/starters/deliveries-today.json, engine/pages/starters/waiting-list.json, engine/pages/starters/service-log.json]
verified: 593a35549
---

# Make a page

## What it is

You can make a screen of your own in Taskiem, called a page. It shows the numbers, lists and buttons that your business needs for one job.

For example, Ada wants to know who asked for time off. She presses **From a starter**, chooses **Leave** and presses **Add Leave**. Now she has a page with every request, how many are waiting, and **Approve** and **Decline** on each. It took one minute.

There are five ways to start:

| Way | Best for | When it is ready |
| --- | --- | --- |
| **From a starter** | A page Taskiem has already made, with its table and tools | Live at once, if you may publish |
| **Show as a page**, on a table | Rows you already keep | A draft |
| **New page** | A table, Taskiem's own orders or invoices, or an empty page | A draft |
| **Describe it** | Something no starter does. You say it, and AI drafts it. | Live at once, after you press **Make it** |
| **Make from a file** | A page saved from another business | A draft |

You can also press **Pin as a page** under the answer of one of your tools. See Your own tools.

If you are new to this, use a starter.

## When to use it

- You keep a list on paper or in WhatsApp, and want everybody to see it on their phone.
- You want one screen for repairs, leave, deliveries, expenses or a queue.
- You have a table and want to see its totals, not only its rows.

## Words you will see

- **Starter**: a page Taskiem has made ready, with all it needs.
- **Table**: where the rows are kept, like a sheet with columns.
- **Tool**: a small form that does one job, such as adding a ticket. You call it by a word, such as `/new-ticket`.
- **Workflow**: a job Taskiem does by itself. Each tool is one.
- **Draft**: saved, but only people who change pages can see it.
- **Publish**: let your staff open it.
- **(Taskiem's)**: records Taskiem already keeps for you, such as **Orders (Taskiem's)**.
- **Short name**: the last part of the page's address, such as `tickets`. People type it in chat to see the page.

## Where to find it

- **Web:** in the menu, open **Build** and choose **Pages**. The buttons are at the top. For **Show as a page**, open **Build**, **Tables**, then the table.
- **Phone:** tap **Today**, go to **Your pages**, and tap **All pages**. **Add a page** is at the bottom. If you have no page yet, **Your pages** is not on **Today**: open **Chats**, **Taskiem**, type `open pages` and tap the link.
- **Chat:** you cannot make a page in chat. `open pages` gives you the link.

## Who can use it

Owners and admins. An owner can also make a role for it, with **page.edit** to make pages and **page.publish** to publish them. Anybody else sees no buttons for making a page.

A role with **page.edit** alone is not enough for everything:

| To do this | The role also needs |
| --- | --- |
| Make any page | To see tables (**table.read**) |
| Add a starter, or use **Make it** in **Describe it** | To change tables and workflows (**table.edit**, **workflow.edit**) |
| Have it live at once | To publish pages and workflows (**page.publish**, **workflow.publish**) |

**Describe it** may not be on yet for every business. The button is there, but the draft is refused with a line that tells you to start from a starter or a table instead. It also uses your plan's AI for the month.

## How to

### Start from a starter

The seven starters are in the table under "Every setting".

**On the web**

1. Open **Build**, **Pages**, and press **From a starter**.
2. Under "Which page?", choose one. Below, Taskiem lists the table and tools it brings.
3. Press **Add**, for example **Add Tickets desk**.
4. When it says "Tickets is ready, with its tools.", press **Open Tickets**.

**On the phone**

1. Open **Today**, **Your pages**, **All pages**.
2. Under **Add a page**, tap **From a starter**.
3. Tap a page to read what it brings, then tap **Add it**.
4. Tap **Open the page**.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem makes a new empty table, the tools and the page. If you may publish, all of it is live at once. Everyone in the business can open the page, except people whose only role is **Sales**. Nobody is sent a message, so tell your staff. If you may not publish, it is saved as drafts and Taskiem says who to ask.

Cashiers and shift managers can read the page but cannot press its tools, unless they also have the **Operator** role.

**To undo it:** delete the page in its editor. The table and the tools stay. Delete the table in **Tables**, and turn off the tools in **Workflows**.

### Turn a table into a page

**On the web**

1. Open **Build**, **Tables**, and press the table.
2. Press **Show as a page**.
3. The editor opens. Change what you like, then press **Publish**.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat.

**What happens next:** you have a draft. It has **All** (how many rows), **Added this week** beside last week, a list of the rows, and a search. If the table has a status, the list is in groups by it. Only people who change pages see it until you publish.

**To undo it:** press **Delete the page** in the editor. Your table is not touched.

Tables that Taskiem keeps for you, such as the money log, do not have **Show as a page**.

### Make a new page

Use this for Taskiem's own records, or to start with nothing.

**On the web**

1. Open **Build**, **Pages**, and press **New page**.
2. Under "What should it show?", choose one of your tables, or one of Taskiem's: **Orders**, **Invoices**, **Deliveries**, **Customers** or **Staff**. Or choose **Nothing yet: I will add each part**.
3. For Taskiem's records and for nothing, type **Its name**, up to 60 letters. Use two words, such as "Orders today". One word that Taskiem knows, such as "Orders" or "Menu", asks you for another short name for the chat. The page keeps its name.
4. Press **Make the page**.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat.

**What happens next:** the editor opens with a draft. It has how many there are and a list, or only a heading. Add the parts you want and press **Publish**.

**To undo it:** press **Delete the page** in the editor.

### Describe it, and let AI draft the page

**On the web**

1. Open **Build**, **Pages**, and press **Describe it**.
2. Say what you want in a sentence, up to 4,000 letters. For example: "A page of who wants a gas refill, how many are waiting, and a button to add one". You can also press the microphone and speak.
3. Press **Draft the page** and wait.
4. Read the draft. **It has** says the parts. **It will make** says the new tables and tools. **It uses what you have** says which of yours it uses.
5. To change it, type again and press **Draft it again**. If it is right, press **Make it**.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat.

**What happens next:** nothing is made before **Make it**. After it, the tables, tools and page are made, and are live at once if you may publish. The AI is told the names of your tables, columns and tools. It is not given your rows. Check the page yourself, because AI can misunderstand.

**To undo it:** before **Make it**, close the window. After it, delete the page in its editor, the table in **Tables**, and turn off the tools in **Workflows**.

### Make a page from a file

Somebody with two businesses can make the same page in the second. First press **Save as a file** in the page's editor. See Change a page.

**On the web**

1. Move to the business that needs the page.
2. Open **Build**, **Pages**, and press **Make from a file**.
3. Choose the file. Its name ends in `.page.json`.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat.

**What happens next:** the editor opens with "Made from the file as a draft." The file has no rows, tables or tools in it. If something is missing, Taskiem says "Some of what it shows is not here yet:", for example "This business has no table called tickets." Make the table and tools, or change the parts, before you publish.

**To undo it:** press **Delete the page** in the editor.

### Open a draft you left

**On the web**

1. Open **Build**, then **Pages**.
2. Press the page with **Draft** beside it. The editor opens.

**On the phone**

You cannot open or change a draft on the phone. Do it on the web.

**In chat**

You cannot do this in chat.

**What happens next:** the editor opens with your draft as you last saved it.

**To undo it:** there is nothing to undo.

## Every setting

### What should it show?

- **What it does:** says what the new page starts with.
- **Choices:** each of your own tables; **Orders**, **Invoices**, **Deliveries**, **Customers** or **Staff** from Taskiem, where that part is on; **Nothing yet: I will add each part**.
- **Starts as:** the first table in the list.
- **When you change it:** it matters only before you press **Make the page**. After that, change the parts in the editor.
- **Who can change it:** owners, admins and roles that may make pages.
- **Where:** web, Pages, New page.

### Its name

- **What it does:** the title at the top of the page and in the lists. The short name is made from it.
- **Choices:** 1 to 60 letters. The short name has up to 24 small letters, numbers and dashes.
- **Starts as:** empty. A page made from a table takes the table's name.
- **When you change it:** you can change the title at any time in the editor. The short name never changes. For another short name, make a new page.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, Pages, New page. Later, the page's editor, **Name**.

### Which page? (the starters)

- **What it does:** chooses the ready-made page.
- **Choices:** the seven in the table below.
- **Starts as:** none chosen.
- **When you change it:** each time you add one, Taskiem makes a new page, table and tools. It never joins a table you already have.
- **Who can change it:** owners, admins and roles that may change pages, tables and workflows.
- **Where:** web, Pages, From a starter. Phone, All pages, From a starter.

| Starter | What the page shows | The table it makes, and its columns | Its tools |
| --- | --- | --- | --- |
| **Tickets desk** | How many are open, doing and done; a board of cards; a search | Tickets: Title, Customer, Email, Priority, Status | `/new-ticket` adds one. `/move-ticket` moves it to open, doing or done. |
| **Expenses this month** | What was spent this month and how many times, a chart by week, every expense | Expenses: What, Amount, Note | `/log-expense` records one. |
| **Leave** | How many wait and how many are approved; requests in groups, with **Approve** and **Decline**; **Mine** | Leave requests: Who, Email, From, To, Why, Status | `/ask-leave` asks. `/decide-leave` decides, for owners and admins only. |
| **Stock count** | Items counted, pieces counted, counted today; the count, with **Count again**; a chart by where | Stock counts: Item, Counted, Where, Note | `/count-stock` writes one down. `/recount` puts it right. |
| **Deliveries today** | How many are waiting, on the way and delivered; the list, with **On the way** and **Delivered**; dates and a search | Deliveries: Customer, Address, Phone, Rider, Due, Status | `/add-delivery` adds one. `/delivery-status` changes one. |
| **Waiting list** | How many are waiting and seen; the queue, first come first, with **Seen** and **Left** | Waiting list: Name, Phone, How many, Note, Status | `/add-waiting` adds a person. `/waiting-mark` marks them. |
| **Service log** | Services and money spent this month, what is due next, every service, a chart by month | Services: What, Done on, By, Cost, Next due, Note | `/log-service` writes one down. |

Four things to know about the starters:

- **Stock count** is a sheet of its own. It does not change the stock in **Stock**.
- **Deliveries today** is not joined to the riders and deliveries of your shop orders. It also shows every date at first: choose **Today** at the top.
- **Expenses this month** has its own table. What you record there is not in **Money**.
- The leave page shows a card in the Taskiem chat of everybody who can open it, while a request is waiting.

### What should the page show? (Describe it)

- **What it does:** tells the AI what to draft.
- **Choices:** your own words, up to 4,000 letters, typed or spoken.
- **Starts as:** empty.
- **When you change it:** press **Draft it again** for a new draft. The old one is not kept.
- **Who can change it:** owners, admins and roles that may make pages.
- **Where:** web, Pages, Describe it.

## Messages it sends

Making or publishing a page sends nobody a message. It is kept in the **Audit log**. Tell your staff yourself.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "orders is a word Taskiem's chat already uses: pick another short name for the page." | People open a page in chat by its short name, and Taskiem uses this word already. | A box **Its short name** comes, with one filled in, such as my-orders. Keep it or type another, and press **Make the page** again. The page keeps its name, Orders. |
| "this page is not published yet: open Pages on the web to change it and publish it" | It is a draft, and you opened it on the phone or by its address. | On the web, press it in **Pages**. |
| "this plan allows at most 10 pages" | You have as many pages as your plan allows. Drafts count. | Delete one, or an owner can move to a bigger plan. |
| "this plan allows at most 10 pages, and this would make 1 more" | The same, for a starter or **Make it**. It may say tables or workflows instead. | Make room, or move to a bigger plan. |
| "Making its tables needs the right to change tables: ask an owner or an admin." | Your role may not change tables. | Ask them to add the starter. |
| "Making its tools needs the right to change workflows: ask an owner or an admin." | Your role may not change workflows. | Ask them to add the starter. |
| "A table called services was there already, so this one is services_2." | You had a table with that name. | Nothing. The page uses the new table. |
| "/new-ticket is taken, so it is called with /new-ticket-2." | You had a tool with that word. | Use the new word. |
| "Saved as drafts: publishing the tools needs the right to publish workflows. Ask an owner or an admin to publish them, then the page." | You may make it but not publish it. | Ask them to publish the tools, then the page. |
| "Saved: /log-service waits for another person to approve publishing it. Publish the page once it is." | Your business wants a second person to publish. | Wait for that person, then publish the page. |
| "Saved as drafts: this business publishes through Git, so publish the tools there, then the page." | Your workflows are kept outside Taskiem. | Ask the person who looks after them. |
| "This file is not a page saved from Taskiem." | It is another file, or it was changed. | Save the page as a file again. |
| "Describe it is not on yet: start from a starter or a table instead." | It is not on for you yet. | Use a starter. |
| "This month's AI budget is used up: start from a starter or a table instead." | Your plan's AI for the month is finished. | Use a starter, or wait for next month. |
| "Describe it could not draft the page: try again, or start from a starter." | The AI could not do it. | Say it in simpler words. |
| "It cannot be made as it is:" and a list | Something in the draft is wrong. | Say what to change and press **Draft it again**. |

### How many

| Limit | How many |
| --- | --- |
| Pages, drafts counted | 10 on Starter Trader, 50 on Growing Business, no limit on Enterprise & Regulated |
| Letters in a page's name | 60 |
| Letters in what you describe | 4,000 |

A starter also counts as one table and one or two workflows, which have their own limits.

## What it does not do

- It does not make a page for customers. For that, see your shop page.
- It does not fill the table for you. A starter's table is empty.
- It does not tell staff that the page is there.
- On the phone, you can add a starter but not change a page.
- **Describe it** makes tools that add or change a row. It does not make one that pays or sends messages.

## Questions people ask

**Do I need to know computers?**
No. Choose a starter and press one button.

**Does a page cost money?**
Not by itself. It counts in your plan's number of pages, and a tool on it uses your plan's runs when it works.

**Can I add the same starter twice?**
Yes. The second has its own table and tools, with a number at the end of their names.

**I have my list in Excel. Can I use it?**
Yes. Save it from Excel as a CSV file. In **Tables**, make a table and use **Import** to bring the file in. Then press **Show as a page**.

**Who can see my new page?**
A draft: only people who change pages. A published page: everyone in the business, until you choose roles.

**Two tables in the list have the same name. Which is mine?**
The list does not say. Open **Tables** first, then use **Show as a page** on the right one.

## Related

- Change a page (`building/change-a-page`): who may open it, publishing, saving as a file, deleting.
- The parts of a page (`building/page-parts`): figures, lists, boards and charts.
- Buttons on a page (`building/page-buttons`): let staff act from the page.
- Your business's own pages (`building/your-pages`): opening and using a page.
- Your own tools (`chat/your-own-tools`): **Pin as a page**, and who can use a tool.
- Tables (`building/tables`): making a table and bringing in a list.
- Two-person rules (`building/two-person-rules`): when a second person must publish.
- Plans and limits (`settings/plans-and-limits`): how many of each you may have.

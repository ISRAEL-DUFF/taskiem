---
id: building/your-pages
title: Your business's own pages
area: building
also_called: [pages, your pages, own screens, custom page, my business page, dashboard I made, board, kanban, tickets board, pinned page, all pages, open pages, page not found, move a card, this part needs fixing, worked out just now, page alert]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Pages.tsx, web/src/pages/PageG4.tsx, web/src/pages/AreaPageTabs.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/MadeToolSheet.tsx, web/src/lib/pages.ts, web/src/lib/navGroups.ts, web/src/App.tsx, mobile/lib/chat/pages_page.dart, mobile/lib/chat/page_chart.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/tools_tray.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/links_screen.dart, mobile/lib/chat/alerts.dart, api/pages.go, api/pages_actions.go, api/pages_chat.go, api/pages_alerts.go, api/pages_live.go, api/pages_runs.go, api/chat_office_find.go, engine/pages/render.go, engine/pages/records.go, engine/pages/g4.go, engine/pages/saved.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 593a35549
---

# Your business's own pages

## What it is

A page is a screen your business made for itself. It can show how many of something there are, a list, a board, a chart, and buttons to do the work.

For example, Ada's Kitchen has a page called **Deliveries today**. It says how many deliveries are waiting, lists each one with its address, and has a **Delivered** button on each row. Musa, the operator, opens it in the morning and works from it.

A page shows what is in your tables and records at that moment. It is for the people in your business. Customers never see it.

This page of the manual is about opening and using pages. Making one and changing one have their own pages.

## When to use it

- You want one screen for one job, such as repairs, leave or deliveries.
- You want to see a number without counting, such as how many tickets are open.
- You want to move work along, from **Open** to **Doing** to **Done**.
- Your boss says "press the button on the Expenses page".

## Words you will see

- **Your pages**: the pages your business pinned, so that they are easy to reach.
- **Pinned**: put in the menu by somebody who changes pages.
- **Draft**: not published yet. Only the people who change pages can see it.
- **Figure**: one number with its name, such as **Open** 7.
- **Board**: rows shown as cards in columns.
- **Tool**: a small form your business made. A button on a page may open one.
- **Workflow**: a job Taskiem does by itself. A **run** is one time it did the job.
- **Worked out just now**: a tool worked out this part, and when.
- **Mine**: show only the rows with your own email or phone number.
- **Short name**: the last part of the page's address, such as `tickets`. You type it in chat.

## Where to find it

- **Web:** in the menu, open **Build** and choose **Pages**. Pinned pages are also in the menu under **Your pages**. A page may also be a tab in Online shop, Orders, Stock, Money, Linked businesses or Schools.
- **Phone:** tap **Today** and go down to **Your pages**. Pinned pages are there, and **All pages** has the rest. This part shows only when there is a page you may open. **Money** and **Orders** may also have **Your pages**, and **Linked businesses** may have tabs.
- **Chat:** type `open pages` to Taskiem. Or type a page's short name, such as `tickets`.

## Who can use it

Everybody who works in the business, except a person whose only role is **Sales**. That person sees only the Desk.

Whoever made the page chose who may open it. It is either everyone in the business or some roles only. Owners can always open every page. So can people who may change pages, which is owners and admins unless your business made a role for it.

A page that is not for you is not in your list. If you open its link, you see "This page is not here, or it is not open to you. Ask an owner of the business."

Some parts need more than that:

| Part or button | Who sees it or can press it |
| --- | --- |
| Orders and deliveries from Taskiem | People who handle orders. Others see "You cannot see orders." or "You cannot see deliveries." in its place. |
| Invoices and customers from Taskiem | People who may see invoices |
| Staff from Taskiem | Owners, admins and others who manage members |
| A part worked out by a tool | People who may use tools: owner, admin, builder, operator |
| A button that opens a tool, and moving a card on a board | The same people. For others it is grey. |
| A button that tells a run something | The same people. For others it is grey. |
| A box to tick in a row | People who may change tables: owner, admin, shift manager, cashier, builder |
| Who a run is waiting for | People who may see runs: owner, admin, shift manager, builder, operator, auditor, viewer |

A **Cashier** or **Shift manager** can open a page, read it and tick a row. They cannot use its tools unless you also give them the **Operator** role. That role allows other things too, so check it first.

People who may not see your tables, such as an approver, see private details partly hidden, such as a phone number as `+234••••••2222`. On Taskiem's own orders, deliveries, invoices and customers, the customer's name and number are hidden for everybody. Press the row to open the order itself.

The WhatsApp, Telegram and Slack steps work only where those are turned on and linked. They may not be on yet for every business.

## How to

### Open a page

**On the web**

1. In the menu, open **Build** and choose **Pages**. Pinned pages come first.
2. Press the page.

If it is pinned, press its name in the menu under **Your pages**. If it is a tab in **Money** or another part, press the tab.

**On the phone**

1. Tap **Today** and go down to **Your pages**.
2. Tap the page, or tap **All pages** and then the page.

**In chat**

1. Type the page's short name, such as `tickets`. It is the last part of the page's address on the web.
2. Taskiem answers with the page's figures, the first five rows of its first list, and a link that opens the page.

`open pages` gives you the link to all of them.

**What happens next:** the page opens with today's facts. While it is open it follows changes by itself. When somebody adds a row, it shows in a few seconds. Nobody is told that you opened it.

**To undo it:** close it. Opening changes nothing.

### Open a page over your chat

You can look at a page without leaving your chat with Taskiem.

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `/` and the first letters of the page's name. Under **Your pages**, press the page. Or press the four small squares for the pinned ones.
3. Press **Open the whole page** if you want more room.

**On the phone**

1. Open **Chats**, then **Taskiem**.
2. Type `/` and the first letters, and tap the page. Or tap the four small squares, then **Yours**, for the pinned ones.

**In chat**

On WhatsApp, Telegram or Slack, type `/` and the short name, such as `/tickets`. You get the short answer with the link.

**What happens next:** on the web the page opens on top of the chat. On the phone it opens in full, and going back takes you to the chat.

**To undo it:** close it. Your chat is where you left it.

### Show only the rows you want

A page may have a search box, choices, dates or **Mine** at the top. Whoever made the page decides which.

**On the web**

1. To search, type in the box and press Enter or the search button.
2. For a choice, pick it from the list.
3. For dates, press **Any time**, **Today**, **This week** or **This month**. A week starts on Monday.
4. For your own rows, tick **Mine**.

**On the phone**

1. To search, type in the box. It looks as you type.
2. For a choice or dates, tap it at the top of the page.
3. For your own rows, tap **Mine**. Tap **Everyone's** to go back.

**In chat**

You cannot do this in chat. Open the page.

**What happens next:** lists, tables and boards show only those rows. The figures and charts do not change: they still count everything. On the web, this browser remembers your choice for next time. The phone app does not.

**To undo it:** empty the search box, or choose **All** or **Any time**, or take the tick off **Mine**.

### Put rows in order, or see more

**On the web**

1. In a table, press a column's name. Press it again to turn the order round.
2. Under a list, table or board column, press **More** for the next 25 rows.

**On the phone**

1. In a table, tap **Order** and choose a column. Choose it again to turn it round. **As the page puts them** goes back.
2. Tap **Show more** for the next rows.

**In chat**

You cannot do this in chat. The answer has five rows, and says how many more are on the page.

**What happens next:** the order changes for you alone. Lists and boards keep the page's own order. A column that cannot be pressed holds private details.

**To undo it:** open the page again.

### Open a row

**On the web**

Press the row's title, or **Open** at the end of a table's row.

**On the phone**

Tap the row.

**In chat**

You cannot do this in chat. Press the link to the page.

**What happens next:** a small card shows the row's details and its buttons. A row of Taskiem's own orders or invoices opens the order or the invoice. If a row does not open, the page has nothing more to show for it.

**To undo it:** press **Close**. Looking changes nothing.

### Press a button that opens a tool

For example, **New ticket** opens a form. **Delivered** on a row opens a form already filled in for that row.

**On the web**

1. Press the button at the top or on the row.
2. Check the form and fill in what is empty. Press **Next**, or **Go** if the tool only looks something up.
3. Read "Check what will run, then say yes." Press **Yes**, or **Change** to go back.

**On the phone**

1. Tap the button. For a row's button, tap the row first.
2. Check the form, go on, and say yes.

**In chat**

A page's buttons are not in chat. Use the tool itself. Type `/` and its name.

**What happens next:** the tool does its work and answers, for example "Changed in Deliveries." Then the page shows it. A tool may send a message or pay somebody. Read what it says before you press **Yes**.

**To undo it:** closing the form before **Yes** does nothing. After **Yes**, it depends on the tool. For a changed row, use the tool again or correct the row in **Tables**.

### Press a button that tells a run something

Some work stops and waits for somebody to say "it is done". Taskiem calls that a run that is waiting. For example, a delivery's run waits until you press **Confirm**.

**On the web**

1. Press the button on the row.
2. Taskiem asks, for example "Confirm: ORD-12?". It names the row, so check that it is the right one. Press **Yes, confirm**.

**On the phone**

1. Tap the row, then the button.
2. Tap **Yes, confirm**.

**In chat**

You cannot do this in chat. Open the page.

**What happens next:** you see "Done: Confirm." The run goes on with its next step at once. That step may send a message or pay, so press only when it is true.

**To undo it:** you cannot. The run has moved on.

### Approve from a page

**On the web**

1. Press the button on the row. The request opens.
2. Read it, add a comment if you like, and press **Confirm**.

**On the phone**

1. Tap the row, then the button. The request opens.
2. Read it and approve.

**In chat**

The button is not in chat, but the same request is. See Approvals.

**What happens next:** the run goes on. Your name and what you were shown are kept. Only a person the request is waiting for can do this. Others see "This approval is not waiting for you."

**To undo it:** you cannot take an approval back. To stop before you approve, press **Cancel**.

### Move a card on a board

**On the web**

1. Press **Move** on the card, then the column, such as **To Doing**. This works with a finger too. With a mouse you can also drag the card. With the keyboard, press Enter on **Move**, choose with the arrow keys, and press Enter again. Escape leaves it.
2. A tool opens with the card and its new column filled in. Press **Next**.
3. Taskiem shows what will run and which card it is for. Press **Yes**.

**On the phone**

1. Tap the card.
2. Under **Move to**, tap the column.
3. Check the form and say yes.

**In chat**

You cannot do this in chat. Open the page.

**What happens next:** the card moves only after you say yes. For everybody else the page shows it in a few seconds.

**To undo it:** move the card back the same way. If the tool also sent a message, that cannot be called back.

### Tick a row as done

Some tables have a box to tick, such as **Paid**.

**On the web**

Press the box in the row.

**On the phone**

Tap the box at the end of the row.

**In chat**

You cannot do this in chat. Open the page.

**What happens next:** the row in your table changes at once. Taskiem does not ask first. No message is sent.

**To undo it:** press it again.

### See the newest answer of a tool

A part may say **Worked out 3 minutes ago**. A tool worked it out for you, and Taskiem keeps the answer for a minute.

**On the web**

Press **Refresh**.

**On the phone**

Pull the page down. An answer that is less than a minute old stays, so wait a minute and pull again.

**In chat**

Type the page's short name again. An answer from the last minute may be shown again.

**What happens next:** the tool works again. **Still working…** changes to the answer by itself. Each time a tool works is a run, and counts in your plan.

**To undo it:** there is nothing to undo.

## Every setting

You choose these for yourself while you use a page. What the page shows and who may open it are set by the people who change pages.

### Search, choices, dates and Mine

- **What it does:** shows only some of the rows in the page's lists, tables and boards.
- **Choices:** words of up to 100 characters; one of the page's choices; **Any time**, **Today**, **This week** or **This month**; **Mine** on or off.
- **Starts as:** everything shown. On the web, your last choice in this browser.
- **When you change it:** only your own view changes.
- **Who can change it:** anybody who can open the page.
- **Where:** at the top of the page, if the page has them.

### The order of a table

- **What it does:** puts a table's rows in the order of one column.
- **Choices:** any column that is not private to you, first to last or last to first.
- **Starts as:** the order the page was made with.
- **When you change it:** only your own view changes, until you open the page again.
- **Who can change it:** anybody who can open the page.
- **Where:** web, the column's name. Phone, **Order**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| A card with the page's name and a count, such as "Leave" and "Waiting for a decision: 1", with **Open the page** | Everybody who may open that page, in their chat with Taskiem on the web and the phone | While the count is above 0 | For yourself, press **Later**. For everybody, somebody who changes pages takes the alert off the figure. |

The card is only in the chat. It does not ring a phone, and is not sent to WhatsApp or email. At most five pages show a card at a time.

Opening a page, searching and moving a card send nothing by themselves. What a button's tool or workflow sends is told by that tool or workflow.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "This page is not here, or it is not open to you. Ask an owner of the business." | The page was deleted, is still a draft, or is not for your role. | Ask the owner to let your role open it. |
| "No pages have been shared with you yet." On the phone, "No pages yet" | Your business has no published page that you may open. | Ask the owner. |
| A page's short name gets another answer in chat, or none | The name is not exact, the page is still a draft, or it is not for you. | Type `open pages` and press the link. |
| "You cannot see orders." or another record | Your role may not see them. | An owner can give you a role that may. |
| "… is turned off for this business, so this part is not shown." | That part of Taskiem is off in Settings. | An owner can turn it on. |
| "Your role does not use tools." | Your role cannot use tools. This is so for cashier, shift manager, approver, auditor and viewer. | Ask somebody who can. |
| "Only admin can use Decide on leave." or another role and tool | The tool is for some roles. The words are under the grey button. | Ask one of them. |
| "This tool is not available any more." | The tool was removed or turned off. | Tell the person who changes the page. |
| "Already done: Ada Obi took it at 16:40 on 31 Dec." | This button works once, and somebody used it. | Nothing. It is done. |
| "This has moved on: it is not waiting for Confirm any more." | Somebody pressed it already, or no work is waiting for this row. | Look at the row again. |
| "There is no approval here to open." | Nothing is waiting for approval for this row. | Nothing. |
| "This approval is not waiting for you." | It waits for another person or role. | Leave it to them. |
| "Your role does not use this button." | Your role cannot tell a run something. | Ask an owner, an admin or an operator. |
| "This card is in that column already." or "This card is not on the board any more." | Somebody moved it first. | Look at the board again. |
| "This part needs fixing" | Something it needs is gone, such as a table or a tool. Only people who change pages see this. For others the part is left out. | Change the page on the web. |
| "Taskiem could not read this part just now. Try again in a moment." | It did not come through. | On the web, press **Refresh**. On the phone, pull down. |
| "The tool could not work this out. Try again in a moment." | The tool failed. | Try again. If it fails again, tell the person who made the tool. |
| "A search is at most 100 letters." | The search is too long. | Use fewer words. |

### How many

| Limit | How many |
| --- | --- |
| Rows shown before **More** | 25 |
| Cards shown in a board's column before **More** | 25 |
| Letters in a search | 100 |
| Rows in the chat's answer | 5 |
| Pages that show an alert at one time | 5 |
| Rows a total or a chart adds up | 5,000. It then says "Added up over the first 5,000 rows." |

## What it does not do

- Customers cannot open a page. For them, use your shop page or a form.
- A page does not keep your rows. They are in **Tables**, or in Orders and Invoices.
- You cannot print a page or save its rows as a file from the page.
- A board does not move a card without a tool, and does not move many at once.
- The figures at the top do not follow your search.
- You cannot search all your pages at once.

## Questions people ask

**Why can my cashier not see a page I can see?**
It is still a draft, or it is for other roles only. An owner can open every page.

**The figure says 7, but I see only 2 rows. Which is right?**
Both. You searched or chose something, and only the rows follow that. The figure counts all.

**Can I use a page with no network?**
No. The page needs the network each time.

**I pressed the button and nothing changed on the page.**
Did you press **Yes**? Closing the form before that does nothing. If you did, wait a few seconds.

**Will it show another person that I looked?**
No. Nobody is told who opened a page.

**What does "up 12% on last week" mean?**
The figure counts this week so far, and puts the whole of last week beside it. So on a Monday it often says "down".

**How do I read the exact number on a chart?**
On the web, press **The figures** under the chart, or hold the mouse over a bar. On the phone, tap a bar, or tap **See the figures**.

**Where is a run, when a page says "Waiting"?**
It stopped for somebody to act. If your role may see it, the page also says who. The words you may see are **Queued**, **Working**, **Waiting**, **Done**, **Failed**, **Stopped** and **Not started**.

## Related

- Make a page (`building/make-a-page`): start one from a table, a starter or your own words.
- Change a page (`building/change-a-page`): who may open it, pinning and publishing.
- Buttons on a page (`building/page-buttons`): what a button can do, and who can press it.
- Your own tools (`chat/your-own-tools`): the forms that buttons open.
- Cards that need you (`chat/cards-that-need-you`): the chat's cards, and **Later**.
- Tables (`building/tables`): where the rows are kept.
- Approvals (`building/approvals`): saying yes or no to a request.
- What each role may do (`team/what-each-role-may-do`): who sees what.

---
id: building/page-parts
title: The parts of a page
area: building
also_called: [add a part, blocks, widgets, count, total, figure, list, table on a page, heading, chart, graph, bar chart, line chart, board, kanban columns, conditions, only rows where, group by, sort, main figure, alert on a page, it is money, saved things on a page, status of a run, move a part, remove a part]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/PageEditor.tsx, web/src/pages/PageEditorParts.tsx, web/src/pages/PageEditorG4.tsx, web/src/pages/PageEditorG5.tsx, web/src/pages/PageG4.tsx, web/src/lib/pages.ts, web/src/lib/pages_g5.ts, api/pages.go, api/pages_actions.go, api/pages_choices.go, api/pages_saved.go, engine/pages/pages.go, engine/pages/check.go, engine/pages/render.go, engine/pages/records.go, engine/pages/g4.go, engine/pages/saved.go, engine/pages/tools.go, engine/access/access.go]
verified: 593a35549
---

# The parts of a page

## What it is

A page your business made is built from parts, one under another. A part shows one thing: a number, a list, a table, a board, a chart, some buttons or a heading.

For example, Ada's page **Repairs** has three parts. A count says "Open 7". A list shows each open job with the customer's name. A chart shows how many jobs came in each week.

For each part you say which table it reads and which rows. Taskiem counts and draws it.

## When to use it

- The page should also say how much is owed, or how many are late.
- You want fewer rows, such as only the open ones.
- You want the work in columns, such as **Open**, **Doing** and **Done**.
- You want to compare this week with last week.
- A page says a part needs fixing.

## Words you will see

- **Part**: one thing on the page.
- **Table**: where rows are kept. **Row**: one line in it. **Column**: one fact about each row, such as Status.
- **(Taskiem's)**: records Taskiem keeps for you, such as orders and invoices.
- **Figure**: one number with a name.
- **Condition**: a rule for which rows count, such as "Status is open".
- **Tool**: a small form that does one job. Some tools only look something up, and a part can show their answer.
- **Workflow**: a job Taskiem does by itself. A **run** is one time it did the job.
- **Saved things**: kinds of things your business keeps with their dates, such as generators.
- **Board**: rows as cards in columns.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Pages**, press the page, then **Change**. The parts are under **What it shows**. Press **Change** beside a part to open its settings.
- **Phone and chat:** you can see the parts there, but not change them.

## Who can use it

Owners and admins. An owner can make a role with **page.edit** for others. Nobody else sees **Change**.

What each person sees in a part depends on their role too:

| The part shows | Who sees it |
| --- | --- |
| Your own table | Everybody who may open the page. Private details are partly hidden for people who may not see tables. |
| Taskiem's orders or deliveries | People who handle orders or run the shop page |
| Taskiem's invoices or customers | People who may see invoices |
| Taskiem's staff | People who manage members |
| A tool's answer | People who may use that tool |

Others see a line in its place, such as "You cannot see orders."

## How to

### Add a part

**On the web**

1. Open the page and press **Change**.
2. Under **What it shows**, press **Add a part**.
3. Under "What kind?", choose one. A grey one says why you cannot use it yet, such as "No table of your own yet".
4. Choose which table or records it reads, if Taskiem asks. Press **Add**.
5. Fill in the part's settings and press **Done**.
6. Press **Save draft**. Look at the picture of the phone.
7. Press **Publish**, then **Publish** again.

**What happens next:** the part is at the end of the page. Staff see it only after you publish. Nobody is sent a message.

**To undo it:** press **Remove** beside the part, then save and publish.

### Change, move or remove a part

**On the web**

1. In the editor, go to the part under **What it shows**.
2. Press **Change** to open its settings, and **Done** to close them.
3. Press **Move up** or **Move down** to change its place.
4. Press **Remove** to take it away. Taskiem does not ask first. A page keeps at least one part.
5. Save and publish.

**What happens next:** figures that follow each other stand side by side, up to four. Put another part between them to start a new line. Rows in your table are not touched.

**To undo it:** before you save, leave the editor without saving. After you publish, use **Earlier versions**.

### Show only some rows

**On the web**

1. Open the part's settings and go to **Only rows where**. It says "Every row." at first.
2. Press **Add a condition**.
3. Choose the column, then how, then the value. For example: Status, is, open.
4. Add more if you need them. A row must agree with all of them.
5. Save and publish.

**What happens next:** the part counts or lists only those rows. Write the value exactly as it is in the table: "open" and "opened" are not the same. An amount from Taskiem's records, such as an order's **Total**, is typed in naira: 5000 is ₦5,000, and the line beside the box reads it back.

**To undo it:** press **Remove** beside the condition, then save and publish.

### Make a board

**On the web**

1. Press **Add a part**, choose **A board**, and choose your table. Press **Add**.
2. Under **In columns by**, choose the column that changes as work goes on, such as Status.
3. Under **Its columns, left to right**, give two to six. For each one, type the value in the table and the heading people read.
4. Under **Moving a card to another column**, choose the tool that changes the row. Without one, the cards stay where they are.
5. For the tool's value that says where the card goes, choose **The column it goes to**. For the one that says which row, choose **From the card**.
6. Save and publish.

**What happens next:** staff move a card, check the form that opens and press **Yes**. A row whose value is not one of your columns is not on the board.

**To undo it:** remove the part. The rows stay in the table.

The starter **Tickets desk** brings a board that works, with its tool. It is a good one to look at.

### Make a chart

**On the web**

1. Press **Add a part**, choose **A chart**, and choose your table. Press **Add**.
2. Under **Shows**, choose how many rows, or a column added up.
3. Under **For each**, choose a day, week or month by a date, or a bar for each kind, such as Status.
4. For days, weeks or months, choose how many to go back.
5. Choose **Bars** or **A line**. A line works only over days, weeks or months.
6. Save and publish.

**What happens next:** the chart draws itself again as rows are added. People can open **The figures** under it to read the numbers. The filters at the top of the page do not change it.

**To undo it:** remove the part, then save and publish.

### Show an alert in the chat while something waits

**On the web**

1. Open the settings of a count, such as "Waiting for a decision".
2. Tick **An alert while it is above 0**.
3. Save and publish.

**What happens next:** while the count is above 0, everybody who may open the page sees a card in their Taskiem chat, with **Open the page**. It does not ring a phone, and nothing goes to WhatsApp or email.

**To undo it:** take the tick off, then save and publish.

## Every setting

### What kind?

- **What it does:** says what the part is.
- **Choices:** the fourteen in the table below.
- **Starts as:** you choose it when you add the part.
- **When you change it:** you cannot change the kind later. Remove the part and add another.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, Add a part.

| Kind | What it shows | What it needs |
| --- | --- | --- |
| **A count** | How many rows | A table, or Taskiem's records |
| **A total** | A column added up | A column of numbers |
| **A list** | Rows one under another, in groups if you like | A table, or Taskiem's records |
| **A table** | Rows in columns you pick | A table, or Taskiem's records |
| **A heading** | A title and a line of words | Nothing |
| **A figure a tool works out** | One of a tool's answers | A tool that only looks something up |
| **A list a tool works out** | The rows a tool answers with | A tool that only looks up rows |
| **Buttons** | Up to three for the whole page | A tool or a workflow |
| **Where a run is** | Waiting, done or stopped, and who it waits for | A workflow in use |
| **A board** | Rows as cards in columns | A table of your own |
| **A chart** | Bars or a line, by time or by kind | A table of your own |
| **A chart a tool works out** | Bars or a line of a tool's rows | A tool that only looks up rows |
| **A board a tool works out** | A tool's rows as cards | A tool that only looks up rows |
| **A list of saved things** | Things of a kind you made, with their dates | A kind of saved things |

### From which table?

- **What it does:** says where the part's rows come from.
- **Choices:** each of your own tables, or Taskiem's records in the table below. Boards and charts read your own tables only.
- **Starts as:** the one you chose when you added the part.
- **When you change it:** check every other setting of the part, because the columns are different.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a part, Change.

| Taskiem's records | Columns you can use |
| --- | --- |
| **Orders** | Number, Customer, Phone, Email, Status, Kind, Came from, Total, Paid, Pickup or delivery, Delivery area, Delivery, Placed, Paid on |
| **Invoices** | Number, Customer, Phone, Email, Status, Kind, Total, Paid, Owed, Due, Sent, Paid on |
| **Deliveries** | Order, Customer, Phone, Rider, Status, Delivery area, Rider's fee, Owed to the rider, Paid at the door, Offered, Delivered, Confirmed |
| **Customers** | Customer, Phone, Email, Invoices, Owed, Added |
| **Staff** | Name, Email, Roles, Joined |

On these, a customer's name, phone and email are partly hidden for everybody, and cannot be used in a condition or for the order. Pressing an order or an invoice opens it.

### It is money (shown in naira)

- **What it does:** shows a number as money, with ₦ and commas.
- **Choices:** on or off. When it is on, **Its numbers are in** has **Naira** or **Kobo (100 kobo is ₦1)**.
- **Starts as:** off for your own tables, and on for amounts from Taskiem's records. When you tick it, Taskiem chooses kobo for a column whose name ends in kobo, and naira for any other.
- **When you change it:** the line under it says how your first row will read, such as "The first row's 5,000 will read ₦5,000." If that is a hundred times too small or too big, choose the other one. Taskiem's own records need no choice.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a total, a table's column, a tool's figure or a chart.

### Only this period, beside the one before

- **What it does:** counts only today, this week or this month, and says how it compares with the whole day, week or month before, such as "up 12% on last week".
- **Choices:** **All the rows**, or **This day**, **This week** or **This month** by when the row was added or by a date column.
- **Starts as:** All the rows.
- **When you change it:** the figure starts from nothing again each day, week or month. A week starts on Monday.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a count or a total.

### Colour

- **What it does:** colours the figure.
- **Choices:** **Plain**, **Green (good)**, **Amber (needs a look)**, **Red (a problem)**.
- **Starts as:** Plain.
- **When you change it:** the colour stays the same whatever the number is. It does not turn red by itself.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a figure.

### The page's main figure, drawn large

- **What it does:** draws one figure bigger than the others.
- **Choices:** on or off. One figure on a page.
- **Starts as:** off.
- **When you change it:** if two figures have it, Taskiem says "Only one figure can be the page's main figure."
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a figure.

### An alert while it is above 0

- **What it does:** shows a card in the Taskiem chat while the count is above 0.
- **Choices:** on or off. It is for **A count** only.
- **Starts as:** off.
- **When you change it:** it works after you publish. At most five pages show a card at one time.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a count.

### Only rows where

- **What it does:** keeps only the rows that agree with every condition.
- **Choices:** up to five conditions. How they compare is in the table below.
- **Starts as:** Every row.
- **When you change it:** the part shows fewer or more rows after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a part that reads a table.

| The column holds | You can say |
| --- | --- |
| Words | is, is not, has the words, is empty, is not empty |
| Numbers or dates | is, is not, is more than, is at least, is less than, is at most, is empty, is not empty |

Amounts from Taskiem's records are in naira. A page saved before 31 December 2026 keeps its meaning: there, 5000 meant ₦50, and the box now shows 50. Open the part and check any condition on an amount.
| Yes or no | is Yes, is No, is empty, is not empty |

A date in a condition is a fixed day. For "this week", use **Only this period**, or **Dates** at the top of the page.

### In groups by

- **What it does:** puts a list's rows under headings, one for each value, such as open and done.
- **Choices:** no groups, or a column of words that is not private.
- **Starts as:** no groups. A page made from a table that has a status is in groups by it.
- **When you change it:** the list is in groups after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a list.

### In order of

- **What it does:** says which row comes first.
- **Choices:** **Newest first**, or a column, with the newest or largest first or the oldest or smallest first.
- **Starts as:** Newest first.
- **When you change it:** the order is for everybody. In a table, each person can still press a column's name for their own order.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a list or a table.

The tables below have the smaller settings. The same people change them, in the page editor, and staff see them after you publish.

**Other settings of a list or a table**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Title** | The words over the part | Up to 60 letters |
| **Each row's title** (list) | The main words of each row | Any column |
| **Then, after a dot** (list) | Adds a second fact after the title | A column, or nothing |
| **The line under it** (list) | Smaller words under the title | A column, or nothing |
| **Its state, at the end** (list) | A short word at the right, such as paid | A column, or nothing |
| **Columns it shows (up to six)** (table) | Which columns people see. It starts with the first three. | One to six |
| **can be ticked here** (table) | Lets people tick a yes or no column on the page. It changes the table at once, and only people who may change tables can do it. | On or off, for each yes or no column of your own table |
| **Opening a row shows** | The facts on the card when somebody presses a row | Up to 12 columns |
| **When there are none, say** | The words when the part is empty | Up to 120 letters. "Nothing to show" at first. |
| **Buttons on each row (up to two)** | See Buttons on a page | None, one or two |
| **Where each row's run is** | Shows on each row how far its run has gone, such as Waiting or Done | Not shown, or a workflow. Then **The one waiting for this row, or that last did** and the column that names the row, or **The one whose number is in a column**. |

**Settings of a figure and a heading**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Label** | The figure's name | 1 to 40 letters |
| **Shows** (a total) | What is added up | A column of numbers that is not private |
| **Words** (a heading) | The heading | 1 to 80 letters |
| **A line under it (optional)** (a heading) | Smaller words under it | Up to 300 letters |

**Settings of a board**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Each row's title**, **Then, after a dot**, **The line under it** | The words on a card | Columns of the table |
| **In columns by** | The column that decides where a card is | A column of words that is not private |
| **Its columns, left to right (two to six)** | The value the cards hold, and the heading | Two to six. A value has up to 100 letters and a heading up to 30. |
| **Opens which tool** | The tool that moves a card | "Nothing: the cards stay where they are", or a tool |
| **Its button says** | The word on the card's button | Up to 30 letters |
| Each value of the tool | What the form is filled in with | **The column it goes to**, **From the card**, **These words**, **Asked when moved** |
| **Opening a card shows** | The facts when a card is pressed | Up to 12 columns |
| **When a column has none, say** | The words in an empty column | "Nothing here" at first |

**Settings of a chart**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Title** | The words over the chart | Up to 60 letters |
| **Shows** | What is measured | How many rows, or a column of numbers added up |
| **For each** | What each bar is | A day, week or month by a date, or each value of a column |
| **How many days, weeks or months, up to now** | How far back it goes | 2 to 12. It starts as 8. |
| **Drawn as** | The shape | **Bars** or **A line** |

By kind, a chart over a table shows the 11 largest, and the rest together as "Others". Over a tool's answer it shows the first 12. Rows with nothing in the column are under "None given".

**Settings of a part a tool works out**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Worked out by which tool** | The tool that gives the answer | Tools that only look something up |
| **Shows its answer** | Which of its answers | The tool's answers |
| Each value the tool needs | What the tool is given | **From a filter at the top**, **These words**, or **Left empty** |
| **Each row's title is the answer's**, **The line under it is the answer's (optional)** (a list) | Which names in the answer to show | The name, up to 40 letters |
| **Each card's title is the answer's**, **In columns by the answer's** (a board) | The same, for cards | The name |
| **Each bar's words are the answer's**, **Each bar's number is the answer's** (a chart) | The same, for bars | The name |

The tool runs for each person who opens the page, and its answer is kept for a minute. Each time is a run, which counts in your plan. Nobody is asked for a value when the page opens, so do not leave a value the tool must have on **Left empty**.

**Settings of Where a run is**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Title** | The words over the part | It starts as "Where it is" |
| **Where a run of which workflow is** | The workflow to follow | Your workflows in use |

It shows the latest run. Before the first one it says "Nothing has run yet." Only people who may see runs read who it waits for.

**Settings of A list of saved things**

| Setting | What it does | Choices |
| --- | --- | --- |
| **Which saved things** | The kind to list. Fields kept private stay hidden. | A kind your business made |
| **In the order a date comes** | Puts the soonest first, with the late ones at the top. Each says when, such as "In 3 days" or "2 days ago". | By name, or a date field that is not private |
| **Only those due within (days)** | Leaves out things that are further away | 1 to 366, or empty for all |
| **When there are none, say** | The words when it is empty | "None saved yet" at first |

## Messages it sends

A part sends no message. A count with **An alert while it is above 0** shows a card in the Taskiem chat of people who may open the page. Each person can press **Later** to put it away.

## If something goes wrong

Taskiem tells you these when you save or publish. The words in quotes at the start are your part's name.

| What you see | What to do |
| --- | --- |
| "A figure needs a label of up to 40 letters, like Open or Paid this week." | Type its label. |
| "Only one figure can be the page's main figure." | Take the tick off one. |
| "At most 4 figures sit side by side: put another part between them." | Move a list or a heading between them. |
| "At most 3 parts of a page are worked out by a tool." | Remove one. |
| "A page has at most 12 parts." | Remove one, or make a second page. |
| "… shows the table tickets, which the business does not have." | The table was deleted or renamed. Choose another, or make it again. |
| "… adds up What, which does not hold numbers." | Choose a column of numbers. |
| "… cannot add up Phone: it is personal." or another line with "it is personal" | The column is marked private in the table. Choose another. |
| "… shows the business's orders, and … is turned off in Settings." | Turn that part of Taskiem on, or remove the part. |
| "… has 2 to 6 columns." | Give a board at least two columns. |
| "Each column of … needs the value its cards hold, given once." | Fill in the empty value, or change the one you used twice. |
| "… is a line, which shows a measure over time: by a group, draw bars." | Choose **Bars**. |
| "… is worked out by …, which only admin may use, and the page opens to more people: let the page open to admin only." | Change who may open the page, or remove the part. |
| "… is worked out by …, which asks before it runs: only a tool that answers at once can feed a page, so opening it never changes anything." | Use that tool on a button instead. |

These you may see on the page itself:

| What you see | Why | What to do |
| --- | --- | --- |
| "This part needs fixing" | Something it reads is gone. Only people who change pages see this. | Open the editor. The reason is under the part. |
| The money is a hundred times too small | The table holds naira, and the page reads it as kobo. Pages made before this choice was there read kobo. | Under **It is money**, choose **Naira**, then publish. |
| "Added up over the first 5,000 rows." | The table has more rows than Taskiem adds up for one part. | Add a condition, such as only open rows. |
| A card is missing from a board | Its value is not one of the board's columns. | Correct the row, or add a column. |
| The count is 0 but there are rows | A condition's value is not written as it is in the table. | Copy the value from the table. |

### How many

| Limit | How many |
| --- | --- |
| Parts on a page | 12 |
| Figures side by side | 4 |
| Parts worked out by tools | 3 |
| Conditions on a part | 5 |
| Columns in a table | 6 |
| Lines when a row opens | 12 |
| Columns on a board | 2 to 6 |
| Days, weeks or months in a chart | 2 to 12 |
| Bars in a chart by kind | 12, "Others" counted |
| Rows added up in one part | 5,000 |

## What it does not do

- It does not do sums between columns, such as price times quantity. Keep the answer in a column, or use a tool.
- It does not join two tables in one part.
- A board or a chart cannot read Taskiem's own orders or invoices.
- A part has no "or" between conditions. Make two parts.
- It does not show pictures, maps or files.
- You cannot copy a part. Add a new one.

## Questions people ask

**What is the difference between a list and a table?**
A list is easier to read on a phone. A table lets you compare many facts and put them in order.

**Can a chart show my shop's sales by week?**
Not from **Orders (Taskiem's)**. A total can show this week's orders beside last week's. A tool that looks it up can feed a chart.

**Can the count turn red when it is too high?**
No. The colour is fixed. Use the alert instead.

**Why is my column missing from the choices?**
It is the wrong type for that setting, or it is private. A total needs numbers, and groups need words.

**Can I show only my own rows to each person?**
Add the filter **Mine** at the top of the page. Each person chooses to use it. It does not hide other rows from them.

## Related

- Change a page (`building/change-a-page`): filters at the top, saving and publishing.
- Buttons on a page (`building/page-buttons`): what buttons can do.
- Make a page (`building/make-a-page`): starters whose parts are ready.
- Your business's own pages (`building/your-pages`): how the parts look and work for staff.
- Tables (`building/tables`): columns, their types and private ones.
- Your own tools (`chat/your-own-tools`): tools that look something up.

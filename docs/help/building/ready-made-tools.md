---
id: building/ready-made-tools
title: Ready-made tools for the chat
area: building
also_called: [Tools for the chat, Ready-made tools, recipes, add a tool, slash command, /find-customer, /add-sale, /open-tickets, /ask-approval, /tell-team, /sales-today, look up a customer, record a sale by chat, tell all my staff, daily report, list of open jobs, watch a table]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, shift_manager, cashier, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: [a table of yours for five of the eight]
on: [web, phone, chat]
sources: [web/src/pages/Templates.tsx, web/src/lib/templates.ts, web/src/forms/RolePicker.tsx, web/src/forms/Pickers.tsx, mobile/lib/chat/recipes.dart, mobile/lib/chat/taskiem.dart, api/templates.go, api/readiness.go, engine/access/access.go, templates/templates.go, templates/library/tool-add-a-record.json, templates/library/tool-ask-for-approval.json, templates/library/tool-call-a-system.json, templates/library/tool-daily-report.json, templates/library/tool-list-and-act.json, templates/library/tool-look-up.json, templates/library/tool-tell-the-team.json, templates/library/tool-watch-and-act.json]
verified: bdc756d52
---

# Ready-made tools for the chat

## What it is

A **tool** is something your staff call from the chat by a word, such as `/open-tickets`. Taskiem has eight ready for you to add. You choose one, give it a word, say which table it uses, and publish it.

For example, a hotel keeps its repairs in a table. The owner adds **A list to act on from the chat**. Now the admin types `/open-tickets`, sees "Gate lock" and "Fridge is noisy", and presses **Mark it done** beside the one that is fixed.

Each tool is a **workflow**, a job Taskiem does for you by itself. This page says what each of the eight does and what it asks when you add it. How to use a tool, and how to make one of your own, is in "Your own tools" (`chat/your-own-tools`).

## When to use it

- Staff should be able to look something up without opening the table.
- You want sales, fuel or visitors recorded by typing one line.
- Staff ask for things and you want a clear yes or no.
- You want to send one message to everybody with a role.
- You want a total of the day sent to you each evening.

## Words you will see

- **Tools for the chat** (web) or **Ready-made tools** (phone): the list of these eight.
- **Its word** (web) or **The word to type in the chat** (phone): what people type after `/`.
- **Draft**: saved, but nobody can use it yet.
- **Publish**: make it work.
- **Table**: a list your business keeps in Taskiem, with rows and columns.
- **Answers at once**: it only reads, so it does not ask first.
- **Asks yes first**: it shows what it will do and waits for your yes.
- **Its schedule**: a second workflow that comes with two of the tools and sends a message every day.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Templates**, then press **Tools for the chat**.
- **Phone:** tap the **Chats** tab, then **Taskiem**, then the four small squares, then **Add a tool**.
- **Chat:** you cannot add one by typing. Type `tools` to see the tools your business has already.

### What each tool does

| Tool | Its word | What a person types or presses | What it says back | Before it runs |
| --- | --- | --- | --- | --- |
| **Add a record from the chat** | `/add-sale` | What it was, the amount, and a note if they like. An amount typed last, as in `/add-sale 2 bags of rice 45000`, goes into **Amount** | "Added to records: 45000." | Asks yes |
| **Ask for approval from the chat** | `/ask-approval` | What they need, and why | "Approved: New printer" or "Not approved: New printer" | Asks yes |
| **Ask another system from the chat** | `/check-order` | What to ask about, such as an order number | A card with two parts of the other system's answer | Answers at once |
| **A daily report with a button to the list** | `/sales-today` | Nothing more | A list called "Today" of the rows added since midnight, or "Nothing yet today" | Answers at once |
| **A list to act on from the chat** | `/open-tickets` | Nothing more, or **Mark it done** beside a row | A list called "Still open", or "Nothing is open" | The list comes at once. Marking a row asks yes |
| **Look something up from the chat** | `/find-customer` | At least two letters of what they want | A card with the first row that matches, or "Not found" | Answers at once |
| **Tell the team from the chat** | `/tell-team` | The message, up to 1,000 letters | "Sent to 4 people." | Asks yes |
| **Watch a table and act from the message** | `/handle` | The number of the row. The button in the daily message fills it in | "Marked handled." or "That row was not found." | Asks yes |

The chat shows ten rows of a list. The web and the app show more.

## Who can use it

- **Add a tool:** an owner, an admin and a builder.
- **Publish it:** an owner and an admin. A builder makes the draft and asks one of them.
- **Use a tool:** owners and admins, as the tool starts. You can also tick a builder and an operator.
- **Everybody else:** a cashier, a shift manager, an approver, an auditor and a viewer cannot use these tools. On the web they can read what each one does. On the phone they do not see **Add a tool**.

WhatsApp, Telegram, Slack and email may not be on yet for every business. The tools work in the Taskiem chat on the web and in the app.

## How to

### Add one of the eight tools

Five of them work on a table. **Add a record from the chat** makes its table for you. For the others, make the table first, with its columns.

**On the web**

1. In the menu, open **Build**, choose **Templates**, then **Tools for the chat**.
2. Press a tool. Read what it does and how it answers.
3. Under **Details**, type **Its word**, choose the table and columns, and answer the rest.
4. Press **Create draft**. You see "Saved as a draft." and the word it got.
5. Press **Open the draft**. An owner or an admin presses **Publish**.

**On the phone**

1. In the chat with Taskiem, tap the four small squares, then **Add a tool**.
2. Tap a tool. Check **The word to type in the chat**, and **Who can use it** if it is there.
3. Tap **Add it as a draft**.

The phone does not ask for the table, its columns, the time or who approves. They stay as the tool comes. Change them on the web before you publish.

**In chat**

You cannot add one by typing. When the draft is there, an owner or an admin can type `publish` and the workflow's name, such as `publish look up`.

**What happens next:** once published, the tool is under **Your tools** for the people who may use it. If your word was taken, the tool has the next free one, such as `/find-customer-2`. Nobody is told by a message, so tell your staff the word.

**To undo it:** type `stop` and the workflow's name in your chat with Taskiem, or turn off **Use it from chat** in the workflow's **Settings** and press **Publish**. Rows it added stay in the table.

### Get a total of the day every evening

Use this for any table with a column of amounts, such as sales or fuel.

**On the web**

1. Open **Tools for the chat** and press **A daily report with a button to the list**.
2. Choose the **Table**. Under **Each row shows**, choose the column with the name. Under **Adds up**, choose the column with the amount.
3. Choose the **Time** and **Who hears it**. Press **Create draft**.
4. Two drafts were made. Publish both: **Today's list**, which is the tool, and **Daily report**, which sends the message. Both are in **Workflows**.

**On the phone**

You can add it, but the table and the time are chosen on the web.

**In chat**

Type `publish daily report` and `publish today's list` when the drafts are ready.

**What happens next:** each day at that time, the people with the role get a message such as "2 today, ₦6,500 in all." with the button **See the list**. It comes on a day with no rows too. If you publish only one of the two, only that half works.

**To undo it:** type `stop daily report` in your chat with Taskiem. The tool stays.

### Be told when a number in a table is low

**On the web**

1. Make sure the table has a number column to watch and a column for the state, such as "status".
2. Open **Tools for the chat** and press **Watch a table and act from the message**.
3. Choose the table and the columns. In **Tells you at or below**, type the number.
4. Choose the **Time** and **Who hears it**, and press **Create draft**.
5. Publish both drafts: **Mark it handled** and **Watch the table**.

**On the phone**

You can add it, but the table, the columns and the number are chosen on the web.

**In chat**

You can only publish the drafts there.

**What happens next:** each day, if a row is at or below the number and not handled, people get its name with the button **Deal with it**. The button opens the tool on the first row only. For the others, type the word and the number of the row. A day with no such row sends nothing.

**To undo it:** type `stop watch the table` in your chat with Taskiem.

## Every setting

These are the questions under **Details** on the web. On the phone, only the word and **Who can use it** are asked, and the web address for **Ask another system from the chat**.

### Its word

- **What it does:** what people type after `/` to use the tool.
- **Choices:** 2 to 24 small letters, numbers and dashes, starting with a letter. "Add Sale" becomes `add-sale`.
- **Starts as:** the word in the table of the eight tools.
- **When you change it:** after publishing, the old word stops working.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web and phone, when you add the tool. Later, web, the workflow's **Settings**.

### Who can use it

- **What it does:** keeps the tool to some roles. The five tools that read or write a table of yours ask this, because they show what is in the table to whoever uses them.
- **Choices:** tick the roles. The list has every role that may start workflows, with your own roles. Owners always can. With none ticked, only owners can.
- **Starts as:** owners and admins.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web and phone, when you add the tool. Later, web, the workflow's **Settings**, **Who can start it**.

### The table and its columns

- **What it does:** says which of your tables the tool uses, and what each column is for.
- **Choices:** your own tables, and the columns of the one you chose.
- **Starts as:** a table name the tool expects. It works only if you have a table with that name and those columns. The table below shows them.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web only, under **Details**.

| Tool | Table it expects | Its questions, and what they start as |
| --- | --- | --- |
| **Add a record** | records, made for you | None. The columns are What, Amount and Note |
| **Look something up** | customers | **Found by**: name. **Shows first**: phone. **Shows next**: email |
| **A list to act on** | tickets | **Each row shows**: title. **State column**: status. **Listed when**: open. **The button makes it**: done |
| **A daily report** | sales | **Each row shows**: what. **Adds up**: amount |
| **Watch a table** | items | **Each row is called**: name. **Watches**: quantity. **State column**: status. **The button makes it**: handled |

Phone numbers, emails and other personal columns show as ••• in the chat, to the owner too, and the answer says "Personal details are not shown in the chat." In the list of columns they have **(personal)** beside them. So on **Look something up from the chat**, choose columns that are not personal, such as the town or the balance.

### Who approves

- **What it does:** says who decides what staff ask for with **Ask for approval from the chat**.
- **Choices:** **Owner**, **Approver**, or a role you made. The list shows how many people have each.
- **Starts as:** **Owner**.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Details**.

### Who hears it

- **What it does:** says who gets the message, on **Tell the team**, **A daily report** and **Watch a table**.
- **Choices:** any role in the business, such as **Owner**, **Cashier** or **Shift manager**, and the roles you made. The list shows how many people have each.
- **Starts as:** **Owner**.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Details**.

### Time

- **What it does:** says when the daily message goes, in Lagos time.
- **Choices:** any time.
- **Starts as:** 19:00 for **A daily report**. 08:00 for **Watch a table**.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Details**.

### Tells you at or below

- **What it does:** the number that makes **Watch a table** send its message.
- **Choices:** any number.
- **Starts as:** 5.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Details**.

### Web address, Shows first and Shows next

- **What it does:** tells **Ask another system from the chat** where to ask, and which two parts of the answer to show. This one is for somebody technical.
- **Choices:** an address that starts with `https://`. Never put a password or a key in it. What the person typed is added to it as `q`.
- **Starts as:** the address is empty and must be filled. The two parts start as "status" and "updated".
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web. The phone asks for the address only.

## Messages it sends

| Tool | Who gets a message | When |
| --- | --- | --- |
| **Tell the team** | Everybody with the role you chose | Each time somebody uses it and says yes |
| **Ask for approval** | The people who may decide. The one who asked is told the answer in the chat where they asked | Each time somebody uses it |
| **A daily report** | Everybody with the role you chose | Every day at the time |
| **Watch a table** | Everybody with the role you chose | Every day at the time, only if a row is low |

They come on the WhatsApp or Telegram the person linked to Taskiem, or by email. The other four tools message nobody. To stop one, stop its workflow.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "must be 2 to 24 letters, digits and dashes, starting with a letter" | The word is too short, too long, or starts with a number. | Type another word. |
| "/stock is taken, so it is called with /stock-2." (web) or "Called with /stock-2: /stock was taken." (phone) | Taskiem, another tool or a page has that word. | Use the new word, or add the tool again with another. |
| "Its word is needed." or another name "is needed." on the phone | A box is empty. | Fill it in. |
| "this workflow is not ready to publish yet" with "Make the table" and a name | You have no table with that name. | Make the table, or open the draft on the web and choose yours. |
| "Adding a tool needs a builder" on the phone | Your role may not add tools. | Ask an owner to add one for you. |
| The card shows ••• | Those columns hold personal details. | Choose other columns for the tool. |
| The amount went into **What** | Taskiem could not tell the words apart. | Check the form before you say yes, and type the amount in its own box. |
| The daily message does not come | Only the tool was published, not its schedule. | Publish **Daily report** or **Watch the table** too. |
| Nobody answers a request | It waits up to 72 hours. | Remind the person. After that it counts as not approved, and they can ask again. |

## What it does not do

- It does not pay or buy anything. **Ask for approval** only gives an answer.
- **Look something up** shows one row, the first that matches.
- **A daily report** adds up at most 1,000 rows. **Watch a table** names at most 20.
- **Add a record** writes to a table. It does not record a sale in your sales or take items off your stock. For that, type `sold` and what you sold.
- Customers cannot use these tools.

## Questions people ask

**Which one should I start with?**
**Tell the team from the chat** or **Ask for approval from the chat**. They need no table.

**Can my cashier use /add-sale?**
No. A cashier cannot start workflows. An operator can, if you add that role under **Who can use it**.

**Can I add the same tool twice?**
Yes, one for each table. Give each its own word.

**Can I change what a tool says?**
Yes, on the web, in the workflow's **Settings**. See "Your own tools" (`chat/your-own-tools`).

**Does it work on WhatsApp?**
Yes, for staff who linked their WhatsApp, once WhatsApp is on for your business.

## Related

- Your own tools (`chat/your-own-tools`): using a tool, changing its answer, and making one from a workflow.
- Templates (`building/templates`): all the other ready workflows.
- Tables (`building/tables`): making the table a tool needs.
- Publish a workflow (`building/publish-a-workflow`): turning the draft on.
- Approvals (`building/approvals`): where a request waits for a yes or a no.
- Members and roles (`team/members-and-roles`): who has which role.

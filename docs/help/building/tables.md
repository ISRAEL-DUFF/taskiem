---
id: building/tables
title: Tables
area: building
also_called: [data tables, lists, my lists, new table, new list, keep a list, customer list, debtors list, spreadsheet, Excel, Google Sheet, columns, add a column, database, records, Xenibase, kept by Taskiem, delete table]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Tables.tsx, web/src/pages/NewTable.tsx, web/src/lib/tables.ts, web/src/pages/TableViewer.tsx, mobile/lib/chat/table_tool.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, api/datatables.go, api/chat_tables_make.go, api/chat_tables_files.go, api/whatsapp_tables.go, engine/datatables/datatables.go, engine/runtime/limits.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 593a35549
---

# Tables

## What it is

A table is a list your business keeps in Taskiem, like a page in an exercise book. You choose what to write down for each one: these are the columns. Each one you add is a row.

For example, a provision store in Ibadan keeps a table called **Debtors**. Its columns are Name, Phone, Amount owed and Pay by. Mrs Adeyemi owes ₦12,000, so she is one row.

Your team can look at a table and add to it. A **workflow**, which is a job Taskiem does by itself, can use it too. It could send each debtor a reminder on the day in Pay by.

This page is about making tables. To add, find and change what is in them, see Rows of a table (`building/table-rows`).

## When to use it

- You keep a list in a book or a spreadsheet, and more than one person needs it.
- You want a workflow to read or write a list.
- You want to bring a customer list into Taskiem.

Do not make a table for things Taskiem keeps already: stock, invoices, orders, money and staff on payroll.

## Words you will see

- **Column**: one thing you write down about each row, such as Phone.
- **Row**: one entry, such as one debtor.
- **Must fill in**: a row cannot be saved without it.
- **Private**: it holds something about a person, such as a phone number. Taskiem hides it in the history of workflows.
- **Kept by Taskiem**: a table Taskiem makes itself, such as **Money log**. You can look, but not change it.
- **CSV**: a simple file that every spreadsheet program can save.
- **Data project**: where your tables are stored. Most people never need it.

## Where to find it

- **Web:** in the menu, open **Build**, then **Tables**.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Tap the four small squares, then **Tables**, then **Open tables**. Cashiers and shift managers do not have this tool in the app. They can use the web or the chat.
- **Chat:** send `tables` to Taskiem to see their names.

## Who can use it

| Who | See tables | Make tables and columns, delete them |
| --- | --- | --- |
| Owner, Admin, Shift manager, Cashier, Builder | Yes | Yes |
| Operator, Auditor, Viewer | Yes | No |
| Approver | No | No |

A role you make yourself does what you tick for it.

People who may only look see no **New table**, **Add a column** or **Delete table**. An approver has no **Tables** in the menu.

If Taskiem says "Tables are not available", they are not on yet for your business.

## How to

### Make a table

**On the web**

1. In the menu, open **Build**, then **Tables**. Press **New table**.
2. Under **Start from**, press **Blank**, or a ready one: **Customers**, **Debtors**, **Staff** or **Equipment**.
3. Under **What is it called?**, type a name.
4. For each column, type its name and choose what it holds. Tick **Must fill in** or **Private** if you need them.
5. Press **Add a column** for more.
6. Look at the example on the page, then press **Make the table**.

**On the phone**

There is no button for it in the app. Send `new table` in the chat with Taskiem.

**In chat**

1. Send `new table`.
2. Reply with the number of a list, or of **Something else**.
3. If you chose something else, send its name, such as `Members`.
4. Send the columns with commas between them, such as `name, phone, savings amount, date joined`.
5. Taskiem reads them back, with what it thinks each one holds. Send `yes`, or send the list again.

**What happens next:** the table is there for the whole team, with no rows. The very first table takes a minute or two.

**To undo it:** delete the table.

### Make a table from a file

**On the web**

The file must be a CSV file, with the names of the columns in its first line. In Excel or Google Sheets, save or download it as CSV first.

1. On **Tables**, press **Make a table from a file**.
2. Choose the file.

The table is made at once, with no question. Its name is the file's name. Taskiem guesses what each column holds, so check them.

**On the phone**

You cannot make a new table from a file in the app. You can add a file's rows to a table you have.

**In chat**

On WhatsApp or Telegram only:

1. Send the CSV or Excel (.xlsx) file to Taskiem. It may be at most 2 MB.
2. Tap **New table**.
3. Read the columns and the first rows, and send `yes`.

The chat with Taskiem on the web and in the app does not take these files, and neither does Slack.

**What happens next:** you have a new table with the file's rows in it. Taskiem does not keep the file.

**To undo it:** delete the table.

### Copy a Google Sheet into a table

**On the web**

There is no button for it. Send the words in the chat with Taskiem, or download the sheet as CSV and make a table from the file.

**On the phone**

Send the words in the chat with Taskiem.

**In chat**

1. Connect Google Sheets first. See Connect each service (`building/connect-each-service`).
2. Send `copy my sheet` and the sheet's link.
3. Tap **New table**, then send `yes`.

**What happens next:** it is a copy. Later changes in the sheet do not come into the table.

**To undo it:** delete the table. The sheet is not changed.

### Add a column

**On the web**

1. Open the table and press **Add a column**.
2. Type its name and choose what it holds.
3. Save it with the button in the box.

**On the phone**

You cannot add a column in the app's table page.

**In chat**

Send `add column`, its name, `to` and the table: `add column area to debtors`. Reply with the number of what it holds, then `yes`.

**What happens next:** the rows you have are empty in the new column. A column that must be filled in cannot be added once the table has rows.

**To undo it:** remove the column.

### Change a table's name or description

**On the web**

1. Open the table and press **Name and description**.
2. Change what is there and press **Save**.

**On the phone**

Send the words in the chat with Taskiem.

**In chat**

Send `rename`, the table, `to` and the new name: `rename debtors to People who owe`.

The chat changes the name only, not the description.

**What happens next:** it changes at once. Workflows go on working, because they use the inside name, which stays the same.

**To undo it:** rename it back.

### Remove a column

**Everything in that column is deleted. There is no undo.** Export the table first if you may want it.

**On the web**

1. Open the table and go down to **Columns**.
2. Press **Remove** beside the column.
3. Type the column's name to confirm, such as Amount owed.
4. Press **Delete**.

**On the phone**

You cannot remove a column in the app.

**In chat**

You cannot do it in chat. Taskiem sends you to the web.

**What happens next:** the column goes from every row. A workflow or a page that uses it may stop working, and Taskiem does not list them first.

**To undo it:** you cannot. Add the column again and type in the values.

### Delete a table

**Every row is deleted. There is no undo.** Export the table first if you may want it.

**On the web**

1. Open the table and press **Delete table**.
2. Type the table's name to confirm, such as Debtors.
3. Press **Delete**.

**On the phone**

1. Open the table and tap the three dots, then **Delete table**.
2. Type the table's name and confirm, or tap **Keep it**.

**In chat**

You cannot do it in chat. Taskiem sends you to the web.

**What happens next:** the table is gone for everybody. Workflows that use it fail at that step.

**To undo it:** you cannot. If you saved a CSV file, make a new table from it.

### Keep your tables in your own Xenibase project

This is for a developer whose business already has a Xenibase project. Nobody else needs it. It works only **before the first table**.

**On the web**

1. Connect Xenibase on **Connections**, in prod, with the project's secret key and data API URL.
2. Turn on the technical parts. See Settings for the whole business (`settings/business-settings`).
3. Open **Tables**. Under **Data project**, choose the connection beside **Use my own Xenibase project**.
4. Press **Use this project**.

**On the phone**

It is not in the app.

**In chat**

It is not in the chat.

**What happens next:** Taskiem tests the connection. New tables are then made in your project.

**To undo it:** choose another one while you still have no tables.

## Every setting

### What is it called?

- **What it does:** the table's name, as your team sees it.
- **Choices:** up to 100 characters on the web, and under 60 in chat.
- **Starts as:** empty, or the name of the ready table you started from.
- **When you change it:** it can be changed later: on the web with **Name and description**, or in chat with `rename`.
- **Who can change it:** whoever may change tables.
- **Where:** web, **New table**; chat.

### What it holds

- **What it does:** says what may be typed in a column. Anything else is refused.
- **Choices:** the kinds in the table below this list.
- **Starts as:** Words.
- **When you change it:** you cannot change it later. Add a new column instead. To carry the values over, press **Export CSV**, copy them into the new column in the file, and import it.
- **Who can change it:** whoever may change tables.
- **Where:** web, **New table** and **Add a column**; chat, when you add a column.

| On the web | For | In chat, when you add a column |
| --- | --- | --- |
| **Words** | Names, places, notes | words |
| **Whole number** | A count, such as 12 | a whole number (a count) |
| **Number** | An amount, such as 2500.50 | a number (an amount, a price) |
| **Yes or no** | Paid, or not paid | yes or no |
| **Date** | A day, written 2026-11-01 | a date |
| **Date and time** | A day with an hour | Not offered |
| **Phone number** | 08031234567 or 2348031234567 | a phone number |
| **Email** | An email address | an email address |
| **Other data** | Several values together, for developers | Not offered |

### Must fill in

- **What it does:** a row cannot be saved while this is empty.
- **Choices:** ticked or not.
- **Starts as:** not ticked. In the ready tables, the name is ticked.
- **When you change it:** you cannot change it later.
- **Who can change it:** whoever may change tables.
- **Where:** web, **New table**, and **Add a column** while the table has no rows.

### Private

- **What it does:** marks the column as holding something about a person. Workflows then hide it in their history. Your team still sees it in the table.
- **Choices:** ticked or not.
- **Starts as:** ticked for **Phone number** and **Email**, and for the name in the ready tables of people.
- **When you change it:** you cannot change it later.
- **Who can change it:** whoever may change tables.
- **Where:** web, **New table** and **Add a column**.

### Description, and the names workflows use

- **What it does:** **Description** says what the table is for. **Table name for workflows** is its inside name.
- **Choices:** the description takes up to 1,000 characters. The inside name takes small letters, numbers and underscores, up to 63, and starts with a letter.
- **Starts as:** empty. Taskiem works out the inside name from the table's name.
- **When you change it:** the description can be changed later, with **Name and description**. The inside name cannot.
- **Who can change it:** whoever may change tables.
- **Where:** web, **New table**. The description is also under **Name and description**.

## Messages it sends

Making, changing or deleting a table sends nothing to anybody. A workflow may be set to start when a row changes. See What starts a workflow (`building/what-starts-a-workflow`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Give the table a name." | The name is empty. | Type one. |
| "Give this column a name, or remove it." | A column has no name. | Type one, or remove it. |
| "There are two columns called" … | Two columns have the same name. | Change one. |
| "A table needs at least one column." | You removed them all. | Add one. |
| "you already have a table with this name" | The inside name is in use. | Type another under **Table name for workflows**. |
| "You already have a table called" … | You have one with that name. | Add to it, or choose another name. |
| "is kept for a table Taskiem keeps itself; choose another" | The inside name belongs to Taskiem. | Choose another. |
| "this plan allows at most" … "tables" | You have as many tables as your plan allows. | Delete one you do not use, or move to a bigger plan. |
| "this plan allows at most" … "columns per table" | The table is full. | Remove a column you do not use. |
| "the organisation's data project is being created; try again in a minute" | Your first table is still being set up. | Wait a minute, then try again. |
| "I could not set up your records just now" (chat) | Taskiem could not prepare the place. | Send `try again` in a few minutes. It is kept for a day. |
| "This table is kept by Taskiem: rows are added by Taskiem and cannot be changed or deleted. Corrections are new rows." | It is a table such as Stock items. | Change the thing where it belongs, such as **Stock**. |
| "You cannot make or change tables in" … (chat) | Your role may not. | Ask the owner. |
| "Connect Google Sheets first" (chat) | Google Sheets is not connected. | Connect it, then send the link again. |
| "Taskiem cannot open that sheet with your Google account." (chat) | The account you connected cannot open it. | Share the sheet with that account, or check the link. |
| "I can read CSV and Excel (.xlsx) files." (chat) | It is another kind of file. | Save it as one of those. |
| "That file is over 2 MB." (chat) | The file is too big for chat. | Import it as CSV on the web. |

## What it does not do

- It is not a spreadsheet: there are no formulas and no colours.
- It does not keep a Google Sheet and a table the same.
- It does not make a table from an Excel file on the web. Save the file as CSV first.
- You cannot change the kind of a column, or put columns in another order.
- Customers cannot see a table, unless you make a page or a form that shows it.

## Questions people ask

**How many tables can I have?**
It depends on your plan: between 10 and 50 today. Tables kept by Taskiem do not count. A table can have up to 50 columns. See Plans and limits (`settings/plans-and-limits`).

**Can I have two tables with the same name?**
No. Taskiem asks you to give the second one another name. If you have two from before, rename one on the web, with **Name and description**.

**Does renaming a table break my workflows?**
No. They use the inside name, which stays the same.

**Which tables does Taskiem keep itself?**
Money log, Stock items and Stock movements are the ones most businesses see. A school also has tables for its students, classes and fees.

**I have a column of amounts. Which kind do I choose?**
Choose **Number**.

## Related

- Rows of a table (`building/table-rows`): add, find, change, import and export.
- Every kind of step (`building/steps`): using a table in a workflow.
- Make a page (`building/make-a-page`): showing a table on a page of your own.
- Forms (`building/forms`): letting people fill in a table.
- Tools (`chat/tools`): the Tables tool in the chat.
- Connect each service (`building/connect-each-service`): Google Sheets.
- Plans and limits (`settings/plans-and-limits`): how many tables you may have.

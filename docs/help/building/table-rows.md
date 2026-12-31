---
id: building/table-rows
title: Rows of a table
area: building
also_called: [add a row, change a row, edit a record, delete a row, remove a row, find a customer in a table, search a table, sort, import CSV, export CSV, upload a list, download a table, Excel, spreadsheet, records, entries, how many customers, total]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Tables.tsx, web/src/pages/TableViewer.tsx, web/src/pages/ChatToolForms.tsx, web/src/lib/tables.ts, mobile/lib/chat/table_tool.dart, api/datatables_rows.go, api/chat_tables_rows.go, api/chat_tables_ask.go, api/chat_tables_files.go, api/whatsapp_tables.go, engine/datatables/datatables.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 593a35549
---

# Rows of a table

## What it is

A table is a list your business keeps in Taskiem. Each entry in it is a row. This page is about the rows: adding them, finding them, changing them, and bringing many in from a file.

For example, a tailor in Aba has a table called **Customers**. A new customer comes in. She adds a row with the name, phone number and measurements. Next month she searches for the name and finds the row again.

To make the table itself, or its columns, see Tables (`building/tables`).

## When to use it

- You have something new to write down in a list.
- You want to look something up.
- You have a long list in Excel or in another program.
- You want a copy of a list, for your accountant or for safety.

## Words you will see

- **Row**: one entry, such as one customer.
- **Column**: one thing you write down about each row, such as Phone.
- **id**: the number Taskiem gives each row. It never changes.
- **CSV**: a simple file that every spreadsheet program can save and open.
- **Header row**: the first line of the file, with the names of the columns.
- **Kept by Taskiem**: a table whose rows only Taskiem adds, such as **Stock items**.

## Where to find it

- **Web:** in the menu, open **Build**, then **Tables**, then the table.
- **Web, in the chat:** open the chat with Taskiem, press the four small squares, then **Tables**, then the table.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Tap the four small squares, then **Tables**, then the table.
- **Chat:** send `find`, `add to` and the other words on this page to Taskiem.

Cashiers and shift managers do not have **Tables** behind the four small squares. They use the menu on the web, or the words in chat.

## Who can use it

| Who | See and export rows | Add, change, remove and import rows |
| --- | --- | --- |
| Owner, Admin, Shift manager, Cashier, Builder | Yes | Yes |
| Operator, Auditor, Viewer | Yes | No |
| Approver | No | No |

A role you make yourself does what you tick for it.

People who may only look see no **Add a row**, **Edit**, **Delete** or **Import CSV**. Nobody can change the rows of a table kept by Taskiem.

Asking questions in your own words needs Taskiem's AI. It may not be on yet for every business. Without it, `find`, `how many` and `total` still work.

## How to

### Find a row

**On the web**

1. Open the table.
2. In the search box, type a word and press Enter.
3. To look in one column only, type its inside name, a colon and the word: `phone:0803`. The inside names are under **Use in a workflow**, lower down.

A plain word is looked for in every column that holds words, phone numbers or email addresses. Amounts and dates are not searched.

In the chat's **Tables** tool, choose the column beside the search box instead. Press a column's name to sort by it.

**On the phone**

1. Open the table and type in the search box.
2. Tap **In everything** to look in one column only.
3. Tap **Sort** to change the order.

**In chat**

Send `find`, the table and the word: `find customers Ada`. If two tables could be meant, Taskiem asks which: send its number. You get five at a time. Send `more` for the next five.

**What happens next:** you see the rows that match. In chat, private things such as phone numbers show only in part.

**To undo it:** clear the search box.

### Add a row

**On the web**

1. Open the table and press **Add a row**.
2. Fill in the boxes. A star marks what you must fill in.
3. Press **Save**.

**On the phone**

1. Open the table and tap the plus at the top.
2. Fill in the boxes and tap **Add the row**.

**In chat**

1. Send `add to` and the table: `add to customers`.
2. Answer each question. Send `skip` to leave one empty.
3. Read it back and send `yes`.

**What happens next:** the row is at the top of the table, for the whole team. If a workflow starts when a row is added, it starts. If it is the table your shop sells from, customers see the change.

**To undo it:** remove the row.

### Change a row

**On the web**

1. Find the row and press **Edit** beside it. On a wide screen you can also press its number to open it.
2. Change what is wrong and press **Save**.

**On the phone**

Tap the row, change it, and tap **Save**.

**In chat**

1. Find it first: `find customers Ada`.
2. Send `change 1` for the first one found.
3. Send the number of the detail, then the new value.
4. Send `yes`.

**What happens next:** the old value is replaced for everybody.

**To undo it:** change it back. Taskiem does not show the old value in the table.

### Remove a row

**A removed row cannot be brought back.**

**On the web**

Press **Delete** beside the row, and confirm "Delete row 5?".

**On the phone**

Tap the row, then **Remove this row**, then **Remove row**.

**In chat**

Find it first, then send `delete 1` and `yes`.

**What happens next:** it goes for everybody.

**To undo it:** you cannot. Add it again.

### Bring in many rows from a file

**On the web**

1. In Excel or Google Sheets, save the list as CSV. The first line must name the columns.
2. Open the table. Under **Import CSV**, choose the file.
3. If a name in the file matches no column, choose the column it goes in, or **Leave it out**.
4. Press **Import**.

**On the phone**

1. Open the table and tap the three dots, then **Import CSV**.
2. Choose the file. Match any column that is asked for, or choose **Leave it out**.
3. Tap **Import**.

**In chat**

On WhatsApp or Telegram, send the CSV or Excel (.xlsx) file, up to 2 MB. Tap **Add to table**, or send `add to` and the table's name. Match the columns by number, then send `yes`.

**What happens next:** Taskiem says how many rows came in, such as "12 rows came in." If you bring in the very same file again, it says the rows were already in, and nothing is added twice.

If any line is wrong, nothing comes in. The message says how many rows were refused, and the first three lines with the reason. Mend the file and choose it again.

A long file goes in by parts of 500 rows. If something stops it part way, the message says which rows came in and which did not. Import the very same file again, and only the rest is added.

**To undo it:** remove the rows one by one. There is no button to take back an import.

### Change many rows at once

**On the web**

1. Press **Export CSV**. The file has a column called `id`.
2. Change the values in a spreadsheet. Do not change the `id` numbers.
3. You may remove columns you did not change, but keep `id`.
4. Save it as CSV and import it.

**On the phone**

Use **Export CSV** and **Import CSV** behind the three dots in the same way.

**In chat**

You can change only one row at a time.

**What happens next:** each row with that `id` is changed. Columns that are not in the file stay as they were. An `id` that is not in the table makes a new row, and Taskiem tells you which.

**To undo it:** import the first file you exported.

### Save a copy of a table

**On the web**

Open the table and press **Export CSV**.

**On the phone**

Tap the three dots, then **Export CSV**. Choose where to share or save it.

**In chat**

You cannot do it in chat.

**What happens next:** you have a file that Excel can open, with up to 100,000 rows. It shows private things such as phone numbers in full, so be careful who you send it to.

**To undo it:** delete the file.

### Count, add up and ask questions

**On the web**

Type the words in the chat with Taskiem. The table's own page only shows the number of rows.

**On the phone**

Type the words in the chat with Taskiem.

**In chat**

| Send | You get |
| --- | --- |
| `how many customers` | The number of rows |
| `total balance` | That column added up. Send only the column's name |
| `ask who owes more than 10,000?` | An answer from your tables, if the AI is on |

**What happens next:** nothing is changed. With `ask`, Taskiem also says how it understood you. Read that, to be sure it is what you meant.

**To undo it:** there is nothing to undo.

### Use a table in a workflow

This is for whoever builds your workflows.

**On the web**

1. Open the table and go down to **Use in a workflow**.
2. Note the table's inside name and the names of its columns.
3. In the workflow, add a step that reads or changes rows. See Every kind of step (`building/steps`).

**On the phone**

It is not in the app.

**In chat**

It is not in the chat.

**What happens next:** nothing, until the workflow is published.

**To undo it:** take the step out of the workflow.

## Every setting

There are no settings here. These are the ways to write each kind of value:

| The column holds | Write | Not |
| --- | --- | --- |
| Words | Anything | |
| Whole number | 12 | 12.5 |
| Number | 5000, 5,000 or 2500.50 | 2500,50 |
| Yes or no | yes or no | paid |
| Date | 2026-10-17 | 17/10/2026 |
| Date and time | 2026-10-17T09:30:00+01:00 | 9.30am |
| Phone number | 08031234567 or 2348031234567 | a name |
| Email | ada@example.com | |

## Messages it sends

Adding or changing a row sends nothing to anybody by itself. A workflow that starts when a row changes may send messages. Bringing in 500 rows can start it 500 times, so ask whoever built it before a big import.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "column … must be filled in" | Something that must be filled in is empty. | Fill it in. |
| "column … takes a number" | You typed words, or a comma in the wrong place. | Type 5000 or 5,000, with no ₦. |
| "column … takes a date, like 2026-11-30" | The date is written another way. | Write 2026-10-17. |
| "column … takes a phone number (digits, with the country code: …" | It is not a phone number. | Type the digits only. |
| "line 3:" and a reason, then "Nothing came in: mend the file and import it again" | That line of the file is wrong. The header row is line 1. | Correct the line, save the file, and choose it again. |
| "were not in the table" and some numbers, then "came in as new rows" | The `id` in the file belongs to no row. Perhaps it was changed, or the row was removed. | Look at the new rows, and remove them if you did not want them. |
| **Import** is grey | A name in the file has no column yet. | Choose a column for each, or **Leave it out**. |
| One long name with `;` in it, such as "name;phone" | The file was saved with semicolons. | Save it again as CSV with commas. |
| "rows 1 to 500 came in, rows 501 to 1000 did not" | Something stopped a long file part way. | Import the very same file again. |
| "the file has no rows" | Only the header row is there. | Add rows, or choose the right file. |
| "at most 5000 rows per import; split the file" | The file is too long. | Make smaller files. |
| "id is empty; leave the id column out to add new rows" | The file has an `id` column with an empty box. | Remove that column for new rows. |
| "No rows match." | The word is in no column that holds words. | Try a shorter word. |
| "Row … changed after you saw it, so nothing was written." (chat) | Somebody else changed it. | Look at it as it is now, and try again. |
| "Which one?" (chat) | More than one table matches. | Send the number of the one you mean. |
| "No data table matches" … (chat) | The name is not right. | Send `tables` to see the names. |
| "You cannot add rows in" … (chat) | Your role may only look. | Ask the owner. |
| "is kept by Taskiem: rows are added by Taskiem and cannot be changed or deleted here." (chat) | It is a table such as Stock items. | Change the thing where it belongs, such as **Stock**. |
| "I couldn't answer that from your tables." (chat) | The question was not clear, or no table has the answer. | Use `find`, `how many` or `total`. |
| "This month's AI allowance is used up" … (chat) | Your plan's AI for the month is finished. | Use `find`, `how many` or `total`. |
| "questions this hour. Ask again a little later" (chat) | You may ask 20 questions in an hour. | Wait a little. |

## What it does not do

- It does not take an Excel file on the web or in the app. Save it as CSV.
- You cannot tick many rows and remove them together.
- It does not show who changed a value, or what it was before.
- You cannot sort on the table's own page. Newest rows come first. Sort in the chat's **Tables** tool or on the phone.
- You cannot add a photo to a row here. Add photos from **Products**.

## Questions people ask

**How many rows can I bring in at once?**
Up to 5,000 in one file, and the file may be up to 16 MB. In chat it may be up to 2 MB.

**Will importing the same list twice make doubles?**
The very same file does not. If you change the file and leave out `id`, all its rows are added again.

**Can I search Stock items and Money log?**
Yes. Type a plain word, such as `rice`.

**How many rows show on a page?**
50. Press **Next** for more.

**Can my customers see these rows?**
No, unless the table is one your shop or a page of yours shows.

## Related

- Tables (`building/tables`): making a table and its columns.
- Every kind of step (`building/steps`): reading and changing rows in a workflow.
- What starts a workflow (`building/what-starts-a-workflow`): starting when a row changes.
- Tools (`chat/tools`): the Tables tool in the chat.
- Words that work (`chat/words-that-work`): more to type in chat.
- Plans and limits (`settings/plans-and-limits`): your AI for the month.

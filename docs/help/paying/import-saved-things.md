---
id: paying/import-saved-things
title: Import saved things from a file
area: paying
also_called: [import saved accounts, upload suppliers, upload account numbers, bring in a list, CSV, Excel list, spreadsheet, bulk upload, import contacts, import payees, saved things file, many accounts at once]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone]
sources: [api/saved_import.go, api/saved.go, api/chat_menus.go, engine/saved/importer.go, engine/saved/saved.go, engine/access/access.go, web/src/pages/Saved.tsx, web/src/pages/SavedImport.tsx, web/src/lib/savedImport.ts, mobile/lib/chat/saved_import.dart, mobile/lib/chat/saved_accounts.dart]
verified: 2f3ed8539
---

# Import saved things from a file

## What it is

If you keep your suppliers, customers or branches in a spreadsheet, you can bring them into the business's saved things in one go. You save the spreadsheet as a CSV file. Taskiem checks every line and shows you what it will save. Nothing is saved until you say so.

It brings in bank accounts, people, places, texts and your numbers with providers. After that you call each one up by its name, like `@bayo-rice`.

## When to use it

- You are new on Taskiem and have a long list of supplier accounts in Excel.
- You want all your branches saved as places for deliveries.
- You have added new names to your list and want only the new ones saved.

## Words you will see

- **CSV**: a plain kind of spreadsheet file. Excel and Google Sheets can both save one.
- **Column**: one line of boxes going down the spreadsheet, such as all the phone numbers.
- **Title**: how the thing is shown, such as Bayo Rice Mills.
- **Name**: what you type after @, such as `bayo`. If you leave it out, Taskiem makes it from the title.
- **Kind**: what the line is: `bank_account`, `person`, `place`, `text` or `provider_account`.
- **Saved already: skipped**: something of that name and kind is saved, so the line is passed over.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**, then **Open saved accounts**. Press **Import from a file**.
- **Phone:** tap the **Chats** tab, the three dots at the top, then **Settings**, then **Saved things**. Tap **Import a file** at the bottom.
- **Chat:** you cannot send the file in chat. Type `saved things`, then the button that ends **for Saved things** (such as **All 7 for Saved things**), then **Import from a file**. That opens the page.

## Who can use it

Owners and admins of the business, and a role the business made that may manage saved things. Other staff do not see the button.

It is for the business's list only. You cannot bring a file into your own saved things.

No part of Taskiem has to be turned on. If the business has a Taskiem wallet or a connected payment company, the bank's name for each account is checked too. The wallet may not be on yet for every business.

## How to

### Prepare your file

**On the web**

1. Open **Import from a file** and press **Download an example** to see how a file should look.
2. In your spreadsheet, put the name of each column in the first line. Put one thing on each line below it.
3. Give every line a `title`. Then fill only the columns that line needs:

| To save | Columns |
| --- | --- |
| A bank account | `bank`, `account_number` |
| A person | `phone`, `email`, `address`, `birthday` (like 1970-03-21) |
| A place | `street`, `area`, `landmark`, `phone` |
| A text | `text` |
| A number with a provider | `provider`, `type`, `number`, `name_on_it` |
| Any of them | `name`, `kind`, `note` |

4. Set the account number and phone columns to **Text** in your spreadsheet before you type in them. If not, the first 0 is lost and the number is refused.
5. Save or download the sheet as **CSV**. It can have up to 200 lines and be up to 256 KB.

**On the phone**

1. Open **Import a file**. Beside **Columns it reads**, tap **See all**.
2. Prepare the sheet in your spreadsheet app with those columns, and save it as CSV on the phone.

The example file is only on the web.

**In chat**

You cannot do this by typing.

**What happens next:** the file is ready to be checked. Some other words for columns are understood too, such as Account No., Phone number and Company. A column Taskiem does not know is left out.

Each line becomes one thing. If a line has an account number and a phone, it is saved as a bank account and the phone is left out. If you want both, put the person on another line with another name.

Do not write "supplier" or "customer" in the `kind` column for a line with a bank account. Those words mean a person, and the account number would be left out without a warning. Write `bank_account`, or leave the kind empty. If you already imported them as people, remove those people from **Saved**, correct the file and import it again.

**To undo it:** there is nothing to undo.

### Check the file and save

**On the web**

1. Open **Import from a file**. Choose your file under **Saved things file (CSV)**.
2. Press **Check the file**.
3. If lines are wrong, you see each line's number and what to change. Correct them in the spreadsheet, save it as CSV again, and choose it again.
4. When all is well you see **Check before saving**, with each thing, its name and its kind. Make sure each one is the kind you want.
5. Press **Save**. The button says how many, such as **Save 7 things**.
6. Read the result, then press **Done** or **Import another file**.

**On the phone**

1. Open **Import a file** and tap **Choose a CSV file**. It is checked at once.
2. If you see **What to fix**, correct those lines in the spreadsheet, then tap **Choose another file**.
3. Look through **To save** and **Saved already**.
4. Tap **Save**. The button says how many, such as **Save 3 things**. Tap **Not now** to stop.
5. Read the result and tap **Done**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** the new things are in the business's list, and everyone in the business sees them with the numbers partly hidden. Each bank account is checked with the bank if the business can check names. The bank is asked while Taskiem saves, after your lines have passed. So an account the bank does not have is left out by itself, you see its line, and the rest are saved. The people in the file are not told.

**To undo it:** nothing removes the whole file at once. Remove each one from **Saved**.

### Bring in the same list again

**On the web**

1. Add the new lines to your spreadsheet and save it as CSV.
2. Choose the whole file again and press **Check the file**. Lines that are saved already are marked and skipped.
3. Press **Save** to save the new ones.

**On the phone**

1. Choose the whole file again. Look under **Saved already** for those it skips.
2. Tap **Save** to save the new ones.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** only new names are saved. If you changed a phone or an account number in the spreadsheet, the saved one does not change. Change it on the Saved page.

**To undo it:** remove the new ones from **Saved**.

## Every setting

There is nothing to set up.

## Messages it sends

None. Importing sends nothing to anybody.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Some lines cannot be saved: put them right and send the file again." | One wrong line stops the whole file. Correct every line in the list. Nothing has been saved. |
| "An account number is 10 digits." | Often the first 0 was lost in the spreadsheet. Set the column to **Text** and type the number again. |
| "Say what it is in a kind column: bank_account, person, place, text or provider_account." | The line has only a title, or its kind is a word Taskiem does not know. Fill in the details or the kind. |
| "@bisi is on line 3 too: give each its own name." | Two lines have the same name. Change one in the `name` column. |
| "@bayo is saved already as another kind of thing: give this one another name in the name column." | Give the line a different name. |
| "A birthday is a day, like 1970-03-21." | Write the year first, then the month, then the day. |
| "Give the place its street and number." | Fill in `street` for that place. |
| "The first line names the columns: at least title (or name), then what each thing holds, such as phone, bank and account_number, street and area." | The first line has no `title`, or the file is not a CSV. |
| "The file is empty or not a CSV: save it from the spreadsheet as CSV." | Save it again as CSV and choose the new file. |
| "The file has no things to save under its column names." | There is nothing under the columns Taskiem knows. Check the first line. |
| "A file saves up to 200 things: split it in two." | Make smaller files of up to 200 things each, such as three files for 450 lines. Put the column names at the top of each. |
| "The file is too big: up to 256 KB." | Make two files. |
| "This line could not be read: check its quotes." | A quote sign (") in that line is not closed. Remove it. |
| "Your plan keeps up to … saved things" | The file would go past what the business can keep. Remove old ones or bring in fewer. |
| "Nowhere Bank is not a bank Taskiem knows by that name: its name will not be checked." | You can still save it. To have the name checked, correct the bank's name in the file first. |
| "Access Bank has no account ••0000. Check the number and the bank." | That line was not saved. Ask for the right number. |
| **Not checked yet** | It is saved, but the bank's name is not known. Open **Saved** later: it is checked again by itself. If it says to choose the bank again, change the account. |
| "Not saved yet: send the file again" | Checking took too long, so some lines were left. Choose the same file again. Saved ones are skipped. |
| "The file changed since it was shown: look at it again." | The file is not the one you checked. Check it again. |

## What it does not do

- It does not read an Excel file (.xlsx) or a PDF. Save the sheet as CSV first.
- It does not change things that are saved already.
- It does not bring in photos, documents or your own kinds.
- It does not bring anything into your own saved things.
- It cannot save the lines that are right and leave the wrong ones. Every line must pass first.
- It does not give you your saved things back as a file.

## Questions people ask

**Can I bring in my customers this way?** As saved people, yes. That does not put them in your Customers list, and it does not message them.

**Do I need the kind column?** Not often. Taskiem looks at what the line holds: an account number makes it a bank account, a phone makes it a person, a street makes it a place.

**What name will it get?** The `name` you gave, or one made from the title. Mama Ngozi & Sons becomes `@mama-ngozi-sons`.

**Will it pay the people in the file?** No. It only saves them. To pay many people, see Paying several people (`paying/pay-several-people`).

**Are two lines for the same person joined?** No. Each line is its own thing.

## Related

- Saved things (`paying/saved-things`): find, use, change and share what you brought in.
- Your own kinds (`paying/your-own-kinds`): things with your own fields, saved one at a time.
- Paying several people (`paying/pay-several-people`): pay many at once.
- Smartos (`paying/smartos`): put one person's accounts and numbers together.

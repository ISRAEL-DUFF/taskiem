---
id: money/add-a-bank-statement
title: Add a bank statement
area: money
also_called: [upload statement, bank statement, statement of account, CSV, import transactions, import from my bank, add my bank account, GTBank statement, Access statement, statement upload, transfers to confirm, same money, different money, match columns]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone]
sources: [api/money.go, engine/moneylog/statement.go, engine/moneylog/pairing.go, engine/moneylog/moneylog.go, engine/moneylog/undo.go, engine/access/access.go, api/debtors.go, api/chat_debtors.go, api/chat_money_in_card.go, web/src/pages/Money.tsx, web/src/lib/money.ts, web/src/pages/Transactions.tsx, mobile/lib/chat/money_page.dart]
verified: 498722b4b
---

# Add a bank statement

## What it is

Taskiem cannot see inside a bank account you have not connected. You can download the account's statement from your bank and give the file to Taskiem. Each line becomes a payment in or out in your business's money, and money in can then be matched to your invoices.

The file must be a **CSV**. That is a plain list that Excel and most banks can save. Taskiem does not read a PDF or an Excel file here.

## When to use it

- Customers pay into your bank account, and Taskiem does not show it.
- You want to know which transfer paid which invoice.
- You want money in and money out to include what passed through your bank.
- You recorded a transfer by hand, and now the bank's statement shows it too.

## Words you will see

- **CSV**: a file with one line for each payment, and commas between the parts.
- **Account**: the short name you give the bank account, such as `gtbank/current`.
- **Columns**: the parts of each line, such as the date, the description and the amount.
- **Money log**: the list of all money in and out that Taskiem knows of. You see it under **Transactions**.
- **Transfers to confirm**: lines that may be money somebody already wrote down by hand, a transfer or an expense.
- **Same money**: the line and the payment recorded by hand are one payment. It is counted once.
- **Different money**: the line is another payment. It is added as new money.
- **Used before** (phone): names of accounts Taskiem already knows. Tap one to use it.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Upload statement**. The page is called **Upload a statement**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Bank statement**.
- **Chat:** you cannot send a statement in chat.

## Who can use it

**To upload a statement, or answer Transfers to confirm:** an owner, an admin, a shift manager and an operator.

**To look:** a cashier, an auditor and a viewer can open the page, but there is no form. They see "You can see money, but not add to it. Someone who manages invoices can upload statements." They can see the uploaded lines under **Transactions**.

The **Money and invoices** part of Taskiem must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Get the file ready

1. In your bank's website or app, download the statement as **CSV**. If your bank gives only Excel, open the file in Excel or Google Sheets and save it as CSV.
2. Open the file and look at the top. The **first line must be the names of the columns**, such as Date, Description, Amount. Delete the lines above it, such as your name and account number.
3. Delete lines that are not payments, such as "Opening balance" and "Total". One line that Taskiem cannot read stops the whole file.
4. Look at how money out is shown. It can have a minus sign, "DR" or brackets in the amount itself, or be in a column of its own. Or a column beside the amount can say DR or CR on every line: Taskiem reads that too. If nothing in the file says which money went out, put a minus sign on it first, or it is added as money in.

**On the web**

Prepare the file on your computer, then upload it.

**On the phone**

Save the file on your phone, or send it to yourself, then upload it. It is easier to change a file on a computer.

**What happens next:** the file is ready. Nothing is in Taskiem yet.

**To undo it:** there is nothing to undo. Taskiem has not seen the file.

### Upload a statement

Check the account's name and the file before you upload. If you make a mistake, you can take the statement out again.

**On the web**

1. In the menu, under Money, choose **Money**, then **Upload statement**.
2. In **Account**, type the bank and the account in small letters with a / between them, such as `gtbank/current`. Use the same name every time for the same account.
3. Under **Statement file (CSV)**, choose the file.
4. Press **Upload statement**.
5. If you see **Match the file's columns**, choose which column holds each part, then press **Upload statement** again.
6. Read the message at the top, such as "Added 42 lines, skipped 3 already in the log. The file has ₦512,000 coming in (30 lines) and ₦180,000 going out (15 lines)." If money out is wrong there, take the statement out.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Bank statement**.
2. In **Account**, type the bank and the account in small letters with a / between them, such as `gtbank/current`. Or tap a name under **Used before**.
3. Tap **Choose the file** and pick the CSV. You see its name and how many lines it has.
4. Tap **Upload statement**.
5. If you see **Match the columns**, choose which column holds each part, then tap **Upload statement** again.
6. Read the message, such as "Added 42 lines, skipped 3 already in the log." It also says how much came in and went out in the file. To add another file, tap **Upload another statement**.

**What happens next:** the lines show under **Transactions**, marked "From a statement". Money in waits in **To match** until it is matched to an invoice, or somebody says what it was. In the chat with Taskiem, those who can match money get cards for the first few payments, and one card for the rest. Uploading does not message your customers. A customer can get a receipt when a payment is then matched to their invoice.

**To undo it:** use **Take out**, in the next steps. If money in was real but not income, such as a loan, open **To match**, press **Not for an invoice…** and say what it was. Then it is left out of **Income**.

### Take out a statement, or one line of it

Use this when you uploaded the wrong file, used the wrong account name, or see money out counted as money in. It works for lines you can see in **Transactions**.

**On the web**

1. In the menu, under Money, choose **Money**, then **Upload statement**.
2. Under **Statements you uploaded**, find it by its account, day and amounts. The last 20 are there.
3. Press **Take out**, read the question, and press **Take it out**.
4. For one line only: open it in **Transactions** and press **Added by mistake? Take it out**.

**On the phone**

1. Open **Money**, then **Bank statement**.
2. Under **Statements you uploaded**, tap **Take out**, then **Take it out**.
3. For one line only: open it in **Transactions** and tap **Added by mistake? Take it out**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the lines count in no figure any more. They stay in **Transactions** as **Reversed**, so everyone can see what happened. You are told how many were taken out and how many stay. A line stays when it is matched to an invoice, an order or a sale, or when it confirmed money somebody wrote down. Undo that first, then take the line out.

**To undo it:** upload the file again. The lines are added again.

A statement uploaded before 29 December 2026 is not in the list. Take its lines out one by one.

### Match columns myself

Use this when the file's columns have other names, or when Taskiem chose the wrong ones last time.

**On the web**

1. Type the **Account** and choose the file.
2. Press **Match columns myself**.
3. Under **Amounts**, choose **One column: money out has a minus sign, or DR beside it** or **Two columns: money in and money out**. When the file has two, **Credit** is money in and **Debit** is money out.
4. For **Date**, **Description** and the amounts, choose the file's column. If a column says DR or CR, choose it in **DR or CR (optional)**. **Reference (optional)** and **Balance (optional)** can stay **Not in the file**.
5. Press **Upload statement**.

**On the phone**

1. Type the **Account** and choose the file.
2. Turn on **Match columns myself**.
3. Tap **Date** and **Description** and choose the file's column for each.
4. Under **The amounts are**, tap **In one column** or **In two: in and out**, then choose the column or columns. If a column says DR or CR, choose it in **DR or CR**.
5. Choose **Reference** and **Balance** if the file has them.
6. Tap **Upload statement**.

**What happens next:** Taskiem remembers these columns for this account. The next file with the same columns goes in without asking.

**To undo it:** choose other columns the next time you upload for this account. The new choice is then remembered. Lines already added do not change.

### Say if a line is the same money you recorded

This shows when someone wrote down a transfer or an expense by hand, such as `Femi Ade paid 1,000 transfer` or `spent 12,000 on diesel` in chat, and the statement has a line that could be it.

When the account and the amount are the same, the days are 3 days apart or less, and only one fits, Taskiem joins them by itself. The message says "1 line confirmed money written down by hand." When it is not sure, the line waits for you under **Transfers to confirm**. An expense you wrote down as cash is always asked about. The line is not counted until you answer.

**On the web**

1. Open **Money**, then **Upload statement**, and find **Transfers to confirm**. Each line says if the money came in or went out.
2. Compare the line with the payment written on the **Same money** button. It says if that was written down under another account, such as cash.
3. Press **Same money** if they are one payment. Press **Different money** if they are two.

**On the phone**

1. Open **Money**, then **Bank statement**, and find **Transfers to confirm**.
2. Compare the line with the payment written on the **Same money** button.
3. Tap **Same money** if they are one payment. Tap **Different money** if they are two.

**What happens next:** the line leaves the list, and the page says "is the same money: counted once." or "is different money: added." With **Same money**, what the customer still owes does not change, because their payment was counted when it was recorded. An expense keeps its label and your words. **Different money** adds the line as new money. Money in goes to **To match**.

**To undo it:** press **Undo** beside that message. Later, open the payment in **Transactions** and press **Bank line matched wrongly? Ask me again**. The line then waits again.

## Every setting

### Account

- **What it does:** says which bank account the statement is from. Taskiem uses it to skip lines it already has, and to remember the file's columns.
- **Choices:** a name in small letters, digits, -, _ or a full stop, with one / between the bank and the account, such as `gtbank/current` or `access/savings`. Each side is at most 41 letters.
- **Starts as:** empty.
- **When you change it:** another name is another account to Taskiem. If you upload the same days under two names, every line is counted twice. Taskiem warns you when half of the lines or more are already under another account.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** on **Upload a statement**, on the web and on the phone.

### Amounts

- **What it does:** says how the file shows money in and money out.
- **Choices:** one column, where money out has a minus sign or DR in a column beside it, or two columns, one for money in and one for money out. The phone calls them **In one column** and **In two: in and out**.
- **Starts as:** what this account used last time, or else what fits the names in the file.
- **When you change it:** it is used for this file and remembered for this account.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Match the file's columns** on the web, and **Match the columns** on the phone, where it is called **The amounts are**.

### The file's columns

- **What it does:** says which of the file's columns is the **Date**, the **Description**, the amount, **DR or CR**, the **Reference** and the **Balance**.
- **Choices:** any column in the file, each used for one thing only. DR or CR, Reference and Balance can be left out. If you leave out **DR or CR** and a column says it on every line, Taskiem finds it by itself.
- **Starts as:** what this account used last time. The first time, Taskiem looks for date, description and amount, then guesses from names such as Narration, Credit and Debit.
- **When you change it:** it is remembered for this account once a file is added. The balance is not used to check your money.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Match the file's columns** on the web, and **Match the columns** on the phone.

## Messages it sends

**To you and your staff:** in the chat with Taskiem, a card for each payment that came in, up to five at a time, then one card that says how many more came in. Owners, admins, shift managers and operators get them.

**To your customers:** nothing for the upload. A receipt can go out when a payment is matched to an invoice.

## If something goes wrong

### I can't see the form

You are a cashier, an auditor or a viewer. You can look at money but not add to it. Ask an owner, an admin, a shift manager or an operator.

If you cannot see **Money** in the menu, your role does not include it, or the **Money and invoices** part is off. An owner turns it on, on the web, in **Settings**, **What your business uses**.

### The file was refused

When a file is refused, nothing in it is added. Correct it and upload it again.

| What it says | What to do |
| --- | --- |
| "Name the account, such as gtbank/current." | Type the bank and the account in **Account**. |
| "The account is written in small letters, digits, - or _, with one / between the bank and the account: gtbank/current." | Use no spaces and no capital letters. |
| "Choose the statement file." | Choose a CSV file. |
| "The file is larger than 5 MB; upload it in parts." | Split the file by month. |
| "the file has more than 5000 lines; upload it in parts" | Split the file by month. |
| "the file is empty or not a CSV" | Download it again as CSV. |
| "the file has no lines under its header" | The file has only the names of the columns. Download the right days. |
| "the file has no column" and a name | Choose the columns when Taskiem shows them. If the choices look strange, there are lines above the names of the columns, or the file uses ; in place of commas. Correct the file. |
| "Choose the column with each line's date." or another "Choose the column" message | Choose a column for each part. |
| "Each column can be used for one thing only." | You chose one column twice. |
| "lines cannot be read; nothing was added" | Read the list of lines below it. It shows the first 20. Correct those lines in the file. Line 1 is the names of the columns. |
| "the date … is not one Taskiem reads" | Write it as 2026-10-23, 23/10/2026 or 23-Oct-2026. The day comes before the month. |
| "the amount … is not a number of naira" | Leave only the number, such as 1500 or 1,500.00. |
| "says neither DR (money out) nor CR (money in)" | The column you chose for **DR or CR** has something else on that line. Correct it, or choose another column. |
| "some lines are dated after today; nothing was added" | A date is wrong, or the month is before the day. Write 5 December as 05/12/2026. |
| "the amount is zero" | Delete that line. |
| "a line needs an amount in money in or in money out, not both" | Often the opening balance or a total. Delete that line, and clear a dash in the empty column. |
| "another statement line already confirms that transfer" | Another line was joined to that payment. Choose **Different money**. |

### It says it skipped lines

Taskiem already has those lines. A line is the same when the account, the day, the amount and the reference are the same. If the file has no reference, the description is used. So you can upload the same days again.

Two lines in one file with the same day, amount and words, and no reference, are two payments, and both are added. Two lines with the same reference are one.

### My spending is shown as money in

The file shows money out in a way Taskiem does not read. Take the statement out: under **Statements you uploaded**, press **Take out**. Then put a minus sign on money out in the file, or choose the column that says DR or CR, and upload it again.

### Money out is counted twice

You wrote the spending under **Cash and expenses**, and the bank's statement has it too, but Taskiem did not see that they are one: the amounts are not the same, or the days are more than 3 days apart. Take your own entry out in **Transactions**.

### I used the wrong account name

Take the statement out, then upload it again with the right name. If you leave both, the same days count twice. The page warns you, for example, "42 lines of this file are already under gtbank/main. If gtbank/main and gtbank/current are one account, take this statement out below: its money is counted twice."

### The invoice was not matched

A statement line usually has a day but no time. If you sent the invoice on the same day, the line looks older than the invoice, and Taskiem does not suggest it. Match it yourself in **To match**.

## What it does not do

- It does not read a PDF, a picture or an Excel file.
- It does not connect to your bank. New payments show only after you upload again.
- It does not move a line to another account. Take it out and upload it with the right name.
- It does not check the balance.
- It does not work in chat.
- It is not for your personal account. This is the business's money only.

## Questions people ask

**How often should I upload?** As often as you like. Lines already there are skipped, so you can upload the whole month each week.

**Can I upload last year?** Yes. Use one file for each part if it is more than 5,000 lines or 5 MB.

**My bank only gives PDF. What can I do?** Ask your bank for a CSV or Excel file. Taskiem cannot read the PDF here.

**Must I upload if my payment company is connected?** Not for that account. Its payments come by themselves. Uploading its statement too can count the money twice.

**Can my cashier upload it?** No. An owner, an admin, a shift manager or an operator can.

**Will my customers know?** No. They hear only when you match their payment and a receipt goes to them.

**Femi's transfer is ₦950 on the statement, but I recorded ₦1,000. What do I press?** If it is the same transfer, press **Same money**. Femi's invoice keeps the ₦1,000 you counted.

## Related

- Match money to invoices (`invoices/match-money-to-invoices`): what to do with the money in To match.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): owner's money, a loan or a sale with no invoice.
- Transactions (`money/transactions`): find the lines you added.
- Expenses (`money/expenses`): writing down spending by hand.
- Money paid to your bank (`money/paid-to-your-bank`): what a payment company sent to your bank.
- Debtors (who owes you) (`invoices/who-owes-you`): recording a customer's transfer by hand.

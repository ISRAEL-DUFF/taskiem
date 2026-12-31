---
id: money/transactions
title: Transactions
area: money
also_called: [transaction history, statement, account statement, money log, payments list, all payments, money that came in, money that went out, download statement, PDF statement, CSV, spreadsheet for my accountant, accounting journal, find a payment, who paid me, receipt of a transfer]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone]
sources: [web/src/pages/Transactions.tsx, web/src/pages/Money.tsx, web/src/pages/MoneyIn.tsx, web/src/pages/Voice.tsx, web/src/lib/transactions.ts, web/src/lib/moneyIn.ts, mobile/lib/chat/transactions_page.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/today_tab.dart, api/money_transactions.go, api/money_entries.go, api/money_reports.go, api/money_statement.go, api/money_sale.go, api/chat_everyday_answers.go, api/chat_office_find.go, engine/moneyreport/movements.go, engine/moneyreport/payees.go, engine/moneylog/moneylog.go, engine/access/access.go]
verified: 498722b4b
---

# Transactions

## What it is

**Transactions** is the list of every payment in and out of your business that Taskiem knows about, newest first. You can search it, show only the ones you want, open one to see its details, and download the list as a statement.

A person's own wallet, on the You side, has its own list. It is explained in the You pages.

## When to use it

- A customer says they paid, and you want to find the payment.
- You want to see only the money that went out last month.
- Your bank, landlord or accountant asks for a statement.
- You want to know the fee, the reference or the time of one payment.
- You want to see payments that failed or were sent back.

## Words you will see

- **Successful**: the money has really moved.
- **Pending**: the money is still on its way.
- **Failed**: the money did not move.
- **Reversed**: the money moved, then went back.
- **Matched**: the payment is counted on an invoice, an order or a sale.
- **To match**: the payment came in and is waiting for you to say what it was for.
- **Not for an invoice**: somebody said what the money was, such as a loan.
- **Reference**: the number the bank or payment company gave the payment.
- **Statement**: a PDF with the totals and each payment, to send or print.
- **CSV**: a file that opens in a spreadsheet, such as Excel.
- **Accounting journal**: a CSV made for bookkeeping software.

## Where to find it

- **Web:** in the menu, under Money, choose **Transactions**.
- **Phone:** tap the **Today** tab, then **Transactions**. You can also open **Money**, go down to **Recent** and tap **All transactions**.
- **Chat:** you cannot see the full list in chat. Type `open transactions` in your chat with Taskiem to get the link.

## Who can use it

**To see, search and download:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer.

**To match a payment or say what it was:** an owner, an admin, a shift manager and an operator. Others do not see those buttons.

**To see the full name of who paid:** an owner. Everyone else sees only the first letter, such as "R•••".

**To see who your business paid** from its payments account: an owner. Others see what it was for, not the name.

**Who cannot see it:** a builder and an approver.

**Money and invoices** must be on. An owner turns it on on the web, in **Settings**, **What your business uses**.

## How to

### Find a payment

**On the web**

1. In the menu, under Money, choose **Transactions**. It shows this month.
2. If the payment may be older, open the **Other…** list and choose **Everything**. The search looks only in the period you chose.
3. Type in the box **Who, reference or amount**. For anyone who may not see who paid, it says **Description, reference or amount**. Type the amount in full, such as `35000`, or the reference, or a word from the description.
4. Press the payment to open it. It opens beside the list, or on its own page on a smaller screen.

**On the phone**

1. Tap the **Today** tab, then **Transactions**. It shows all time.
2. Type in the box **Name, reference or amount**. For anyone who may not see who paid, it says **Description, reference or amount**.
3. Tap the payment to open it.

**In chat**

You cannot search the full list in chat. On the web and the phone, type `/money` in your chat with Taskiem and press **Money** to search the last 100 payments. A cashier and a shift manager do not have this tool.

**What happens next:** the list shows only what matches, and the totals at the top change to match it.

**To undo it:** clear the search box.

**What the search looks at:** the description, the reference, the label, the note, the account, the amount, and the invoice, order or sale the payment is on. For an owner it also looks at the name of who paid, on the newest 3,000 payments in the period. For everybody else it does not, because they may not see that name. If a name finds nothing, search with the amount.

### Show only some payments

**On the web**

1. Open **Transactions**.
2. Choose the period: **Today**, **This week**, **This month**, or in the **Other…** list **Last month**, **Everything** or **Choose dates**.
3. Use the lists beside the search box:
   - **In and out**: choose **Money in** or **Money out**.
   - **Any status**: choose **Successful**, **Pending**, **Failed** or **Reversed**.
   - **Every account**: choose one account, such as Cash.
   - **Matched or not**: choose **Matched**, **Not matched** or **Not for an invoice**. With **Not for an invoice**, one more list lets you choose the reason, such as **A loan**.
   - **Sales or not**: choose **Every sale**.

**On the phone**

1. Open **Transactions**.
2. Tap **Money in** or **Money out** at the top for one kind only.
3. For more, tap **Filter**. Choose the **Date**, **Type**, **Status**, **Account**, **Matched to an invoice or order**, or **Not for an invoice: what it was**. Turn on **Sales only** for sales.
4. Tap the button at the bottom, such as **Show 4 transactions**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the list and the totals show only what you chose. Nothing in your records changes.

**To undo it:** on the web, set the lists back to their first choice. On the phone, tap **Clear**, or the x beside one choice.

### Read one payment

**On the web**

1. Open **Transactions** and press the payment.
2. Read the amount, the time and the fee at the top.
3. **Details** shows what kind of money it was, who it was from or to, the account, the reference and when Taskiem heard of it.
4. **What it paid for** shows the invoice, order or sale. Press an invoice or an order to open it.
5. **What happened** shows each status the payment had, when it had more than one.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Read the amount, the status and the time, then the lines under them.
3. Go down for **What it paid for** and **What happened**.
4. To copy the reference, tap the copy sign beside it.

**In chat**

You cannot open one payment's full page in chat. In the **Money** tool you can press a payment to see its account, reference and fee.

**What happens next:** nothing changes. If the payment was recorded with your voice, the web also shows **By voice**, who said it and the words.

**To undo it:** there is nothing to undo.

### Match a payment from its own page

You can do this only when the payment says **To match**.

**On the web**

1. Open **Transactions** and press the payment.
2. Press **Match it to an invoice**. It opens **To match**, where you choose the invoice or order.
3. If it was not for an invoice, press **Not for an invoice…** and say what it was.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Tap **Match**. It opens **To match**.
3. If it was not for an invoice, tap **Not for an invoice…** and say what it was.

**In chat**

You can match from the card Taskiem sends you, or from the **Money** tool. The steps are in Match money to invoices.

**What happens next:** the payment shows as **Matched**, or shows what you said it was. Match money to invoices explains what the customer is told.

**To undo it:** open the payment again. A payment matched to a sale has **Undo** under **What it paid for**. What you said it was has **Undo** under **What it was**. For an invoice or an order, open the invoice or order and undo it there.

### Take out money added by mistake

This is for cash or an expense somebody wrote down, or a line of a bank statement you uploaded. An owner, an admin, a shift manager and an operator can do it.

**On the web**

1. Open **Transactions** and press the payment.
2. Under **Details**, press **Added by mistake? Take it out**.
3. Read the question and press **Take it out**.
4. To write cash or an expense again, press **Write it again, put right**.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Tap **Added by mistake? Take it out**, then **Take it out**.
3. To write cash or an expense again, tap **Write it again, put right**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** it counts in no figure any more. It stays in the list as **Reversed**. If the button is not there, the payment came from a bank or a payment company, or it counts for an invoice, an order or a sale. Undo that first.

**To undo it:** you cannot bring it back. Write it again, or upload the statement again.

### Give an expense a label

This is for an expense somebody wrote down by hand. An owner, an admin, a shift manager and an operator can do it.

**On the web**

1. Open **Transactions** and press the expense.
2. Under **Details**, press **Give it a label**, or **Change its label**.
3. Type a label, or press one of yours, and press **Save**.

**On the phone**

1. Open **Transactions** and tap the expense.
2. Tap **Give it a label**, or **Change its label**, and choose one.

**In chat**

You cannot do this in chat after the expense is saved.

**What happens next:** the page says "Now under" and the label. Your spending moves it to that label.

**To undo it:** change the label again.

### Say again what a bank line was

Use this when a line of your bank statement was joined to the wrong payment, or was called different money by mistake. The button shows only on such a payment.

**On the web**

1. Open **Transactions** and press the payment.
2. Under **Details**, press **Bank line matched wrongly? Ask me again**.
3. Read the question and press **Ask me again**.
4. **Upload a statement** opens. Under **Transfers to confirm**, press **Same money** or **Different money**.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Tap **Bank line matched wrongly? Ask me again**, then **Ask me again**.
3. Under **Transfers to confirm**, tap **Same money** or **Different money**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the line waits to be answered. It is not counted until you answer. The payment written down by hand stands as it was. If the line counts for an invoice, an order or a sale, undo that first.

**To undo it:** answer the line.

### See the full name of who paid

Only an owner can do this. Each look is recorded with your name in your business's audit log.

**On the web**

1. Open **Transactions** and press the payment.
2. Beside **From**, press **Show who paid**.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Beside **From**, tap **Show**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** you see the name, and the account number if Taskiem was given it. The payer is not told.

**To undo it:** the name is hidden again when you leave the page. The record that you looked stays.

If there is no **From** line, Taskiem was not told who paid. For a transfer into the Taskiem wallet, the name shows only when the bank sends it.

### Download a statement

**On the web**

1. Open **Transactions**.
2. Choose the period. It cannot be **Everything**, and it can be at most 400 days.
3. Choose the filters if you want only some payments.
4. Go down to **Download**.
5. Press **PDF statement** to send or print, or **CSV spreadsheet** for your accountant.

**On the phone**

1. Open **Transactions** and choose your filters.
2. Tap the download sign at the top right.
3. Choose the **Period**. If the list shows all time, it starts on **This month**. For your own dates, choose them in **Filter** first.
4. Choose **PDF statement** or **CSV spreadsheet**.
5. Tap **Share the statement** or **Share the CSV**, and choose where to send it.

**In chat**

You cannot ask for the file in chat. Only last week's statement comes there by itself: press **Get the statement (PDF)** on the money card that comes on Monday. If you type `my statement for this month`, Taskiem sends a link to **Transactions**, where you download it.

**What happens next:** you have a file with exactly what the filters show. The PDF has your business's name, the dates, money in, money out, the net, the fees and each payment, oldest first. It does not name who paid you, unless a payment's own description does. Taskiem sends it to nobody. The download is recorded in your business's audit log.

**To undo it:** there is nothing to undo in Taskiem. A file you already sent to somebody cannot be taken back.

### Download the money log, invoices or accounting journal

**On the web**

1. In the menu, under Money, choose **Money**.
2. Choose the period at the top.
3. Go down to **Exports**.
4. An owner can tick **Invoices with customers' names**. Without it, the customer column is empty.
5. Press **Download money log**, **Download invoices** or **Download accounting journal**.

**On the phone**

1. Open **Money** and choose the period.
2. Tap the three dots at the top, then **Download as a spreadsheet**.
3. An owner can turn on **Customers' names in Invoices**.
4. Tap **Money log**, **Invoices** or **Accounting journal**, and choose where to send it.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** you have a CSV file. **Invoices** has the invoices sent in the period, with what was paid on each. The download is recorded in your business's audit log, and the record says if the names were in it.

**To undo it:** there is nothing to undo in Taskiem. A file with customers' names is private: be careful who you send it to.

### Share one payment's details

**On the web**

There is no button for this. Use the phone.

**On the phone**

1. Open **Transactions** and tap the payment.
2. Tap **Share receipt**, and choose where to send it.

**In chat**

You cannot do this in chat. Use the phone.

**What happens next:** it sends plain words: the amount, what it was, the status, the time, the reference, the account and your business's name. It is not the numbered receipt customers get for an invoice.

**To undo it:** you cannot take it back after you send it.

## Every setting

### Invoices with customers' names

- **What it does:** puts your customers' names in the invoices file you download.
- **Choices:** on or off.
- **Starts as:** off, each time.
- **When you change it:** only the invoices file changes. The money log and the journal never have customers' names from this choice. Each download with names is recorded.
- **Who can change it:** an owner. Others do not see it.
- **Where:** on the web: Money, **Exports**. On the phone: Money, the three dots, **Download as a spreadsheet**, **Customers' names in Invoices**.

## Messages it sends

None. Looking, searching and downloading tell nobody. When you match a payment, the customer may be told: see Match money to invoices.

## If something goes wrong

### I can't find a payment

- On the web, the list shows this month only. Choose **Everything** in the **Other…** list.
- A filter is still on. The web shows **Filtered** beside the total. The phone shows how many are on, such as **Filter · 1**.
- You searched with the customer's name. Only an owner's search looks at who paid, and the bank does not always send a name. Search with the amount.
- Taskiem has not heard of it. A bank transfer shows only when it came through a connected account, your Taskiem wallet or a bank statement you added.

### Download has no buttons on the web

You chose **Everything**. Choose a period of at most 400 days, and the buttons show.

### The totals are smaller than the list

The totals count successful money in naira only. The line under them says what is left out: pending money, other currencies, payouts of your sales, and cash given out at your POS.

### It was refused

| What it says | What to do |
| --- | --- |
| "Nothing matches these filters." or "No transactions match" | Clear the search and the filters, or choose a longer period. |
| "Choose the first day." or "Choose the last day." | Fill in both dates. |
| "The last day is on or after the first." | Change one of the dates. |
| "A period is at most 400 days." | Choose dates that are closer together, or download two files. |
| "more than 2000 transactions for one statement; choose a shorter period or download the CSV" | Do as it says. The CSV has no such limit. |
| "a search is at most 100 characters" | Type fewer words. |
| "No money is matched to that sale: it was undone already." | Somebody undid it before you. Open the payment again. |

## What it does not do

- You cannot edit or delete a payment the bank or a payment company told Taskiem about. Money that a person added can be taken out.
- It does not send money back to a customer.
- Only an owner can search by the name of who paid.
- It is not a bank's own statement. It has only what Taskiem knows about.
- The PDF holds at most 2,000 payments.

## Questions people ask

**What does Reversed mean?** The money came in or went out, then went back. It is no longer in your totals. If it was counted on an invoice, that invoice is open again. How long a bank takes to send money back is for the bank to say.

**What does Pending mean?** The money is on its way. It is counted when it becomes **Successful**.

**Can my cashier download our statement?** Yes. A cashier can see and download everything here, but sees only the first letter of who paid.

**Can I use the PDF for a loan or a visa?** You can send it to anyone. Taskiem cannot say if they will accept it, because it is not from your bank.

**Why does a payment show the same money twice?** When a payment company pays your sales into your bank, the bank line shows too. Say it is **A payout of our sales**, and it is not counted again.

**Can I see all my payments since I started?** Yes. On the web choose **Everything**. On the phone it shows all time when you open it.

**Is there a way to put a payment in this list by hand?** Yes, for cash and expenses. See Cash and expenses.

## Related

- Money (`money/money`): the totals for a period, and what is left.
- Match money to invoices (`invoices/match-money-to-invoices`): the steps for **To match**.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): what each reason means.
- Cash and expenses (`money/expenses`): writing down cash and what you spent, and putting it right.
- Adding a bank statement (`money/add-a-bank-statement`): bringing in payments from your bank.
- Your accountant (`money/your-accountant`): emailing the files each week.
- Your wallet (`money/your-wallet`): payments in and out of the Taskiem wallet.
- Receipts (`money/receipts`): the numbered receipts customers get.

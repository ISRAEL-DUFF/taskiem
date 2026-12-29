---
id: money/spending
title: Spending by label and profit
area: money
also_called: [what I spent, expenses report, where my money goes, profit, loss, profit and loss, costs, running costs, spending card, not labelled, how much did I spend, am I making profit]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: []
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/Money.tsx, web/src/pages/MoneySpending.tsx, web/src/pages/ChatExpenseCard.tsx, web/src/lib/things.ts, mobile/lib/chat/spending.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/expense_card.dart, api/money_reports.go, api/chat_spending.go, api/chat_everyday_answers.go, engine/moneyreport/spending.go, engine/moneyreport/moneyreport.go, engine/spend/labels.go, engine/access/access.go]
verified: d0eac6019
---

# Spending by label and profit

## What it is

**Spending by label** shows what your business spent in a period, grouped by what it was for, such as Diesel or Rent. Under it, Taskiem works out a simple profit or loss: money you earned, less fees and costs. Loans and your own money are not counted as earned. What you pay with **Pay people**, such as wages, is counted as a cost.

It is a quick guide, not your final accounts. Some money is not in it: read What it does not do before you rely on the profit.

## When to use it

- You want to know what takes most of your money.
- You want to compare what you spent this month with last month.
- You want a quick idea of your profit.
- You want to see how much went on stock, and how much on running the business.

## Words you will see

- **Label**: the name your spending is grouped under, such as Diesel.
- **Not labelled**: spending with no label.
- **Running costs**: money spent to run the business, such as fuel, rent or repairs.
- **Bought to sell or make with**: things you bought and added to your stock.
- **Bought to keep**: things you bought and still have, such as a freezer or a machine.
- **Profit**: money you earned, less fees, running costs and what you bought to sell or make with.
- **Loss**: you spent more than came in.
- **Entry**: one expense, one purchase or one payment with Pay people. The phone counts them, such as **3 entries**.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then go down to **Spending by label**.
- **Phone:** tap the **Today** tab, tap the **Money in today** amount at the top, then go down to **Spending by label**.
- **Chat:** in your chat with Taskiem, type `what did I spend this month`.

## Who can use it

**To see it:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. A cashier sees the profit too.

**Who cannot see it:** a builder and an approver. In chat, Taskiem tells them "You cannot see money in" and the name of your business.

Nobody changes anything here. It is worked out from the expenses and purchases you recorded, and what you paid with **Pay people**.

**Money and invoices** must be on. An owner turns it on on the web, in **Settings**, **What your business uses**.

## How to

### See what you spent, by label

**On the web**

1. In the menu, under Money, choose **Money**.
2. Choose the period at the top, such as **This month**. It starts on today.
3. Go down to **Spending by label**.
4. Read **Running costs**, **Bought to sell or make with**, **Bought to keep** and **All spending**.
5. Under them, each label shows what you spent on it, the biggest first.

**On the phone**

1. Open **Money** and choose the period at the top.
2. Go down to **Spending by label**. It shows your three biggest labels for that period.
3. Tap **See all** for every label, one month at a time.

**In chat**

1. In your chat with Taskiem, type `what did I spend this month`.
2. For another time, use `today`, `yesterday`, `this week`, `last week` or `last month`.

**What happens next:** in chat you get the total and your five biggest labels. The rest are added together as **Other**. On the web and the phone, a card shows the same, and **See it on Money** opens the full list. WhatsApp and Telegram give the answer in words only, and may not be on yet for every business.

**To undo it:** there is nothing to undo. You are only looking.

### See your profit

**On the web**

1. Open **Money** and choose the period.
2. Go down to the end of **Spending by label**. It shows your profit or loss, and how it was worked out.

**On the phone**

1. Open **Money** and go down to **Spending by label**.
2. Tap **See all**.
3. The amount at the top is your **Profit** for the month, or your **Loss**.

**In chat**

Type `how much profit did we make this month`. `today`, `yesterday`, `this week`, `last week` and `last month` work too. Taskiem says, for example, "This month you made a profit of ₦1,210,000: ₦1,800,000 came in, less ₦575,000 of stock and running costs and ₦15,000 in fees." It is the same figure as on the page. It cannot work out tax.

**What happens next:** nothing changes.

An example: ₦1,800,000 came in. Fees were ₦15,000. You spent ₦275,000 on running costs, ₦300,000 on cloth to sew and sell, and ₦450,000 on a sewing machine. Your profit is ₦1,210,000. The machine is left out, because you still have it. If ₦500,000 of a loan also came in, it is not in the profit, and the page says how much was left out.

**To undo it:** there is nothing to undo.

### Look at another month

**On the web**

1. Open **Money**.
2. Open the **Other…** list and choose **Last month**, or **Choose dates** for any other month.
3. Go down to **Spending by label**.

**On the phone**

1. Open **Money**, go down to **Spending by label** and tap **See all**.
2. At the top, tap the month. You can choose this month or one of the five before it.

**In chat**

Type `what did I spend last month`. Older months are not in chat.

**What happens next:** the labels and the profit change to that month.

**To undo it:** choose this month again.

### Ask what you spent on one thing

**On the web**

Open **Transactions**, choose **Money out**, and type the word in the search box, such as `diesel`. The total is at the top.

**On the phone**

Open **Transactions**, tap **Money out**, and type the word in the search box.

**In chat**

Type `what did we spend on diesel this month`, or `spent on diesel this week`. You can change the thing and the time.

**What happens next:** Taskiem adds up every payment out that has that word in it. This can differ from the label's amount, because it also finds payments with the word and another label, or no label.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings here. The labels are explained in Labels.

## Messages it sends

None. The answer in chat goes only to the person who asked.

## If something goes wrong

### I can't see Spending by label

- You have no **Money** in the menu: your role may be builder or approver, or **Money and invoices** is off.
- On the phone, it is missing from Money: it could not be loaded. Check your internet and open Money again.

### Most of my spending is under Not labelled

An expense you type in your chat with Taskiem gets a label. So does a purchase, when you choose one. An expense written on the **Cash and expenses** page gets one when you fill in **Label**. To give a label to an expense that has none, open it in **Transactions** and press **Give it a label**.

What you paid with **Pay people** is grouped by what you said it was for, such as **Wages** or **Delivery**. If you have a label with the same name, it goes under that label.

### An expense is missing

- Look at the period. The page opens on today.
- It was not saved. A card in chat that says **Not saved** is not counted.
- It is not an expense in Taskiem. See What it does not do.

### My profit looks too high

- Money the owner put in, or a loan, waits in **To match**. It counts as earned until somebody says what it was. See Money not for an invoice (`money/money-not-for-an-invoice`).
- You paid wages in cash, or from a bank account, and did not write them down as an expense.
- Payments out that came from a bank statement are not taken off.

### My profit looks too low

- You bought a lot of stock this month. It is taken off when you pay for it, not when you sell it.
- You sold on credit, or by transfer or POS that Taskiem has not seen in your account yet.

### It was refused

| What it says | What to do |
| --- | --- |
| "You cannot see money in" and your business's name | Your role cannot see money. Ask an owner. |
| "A period is at most 400 days." | Choose dates that are closer together. |
| "Nothing spent in" and the dates, or "Nothing spent this month" | No expense or paid purchase was recorded then. |
| "Couldn't load the month's spending" | On the phone, check your internet and try again. |

## What it does not do

- It leaves out loans, the owner's own money, transfers from your own accounts and money you must send back, once somebody has said that is what they are.
- It leaves out payments out from a bank statement, cash you took out, withdrawals to your own bank, and money that a workflow of your own making sent.
- It does not count what you gave back to a customer as spending. It takes it off the money in, when you gave it back through a payment company or with **Pay people** as a refund.
- It does not work out tax.
- It does not work out the profit on one product or one sale.
- It does not count what customers still owe you, or what you still owe.
- You cannot press a label to see its payments.
- You cannot download it.

## Questions people ask

**Why is my freezer not in the costs?** You still have it, so it is **Bought to keep**. It is in **All spending** but not in the profit.

**I sold an old machine. Does it change my profit?** Yes. If you recorded the sale with a price in **Things we have**, the money you got counts as money in and what the machine cost you counts as a cost.

**Is this the profit to show my bank or the tax office?** No. It leaves out things such as payments on your bank statement, what customers owe you, and tax. Ask your accountant for that.

**Are wages in it?** Yes, when you pay them with **Pay people** or write them down as an expense. Do not do both for the same wages, or they count twice.

**Is Net the same as profit?** No. **Net** on the Money page is all money in less all money out. Profit leaves out what you bought to keep.

**Can my cashier see my profit?** Yes. Anyone who can open Money sees it.

## Related

- Labels (`money/labels`): renaming a label, and joining two that mean the same.
- Money (`money/money`): everything that came in and went out.
- Cash and expenses (`money/expenses`): writing down what you spent. Only an expense typed in chat gets a label.
- Things we have (`money/things-we-have`): what you bought to keep.
- Transactions (`money/transactions`): each payment out, and downloads.
- How to treat something you buy (`stock/treat-what-you-buy`): choosing stock, keep or just record.

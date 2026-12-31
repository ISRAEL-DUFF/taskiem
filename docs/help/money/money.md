---
id: money/money
title: Money
area: money
also_called: [money page, money overview, money in and out, what is left, net, how much came in, cash flow, daily money summary, morning summary, weekly money card, monthly money email, by terminal, POS totals, where my money came from, income]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/Money.tsx, web/src/pages/MoneyParts.tsx, web/src/pages/MoneyIn.tsx, web/src/pages/MoneyPayouts.tsx, web/src/pages/MoneyTerminals.tsx, web/src/pages/ReceiveMoney.tsx, web/src/pages/ChatMoneyWeekCard.tsx, web/src/pages/ChatTools.tsx, web/src/lib/money.ts, web/src/lib/moneyIn.ts, web/src/lib/moneyChart.ts, web/src/lib/moneyweek.ts, web/src/lib/tools.ts, web/src/lib/notifications.ts, web/src/App.tsx, mobile/lib/chat/money_page.dart, mobile/lib/chat/money_in.dart, mobile/lib/chat/settlements.dart, mobile/lib/chat/money_week_card.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/tool_sheet.dart, api/money_reports.go, api/money_settlements.go, api/money_digest.go, api/receipts.go, api/chat_money_week.go, api/chat_everyday_answers.go, api/chat_office_find.go, engine/moneyreport/moneyreport.go, engine/moneydigest/moneydigest.go, engine/moneydigest/schools.go, engine/moneydigest/weekly.go, engine/matching/reversals.go, engine/notices/notices.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Money

## What it is

**Money** shows your business's money for a day, a week, a month or any dates you choose: what came in, what went out, and what is left. It also shows what kind of money came in, which account it came through, and what needs your attention.

Money counts what Taskiem knows about: payments that came through a connected account or your Taskiem wallet, bank statements you added, cash and expenses you wrote down, and cash sales at your counter. It is not your bank balance.

This page is about a business's money. A person's own wallet, on the You side, is explained in the You pages.

## When to use it

- You want to know how much came in today, or last month.
- You want to know if more went out than came in.
- You want to see how much was cash, how much was transfer and how much was POS.
- You want to compare the sales on two POS terminals.
- You got the money message in the morning, or the money card on Monday, and want to know what it means.

## Words you will see

- **Money in**: money that has really come in, in the days you chose.
- **Money out**: money that has really gone out.
- **Net**: money in less money out. It is not profit. On the phone it is the big amount at the top, with no name. Profit is explained in Spending by label.
- **pending**: money still on its way. It is not in the totals yet. The phone says **more coming in** and **more going out**.
- **Income**: money in, without the owner's own money, loans, transfers from your own accounts and money to send back.
- **Not explained yet**: money that came in, and nobody has said what it was for.
- **Moved, not money in**: money that moved but is not new money.
- **Payouts of your sales**: a payment company sent your sales money to your bank. It was counted already, when the customers paid.
- **Cash given out at your POS**: cash you gave to customers who withdrew at your terminal. The phone says **Cash given out at POS**.
- **To match**: money that came in and is not yet put on an invoice or an order, or explained.
- **Leaks**: money your business may be losing.
- **By channel**: the web's table of each account. A channel is an account money moves through, such as cash, a bank or a payment company.
- **Movements**: how many times money moved, in or out. A payment that failed is not counted.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**. It opens on **Overview**. The other pages of Money are at the top, in four groups. **Your money** has **Wallet**, **Transactions** and **Paid to your bank**. **Owed and lost** has **Leaks**, **Fees** and **Debtors**. **Add by hand** has **Upload statement**, **Cash and expenses** and **Things we have**. **Set up** has **Labels** and **Settings**. You see only the ones your role may open.
- **Phone:** tap the **Today** tab, then tap the **Money in today** amount at the top. When your business has a Taskiem wallet or a connected payments account, you can also tap the **Wallet** tab, then **Money**.
- **Chat:** in your chat with Taskiem, type `open money` for the link to the page. To get an answer in the chat itself, type a question such as `money in this week`.

## Who can use it

**To see it:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. A cashier sees all the figures, for the whole business.

**To name a POS terminal:** an owner, an admin, a shift manager and an operator. Others see the terminals with no **Name** button.

**Who cannot see it:** a builder sees only **Things we have**. On the phone, the **Wallet** tab then says "The money itself is for those who manage it." An approver has no **Money** in the menu.

**Money and invoices** must be on. An owner turns it on on the web, in **Settings**, **What your business uses**.

Payment companies, POS connections, the Taskiem wallet, email, WhatsApp and Telegram may not be on yet for every business. Without them, Money still counts your cash, your expenses and the bank statements you add.

## How to

### See what came in, what went out and what is left

**On the web**

1. In the menu, under Money, choose **Money**. It shows today.
2. Read **Money in**, **Money out** and **Net** at the top. Money still on its way is written under them as "more pending".
3. Look at the bars for each hour or each day. Press a bar to see its amounts.
4. Press **See the figures** under the bars for the same amounts in a table.

**On the phone**

1. Tap the **Today** tab, then tap the **Money in today** amount at the top.
2. Read the big amount. It is money in less money out. Under it is how that compares with an earlier time, such as "About the same as last Thursday".
3. Read **Money in** and **Money out**.
4. Tap a bar to see that hour or day.
5. Tap **See the figures** for a list of the hours or days when money moved, with a total.

**In chat**

1. In your chat with Taskiem, type one of these:
   - `money in today`, for what came in and how much was cash, transfer and POS. Put `yesterday`, `this week`, `last week`, `this month` or `last month` in place of `today`.
   - `who paid today`, for the first 8 payments and how many more there are.
   - `cash in the till`, for today's cash in and cash out. It does not know how much was in the till when you opened.
   - `my balance`, for what your Taskiem wallet holds, if you have one.
   - `how much profit did we make this month`, for your profit and what it is made of. `today`, `yesterday`, `this week`, `last week` and `last month` work too.

**What happens next:** nothing changes and nobody is told. You are only looking.

**To undo it:** there is nothing to undo.

### Look at another day, week or month

**On the web**

1. Open **Money**.
2. Press **Today**, **This week** or **This month**.
3. For another time, open the **Other…** list and choose **Yesterday**, **Last month** or **Choose dates**.
4. If you chose **Choose dates**, fill in **From** and **To**. A period is at most 400 days.

**On the phone**

1. Open **Money**.
2. Tap **Today**, **Yesterday**, **This week**, **This month** or **Last month** at the top.
3. For your own dates, slide the row and tap **Pick dates**. Type **From** and **To** as year, month and day, such as `2026-11-01`. A period is at most 400 days.

**In chat**

Type the period in your question, such as `money in last month`. You cannot use your own dates in chat.

**What happens next:** every figure on the page changes to that period, except the open leaks, the money to match and the last payout. Those are always as they are now. A week starts on Monday. Days start and end at midnight, Lagos time.

**To undo it:** choose **Today** again.

### See what kind of money came in, and from where

**On the web**

1. Open **Money** and choose the period.
2. Under **Money in by kind**, read each line: **Invoices and orders**, **Sales**, **Owner's money**, **Loans**, **From our own accounts**, **Other**, **To send back**, **Customers' credit** and **Not explained yet**. Except for **Not explained yet**, a kind with no money is not shown.
3. Press a line to see its payments. **Not explained yet** opens **To match**. **Customers' credit** does not open.
4. Under **Where it came from**, see how much came through each account.
5. For money out, fees and pending money of each account, look at the table **By channel**.

**On the phone**

1. Open **Money** and choose the period.
2. Under **Where it came from**, see each account with its share, what went out, its fees and how many movements it had.
3. Under **Money in by kind**, tap a line to see its payments. **Not explained yet** opens **To match**. **Customers' credit** does not open.

**In chat**

Type `money in by cash`, `money in by transfer` or `money in by pos`, with a period if you like, such as `money in this week by pos`. The kinds are only on the web and the phone.

**What happens next:** nothing changes. If **Not explained yet** has money in it, open it and say what the money was.

**To undo it:** there is nothing to undo.

### Check what needs a look

**On the web**

1. Open **Money** and find **To look at**. It is at the right, or further down on a smaller screen.
2. Press the line you want:
   - **Counted twice?**: payouts of your sales that may have been counted as new money. Press **Answer**.
   - A line such as **2 payments not matched**: press **Match**.
   - **To send back**: money sent to you by mistake.
   - **See the leaks**: how many leaks are open, and what you got back so far.
   - **Fees taken** and **Invoices paid**: these are for the period you chose.

**On the phone**

1. Open **Money**. **Needs a look** is under the green part.
2. Tap **Leaks**, **To match** or **Counted twice?**. The last one shows only when there is something to answer.
3. **Fees taken** and **Invoices paid** are further down, under **In this period**. **Leaks found** is there too when some were found in the period.

**In chat**

There is no list of all of these. Payments that need matching and new leaks come as cards in your chat with Taskiem.

**What happens next:** each line opens its own page, where you act. The line goes when nothing is waiting.

**To undo it:** opening a line changes nothing.

### Name a POS terminal

This is for a business whose POS terminals are connected to Taskiem. A terminal shows under **By terminal** only when it had a sale or a withdrawal in the period.

**On the web**

1. Open **Money**, choose a period when the terminal was used, and go down to **By terminal**.
2. Press **Name** beside the terminal. If it has a name already, press **Rename**.
3. Type what you call it, such as "Counter 1". It can be up to 60 characters.
4. Press **Save**.

**On the phone**

1. Open **Money**, choose a period when the terminal was used, and go down to **By terminal**.
2. Tap the terminal.
3. Type its **Name**, up to 60 characters, and tap **Save**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** everybody in your business sees the name in place of the terminal's number. Nobody is told. No money changes.

**To undo it:** open it again, clear the name and press **Save**. The number shows again.

### Get last week's statement from the Monday card

**On the web**

1. Open **Chat**, then **Taskiem**, and find the card that starts with **Money** and last week's dates.
2. Press **Get the statement (PDF)**. The file downloads.

**On the phone**

1. Open your chat with Taskiem and find the card that starts with **Money** and last week's dates.
2. Tap **Statement (PDF)**, then share the file or keep it on your phone.

**In chat**

The card is in the Taskiem app and on the web only. It is not sent to WhatsApp or Telegram.

**What happens next:** you have a PDF of every payment in and out from Monday to Sunday. Nobody is told. To email it to your accountant instead, press **Send to my accountant**. The phone says **Send to accountant**.

**To undo it:** there is nothing to undo. You can get the file again at any time while the card is in your chat.

## Every setting

### Period

- **What it does:** says which days the page shows.
- **Choices:** **Today**, **Yesterday**, **This week**, **This month**, **Last month**, or your own dates, up to 400 days.
- **Starts as:** **Today**, each time you open Money.
- **When you change it:** only what you see changes. For one day you get bars for each hour. For 2 to 92 days you get bars for each day. For more than 92 days there are no bars.
- **Who can change it:** everyone who can see Money, for themselves.
- **Where:** at the top of Money, on the web and the phone.

### A terminal's name

- **What it does:** shows your own name for a POS terminal in place of its number.
- **Choices:** any words, up to 60 characters.
- **Starts as:** no name. The terminal's number shows.
- **When you change it:** the new name shows for every period, old ones too.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** Money, **By terminal**, on the web and the phone.

## Messages it sends

All of these go to people in your business, never to customers.

**Yesterday's money, each morning.** From 8:00 on WhatsApp or Telegram, whichever you linked. If you linked both, it goes to WhatsApp. A business with **E-commerce** on gets it from 7:00, with the order desk's morning summary at the top.

- It says how much came in and through which accounts, how much went out, how many invoices were paid and how many leaks were found.
- When there is something to say, it adds: what your Taskiem wallet holds, payments not explained yet, sales you recorded, stock lost or running low, bills due, today's deliveries and bookings, and what each rider collected and owes.
- In a school, it adds the fees collected, the fees outstanding and how many students are cleared this term.
- If no money moved, no invoice was paid and no leak was found, there is no message that day. It still comes if a bill from a linked supplier is due within 3 days or late, or if there is order desk news.

**Last week's money, on Monday.** From 8:00, a card in your chat with Taskiem, on the web and the phone. It has the week's money in and out, invoices paid, fees and leaks found. **Not explained** on it is what was waiting when the card was made, not only last week's. A week with no money in or out sends no card.

**Last month's money, on the 1st.** From 9:00, an email with the month's totals, each account, the fees, the invoices paid, the leaks and a link to Money. In a school it has the school fees too. A month when no money moved, no invoice was paid and no leak was found sends no email.

**Who gets them, and how to turn them off.** Owners get all of them. Anyone else who can see money gets none until they turn them on. Each person chooses for themselves on the web: Settings, **Notifications**, **Money summaries**. **Daily money summary** is for the morning message and the Monday card together. **Monthly money email** is for the email. This cannot be changed on the phone.

**Money went back to the payer.** When a payment is returned or refunded after it was counted on an invoice, a notice such as "Money went back to the payer (₦60,000): INV-0002 is open again" goes to the bell of owners, admins, shift managers and operators. Owners also get it on the chat they linked. If the customer had a receipt for that payment, they are told it is cancelled because the money went back. They are not asked to pay again: do that yourself if they still owe you.

**Money went back, and Taskiem could not find the payment.** Taskiem keeps looking for 7 days, then tells the owners, on the bell and the chat they linked: "A refund of ₦5,000 could not be matched to a payment". Nothing was changed. If that payment was counted on an invoice, undo it on the invoice.

## If something goes wrong

### I can't see Money

- It is not in your menu: your role may be builder or approver, so ask an owner to change it. If you are the owner, **Money and invoices** is off: turn it on on the web, in **Settings**, **What your business uses**.
- "Money and invoices is not turned on for your business.": an owner turns it on on the web, in **Settings**, **What your business uses**.
- "You cannot see money in" and your business's name, in chat: your role cannot see money.
- On the phone, there is no **Money** button on the **Wallet** tab: your business has no wallet and no connected payments account yet. Open it from the **Today** tab: tap the **Money in today** amount.

### The total is not what I expected

- **A transfer or POS sale is missing.** A sale you recorded as transfer or POS counts when the money is seen in your account. In chat, `money in today` tells you how much was "sold and not yet seen in your account".
- **A bank transfer is missing.** Taskiem sees it only through a connected account, your Taskiem wallet or a bank statement you add.
- **The payment company's payout is not in Money in.** That is right. It is your sales money, counted when the customers paid. Look under **Moved, not money in**.
- **An old day's total went down.** A payment of that day was returned or refunded.
- **Money in another currency is missing.** Only naira is added up. The web says how many payments are left out.

### I did not get the morning message

- No money moved yesterday, no invoice was paid and no leak was found.
- You have not linked WhatsApp or Telegram to your Taskiem.
- You are not an owner, and have not turned on **Daily money summary** in Settings, **Notifications**.
- WhatsApp or Telegram may not be on yet for your business.

### It was refused

| What it says | What to do |
| --- | --- |
| "Choose the first day." or "Choose the last day." | Fill in both dates. |
| "The first day does not look right." or "The last day does not look right." | On the phone, type the date as year, month and day, such as 2026-11-01. |
| "The last day is on or after the first." | Change one of the dates, so that **To** is not before **From**. |
| "A period is at most 400 days." | Choose dates that are closer together. |
| "A terminal's name is at most 60 characters." | Make the name shorter. |
| "Taskiem has heard of no such terminal." | The page is old. Open Money again. |

## What it does not do

- It does not show your bank balance.
- It does not know about cash or transfers that nobody recorded.
- It does not add up money that is not naira.
- It has no graph for more than 92 days.
- The web does not say if this period is better than the last one. The phone does.
- In chat, a cashier and a shift manager have no **Money** in the chat's tools. They can still type questions, or open the page.

### Parts only some businesses see

- **By terminal**: a business with connected POS terminals.
- **Riders**: a business with riders who delivered in the period. It shows how many each delivered, cash collected, cash handed in, their fees, their rating and what each still **owes**.
- **Paid to your bank** on the phone, and the lines "Paid to" and "Into your account" on the web: a business whose payment company sends payouts to its bank.
- **Your account number**, on the web, at the right or near the top on a smaller screen: a business with a Taskiem wallet.
- In a school: **Collected for others** is money parents paid that belongs to somebody else, such as an exam body. It is inside **Money in**. Your own part is written beside it.

## Questions people ask

**Is Net my profit?** No. It is only money in less money out. Goods you bought to keep, loans and your own money can be in it. For profit, see **Spending by label**, lower on the same page, or type `how much profit did we make this month` in your chat with Taskiem.

**Can my cashier see how much we make?** Yes. A cashier can open Money and see everything on it.

**I gave a customer ₦20,000 cash at my POS. Why is it not in Money in?** It is a withdrawal, not a sale. It is under **Moved, not money in**. If you charged for it, record the charge as cash in. Taskiem cannot see it from the terminal.

**What is the Money tool in the chat?** On the web and the phone, type `/money` in your chat with Taskiem and press **Money**. It shows the last payments, with **In**, **Out** and **To match**, and a button to add cash or an expense. **Open money** at the bottom opens the full page.

**Can I get the money message at another time?** No. You can only turn it on or off.

**Can I have the Monday card on WhatsApp?** No. It comes only in your chat with Taskiem, on the web and the phone.

**How do I download these figures?** On the web, go to **Exports** at the bottom of Money. On the phone, tap the three dots at the top, then **Download as a spreadsheet**.

**Does Money show today only?** It opens on today. Choose another period at the top.

## Related

- Transactions (`money/transactions`): every payment in and out, and the downloads.
- Spending by label and profit (`money/spending`): what you spent on, and what is left as profit.
- Cash and expenses (`money/expenses`): writing down cash and what you spent.
- Adding a bank statement (`money/add-a-bank-statement`): bringing in what your bank account did.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): saying what unexplained money was.
- Match money to invoices (`invoices/match-money-to-invoices`): money waiting in To match.
- Leaks (`money/leaks`): money you may be losing, and how to close a leak.
- Paid to your bank (`money/paid-to-your-bank`): payouts from payment companies.
- Fees (`money/fees`): what payment companies charge you.
- Your accountant (`money/your-accountant`): emailing the week's files.

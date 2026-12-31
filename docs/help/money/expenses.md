---
id: money/expenses
title: Cash and expenses
area: money
also_called: [record an expense, record money spent, money log, petty cash, till money, cash in, cash out, diesel money, fuel money, write down spending, daily expenses, I spent money, Expense check it, float]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/money.go, api/money_entries.go, api/money_labels.go, api/chat_expense.go, api/whatsapp_money.go, api/chat_everyday.go, api/chat_everyday_answers.go, api/voice_said.go, api/chat_actions.go, engine/moneylog/statement.go, engine/moneylog/pairing.go, engine/moneylog/undo.go, engine/moneyreport/moneyreport.go, engine/moneyreport/spending.go, engine/spend/labels.go, engine/access/access.go, engine/lang/messages/en.json, engine/lang/intents/en.json, web/src/pages/Money.tsx, web/src/pages/ChatMoney.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatExpenseCard.tsx, web/src/pages/Transactions.tsx, web/src/lib/money.ts, web/src/lib/chatmoney.ts, web/src/lib/chatexpense.ts, mobile/lib/chat/money_page.dart, mobile/lib/chat/money_sheets.dart, mobile/lib/chat/expense_card.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/wallet_page.dart]
verified: 498722b4b
---

# Cash and expenses

## What it is

Taskiem hears by itself about money that comes through a payment company or your Taskiem wallet. It cannot hear about cash. **Cash and expenses** is where you write that money down: what the business spent, cash it took, and cash taken out of the till or the safe.

It only writes things down. It does not send or move any money.

## When to use it

- You bought diesel, paid rent or paid the electrician.
- Somebody put cash in the till, such as the owner's own money or a loan.
- You took cash out of the till or the safe, such as change for the riders.
- You took cash for something you did not record as a sale.

Do not use it for:

- **Goods you sold through Taskiem.** Counter sales and orders paid in cash are counted already. If you also write "the day's cash sales" here, the money is counted twice.
- **A customer paying an invoice or a debt.** Record it as their payment instead, so that what they owe goes down.
- **An order you owe a supplier for.** Pay it on the order or the bill, so that it is not counted twice.

## Words you will see

- **Expense**: money the business spent.
- **Cash in**: cash the business took.
- **Cash out**: cash taken out of the till or the safe. It is not a cost, and it does not lower your profit.
- **Money log**: Taskiem's list of all your money in and out. You read it on the **Transactions** page.
- **Vendor**, or **Paid to**: who you paid.
- **Label**: a name your spending is grouped by, such as Diesel or Rent.
- **Account**: where the money moved, such as `cash` or `gtbank/current`.
- **Not saved** and **Saved**: whether the expense on a card in chat has been written down yet.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Cash and expenses** at the top.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Cash and expenses**.
- **Chat:** in your chat with Taskiem, type what you spent, such as `spent 12,000 on diesel`. Or press **Open tools**, then **Money**, then **Add cash or expense**.

## Who can use it

An owner, an admin, a shift manager and an operator can write money down. So can anyone with a role of your own making that includes managing invoices.

A cashier, an auditor and a viewer can open the page but see no form, only "You can see money, but not add to it. Someone who manages invoices can enter cash and expenses." If they type an expense in chat, Taskiem says "You cannot record money in" and the name of the business. They can read what others wrote on **Transactions**.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Record money you spent

Check the amount before you save. If you make a mistake, you can take the entry out and write it again.

**On the web**

1. In the menu, under Money, choose **Money**, then **Cash and expenses**.
2. Under **What it is**, choose **Expense**.
3. Type the **Amount (₦)**, such as `12000`. Change the **Date** if it was not today.
4. In **Description**, say what it was for, such as "Diesel for the generator".
5. If you like, type a **Label**, or press one of yours under the box, and fill in **Vendor (optional)** and **Account (optional)**. Leave **Account** empty if you paid cash.
6. Press **Add to the money log**. If your screen is wide enough, your newest money stands beside the form, under **Latest movements**. **See all** there opens **Transactions**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Cash and expenses** under **Go to**.
2. Stay on **Expense** at the top.
3. Fill in **How much?** and **What it was for**. Tap **Date** if it was not today.
4. If you like, tap **Label (optional)** and choose one, and fill in **Vendor (optional)** and **Account (optional)**.
5. Tap **Add to the money log**.

**In chat**

1. In your chat with Taskiem, on the web or the phone, type how much and what for: `spent 12,000 on diesel at Total`. Other ways work too, such as `bought fuel 5k`, `I paid the electrician 15k` or `transport 2,000`. For an earlier day, add it: `spent 7,000 on petrol yesterday`.
2. A card shows the amount, **For**, **At** (who you paid, if you said), **Paid from** and **When**. It says **Not saved**.
3. If something is wrong, press **Change**, put it right, and press **Done**.
4. Press **Save**, or type `yes` straight after.

If you do not want it, type `no` or leave the card. Nothing is written down until you save it.

In WhatsApp or Telegram, if yours is linked to Taskiem, there is no card. Taskiem asks "Record ₦12,000 spent on diesel at Total (Diesel)?" Reply `yes`, or `no` to leave it.

**What happens next:** the page says "Expense of ₦12,000 added to the money log." In chat the card says **Saved** and Taskiem says "Recorded. ₦12,000 out, Diesel." The money counts in **Money out**, in your spending and against your profit, on the day you gave. The person you paid is not told.

**To undo it:** take it out. See "Correct or take out something you wrote" on this page. An expense you recorded by speaking to Taskiem also has an **Undo**, on that voice note. Speaking to Taskiem may not be on yet for every business.

### Record money spent from the chat's Money list

This is a short form inside your chat with Taskiem. It has no box for the label or the account, so the expense is kept as cash with no label. You can give it a label after.

**On the web**

1. Open your chat with Taskiem and press **Open tools**, beside the message box.
2. Choose **Money**, then press **Add cash or expense**.
3. Under **What it is**, choose **Expense**, **Cash in** or **Cash out**.
4. Fill in **Amount (₦)** and **What it was for**. For an expense you can add **Paid to (if you like)**. Change the **Date** if it was not today.
5. Press **Add it**. To stop, press **Cancel**.

**On the phone**

1. Open your chat with Taskiem and tap **Open tools**, then **Money**.
2. Tap **Add cash or expense**.
3. Choose **Expense**, **Cash in** or **Cash out**, and fill in the boxes.
4. Tap **Add it**.

**In chat**

The steps on the web and the phone are in your chat with Taskiem.

**What happens next:** the form closes. A line in the chat says, for example, "Added an expense of ₦4,500 to the money log".

**To undo it:** take it out. See "Correct or take out something you wrote" on this page.

### Record cash that came in

First ask what the cash is. A sale you recorded in Taskiem is counted already. A customer paying what they owe is recorded as their payment.

**On the web**

1. In the menu, under Money, choose **Money**, then **Cash and expenses**.
2. Under **What it is**, choose **Cash in**.
3. Type the **Amount (₦)**. Change the **Date** if you need to.
4. Under **What was the cash?**, choose what it was: **Owner's money**, **A loan**, **From our own account**, **A sale with no invoice**, or your own words. If a customer paid an invoice or an order, choose **It paid an invoice or order**.
5. Type the **Description**, such as "Mama Bisi, for change in the till".
6. Press **Add to the money log**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Cash and expenses** under **Go to**.
2. Tap **Cash in** at the top.
3. Fill in **How much?** and **What it was for**, and check **Date**.
4. Under **What was the cash?**, choose what it was, as on the web.
5. Tap **Add to the money log**.

**In chat**

1. Type `cash in 20,000 till`. If you can, say what the money was, so that Taskiem does not ask later: `cash in 50,000 my money`, `cash in 50,000 loan from Ade`, `cash in 20,000 sale` or `cash in 8,000 for old fridge`. If the fridge is on **Things we have**, do not type it here: mark it sold there, or the money is counted twice.
2. Taskiem asks, for example, "Record ₦50,000 cash in: loan from Ade, as a loan?" Press **Yes**, or **No** to leave it.

**What happens next:** the money counts in **Money in** at once, as the kind you said it was. In chat Taskiem says, for example, "Recorded. ₦50,000 in, marked as a loan."

Cash that paid an invoice or an order waits in **To match**, where you match it. So does cash you recorded in chat, or from the chat's Money list, without saying what it was: until you say, it counts as **Sales**. To say what it was later, open **To match**, press **Not for an invoice…** (on the phone, **Not for an invoice**), choose what it was, and save it. The page Money not for an invoice (`money/money-not-for-an-invoice`) explains the choices.

**To undo it:** take it out. See "Correct or take out something you wrote" on this page. To undo only what you said it was, open it in **Transactions** and press **Undo** under **What it was**.

### Record cash taken out

Use this for cash that left the till or the safe but was not a cost, such as change for the riders or money the owner took. If the cash paid for something, record an **Expense** instead, or it will not count as spending.

**On the web**

1. In the menu, under Money, choose **Money**, then **Cash and expenses**.
2. Under **What it is**, choose **Cash out**.
3. Type the **Amount (₦)** and the **Description**.
4. Press **Add to the money log**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Cash and expenses** under **Go to**.
2. Tap **Cash out** at the top.
3. Fill in **How much?** and **What it was for**.
4. Tap **Add to the money log**.

**In chat**

1. Type `cash out 3,000 float`.
2. Taskiem asks "Record ₦3,000 cash out: float?" Press **Yes**, or **No** to leave it.

**What happens next:** it counts in **Money out**. It is not in your spending and does not lower your profit.

**To undo it:** take it out, as in the next steps.

### Correct or take out something you wrote

Use this for a wrong amount, a wrong day, or something you wrote twice. You take the wrong one out and write the right one.

**On the web**

1. In the menu, under Money, choose **Transactions**, and open the entry. Just after you add one, you can also press **See it, or take it out**.
2. Under **Details**, press **Added by mistake? Take it out**.
3. Read the question and press **Take it out**.
4. To put it right, press **Write it again, put right**. The form opens with what you wrote. Change what is wrong and press **Add to the money log**.

**On the phone**

1. Tap the **Today** tab, open **Transactions**, and tap the entry.
2. Tap **Added by mistake? Take it out**, then **Take it out**.
3. To put it right, tap **Write it again, put right**, change what is wrong, and tap **Add to the money log**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the entry counts in no figure any more. It stays in **Transactions** as **Reversed**, so everyone can see what happened. What you said the money was is undone too.

It cannot be taken out when it counts for an invoice, an order or a sale: undo that first. Cash that Taskiem wrote for a sale, an order or a delivery is corrected there, so the button does not show. For a payment on a supplier's order, the button takes out the whole payment, and the order owes it again.

**To undo it:** you cannot bring it back. Write it again.

### Change an expense before you save it

You can do this only on the card in your chat with Taskiem, while it says **Not saved**.

**On the web**

1. On the card, press **Change**.
2. Under **Label**, choose one. **(new)** beside a label means Taskiem will make it when you save.
3. Under **Paid from**, choose **Cash** or an account.
4. Under **When**, choose the day.
5. Press **Done**, then **Save** on the card.

**On the phone**

1. On the card, tap **Change**.
2. Choose the **Label**, **Paid from** and **When**.
3. Tap **Done**, then **Save** on the card.

**In chat**

The card is in your chat with Taskiem, on the web and the phone. In WhatsApp or Telegram there is no card: reply `no` and type the expense again.

**What happens next:** the card shows what you changed. It is written down only when you press **Save**. The amount and who you paid cannot be changed on the card. If they are wrong, leave the card and type the expense again.

**To undo it:** press **Change** again before you save.

### Give an expense a label, or change its label

You can do this for an expense you wrote down yourself, at any time after.

**On the web**

1. In the menu, under Money, choose **Transactions**, and open the expense.
2. Under **Details**, press **Give it a label**. If it has one, press **Change its label**.
3. Under **What was it for?**, type a label, or press one of yours.
4. Press **Save**.

**On the phone**

1. Tap the **Today** tab, open **Transactions**, and tap the expense.
2. Tap **Give it a label**, or **Change its label**.
3. Choose a label, or type a new one.

**In chat**

You cannot do this in chat after the expense is saved. Before you save, press **Change** on the card.

**What happens next:** the page says "Now under Fuel." Your spending moves it to that label, for the day it was spent. What you wrote before stays in its history. Goods bought on an order take their labels from the order, so the button does not show on them.

**To undo it:** change the label again. You cannot take the label off and leave none.

### See one entry you wrote down

**On the web**

1. In the menu, under Money, choose **Transactions**.
2. Find the entry and press it. It shows the amount, **When**, **What**, who you paid, **Where**, and **Label** if it has one.

In your chat with Taskiem you can also press **Open tools**, then **Money**, and press the entry. There the kind is called **Kind of spending**.

**On the phone**

1. Open your chat with Taskiem, tap **Open tools**, then **Money**.
2. Tap the entry. It shows **Where**, **Paid to** and **Kind of spending**.

You can also find it on the **Today** tab, under **Transactions**.

**In chat**

There is nothing to type for one entry. For your spending, type `what did I spend this month?`

**What happens next:** looking changes nothing.

**To undo it:** there is nothing to undo.

## Every setting

These are the boxes on the form and the choices on the chat's card. They apply only to the entry you are adding.

### Date

- **What it does:** the day the money moved.
- **Choices:** today or an earlier day. The phone's calendar on **Cash and expenses** goes back to January two years ago.
- **Starts as:** today.
- **When you change it:** the money counts on that day in every report.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** web and phone. On the chat's card it is **When**. In words, add the day, such as "yesterday" or "on Monday".

### Vendor

- **What it does:** says who you paid.
- **Choices:** any words, up to 120 characters. Only for an expense.
- **Starts as:** empty.
- **When you change it:** the entry shows it. The vendor is not told.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** web and phone. The chat's Money form calls it **Paid to (if you like)**. In words, say "at": `spent 12,000 on diesel at Total`.

### What was the cash?

- **What it does:** says what cash in was, so that it counts as the right kind of money.
- **Choices:** **It paid an invoice or order**, **Owner's money**, **A loan**, **From our own account**, **A sale with no invoice**, or your own words. Only for **Cash in**.
- **Starts as:** nothing chosen. You must choose one.
- **When you change it:** cash that paid an invoice or an order waits in **To match**. The others count at once as what you chose.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Cash and expenses**, on the web and the phone. The chat's Money form does not ask.

### Label

- **What it does:** groups this expense with others of its kind in **Spending by label**.
- **Choices:** one of your labels, or a new one of up to 60 characters. The chat's card offers the label made from your words and up to seven of your own.
- **Starts as:** none on **Cash and expenses**. On the chat's card, what you said it was for: "diesel" becomes **Diesel**.
- **When you change it:** the expense is counted under that label. A new one is made when you save. Without a label it is **Not labelled**.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Cash and expenses**, and the expense's own page in **Transactions**, on the web and the phone. In chat, the expense's card, under **Change**. It is not on the chat's Money form.

### Account

- **What it does:** says where the money moved.
- **Choices:** cash, or the name of an account: small letters, digits, `-`, `_` or `.`, with one `/` between the bank and the account, such as `gtbank/current`. On the card you can choose only **Cash** and accounts already used in Taskiem.
- **Starts as:** cash.
- **When you change it:** the money shows under that account. Taskiem does not check it against the bank. If you also upload that account's statement, Taskiem sees that the line and your expense are the same money, and counts it once. If you wrote it down as cash, it asks you on **Upload a statement**.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Cash and expenses**, on the web and the phone. On the chat's card it is **Paid from**.

## Messages it sends

Nothing goes to the person you paid, or to any customer.

In your chat with Taskiem, a line says who added what, such as "Added an expense of ₦12,000 to the money log". When cash comes in and you did not say what it was, a card says "₦20,000 came in". Later it says the payment "is not matched yet".

## If something goes wrong

### I can't see the form

- "You can see money, but not add to it. Someone who manages invoices can enter cash and expenses.": your role can only look. Ask an owner, an admin, a shift manager or an operator.
- "Money and invoices is not turned on for your business.": ask an owner to turn it on, on the web, in **Settings**, **What your business uses**. While it is off, Taskiem in chat does not understand `spent 5,000 on fuel` either.

### It was refused

| What it says | What to do |
| --- | --- |
| "Give the amount." | Type how much. |
| "The amount is a number of naira, such as 12000 or 12000.50." or "the amount is more than zero" | Type a number above zero. |
| "the amount is at most ₦1,000,000,000; check it and enter it again" | You typed too many zeros. |
| "Say what it was for." | Fill in the description. |
| "The date is in the future." | Choose today or an earlier day. |
| "The description is at most 300 characters.", "The vendor is at most 120 characters." or "The label is at most 60 characters." | Use fewer words. |
| "The account is written in small letters, digits, - or _, with one / between the bank and the account: gtbank/current." | Write it like `gtbank/current`, or leave it empty for cash. |
| "Say what the cash was." | Choose what cash in was. If a customer paid what they owe, choose **It paid an invoice or order**. |
| "that expense is saved already" | The card was saved before, perhaps on another device. Do nothing. |
| "was already in the money log; nothing was added twice" | The same form was sent twice. It is written down once. |
| In chat: "Say how much and what for, like this" | Type the amount and what it was for, such as `spent 5,000 on fuel`. |
| In chat: "I could not record that:" and a reason | Read the reason and type it again. |
| In chat: "You cannot record money in" and the business's name | Your role cannot record money. Ask someone who can. |

### I typed the wrong amount

Take it out and write it again. See "Correct or take out something you wrote" on this page.

### My expense is under "Not labelled"

It was saved with no label. Open it in **Transactions** and press **Give it a label**.

### Taskiem asks about a payment to a supplier instead

If your words name a supplier you owe for an order, Taskiem asks, for example, "Paid Bayo Rice Mills ₦20,000 by transfer, for P-68R9BR?" That is so the order is not paid twice in your books. Press **Yes** if it is right, or **Cancel**. If it was for something else, type it again without the supplier's name.

### My sales are too high after I wrote cash in

Cash you called a sale, and cash in whose reason nobody has said, count as **Sales**. For the second, open **To match** and use **Not for an invoice**. If it was the day's sales, and those sales were recorded in Taskiem too, they are now counted twice: take the cash you wrote out.

## What it does not do

- It does not pay anybody. To pay from your wallet, see the pages on paying people.
- It does not change an entry's amount, day or words in its place. You take it out and write it again. Only an expense's label can be changed.
- It does not work out how much cash is in your till.
- It does not add an expense to a customer's or a supplier's account.
- It is for the business's money. Your own wallet, on the You side, is explained on the pages about you.

## Questions people ask

**I bought fuel for the gen, how I go write am?** Type `bought fuel 5k` in your chat with Taskiem and press **Save** on the card.

**Can I put an expense for last week?** Yes. Change the **Date** on the form, or **When** on the card.

**Can my cashier record expenses?** No, not with the cashier role alone. A shift manager and an operator can.

**I paid by transfer, not cash. Where do I say so?** In **Account** on the page, such as `gtbank/current`, or under **Paid from** on the chat's card.

**Should I write my daily cash sales here?** Not if you record your sales or orders in Taskiem. They are counted already.

**Is cash out the same as an expense?** No. An expense lowers your profit. Cash out does not.

**I typed "yes" and the card still says Not saved. Why?** "yes" saves the card only when the card is the last thing Taskiem said to you, and for 30 minutes after. Press **Save** on the card.

## Related

- Money (`money/money`): your money in and out for a day, a week or a month.
- Transactions (`money/transactions`): finding what you wrote down.
- What you spent (`money/spending`): your spending by label, and your profit.
- Labels (`money/labels`): renaming and joining labels.
- Money not for an invoice (`money/money-not-for-an-invoice`): saying what cash in was.
- Add a bank statement (`money/add-a-bank-statement`): letting the bank's own list tell Taskiem.
- Debtors (who owes you) (`invoices/who-owes-you`): writing down money a customer paid you.
- Match money to invoices (`invoices/match-money-to-invoices`): cash that pays an invoice.

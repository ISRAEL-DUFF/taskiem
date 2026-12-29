---
id: invoices/who-owes-you
title: Who owes you
area: invoices
also_called: [debtors, debt book, credit book, people owing me, customers owing, debts, notebook debts, record a debt, sell on credit, reminder, balance, credit terms]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/ChatOwing.tsx, web/src/pages/WhoOwes.tsx, web/src/lib/owing.ts, web/src/pages/ChatMenu.tsx, web/src/pages/Money.tsx, web/src/pages/Invoices.tsx, web/src/App.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/TaskiemChat.tsx, mobile/lib/chat/owing.dart, mobile/lib/chat/menu_card.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/due_when.dart, mobile/lib/chat/products_page.dart, mobile/lib/chat/invoices_page.dart, api/debtors.go, api/chat_debtors.go, api/chat_actions.go, api/chat_menus.go, api/chat_everyday.go, api/chat_everyday_loose.go, api/chat_everyday_answers.go, api/chat_alerts.go, api/who_search.go, api/receipts.go, api/orders_link.go, api/voice_undo.go, api/invoices.go, api/invoice_chat.go, api/admin.go, api/areas.go, api/money_recognise.go, engine/areas/areas.go, engine/invoicing/owing.go, engine/invoicing/book.go, engine/invoicing/merge.go, engine/invoicing/match.go, engine/invoicing/payplan.go, engine/invoicing/customers.go, engine/invoicing/customerlink.go, engine/invoicing/invoicing.go, engine/invoicing/chat.go, engine/moneylog/undo.go, engine/moneylog/moneylog.go, engine/sender/sender.go, engine/publicweb/customer.go, engine/whatsapp/templates.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/chase-overdue-invoices.json]
verified: e60067596
---

# Who owes you

## What it is

**Who owes you** is your debt book. It shows every customer who has not finished paying you, how much each one owes, who is late, and the total. It counts invoices you sent and debts you only wrote down.

From it you can record a payment, send a customer a reminder, and join two records of the same customer. You write down a new debt in your chat with Taskiem.

## When to use it

- You sold something on credit and want to write it down so you do not forget.
- You want to know who owes you, how much, and who is late.
- A customer has paid part or all of what they owe, in cash or by transfer.
- You want to remind one customer, or everyone, to pay.
- The same customer is in your book twice under two names.

## Words you will see

- **Owed to you**: the total all your customers owe you now.
- **Late**: the day, or the time on that day, the customer had to pay by has passed.
- **Due soon**: the customer has to pay within 3 days, counting today, and is not late yet.
- **Notebook debt**: a debt you wrote down in chat. It has a number like an invoice, such as INV-0004, but it is not sent to the customer when you write it.
- **Credit**: money a customer paid you above what they owed. Taskiem keeps it for them and takes it off their next debt or invoice.
- **Credit terms**: how long your customers have to pay a debt you write down, such as 14 days.
- **Oldest first**: a payment pays the debt that is due earliest, then the next one.
- **Part paid**: some of that debt is paid, and some is left.
- **Reminder**: a message to the customer with what they owe and how to pay it.
- **Merge**: make two records of one customer into one.
- **Linked business**: another business on Taskiem that you are connected to.

## Where to find it

- **Web:** in the menu, choose **Money**, then **Who owes you**. You can also open your chat with Taskiem and type `who owes me`.
- **Phone:** open your chat with Taskiem and type `who owes me`. A card shows the first 4 customers. When more than 4 owe you, tap **See all** and the number, such as **See all 9**, to open the full page.
- **Chat:** type `who owes me`. Or type `menu` and choose **Who owes you**. You see **Who owes you**, **Someone owes you**, **Someone paid** and **Send a customer their balance**.

## Who can use it

An owner, an admin, a shift manager and an operator can see who owes you, write down debts, record payments and send reminders. So can anyone given a role of your own making that includes managing invoices.

Only an owner can merge two customers.

A cashier, an auditor and a viewer can only look. They see the page, the card and each customer's debts, but no **Remind all**, **Record payment** or **Send a reminder**. In chat they can type `who owes me` and `balance` with a name. If they try to record something, Taskiem says "You cannot record debts or payments in" and the name of your business.

Customers' names show in full here. Their phone numbers show only the last few digits.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

Text messages, email, WhatsApp and Telegram may not be on yet for every business. Without them a customer cannot be sent a reminder or a receipt. A link to pay by card or transfer may not be on yet for every business either.

## How to

### See who owes you

**On the web**

1. In the menu, choose **Money**, then **Who owes you**.
2. Read the total under **Owed to you**. Below it is each customer, when they must pay, and what they owe. Late customers say how late, such as "9 days late".
3. To see only some of them, press **Late** or **Due soon**. Press **All** to see everyone again.
4. To put the largest debt at the top, press **Biggest first**.
5. The page shows 20 customers at first. Press **Show more** for the rest.

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. Read the card. It shows the total, how many customers owe you, how many are late, and the first 4 customers.
3. When more than 4 owe you, tap **See all** to open the full page.
4. On the full page, tap **Late**, **Due soon** or **Biggest first** to change the list. A choice is grey when no one is in it.

**In chat**

1. In your chat with Taskiem, type `who owes me`.
2. The card comes with the total and the first 4 customers. Late customers come first, the longest late at the top. After them, the largest debts come first.
3. In WhatsApp or Telegram you get a written list of up to ten customers, largest debt first.

**What happens next:** nothing changes and no customer is told. The card always shows what is owed now, not what was owed when you asked. When nobody owes you, it says "Nobody owes you anything now."

**To undo it:** there is nothing to undo. To fold the card away in the Taskiem chat, press the ✕ on it. It becomes one line, such as "Who owes you · ₦212,000 · 3 customers". Press **Show** to open it again.

### Find one customer and see what they owe

**On the web**

1. In the menu, choose **Money**, then **Who owes you**.
2. Type the customer's name in **Search a name or number**. A phone number is found only by its last three or four digits.
3. Press the customer. You see what they owe in all, each debt with its number and when it is due, and any credit you hold for them.

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. If the customer is on the card, tap them. If not, tap **See all**, then type their name in the search box and tap them.
3. You see what they owe in all, each debt, and any credit you hold for them.

**In chat**

1. In your chat with Taskiem, type `balance` and the name, for example `balance Kemi`.
2. Taskiem lists each debt and when it is due. It also shows their last payment and any credit, for example "Credit kept for them: ₦500."
3. If more than one customer fits, Taskiem lists them. Type `balance` and the full name.

**What happens next:** you only see the information. The customer is not told that you looked.

**To undo it:** there is nothing to undo.

### Write down that someone owes you

This is done in your chat with Taskiem, on the web or on the phone. There is no button for it on the **Who owes you** page. The customer is not told.

**On the web**

1. Open your chat with Taskiem and type `menu`.
2. Press **Who owes you**, then **Someone owes you**.
3. Under **Who owes you?**, type the customer's name and press them in the list. If they are not there, press **New customer** with the name you typed. If Taskiem asks "Did you mean" and shows someone else, press **No, a new customer**.
4. Under **How much?**, type the amount.
5. Under **For what? (optional)**, write what they took, such as "2 trays of puff puff". To set the day they must pay, add it here in words, such as "fried rice by Friday". There is no separate box for the date.
6. Press **Save debt**.
7. Go back to the chat. For a new customer, Taskiem asks for their phone number. Send it, or reply `skip`.
8. Taskiem repeats the debt and when it is due. Press **Yes** to record it, or **Cancel**.

**On the phone**

1. Open your chat with Taskiem and type `menu`.
2. Tap **Who owes you**, then **Someone owes you**.
3. Under **Who owes you?**, type the customer's name and tap them in the list. If they are not there, tap **New customer** with the name you typed.
4. Under **How much?**, type the amount.
5. Under **For what? (optional)**, write what they took. To set the day they must pay, add it here in words, such as "rice by Friday". There is no separate box for the date.
6. Tap **Save debt**.
7. In the chat, answer what Taskiem asks. For a new customer it asks for their phone number. Send it, or reply `skip`.
8. Taskiem repeats the debt and when it is due. Tap **Yes** to record it, or **Cancel**.

**In chat**

1. Type the name, the word owes, and the amount, for example `Kemi owes 12,000 for 2 trays of puff puff`. To set the day or the time, add it: `Kemi owes 5,000 by 5pm tomorrow`.
2. If more than one customer has that name, Taskiem asks which one. Send the number beside the right one, or the number beside **Someone new**.
3. For a new customer, Taskiem asks for their phone number so that receipts and reminders can reach them. Send it, or reply `skip`.
4. The first time, Taskiem may ask how long your customers have to pay. Choose **7 days**, **14 days**, **30 days** or **No fixed time (no reminders)**, or type your own, like `5 days`.
5. Taskiem repeats the debt, for example "Record that Kemi Adebayo owes ₦12,000? Due 12 Jan 2027." Reply `yes`, or `cancel` to stop.

**What happens next:** Taskiem says "Recorded:" with the name, the amount and the debt's number, such as INV-0004, and what the customer owes in all. Nothing is sent to the customer. If the customer has credit with you, it is taken off the new debt at once, and they may be sent a receipt for that part. The day to pay is the one you said. If you did not say one, it follows your credit terms.

If the customer is a business linked with yours on Taskiem, Taskiem says that only your business sees the debt. Reply `invoice` instead of `yes` if you want to send them an invoice into their bills.

**To undo it:** a debt cannot be deleted, but you can void it. Open your invoices (on the web, under Money in the menu, choose **Invoices**; on the phone, tap the **Wallet** tab, then **Money**, then **Invoices**). Open the debt by its number, choose **Void**, write why, and confirm. Voiding cannot be undone. If the customer has paid you, do not void the debt. Record the payment instead.

### Add a customer's phone number

A reminder can reach a customer only if you have their phone number or email. This is done by typing in chat.

**On the web**

There is no box for this on the **Who owes you** page. Open your chat with Taskiem on the web and type the message described for chat.

**On the phone**

There is no box for this on the **Who owes you** page. Open your chat with Taskiem on the phone and type the message described for chat.

**In chat**

1. In your chat with Taskiem, type the name and the number, for example `Kemi's number is 0803 123 4567`.
2. Taskiem says the number is saved and that receipts and reminders can reach them.

**What happens next:** the number is used for this customer's reminders and receipts from now on. The customer is not told.

**To undo it:** send the message again with the right number. This works only for a customer who had no phone number when you first wrote them down. For the others Taskiem says they have "a phone number in the book already" and changes nothing.

### Set how long customers have to pay

These are your credit terms. They decide when a debt you write down is due, if you do not say a day yourself. They do not change invoices you make and send: each of those has its own due date.

**On the web**

1. In the menu, under Money, choose **Invoices**, then **Settings**.
2. Find **Credit terms**. Under **Customers have**, choose how long.
3. To change debts you already wrote down, tick **Change open debts too**.
4. Press **Save credit terms**.

**On the phone**

1. Tap the **Wallet** tab, then **Money**, then **Invoices** under **Go to**.
2. Tap the settings wheel at the top and find **Credit terms**.
3. Under **Customers have**, choose how long.
4. To change debts you already wrote down, turn on **Also date the open debts by these terms**.
5. Tap **Save credit terms**.

**In chat**

1. In your chat with Taskiem, type `credit terms` and the time, for example `credit terms 14 days`. You can add a time of day: `credit terms 1 day by 5pm`. For no fixed time, type `credit terms none`.
2. Taskiem says the new terms are set for new debts.
3. If some debts are still open, Taskiem asks whether to change them too. Press **Yes**, or reply `no`.

**What happens next:** new debts follow the new terms. If you chose to change the open debts, each one gets a new day to pay, counted from the day it was recorded. Customers are not told.

**To undo it:** set the terms again. If you had changed the open debts too, choose to change them again.

### Record that someone paid

Check the name and amount first. When you record a payment, Taskiem may send the customer a receipt, and the form does not say so.

**On the web**

1. In the menu, choose **Money**, then **Who owes you**.
2. Press the customer, then **Record payment**. Or press **Record payment** at the top and type their name under **Who paid?**.
3. Under **How much?**, type what they paid.
4. Under **How did they pay?**, choose **Cash** or **Transfer**.
5. For a transfer, choose the account under **Into which account?**. If it is not there, choose **Another account** and type its bank and a short name, like `gtbank/shop`.
6. Read **It pays**. It shows which debts this money pays, and what is left after. The oldest debt is paid first. If they owe more than one debt, choose another one under **Pay first**.
7. Press **Record** with the amount, such as **Record ₦9,000**. You see "Recorded ₦9,000 from" and the name.

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. Tap **Record payment**, or tap the customer and then **Record payment**.
3. Under **Who paid?**, choose the customer if they are not chosen yet.
4. Under **How much?**, type what they paid.
5. Under **How did they pay?**, tap **Cash** or **Transfer**.
6. For a transfer, choose the account under **Into which account?**, or choose **Another account** and type its bank and a short name, like `gtbank/shop`.
7. Read which debts it pays and what is left. To pay another debt first, tap **Choose**.
8. Tap **Record** with the amount.

**In chat**

1. Type the name, the word paid, and the amount, for example `Kemi paid 6,000`. You can add how: `Kemi paid 6,000 cash`.
2. If you did not say how, Taskiem asks. Send `1` for cash or `2` for transfer. For a transfer it asks which account.
3. Taskiem repeats it and says what the customer will still owe. Reply `yes`, or `cancel` to stop. In chat the oldest debt is always paid first.

**What happens next:** what the customer owes goes down at once. If they paid more than they owe, the rest is kept as their credit. (Money that came in by itself and that you match on **To match** is different: there, what is over can stay in **To match**.) If you recorded it from the Taskiem chat, a card shows **Payment recorded** with **Undo** and **Receipt**. If you recorded it on the **Who owes you** page, you see only a short message. The customer is sent a receipt for each debt it paid, if Taskiem can reach them. For a linked business, the receipt goes into your chat with them.

**To undo it:** a cash payment can be undone from the **Payment recorded** card, or on the invoice's own page. A transfer can be undone only on the invoice's own page.

### Undo a payment you recorded

When you undo a payment, the customer owes the money again. If they were sent a receipt, they are told that it was voided.

**On the web**

For a cash payment you recorded in the Taskiem chat:

1. Open your chat with Taskiem and find the **Payment recorded** card.
2. Press **Undo**. It asks "Undo this payment?"
3. Press **Undo** again. You see "Payment undone".

For a transfer, or a payment you recorded on the **Who owes you** page:

1. In the menu, under Money, choose **Invoices**, and open the debt or invoice it paid.
2. Under **Payments**, press **Undo** beside the payment.
3. Press **Undo payment**, or **Keep it** if you changed your mind.
4. If the payment paid several debts, do the same on each one.

**On the phone**

For a cash payment you recorded in the Taskiem chat:

1. Open your chat with Taskiem and find the **Payment recorded** card.
2. Tap **Undo**. It asks "Undo this payment?"
3. Tap **Undo payment**, or **Keep it** if you changed your mind.

For a transfer, or a payment you recorded on the **Who owes you** page:

1. Tap the **Wallet** tab, then **Money**, then **Invoices** under **Go to**, and open the debt or invoice it paid.
2. Under the payment, tap **Undo**, then **Undo payment**.

**In chat**

You cannot undo a payment by typing. Use **Undo** on the **Payment recorded** card, or on the invoice's own page.

**What happens next:** the debt is owed again and the receipt is voided. The payment stays in the history, marked as undone. With **Undo** on the card, the money is taken out of your records. With **Undo** on the invoice's page, the money still counts as received, and only leaves that invoice. If the same payment also paid another debt, what you took out is kept as the customer's credit. If it paid nothing else, it waits under **Invoices**, **To match**, where you say what it was for.

**To undo it:** you cannot undo an undo. Record the payment again.

### Send one customer a reminder

A reminder is a message to your customer. It cannot be taken back.

**On the web**

1. In the menu, choose **Money**, then **Who owes you**.
2. Press the customer, then **Send a reminder**.
3. Taskiem asks you to be sure and shows what they owe. Press **Send**. You see "Reminder sent to" and the name.

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. Tap the customer, then **Send a reminder**.
3. Tap **Send reminder**. You see "Reminder sent to" and the name.

**In chat**

1. Type `send` and the name and `her balance` or `his balance`, for example `send Kemi her balance`.
2. Taskiem shows the amount, the debts and the end of the phone number it will go to. Press **Yes**, or **Cancel** to stop.

**What happens next:** the customer is sent what they owe in all, with a way to pay. A debt that was only in your notebook now shows as sent, because the customer has seen it.

**To undo it:** a message that was sent cannot be taken back.

### Remind everyone who owes you

This sends a message to every customer who owes you, including those who are not late yet. It cannot be taken back.

**On the web**

1. In the menu, choose **Money**, then **Who owes you**.
2. Press **Remind all**. It asks, for example, "Send to 3 customers?"
3. Press **Send**. You see how many were sent, for example "Sent to 2; 1 could not be reached".

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. Tap **Remind all**. It asks, for example, "Send to 3 customers?"
3. Tap **Send reminders**. You see how many were sent.

**In chat**

1. Type `remind everyone who owes me`.
2. Taskiem lists who will be reminded and what they owe, and names those it has no phone number or email for. Press **Yes, run it** to send, or **Cancel**. One message reminds at most 50 customers.
3. Taskiem says how many were reminded, and names those who were not.

**What happens next:** each customer who can be reached gets their own message with what they owe and a way to pay. They do not see other customers.

**To undo it:** messages that were sent cannot be taken back.

### Send a reminder from the overdue card

When an invoice you sent is late, a card about it shows in your chat with Taskiem. It does not show for debts you only wrote down.

**On the web**

The reminder goes as soon as you press the button. It does not ask "are you sure?"

1. Open your chat with Taskiem and find the card that says the invoice is overdue.
2. Press **Send reminder**. You see "Reminder sent for" and the invoice's number.
3. If you do not want to remind them now, press **Later**.

**On the phone**

The reminder goes as soon as you tap the button. It does not ask "are you sure?"

1. Open your chat with Taskiem and find the invoice stamped **Overdue**.
2. Tap **Send reminder**. If you do not want to remind them now, tap **Not now**.

**In chat**

The card is in the Taskiem chat on the web and on the phone. You cannot ask for it by typing.

**What happens next:** the invoice is sent to the customer again, and the card goes away for a day. If the invoice is still not paid, the card comes back.

**To undo it:** a message that was sent cannot be taken back.

### Make two records of one customer into one

Only an owner can do this. All debts, payments and credit of one customer move to the other.

**On the web**

Do this from the card in your chat with Taskiem, because **Undo** shows only there.

1. Open your chat with Taskiem and type `who owes me`.
2. If the card says that two customers "may be the same customer", press **Merge**. If it does not, press one of the two customers, choose the other under **Merge with another customer…**, and press **Merge**.
3. It asks "Keep which name?" Choose the name to keep.
4. You see "Merged", the two names, and **Undo**.

**On the phone**

1. Open your chat with Taskiem and type `who owes me`.
2. If the card says that two customers may be the same, tap **Merge**. If it does not, tap one of the two customers, tap **Merge with another customer**, and choose the other.
3. It asks "Keep which name?" Tap the name to keep.
4. You see "Merged", the two names, and **Undo** for a few seconds.

**In chat**

You cannot merge customers by typing. Use the card in the Taskiem chat on the web or on the phone.

**What happens next:** one customer is left, with everything both of them owed. New invoices to the other one go to the customer you kept. Neither customer is told.

**To undo it:** press **Undo** right away. On the phone it shows for a few seconds. On the web it goes when you load the chat again. After that there is no place to undo it, so check the two names before you merge.

### If you are the customer: see and pay what you owe

These steps are for a customer who got a reminder from a business.

**On the web**

1. Open the link in the message. The page says "What you owe" and the name of the business, and lists each unpaid invoice, the oldest first. You do not need a Taskiem account.
2. To pay, follow the steps on the page. You can pay all of it or a part. If the page shows no way to pay, ask the business how to pay.
3. If the message has no link, it has an account number to pay into, or it says to ask the business how to pay.

**On the phone**

Open the link in the message in your phone's browser and follow the same page. You do not need the Taskiem app.

**In chat**

If you asked for the business's messages on WhatsApp or Telegram, the reminder comes there. Open its link to pay.

**What happens next:** money you pay on the page counts towards your oldest invoice first. When you owe nothing more, the link says "There is nothing to pay on this page."

**To undo it:** you cannot take a payment back from the page. Ask the business. If the amount is wrong, talk to the business before you pay.

## Every setting

### When a debt is due

- **What it does:** sets the day, and the time if you want, that a customer must pay a debt you write down. After it, the customer shows as late.
- **Choices:** a day or a time said in words when you write the debt, such as "by Friday" or "by 5pm tomorrow".
- **Starts as:** your credit terms. If you never set them, the debt has no day to pay and is never late.
- **When you change it:** what you say counts for that one debt only, and it is used in place of your credit terms.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in your chat with Taskiem on the web and on the phone, typed with the debt or in **For what? (optional)**.

### Credit terms

- **What it does:** sets how long customers have to pay a debt you write down, when you do not say a day.
- **Choices:** the same day, 1 to 365 days, or no fixed time. You can add a time of day, such as 5pm.
- **Starts as:** not set. Taskiem asks the first time you write down a debt.
- **When you change it:** new debts follow it. Debts already written down change only if you say so.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** invoice settings on the web and on the phone, or by typing `credit terms 14 days` in chat.

### How did they pay?

- **What it does:** records whether a payment was cash or a transfer, and which account the transfer went into.
- **Choices:** **Cash** or **Transfer**. For a transfer, one of your accounts or **Another account**, which you name yourself, like `gtbank/shop`.
- **Starts as:** **Cash**. For a transfer, if Taskiem knows only one account of yours, that one is chosen for you.
- **When you change it:** it counts for this payment only.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Someone paid**, on the web and on the phone. In chat, Taskiem asks.

### Which debt is paid first

- **What it does:** chooses which debt a payment pays before the others.
- **Choices:** oldest first, or any one of the customer's debts first.
- **Starts as:** oldest first.
- **When you change it:** it counts for this payment only. What is left goes to the other debts, oldest first.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Someone paid**, as **Pay first** on the web and **Choose** on the phone. Not in chat.

### Keep which name?

- **What it does:** when two customers become one, chooses which of the two stays.
- **Choices:** either of the two customers.
- **Starts as:** nothing chosen. You must choose.
- **When you change it:** the debts, payments and credit of the other customer move to the one you keep.
- **Who can change it:** only an owner.
- **Where:** when you merge two customers, on the web and on the phone.

## Messages it sends

**To the customer, when you send a reminder**

- What they owe in all, the numbers of up to five of their debts, and a way to pay. That is a link to a page of what they owe, or an account number made for that customer. If there is neither, it says "Ask us how to pay."
- It goes by text message and by email, to the phone number and the email you have for them. If they asked for your messages on WhatsApp or Telegram, it goes there too.
- Taskiem does not send these reminders by itself. You press the button each time. You can turn on the ready-made automation "Chase overdue invoices every day", from **Templates** on the web, which reminds customers from the day after a debt was due. It never reminds about a debt with no day to pay.

**To the customer, when you record a payment**

- A receipt for each debt the money paid, if Taskiem can reach them.
- If you undo the payment, they are told that the receipt was voided.
- There is no switch for this in **Someone paid**.

**To you**

- A card in your chat with Taskiem when an invoice you sent is overdue.
- A line in your chat with Taskiem when a receipt is made or voided, for example "Received ₦5,000 from Kemi Adebayo" and the receipt's number.
- **Owed to you** in the morning summary of your chat with Taskiem.

Writing down a debt, looking at a balance, and merging two customers send the customer nothing.

## If something goes wrong

### I can't see Who owes you, or a button is missing

- **Remind all**, **Record payment** and **Send a reminder** are missing: your role can look but not change. Ask an owner to change it.
- **Merge** is missing: only an owner can merge customers.
- "Money and invoices is not turned on for your business.": an owner turns it on, on the web, in **Settings**, **What your business uses**.
- **See all** is missing on the card: it shows only when more than 4 customers owe you.
- "Who owes you did not load" (phone): check your internet and open it again.
- "No one here now." (web) or "Nothing matches" (phone): no customer fits your search or choice. Press **All** and clear the search. For a phone number, type only the last three or four digits.

### A debt or a payment was not recorded

| What it says | What to do |
| --- | --- |
| "You cannot record debts or payments in" and your business | Your role can only look. Ask an owner. |
| "the amount must be more than ₦0" | Type an amount. |
| "name the account the transfer went into" | Choose the account, or type a name for it. |
| "Use letters and digits, and one / at most, like gtbank/shop" | Type the account's name with letters and numbers only, such as `gtbank/shop`. |
| "money into a connected account is recorded by its own report; match it from Money in" | Taskiem already sees money into that account. Do not record it by hand. Match it to the invoice when it comes in. |
| "Nothing to record: Taskiem sees money into" and the account | The same. What they owe goes down when the transfer arrives and is matched. |
| "No one called" a name "owes you." | Check the spelling, or write down the debt first. |
| "no such customer" | The customer is not in your book any more. Open the list again. |
| "an invoice chosen is not one this customer owes" | That debt is paid already. Open the form again and choose another. |
| "Which" and a name | More than one customer fits. Send the number beside the right one. |
| "That is not a phone number I can use." | Send it with the country code, like +234 803 123 4567, or reply `skip`. |
| "That is what you owe, so it was not added to your books" | You wrote that you owe someone. This book keeps only who owes you. |
| "Credit terms are same day or 1 to 365 days" | Choose a time in that range, or `credit terms none`. |

### A reminder did not go

| What it says | What to do |
| --- | --- |
| "the customer has no phone number or email to send to" | Add their phone number by typing `Kemi's number is 0803 123 4567` in chat. You cannot add an email there. For a linked business, send a message in your chat with them. |
| "has no phone number yet" | Send the number in chat, then send the reminder again. |
| "Nothing went to" and the name | They were sent too many messages, or your plan's text messages are used up. Try again later. |
| "Nothing went: no one could be reached" | None of these customers can be reached now. Check that you have their phone numbers. |
| "owes nothing" | There is nothing to remind them of. |

One person can be sent at most 5 messages in an hour and 20 in a day.

### Undo does not work

- "it was undone already", on a payment recorded as a transfer: the card cannot undo a transfer. Open the invoice it paid and undo it there. On the web, under Money in the menu, choose **Invoices**, open the invoice, and press **Undo** under **Payments**. The money still counts as received. It is kept as the customer's credit, or waits under **To match**. If the transfer never happened at all, there is no button to take the money itself out of your records.
- "it was paid, matched, sent, counted or changed since; change it where it is kept": the money is already used for something else. Open the invoice it paid.
- "I can't undo by typing.": use **Undo** on the card or on the invoice's page.
- There is no **Undo**: the payment was recorded on the **Who owes you** page. Open the invoice it paid and undo it there.

### Two customers cannot be merged

- "Only an owner can merge customers.": ask an owner.
- "choose two different customers to merge": you chose the same customer twice.
- "only customers of the book, or known by a phone or an email, can be merged": one of the two is a linked business or a student. They cannot be merged.
- "this merge was undone already": nothing more to do.

### The customer did not get a receipt

Look at the customer. If no phone number or email shows, Taskiem could not reach them. You can also open the receipt yourself: on the web, open the invoice; on the phone, tap **Receipt** on the **Payment recorded** card. If the phone says "No receipt for it yet", wait a moment and try again.

## What it does not do

- It does not take money from a customer. It keeps the record and sends reminders.
- It does not send reminders by itself. Each one is sent when you press the button, unless you turn on the automation for overdue invoices.
- It does not keep what you owe to other people.
- There is no box for the day a debt is due. You say it in words when you write it down. You cannot change the day on one saved debt. Void it and write it again with the right day, if nothing was paid on it.
- The **Who owes you** page has no button to write down a debt. Use your chat with Taskiem.
- You cannot delete a debt. You can void it on its invoice page.
- You cannot find a customer by a full phone number, only by its last three or four digits.
- There is no list of customers you merged before.
- On the phone, the full page opens only from **See all** on the card.

## Questions people ask

**Does the customer know when I write down a debt?** No. Nothing is sent until you send a reminder or the invoice.

**Will the customer get a message when I record their payment?** They may. Taskiem sends a receipt if it can reach them by text message, email or chat.

**Can my cashier record a payment?** No. A cashier can only look. An owner, an admin, a shift manager or an operator records it.

**A customer paid more than they owe. What happens to the rest?** Taskiem keeps it as their credit and takes it off their next debt or invoice.

**Can I write down that someone will pay by Friday?** Yes. Type `Kemi owes 5,000 by Friday` in your chat with Taskiem.

**Does Remind all go to people who are not late?** Yes. It goes to everyone who owes you.

**Does Taskiem remind my customers by itself?** Not unless you turn on the automation "Chase overdue invoices every day".

**Can the customer pay part of it?** Yes. Record what they paid, and the rest stays owed.

**Why is this customer not marked late?** The debt may have no day to pay. Set your credit terms, or say the day when you write it down.

**Can I delete a debt I wrote by mistake?** No, but you can void it on its invoice page, on the web or on the phone.

**Can I keep what I owe my supplier here?** No. This book is only for people who owe you.

## Related

- Sending an invoice (`invoices/send-an-invoice`): asking a customer to pay with a proper invoice.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): voiding a debt or changing an invoice.
- Match money to invoices (`invoices/match-money-to-invoices`): when money comes into an account Taskiem can see.
- How customers pay an invoice (`invoices/how-customers-pay`): what a customer sees when they open the link.
- When they say they paid (`invoices/they-say-they-paid`): when a customer tells you they sent a transfer.
- Invoice settings (`invoices/invoice-settings`): credit terms and the account number on your invoices.

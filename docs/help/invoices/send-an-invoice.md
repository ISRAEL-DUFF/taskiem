---
id: invoices/send-an-invoice
title: Sending an invoice
area: invoices
also_called: [bill a customer, make an invoice, create an invoice, send a bill, ask a customer to pay, request payment, payment request, draft invoice, unpaid invoices]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/Invoices.tsx, web/src/pages/InvoicePreview.tsx, web/src/lib/invoices.ts, web/src/lib/due.ts, web/src/lib/areas.ts, web/src/pages/ChatMoney.tsx, web/src/pages/ChatTools.tsx, web/src/pages/CustomerCards.tsx, web/src/App.tsx, mobile/lib/main.dart, mobile/lib/chat/invoices_page.dart, mobile/lib/chat/due_when.dart, mobile/lib/chat/money_sheets.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_forms.dart, mobile/lib/chat/sales.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/customer_app.dart, api/invoices.go, api/invoice_chat.go, api/invoice_lines.go, api/chat_invoices_list.go, api/chat_actions.go, api/whatsapp_invoices.go, api/sales.go, api/link_credit.go, api/areas.go, engine/invoicing/invoicing.go, engine/invoicing/due.go, engine/invoicing/chat.go, engine/sender/sender.go, engine/access/access.go, engine/areas/areas.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Sending an invoice

## What it is

An invoice asks a customer to pay. It says how much, what for and when it is due. Taskiem gives it a number, such as INV-0001, and sends it by text message (SMS) and email with a link to a page where the customer can see it and pay.

You can save an invoice as a draft first, or send it at once. The **Invoices** page keeps all of them and shows which are paid.

## When to use it

- You did a job or supplied goods, and the customer will pay later.
- You want to send a customer something that says exactly what to pay and how.
- You want to see who has paid, who has paid part, and who is late.
- Another business you are linked with on Taskiem owes you, and you want it to reach their bills.

## Words you will see

- **Draft**: made, but not sent. The customer has not seen it.
- **Sent**: the customer has it and has paid nothing yet.
- **Part-paid**: some of the money has been counted.
- **Paid**: all of the money has been counted.
- **Overdue**: the due date has passed and it is not fully paid.
- **Void**: cancelled. It takes no payment.
- **Recorded**: a debt you wrote down in chat. It is owed, but was not sent to the customer.
- **Notebook debts**: the debts you wrote down in chat, such as "Ada owes 5,000".
- **Linked business**: another business on Taskiem that is connected to yours.
- **Its page**: the web page the customer opens from the link to see the invoice and pay.
- **Payments connection**: the payment company account that takes the customer's money, such as Paystack.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices**. To start a new one from any page, press **New** at the top, then **Invoice**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **Invoices** under **Go to**.
- **Chat:** in your chat with Taskiem, type `/invoices` to see the unpaid ones, or `invoice Ngozi 25,000 for 5 bags of rice` to make one.

## Who can use it

An owner, an admin, a shift manager and an operator can make and send invoices. So can anyone given a role of your own making that includes managing invoices.

A cashier, an auditor and a viewer can look at invoices but not make them. On the web they have no **New invoice** button. If they open the page for a new invoice they see "You can see invoices, but not make them. Someone who manages invoices can."

Most staff see a customer's name and phone number hidden, such as B••• and •••0001. An owner sees them in full with **Show customer details** on the invoice.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on on the web, in **Settings**, **What your business uses**.

Text messages, email, WhatsApp, Telegram and paying by card or transfer through a payment company may not be on yet for every business.

## How to

### See your invoices

**On the web**

1. In the menu, choose **Invoices**. The newest are first. The page shows 50 at a time: press **Show more** at the end for older ones.
2. Read **Owed to you** at the top. It adds up what customers owe you, with how many they are and how many are late. It shows only when somebody owes you. Press **See who owes** for each customer.
3. To see one kind, press **Draft**, **Sent**, **Overdue** or **Paid** above the list. **Notebook debts**, **Recorded**, **Part-paid** and **Void** are in the **Other…** list. Press **All** to see everything again.
4. Press an invoice to open it. It opens beside the list, or on its own page on a smaller screen. Press **Refresh** to read the list again.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**.
2. At the top, read **Still due**: the money owed on all your unpaid invoices. Under it are **Not due yet** and **Overdue**.
3. To see one kind, tap it along the top, such as **Overdue** or **Paid**.
4. Tap an invoice to open it. Tap **Show more** at the end for older ones.

**In chat**

1. In your chat with Taskiem, type `/invoices` or `unpaid invoices`.
2. Taskiem says how many are unpaid and the total, then lists at most 8. Late ones come first, then the ones due soonest. If there are more, it says "And 4 more on the Invoices page."

Debts you wrote down in chat are not in this list.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

### Make and send an invoice

Sending costs a text message from your plan and tells the customer. A sent invoice cannot be called back, and neither the web nor the phone asks "are you sure?".

**On the web**

1. In the menu, choose **Invoices**, then press **New invoice**.
2. If you see **Who is it for?**, leave it on **Someone else**, or choose a linked business.
3. Fill in **Name**, then **Phone number** or **Email**, or both. For someone you saved before, press **Saved** and choose them.
4. Under **Charge**, keep **One amount** and type the amount, or choose **A list of items**.
5. If you want, choose a **Due date** and write a **Note for the customer**.
6. Check the **Total**. If your screen is wide enough, **What your customer sees** stands beside the form and changes as you type.
7. Press **Save and send**. You see "Invoice sent".

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**.
2. Tap **+** at the top.
3. If you see faces of linked businesses, tap one, or **Someone else**.
4. Fill in **Name**, then **Phone number** or **Email**, or both. Tap **Saved** for someone you saved before, or the person icon beside **Name** to pick from your contacts.
5. Keep **One amount** and type the amount, or tap **A list of items**.
6. If you want, tap **When is it due?** and write a **Note for the customer**.
7. Tap **Save and send**. You see "Invoice sent".

**In chat**

1. In your chat with Taskiem, type who, how much and what for: `invoice Ngozi 25,000 for 5 bags of rice`. For someone you saved, use their short name: `invoice @zainab 5k`.
2. If Taskiem has no phone number or email for them, it asks for one. Type it. To stop, type `no` or `cancel`.
3. Taskiem shows the invoice and asks. Tap **Yes, run it**, or reply `yes`. You see "Sent INV-0009" and the customer's name. To stop, tap **Cancel**, or reply `no`.

You can also type `money` and choose **Send an invoice**. It asks who, how much and what for.

**What happens next:** the invoice says what was sent, for example "Sent by SMS and email.", with WhatsApp or Telegram if it went there too. The customer gets a link to its page. If you owe the customer money from before, that credit is counted first. The invoice becomes **Paid** when all the money is counted.

**To undo it:** you cannot take back a sent invoice. You can void it or add a change to it.

### Save an invoice as a draft and send it later

**On the web**

1. In the menu, choose **Invoices**, then **New invoice**.
2. Fill it in, then press **Save draft**. You see "Draft saved". Nothing is sent.
3. When you are ready, open the draft from **Invoices**. Press **Edit** to change it, or **Send** to send it. **Send** does not ask again.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**, then **+**.
2. Fill it in, then tap **Save draft**. You see "Draft saved".
3. When you are ready, open the draft from **Invoices** and tap **Send**. To change it first, tap the three dots, then **Edit**.

**In chat**

When you type an invoice to Taskiem, you cannot keep it as a draft: `yes` sends it, and `no` saves nothing. In the Taskiem app, use the Invoices tool in your chat with Taskiem and choose **Keep as draft**.

**What happens next:** the draft is in the list with the status **Draft**. The customer knows nothing about it until you send it.

**To undo it:** open the draft and choose **Void**. Drafts cannot be deleted.

### Charge for several items

**On the web**

1. In **New invoice**, choose **A list of items** under **Charge**.
2. For each item, type the **Description**, the **Quantity** and the **Price each (₦)**. Taskiem works out the amount.
3. Press **Add an item** for the next one. Press **Remove** to take one out.
4. Check the **Total**.

**On the phone**

1. In **New invoice**, tap **A list of items**.
2. For each item, type what it is, set how many with the minus and plus, and type the price of each.
3. Tap **Add an item** for the next one. Tap **Remove** to take one out.

**In chat**

Name the items with their prices: `invoice Ngozi 2 cakes at 5,000 and delivery 1,500`. Taskiem shows "₦11,500: 2 × Cakes ₦5,000, Delivery ₦1,500". If you write `2 cakes 10,000`, it takes 10,000 as the price of both together. Check what it shows before you say yes. You can add when it is due at the end, such as `by Friday`.

**What happens next:** the customer sees each item, its price and the total on the invoice's page.

**To undo it:** change the items while it is a draft. After it is sent, you can only add a change to it or void it.

### Say when it is due

**On the web**

1. In **New invoice**, choose a day under **Due date**.
2. If a time matters, fill in **Due by (Lagos time)**. If you leave it empty, it is due by the end of that day.

**On the phone**

1. In **New invoice**, tap the box under **When is it due?**
2. Tap **Change** to choose the day.
3. Under **Due by**, choose **End of the day** or **A time**.
4. Tap **Set**. To have no due date, tap **No due date**.

**In chat**

Add it to the end: `invoice Ngozi 25,000 for 5 bags of rice by Friday 5pm`. It works with several items too: `invoice Ngozi cake 5,000 and delivery 1,500 by Friday`. If Taskiem cannot read the day, it says so and makes nothing.

**What happens next:** the customer sees the due date. The invoice becomes **Overdue** when it passes and money is still due.

**To undo it:** change or remove the date while it is a draft.

### Invoice from your chat with Taskiem, with a form

This makes a quick invoice for one amount. It needs a phone number, and has no email, due date or note.

**On the web**

1. Open your chat with Taskiem and press the button with four small squares, **Open tools**.
2. Choose **Invoices**, then **New invoice**.
3. Fill in **Customer's name**, **Their phone number**, **What it is for** and **Amount (₦)**.
4. Press **Send it**, or **Keep as draft**. The buttons stay grey until all four are filled.

**On the phone**

1. Open your chat with Taskiem and open its tools.
2. Tap **Invoices**, then **New invoice**.
3. Fill in the four boxes.
4. Tap **Send it**, or **Keep as draft**.

**In chat**

This form opens only in the Taskiem app and on the web, not in WhatsApp or Telegram. There, type `invoice` and the name instead.

**What happens next:** you see "Sent" and the invoice's number. Your chat with Taskiem keeps a line saying you made it and sent it.

**To undo it:** you cannot take back a sent invoice. You can void it.

### Invoice a linked business

It reaches them in their **Bills** on Taskiem, not by text message or email. A sent invoice cannot be called back.

**On the web**

1. Open your chat with the business.
2. Press **Open tools**, then **Invoice them**.
3. Type **What it is for** and the **Amount (₦)**.
4. Press **Send it**, or **Keep as draft**.

For a list of items, a due date or a note, use **Invoices**, then **New invoice**, and choose the business under **Who is it for?**

**On the phone**

1. Open your chat with the business.
2. Tap the clip, then **Invoice them**.
3. Type what it is for and the amount.
4. Tap **Send it**, or **Keep as draft**.

**In chat**

1. In your chat with Taskiem, type `invoice Eko Events 30,000 for hall decoration`.
2. If more than one business fits, Taskiem lists them. Reply with the number.
3. Taskiem says it goes into their bills. Reply `yes` to send it, or `no` to stop.

**What happens next:** the invoice appears in your chat with them as a card, and in their bills to pay. Their people who look after bills are told. If you agreed how long they have to pay, the due date is filled in for you when you leave it empty.

**To undo it:** you cannot take it back. You can void it.

### Invoice a shop order

The invoice is for what is left to pay on the order. It is sent to the customer at once.

**On the web**

1. In the menu, choose **Chat**, then the customer.
2. Press the three dots at the top, then **Sales**, and open the sale for this order.
3. Press **Invoice this order**. It shows only when the order counts as a sale, has something left to pay and has no invoice yet.
4. A box shows what is left to pay. Press **Send the invoice**.

The order's own page has no button for this.

**On the phone**

1. Open the order.
2. Tap the three dots at the top, then **Invoice this order**. It shows only when the order counts as a sale, has something left to pay, has no invoice yet and is not a linked business's order.
3. The phone asks "Invoice order" and its number. Tap **Send the invoice**.

**In chat**

You cannot invoice an order from chat.

**What happens next:** you see, for example, "Invoice INV-0004 sent". If it was made but not sent, you see why, and the three dots show **Send invoice** to try again.

**To undo it:** you cannot take it back. You can void it.

### Show an invoice to a customer you are chatting with

This sends a card into your chat with a customer who uses the Taskiem app. The invoice must have been sent before, and must be theirs. A card cannot be taken back.

**On the web**

1. Open the customer's chat.
2. Press the button with four small squares, **Send a card**, then **Invoice**.
3. Type its number, such as INV-0001, and press **Send**.

**On the phone**

1. Open the customer's chat.
2. Tap **+** beside the box, then **An invoice**.
3. Tap the invoice.

**In chat**

You cannot do this from your chat with Taskiem.

**What happens next:** the customer sees what is due and can pay from the card.

**To undo it:** it cannot be undone.

### Send an invoice again, or share its page

Each time you send again, the customer gets another message. You are asked before it goes.

**On the web**

1. Open the invoice.
2. Press **Send again**, then **Send again** in the box. You see what was sent, and the link beside **Its page**. You can copy that link and send it yourself. The web shows the link only just after you send, so copy it then.

**On the phone**

1. Open the invoice.
2. Tap **Send again**, then **Send again** when it asks. Just after sending, you can also tap the share button at the top, **Share its page**, to send the link in another app.

**In chat**

In the Taskiem app or on the web, open your chat with Taskiem, press the button with four small squares, then **Invoices**. Tap the invoice, then **Send a reminder**. When an invoice is late, Taskiem's card about it also has **Send reminder**. To send one message with everything a customer owes, type `remind Femi Ade about the invoice`. Taskiem shows the total and asks first.

**What happens next:** you see what was sent, such as "Sent by SMS."

**To undo it:** a message cannot be taken back.

## Every setting

These are the choices on the form for one invoice. The usual choices for every new invoice are on the Invoice settings page.

### Phone number and Email

- **What it does:** says where the invoice is sent. The phone number is for the SMS. The email is for the email.
- **Choices:** a phone number, an email, or both. At least one is needed, unless it is for a linked business.
- **Starts as:** empty, or filled in when you choose someone you saved.
- **When you change it:** it counts for this invoice only, and only while it is a draft.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, under **Customer**, on the web and the phone. In chat, Taskiem asks for one.

### Charge

- **What it does:** charges one sum, or adds up a list.
- **Choices:** **One amount** or **A list of items**. A list has 1 to 50 items.
- **Starts as:** **One amount**. If you write no description, the invoice says "Amount due".
- **When you change it:** the total changes at once on the form.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, under **What it is for**.

### Due date

- **What it does:** says when the money should be paid by.
- **Choices:** any day, with or without a time. Times are Lagos time. Without a time, it is the end of that day.
- **Starts as:** empty. For a linked business you agreed payment days with, an empty date is filled in from what you agreed.
- **When you change it:** it counts for this invoice only. If the day has already passed, the invoice is **Overdue** as soon as you send it.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**: **Due date** on the web, **When is it due?** on the phone.

### Note for the customer

- **What it does:** adds your own words to the invoice's page.
- **Choices:** up to 500 characters.
- **Starts as:** empty.
- **When you change it:** it counts for this invoice only, and only while it is a draft.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, on the web and the phone. Not in chat.

### Payments connection

- **What it does:** chooses which payment company account takes the money for this invoice, if you have more than one.
- **Choices:** the name of one of your connections. Leave it empty for your usual one.
- **Starts as:** your usual one, from Invoice settings.
- **When you change it:** it counts for this invoice only.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, under **More payment options**.

### Who pays the transfer fee

- **What it does:** decides who bears the payment company's fee when the customer pays online.
- **Choices:** **The business**: the customer pays the invoice's amount, and the fee comes out of what you receive. **The customer**: the fee is added to what the customer pays, where the payment company allows it.
- **Starts as:** what your Invoice settings say. That is **The business** until you change it.
- **When you change it:** it counts for this invoice only.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, under **More payment options**.

### The customer may pay part of it

- **What it does:** lets the customer choose how much to pay on the invoice's page, instead of all of it.
- **Choices:** on or off.
- **Starts as:** what your Invoice settings say. That is off until you change it.
- **When you change it:** it counts for this invoice only.
- **Who can change it:** anyone who can make invoices.
- **Where:** **New invoice**, under **More payment options**.

## Messages it sends

- **Text message to the customer**, when you send, if they have a phone number: "Ada's Kitchen: Invoice INV-0004 from Ada's Kitchen: ₦25,000, due 10 Jan 2027, 5:00 pm. See it and pay:" and the link.
- **Email to the customer**, when you send, if they have an email. The subject is "Invoice INV-0004 from Ada's Kitchen".
- **WhatsApp or Telegram message to the customer**, only if they asked for your updates there. It says how much to pay and has two buttons, **Pay by transfer** and **Open invoice**. On WhatsApp it may not arrive if they have not written in the last 24 hours. The SMS and email still go.
- **Paid from credit:** if money the customer paid you before covers the whole invoice, the message says nothing is due.
- **A linked business** gets the invoice in its **Bills** and in your chat with them. Its people who look after bills are told. No SMS or email goes.
- **In a school**, the message says "Fees invoice" and gives the link to the family's page.

You cannot change the words. To send no message, use **Save draft**.

## If something goes wrong

### I can't see Invoices, or I can't make one

- Your role may not include invoices. A cashier, an auditor and a viewer can look only. Ask an owner to change your role.
- "Money and invoices is not turned on for your business.": an owner turns it on on the web, in **Settings**, **What your business uses**.
- "invoices are not available on this server": invoices are not set up yet for your Taskiem. Nothing you can change on this page fixes it.
- "You cannot make invoices in" and the business's name (in chat): your role does not include it.
- "No invoices with this status.": on the web, press **All** above the list. On the phone, choose **All** under **Show**.

### An invoice is missing from the list

The newest 50 show first. Press **Show more** at the end of the list, or choose a status above it, such as **Overdue**, to narrow it.

### The form will not save or send

| What it says | What to do |
| --- | --- |
| "Give the customer's name." | Type a name. It can be up to 120 characters. |
| "Give the customer's phone number or email, or both, so the invoice can be sent." | Fill in at least one. |
| "The email does not look right.", or "is not an email address" | Check the email. |
| "The phone number does not look right. Give a mobile number, such as 0803 123 4567." (web) | Check the number. Nothing is saved yet. |
| "is not a phone number" | Check the number. If you had pressed **Save and send**, the invoice may already be saved as a draft. Look on the **Invoices** page: open it, press **Edit**, correct the number, then send it. Do not make it again. |
| "SMS cannot go to" a number's country | Text messages do not go to that country. Take the number out and use an email. |
| "Give the amount." or "The amount is a number of naira, such as 25000 or 25000.50." | Type the amount in figures. |
| "the total must be at least ₦1" | Charge ₦1 or more. |
| "the total is more than ₦1,000,000,000" | Split it into more than one invoice. |
| "has a price of more than ₦1,000,000,000" or "has a quantity of more than 1,000,000" | Check the figures of that item. |
| "Add at least one item." | Fill in an item, or choose **One amount**. |
| "Item 2 needs a description." | Say what the item is, in up to 200 characters. |
| "quantity is a whole number, 1 or more" or "price is a number of naira" | Correct that item. |
| "an invoice has at most 50 items" | Use a second invoice for the rest. |
| "the note has at most 500 characters" | Shorten the note. |
| "only a draft can be changed (void it and send another)" | It was sent already. Void it and send another, or add a change to it. |
| "is void" or "is paid", when you send | It cannot be sent. Make a new invoice. |

### It was saved but nothing was sent

- "Nothing was sent: the customer has no phone number or email we can use.": there is no phone number or email on the invoice. The invoice counts as sent all the same, so you cannot add one there. Share the link beside **Its page** yourself, or void the invoice and make a new one with the right number or email.
- "Nothing was sent: the customer has had many messages this hour. Send it again later.": the link beside **Its page** still works, so share it yourself, or wait an hour and press **Send again**.
- "Sent: it is in their Bills on Taskiem.": it went to a linked business. It did arrive. Do not send it again.
- "SMS not sent: plan allowance used.": you have used this month's text messages. The link beside **Its page** still works, so you can send it to the customer yourself.
- In chat, "is saved but could not be sent: messages to customers are not set up": the invoice is a draft on the **Invoices** page.

### The customer says they did not get it

Open the invoice and check what it says was sent. Check their number or email. Then press **Send again**, and share the link beside **Its page** yourself too.

### Taskiem gets it wrong in chat

- "Say who, how much and what for, like this: invoice Ada 25,000 for 5 bags of rice": write all three.
- "That is not a phone number or an email.": Taskiem is still waiting for one. Type it, or type `no` or `cancel` to stop.
- "You have nothing saved as" a name: check the short name, or write their full name.
- "is a place: an invoice goes to a person or a business": you used the short name of a place.
- "Reply yes to send the invoice or no to leave it.": answer the question first.
- The name or the amount is wrong: reply `no` and write it again. Nothing is saved.

### An order cannot be invoiced

- "is a linked business's order: its invoice is raised from your chat with them": use your chat with that business.
- "is not a sale yet": accept the order first.
- "was cancelled" or "is paid in full: there is nothing to invoice": no invoice is needed.
- "has its invoice already": open that invoice instead.
- "customer has no phone number or email to send an invoice to": make the invoice yourself in **New invoice**, once you have one.

### An invoice card is refused in a customer's chat

- "No invoice is numbered" and the number: check it on the **Invoices** page.
- "That invoice is another customer's.": choose one that was sent to this customer.
- "Send the invoice first: a draft or a voided invoice is not sent to customers.": send it, then share it.

## What it does not do

- It does not take back a sent invoice or its messages.
- It does not ask "are you sure?" on the web or the phone when you press **Save and send** or **Send**. It asks for **Send again**, and in chat it always asks.
- It cannot be sent on a later day by itself. Save a draft and send it when you are ready.
- It does not repeat by itself every week or month from this page.
- You cannot delete an invoice. You can void it.
- You cannot mark an invoice paid by pressing a button on its own. It is marked paid by the payments counted towards it.
- The list has no search. Choose a status above it to narrow it.
- In chat you cannot save a draft, write a note or choose payment options.
- It is in naira only.
- It has no setting for VAT or tax. You can type tax as its own item in **A list of items**.

## Questions people ask

**Can I change an invoice after I send it?** You cannot edit it. You can add a change with a reason, or void it and send another.

**Does the customer need Taskiem to see it?** No. The link opens in any phone's browser.

**Do I need both a phone number and an email?** No. One is enough.

**Does it cost me to send?** The text message counts towards your plan's monthly text messages. An email does not.

**Can I send it on WhatsApp?** Taskiem sends it there only to customers who asked for your updates on WhatsApp. For anyone else, copy the link beside **Its page** just after you send, and share it yourself.

**Can my cashier send invoices?** No. A cashier can look at them. An owner can give them another role.

**How do I know when it is paid?** The invoice's status changes to **Part-paid** or **Paid** as money is counted towards it.

**What number will my invoice have?** The next one, such as INV-0005. You choose the letters in front and the next number in Invoice settings.

**Is a draft seen by the customer?** No. Only when you send it.

## Related

- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): adding a change, a discount, or voiding it.
- How customers pay an invoice (`invoices/how-customers-pay`): what the customer sees and the ways to pay.
- When they say they paid (`invoices/they-say-they-paid`): answering a customer who says the money is sent.
- Debtors (who owes you) (`invoices/who-owes-you`): debts by customer, and debts you write down in chat.
- Match money to invoices (`invoices/match-money-to-invoices`): counting money that came in.
- Invoice settings (`invoices/invoice-settings`): invoice numbers, fees and part payments for every new invoice.
- One order (`orders/one-order`): sending an invoice for an order.
- Chatting with customers (`orders/chatting-with-customers`): the cards you can send.

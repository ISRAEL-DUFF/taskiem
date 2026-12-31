---
id: orders/what-a-customer-has-bought
title: What a customer has bought
area: orders
also_called: [customer history, sales to a customer, customer's purchases, what a customer owes, customer balance, customer account, order history, who is owing me, statement]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager]
needs: [orders]
on: [web, phone]
sources: [web/src/pages/Sales.tsx, web/src/lib/sales.ts, web/src/pages/CustomerChat.tsx, web/src/pages/Invoices.tsx, web/src/lib/customerchat.ts, mobile/lib/chat/sales.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/storefront_orders_page.dart, api/areas.go, api/sales.go, api/invoices.go, engine/sales/sales.go, engine/sales/pdf.go, engine/sales/steps.go, engine/access/access.go]
verified: 983da2648
---

# What a customer has bought

## What it is

Every customer who chats with you has a **Sales** page. It lists what they bought from you, what they paid and what they still owe.

Open one sale and you see everything about it in one place: the order, the invoice, each payment with its receipt, and what is left to pay.

## When to use it

- A customer says "I have paid" and you want to check.
- You want to know how much one customer owes you.
- A customer wants the same thing they bought last month.
- You need the papers of one sale, to print or to send.
- You want to remind a customer about an unpaid invoice.

## Words you will see

- **Sales to** and the customer's name: the page with all their sales.
- **Sold**: the total of their sales. Cancelled sales are not counted.
- **Paid**: how much of it they have paid, and how many receipts they have.
- **Still owed**: how much is left to pay on all their sales.
- **Their credit with you**: money of theirs that you are holding, for example because they paid too much.
- **Credit note**: the paper that says how much credit they have.
- **To pay**: nothing has been paid on this sale.
- **Part paid**: some of it has been paid. In the list you see how much is left, such as "₦5,500 left".
- **Paid**: all of it has been paid. Inside the sale it says **Paid in full**.
- **Cancelled**: you or the customer stopped it. Its amount has a line through it.
- **What happened**: the story of one sale, step by step, with times.
- **Not sent yet**: there is an invoice for the order, but the customer has not been sent it.

## Where to find it

- **Web:** in the menu, choose **Chat**, then the customer under **Customers**. Press the three dots at the top, then **Sales**.
- **Phone:** tap the **Chats** tab, then the customer. Tap the three dots at the top, then **Sales**.
- **Phone, from an order:** open the order and tap **Sales to** and the customer's name. This also works for a customer who has no chat with you.
- **Chat with Taskiem:** you cannot open this page by typing.

Beside **Sales** in the menu you see how many sales there are and their total, for example "2 · ₦12,500". A customer who has bought nothing yet shows no number.

## Who can use it

An owner, an admin, a shift manager and a cashier can see a customer's sales. So can anyone given a role of your own making that includes looking after orders and seeing invoices.

Sending an invoice or a reminder is for an owner, an admin and a shift manager. A cashier does not see those buttons.

The **Orders** part of Taskiem must be on. An owner turns it on in Settings, under **What your business uses**.

## How to

### See what a customer bought and what they owe

**On the web**

1. Open the customer's chat.
2. Press the three dots at the top, then **Sales**.
3. Read the boxes at the top: **Sold**, **Paid**, **Still owed** and **Their credit with you**.
4. Look down the list. The newest sales are first, month by month. Each shows what was bought, the amount, and whether it is paid. Press **Show more** at the end for older ones.

**On the phone**

1. Open the customer's chat.
2. Tap the three dots at the top, then **Sales**.
3. Read the top: **Sold**, **Paid** and **Still owed**. **Their credit with you** is under it.
4. Look down the list. Tap **Show more** at the end for older ones.

**What happens next:** nothing changes. The customer is not told that you looked.

**To undo it:** there is nothing to undo.

### Find one sale

**On the web**

1. Open the customer's **Sales** page.
2. Type in **Search a reference, item or amount**. You can type an order number, an invoice number, a receipt number, an item such as "parfait", or an amount such as 9500.
3. Or press **To pay**, **Part paid**, **Paid** or **Cancelled** to see only those. Press **All** to see everything again.

**On the phone**

1. Open the customer's **Sales** page.
2. Tap **Search a reference, item or amount** and type.
3. Or tap **To pay**, **Part paid**, **Paid** or **Cancelled**. Tap **All** to see everything again.

An amount finds a sale only if it is the whole amount, the amount left, or the amount paid.

**What happens next:** the list shows only the sales that fit. The boxes at the top still count all the sales.

**To undo it:** empty the search box and choose **All**.

### Open one sale

**On the web**

1. On the customer's **Sales** page, press the sale.
2. Read the top. It shows what is still to pay, or **Paid in full**. Under it you see whether the sale was ordered, invoiced and paid.
3. Under **What happened**, read each step and its time.
4. Press **View order**, **View invoice** or **View receipt** to open that paper.

**On the phone**

1. On the customer's **Sales** page, tap the sale.
2. Read the top. It shows the amount and how much is still to pay, or **Paid in full**.
3. Under **What happened**, read each step and its time.
4. Tap **View order**, **View invoice** or **View receipt** to open that paper.

**What happens next:** nothing changes, and the customer is not told.

**To undo it:** there is nothing to undo.

### See a sale in the chat

**On the web**

1. Open the sale.
2. Press **See in chat**. The customer's chat opens at the message about this sale. If nothing about the sale was sent in the chat, it opens at the end.

**On the phone**

1. Open the sale.
2. Tap **See in chat**. The chat opens at the message about this sale. If the button is grey, nothing about the sale was sent in the chat.

**What happens next:** you are back in the customer's chat.

**To undo it:** go back to return to the sale.

### Download all the papers of a sale

**On the web**

1. Open the sale.
2. Press **Download all**. One PDF opens, with the order, the invoice and the receipts, each on its own page.
3. Save it or print it from there.

**On the phone**

1. Open the sale.
2. If **Download all** is at the bottom, tap it. If another button is there, tap the three dots at the top, then **Download all**.

**What happens next:** the PDF opens. Nothing is sent to the customer.

**To undo it:** there is nothing to undo.

### Send the invoice, or remind the customer to pay

This sends a message to the customer. It cannot be taken back.

**On the web**

1. Open the sale. The first button depends on what is needed.
2. If the invoice was made but not sent, press **Send invoice**. A box shows what is left to pay. Press **Send invoice**.
3. If the invoice was sent and is not fully paid, press **Remind them**. A box asks if you want to send it again. Press **Send again**.
4. If the order has no invoice, press **Invoice this order**. A box shows what is left to pay. Press **Send the invoice**.

**On the phone**

1. Open the sale. The button at the bottom depends on what is needed.
2. If the invoice was made but not sent, tap **Send invoice**. The phone shows what is left to pay. Tap **Send invoice**.
3. If the invoice was sent and is not fully paid, tap **Remind them**. The phone asks if you want to send it again. Tap **Send again**.
4. If the order has no invoice, tap **Invoice this order**. The phone shows what is left to pay. Tap **Send the invoice**.

**What happens next:** the customer gets the invoice, with what is due and a way to pay. The sale shows the invoice under **What happened**.

**To undo it:** a message cannot be taken back. If the invoice is wrong, open it and void it, or amend it.

## Every setting

There is nothing to set up on this page.

## Messages it sends

Looking at sales sends nothing. Only these send something to the customer:

- **Send invoice** and **Invoice this order**: the customer gets the invoice.
- **Remind them**, and **Send again** on the invoice's own page: the customer gets the same invoice again.

## If something goes wrong

### I can't see Sales in the customer's menu

Your role does not include seeing invoices or looking after orders. Ask an owner to change it.

### It says "No sales yet", but the customer ordered

- The order has not been accepted yet. An unpaid order counts as a sale only after you accept it.
- The order was declined, or nobody answered it in time. Those are not sales.
- The customer used another phone number or another name. That order is under a different customer.
- It was a question or a request for a price, not an order.

### The amount owed is different from the amount at the top of the chat

The line at the top of the chat, such as "Owes ₦5,500.00 on 1 invoice", counts only invoices. **Still owed** on the Sales page also counts accepted orders that have no invoice. The Sales page is the full amount.

### The customer paid, but it still says To pay

The payment has not been recorded. If they paid cash or sent a transfer, record the payment on the invoice or match it in Money. Then open the sale again.

### There is no Send invoice or Remind them button

- Your role cannot send invoices. An owner, an admin or a shift manager can.
- The sale is paid in full or cancelled, so there is nothing to ask for.

### I can't make an invoice for the order

| What it says | What it means and what to do |
| --- | --- |
| "is not a sale yet" and "accept it first" | Accept the order, then make the invoice. |
| "has its invoice already" and a number | Send that invoice again instead. |
| "is paid in full: there is nothing to invoice" | Nothing is left to pay. |
| "was cancelled" | A cancelled order cannot be invoiced. |
| "'s customer has no phone number or email to send an invoice to" | There is nowhere to send it. Call or message the customer another way. |
| "Invoice" and a number "made but not sent" | It is saved. Press **Send invoice** on the sale to try again. |

### It says "not found" or "no such customer conversation"

The sale or the chat is not there. Go back to **Chat**, open the customer again and choose **Sales**.

### A search finds nothing

You see "No sale matches" and your words. Check the spelling, choose **All**, and try the order number. For an amount, type the whole amount, such as 9500.

## What it does not do

- It does not list customers side by side. You see one customer at a time.
- It does not show sales you made without knowing the customer, such as a cash sale at the counter with no name.
- It cannot change an order, a price or a payment. Open the order or the invoice to do that.
- It cannot send the papers to the customer. **Download all** saves them for you.
- It does not add up sales for a week or a month. It lists them under each month.

## Questions people ask

**Can my cashier see what a customer owes?** Yes. A cashier can see it but cannot send an invoice or a reminder.

**Are cancelled orders in the total?** No. They show in the list with a line through the amount, and they are not in **Sold**.

**Will the customer know that I looked?** No.

**Can the customer see their own sales?** Yes, their own orders with you. In the Taskiem app they open their chat with you and choose **Sales** in the menu. In a browser they open the tools in the chat and choose **Your orders**.

**What is "Their credit with you"?** Money of theirs you are holding, for example when they paid the same thing twice.

**Can I see this for a customer who has never chatted with me?** On the phone, yes. Open one of their orders and tap **Sales to** and their name.

**Where are the sales of a business I am linked with?** In your chat with that business, under **Sales**.

**How do I print one sale?** Open it, choose **Download all**, and print the PDF.

## Related

- Chatting with customers (`orders/chatting-with-customers`): opening a customer's chat and writing to them.
- One order (`orders/one-order`): everything on an order's own page.
- Accepting and declining orders (`orders/accepting-and-declining`): an order becomes a sale when you accept it.
- Cancelling and refunds (`orders/cancelling-and-refunds`): what happens to money already paid.
- Send an invoice (`invoices/send-an-invoice`): making, sending and changing invoices.
- Chatting with a business (`linked/chatting-with-a-business`): sales to a business you are linked with.

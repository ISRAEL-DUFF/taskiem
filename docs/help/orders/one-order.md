---
id: orders/one-order
title: One order
area: orders
also_called: [open an order, order details, view an order, order page, order card, find an order, customer's phone number on an order, mark an order paid, cash order, invoice an order, undo a match]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontOrders.tsx, web/src/pages/OrderNext.tsx, web/src/pages/SaveAfter.tsx, web/src/pages/Saved.tsx, web/src/pages/Sales.tsx, web/src/pages/ChatPageOrderCard.tsx, web/src/lib/orders.ts, web/src/lib/saved.ts, web/src/lib/pageorder.ts, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, mobile/lib/chat/sales.dart, mobile/lib/chat/saved_one.dart, api/server.go, api/auth.go, api/storefront_orders.go, api/customer_app.go, api/matching.go, api/sales.go, api/order_finish.go, api/chat_order_paid.go, api/chat_order_steps.go, api/chat_actions.go, engine/storefront/matched.go, engine/storefront/orders.go, engine/lang/messages/en.json]
verified: 983da2648
---

# One order

## What it is

Every order has its own page. It shows what the customer wants, where the order has got to, whether it is paid, and who the customer is. From there you can call the customer, move the order on or cancel it.

The same order also shows as a small card in your chat with Taskiem once you have accepted it. The card changes by itself as the order moves on.

## When to use it

- You want to read an order before you accept it.
- You want to call the customer or find their address.
- A customer paid you in cash and you want the order to say so.
- Money was matched to the wrong order and you want to take it off.
- You want to send the customer an invoice for the order.

## Words you will see

- **Order number**: the letters and numbers that name an order, such as AD-3HZ8YY. An order from a linked business starts with P, such as P-7KM2QX.
- **Status**: where the order is now, such as **New**, **Waiting for payment**, **Accepted**, **Paid**, **With a rider**, **Completed**, **Cancelled**, **Refund due** or **Refunded**.
- **Fulfilment**: how the customer gets the order. **Pickup** means they collect it. **Delivery** means it is taken to them.
- **No online payment**: the customer was not asked to pay online for this order, and it is not marked paid. When part of the money is matched to it, the line says "₦5,000 paid, ₦2,500 still to pay" instead, with the order's own amounts.
- **Pays when ordering**, **Pays after you accept**, **Pays at the door**: when the customer is meant to pay.
- **Payment expires**: when the customer's link to pay stops working.
- **Decided**: when the order was accepted or declined, and by whom. If Taskiem's own steps wrote it down, no name shows.
- **Workflow**: the steps Taskiem carries out by itself for the order, such as telling the customer.
- **Money matched** (on the phone, **Money**): payments that Taskiem or a person has counted for this order.
- **Undo the match**: take that payment off this order.
- **Details hidden**: the customer's name, phone, email and address are partly covered, for example "A•••" and "•••4501".

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders** and press the order's number (on the board, the customer's name). For older orders, press **All customer orders**, pick what to see under **Show**, and press the order.
- **Phone:** tap the **Orders** tab at the bottom, then tap the order in any list. Older orders are under **Older orders**, then **From customers**.
- **Chat:** in your chat with Taskiem, type `order` and the number, for example `order AD-3HZ8YY`. You can also ask by name: `where is Amaka's order`.

## Who can use it

An owner, an admin, a shift manager and a cashier can open orders. So can anyone given a role of your own making that includes looking after orders. Someone who works only at certain places (branches) can open only those places' orders.

Some things on the page need more:

| To do this | Who can |
| --- | --- |
| See the customer's full name, phone, email and address | An owner, or a role of your own making that may see personal data |
| Save the customer for next time | An owner, or a role of your own making that may see personal data and change saved things |
| Undo a match | An owner, an admin or a shift manager |
| Mark an order paid in cash | Anyone who looks after orders |
| Mark an order paid by a bank transfer | An owner, an admin or a shift manager |
| Invoice an order | An owner, an admin or a shift manager |

Other members of staff cannot open orders. On the web they see "You cannot work the orders here. Ask an owner or a manager for the access." On the phone they see "No orders for you here".

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**.

Your shop page, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### Open an order and read it

**On the web**

1. In the menu, choose **Orders**.
2. Press the order's number. On the board, press the customer's name, and the order opens beside the board.
3. At the top you see the total, the status, how it is paid, the customer and when it came.
4. Under **Details** you see the items with their prices, the delivery price, the total, pickup or delivery, payment, any note, and who decided it.
5. Under **Customer** you see who ordered.

The page brings itself up to date while you have it open.

**On the phone**

1. Tap the **Orders** tab, then tap the order.
2. The customer and the total are at the top. Below them is where the order has got to: **Ordered**, **Accepted**, and so on.
3. **What they ordered** lists the items and the total.
4. **Money** lists payments counted for the order, if there are any.
5. **About this order** has the note, pickup or delivery, and when it was ordered and decided.

To bring the page up to date, pull it down.

**In chat**

1. In your chat with Taskiem, type `order` and the number, for example `order AD-3HZ8YY`.
2. Taskiem answers with the status, the items, pickup or delivery, the total, the customer (partly hidden) and when it came.

**What happens next:** reading an order changes nothing, and the customer is not told.

**To undo it:** there is nothing to undo.

### Use the order's card in chat

After you accept a customer's order, its card comes into the chat with Taskiem of the people who look after it. There is one card for each order, and it changes as the order moves on.

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Find the card. It shows the order number, where the order is (such as **To collect**, **Needs a rider** or **On the way**), the total, the customer's first name, the items and how it is paid.
3. Press the button on the card for the next step, such as **It's ready** or **Give to a rider**. The customer may be told, so press it only when it is true.
4. For more, press the three dots on the card. **Open the order** opens the order's own page. **Cancel order** is there too while no rider has the order.

**On the phone**

1. Open your chat with **Taskiem**.
2. Find the card. It shows the same things as on the web.
3. Tap the button for the next step. The customer may be told.
4. For more, tap the three dots, then **Open the order** or **Cancel order**.

If the order is to be collected from a place with no address, the card says so and an owner or admin can tap **Add address**. The customer is then told where to come.

**In chat**

The card is itself in chat. You cannot ask for it by typing: `order AD-3HZ8YY` answers in words, not with the card. In WhatsApp or Telegram there is no card. You get a message with a button for the next step.

**What happens next:** the same card changes to the new step. A second card does not come.

**To undo it:** opening the order changes nothing. Steps you take from the card, such as **It's ready**, are explained in Moving an order on.

### See the customer's full details

Each time someone shows a customer's details, it is written in your business's audit log (the list of who did what).

**On the web**

1. Open the order.
2. Under **Customer**, press **Show customer's details**. The name, phone, email, address and message show in full.

If you may not see them, there is no button. The page says "The customer's details are hidden. Someone who may see personal data can show them."

**On the phone**

1. Open the order.
2. At the top, beside **Details hidden**, tap **Show**.

**In chat**

You cannot show the full details in chat. Taskiem always covers part of the name and phone there. Open the order on the web or the phone.

**What happens next:** the details stay in full until you leave the page. The customer is not told.

**To undo it:** leave the page and they are hidden again. The line in the audit log stays.

### Call or write to the customer

**On the web**

1. Open the order and press **Show customer's details**.
2. Press the phone number to call it, **WhatsApp** to write there, or the email address to write an email. If they shared their place, press **Open the map**.

**On the phone**

1. Open the order and tap **Show** beside **Details hidden**.
2. Tap **Call**, **WhatsApp**, **Email** or **Map**. Only the ones the customer gave you show.

**In chat**

You cannot do this from the chat with Taskiem. Open the order on the web or the phone.

**What happens next:** your own phone, WhatsApp, mail or map opens. What you write there is sent from your own account, not by Taskiem.

**To undo it:** a message or call you have made cannot be taken back.

### Write to a customer who ordered in the Taskiem app

This shows only when the customer ordered in the Taskiem app. Anyone who looks after orders can do it.

**On the web**

1. Open the order.
2. Under **Chat with them**, press **Write to them in the app**.
3. Write your message in the conversation that opens.

**On the phone**

1. Open the order.
2. Tap **Write to them in the app**.
3. Write your message in the conversation that opens.

**In chat**

You cannot start it from the chat with Taskiem. Open the order on the web or the phone.

**What happens next:** the conversation is kept in your chats. The customer sees your message in the Taskiem app, with their order.

**To undo it:** opening the conversation sends nothing.

### Mark an order paid in cash

You do this in the chat with Taskiem, not on the order's page. Do it only when you have the money. Taskiem makes a receipt.

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `order`, the order number and `paid cash`, for example `order AD-3HZ8YY paid cash`.
3. Taskiem shows the amount and part of the customer's name, and asks you to confirm. Press **Yes**. You see "AD-3HZ8YY is paid: ₦9,500 in cash." To stop, press **Cancel**.

**On the phone**

1. Open your chat with **Taskiem**.
2. Type `order AD-3HZ8YY paid cash` with your order's number.
3. Tap **Yes**.

**In chat**

1. Type `order AD-3HZ8YY paid`. Taskiem asks "How was AD-3HZ8YY paid (₦9,500)?"
2. Tap **Cash**, then **Yes**.

**What happens next:** a customer who ordered in a WhatsApp chat or in the Taskiem app is sent the receipt. The order becomes **Paid** for its whole amount, and the payment shows on the order as "marked paid in cash in the chat". If the customer was not asked to pay online, the page's payment line now says **Paid in cash**.

**To undo it:** tap **Undo** under Taskiem's answer, or type `undo cash AD-3HZ8YY`. You see "Undone: AD-3HZ8YY is not paid, and the cash is taken back." A customer who was sent the receipt is told that it was voided. **Undo the match** on the order's page does the same. It cannot be undone once the order has moved on.

### Mark an order paid by a transfer that came in

This works when Taskiem has already seen the transfer come in, for the exact amount of the order. It does not take your word that money was sent.

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `order`, the order number and `paid transfer`, for example `order AD-3HZ8YY paid transfer`.
3. Taskiem shows the transfer it found and when it came in. Press **Yes** to use it, or **Cancel**.

**On the phone**

1. Open your chat with **Taskiem**.
2. Type `order AD-3HZ8YY paid transfer` with your order's number.
3. Tap **Yes** to use the transfer Taskiem shows, or **Cancel**.

**In chat**

1. Type `order AD-3HZ8YY paid`, then tap **Transfer**.
2. Tap **Yes** to use the transfer Taskiem shows, or **Cancel**.

**What happens next:** the order becomes paid and the transfer shows on its page. If your business asks for a second person's yes, you see "Sent for a second OK before AD-3HZ8YY counts as paid."

**To undo it:** open the order and press **Undo the match**, while the order has not moved on.

### Undo a match

Do this when a payment was counted for the wrong order.

**On the web**

1. Open the order.
2. Under **Money matched**, press **Undo the match**. A box says the order goes back to unpaid, and the money waits to be matched again. Cash you marked for the order is taken out of your records instead.
3. Press **OK**. You see "Match undone", and the payment is marked **Undone**.

**On the phone**

1. Open the order.
2. Under **Money**, tap **Undo the match**.
3. The phone asks "Undo this match?" Tap **Undo the match**, or **Keep it** if you changed your mind.

**In chat**

If you matched the money from its card in your chat with Taskiem, tap **Undo** beside "Matched to order". If you typed `paid transfer`, there is no **Undo** in chat: open the order on the web or the phone. Cash marked in chat is undone in chat, with **Undo**.

**What happens next:** the order is unpaid again. If the customer paid in parts, only the part you took off goes. The order is unpaid when what is left does not cover it, and it asks for the rest. A customer who was sent a receipt for it is told that the receipt was voided. The money is still yours. It waits to be matched to the right order or invoice.

**To undo it:** match the money to the order again. In the chat with Taskiem, type `order`, the order number and `paid transfer`, check the amount and time it shows, and tap **Yes**.

### Send an invoice for an order

This sends the customer a message with the invoice. The invoice is for what is left to pay.

**On the web**

1. In the menu, choose **Chat**, then the customer.
2. Press the three dots at the top, then **Sales**, and open the sale for this order.
3. Press **Invoice this order**. It shows only when the order counts as a sale, has something left to pay and has no invoice yet.
4. A box shows what is left to pay. Press **Send the invoice**.

The order's own page has no button for this.

**On the phone**

1. Open the order.
2. Tap the three dots at the top, then **Invoice this order**. It shows only when the order counts as a sale, has something left to pay and has no invoice yet.
3. The phone asks you to confirm. Tap **Send the invoice**.

If an invoice was made but could not be sent, the three dots show **Send invoice** instead.

**In chat**

You cannot invoice an order from the chat with Taskiem.

**What happens next:** you see the invoice number and "sent", for example "Invoice INV-0004 sent". If it could not be sent, you see that it was made but not sent, and why.

**To undo it:** a sent invoice cannot be called back.

### Save the customer for next time

You are offered this on a customer's first order with you, if they are not saved already.

**On the web**

1. Open the order and find the line that offers to save them, for example "Save Bola Ade for next time".
2. Press **Save**. You see "Saved as @bola-ade". That short name is how you call them up later.

**On the phone**

1. Open the order and find the line that offers to save them.
2. Tap **Save**. You see the short name they were saved as.

**In chat**

You cannot do this from the order in chat.

**What happens next:** they are kept in your business's saved things with their phone, email and address. Everyone in your business can see saved things.

**To undo it:** on the web, open **Settings**, **Secrets & settings**, then **Saved accounts**, find them and press **Remove**. On the phone, open **Saved things** in Settings, open them and tap **Remove**.

### Open the linked order

An order from a linked business has more to it: their prices, changes and delivery. That is on its own page.

**On the web**

1. Open the order.
2. Under **From a linked business**, press **Open the linked order**.

**On the phone**

1. Open the order.
2. Beside the linked business, tap **Open**.

**In chat**

You cannot open it from the chat with Taskiem.

**What happens next:** the linked order opens. Nothing is changed or sent.

**To undo it:** there is nothing to undo.

### See the steps Taskiem took

**On the web**

1. Open the order.
2. Under **Details**, beside **Workflow**, press **See where the workflow is**. A page shows each step Taskiem did for this order. If it says **Not started yet**, there is nothing to see.

If your role does not include this page, you see only **Started**. Ask an owner or an admin to look.

**On the phone**

The phone shows only **Started** or **Not started yet**, under **About this order**. Use the web to see the steps.

**In chat**

You cannot see the steps in chat.

**What happens next:** looking changes nothing. The page that opens may have a button to stop the steps. Do not press it to cancel an order: use **Cancel order** on the order itself.

**To undo it:** there is nothing to undo.

## Every setting

There is nothing to set up for one order's page.

## Messages it sends

- Reading an order, showing the customer's details, saving the customer or undoing a match tells the customer nothing.
- **Invoice this order** sends the customer the invoice.
- **Cancel order** and most steps that move the order on tell the customer.

Every message is listed in What customers are told.

## If something goes wrong

### I can't see the order or the button

- "You cannot work the orders here. Ask an owner or a manager for the access." (web) or "No orders for you here" (phone): your role does not include orders. Ask an owner to change it.
- "Orders is not turned on for your business.": an owner turns it on in Settings, under **What your business uses**.
- "not found" on the order's page: the number is wrong, or the order is another business's or another place's.
- "There is no order" and the number, in chat: check the number.
- No **Show customer's details**: your role may not see personal data. Ask an owner.
- No **Cancel order**: the order is not accepted yet, is finished, or a rider has it.

### Marking an order paid was refused

| What it says | What to do |
| --- | --- |
| "AD-3HZ8YY is already paid." | Nothing to do. |
| "AD-3HZ8YY can't be marked paid now", and its status | The order is in a step where this cannot be done, or it is finished. Open it to see. |
| "No transfer of ₦9,500 has come in yet for AD-3HZ8YY. When it comes, it is matched to the order." | Taskiem has not seen the money. Check your bank. A transfer of a different amount is not offered here. |
| "Only someone who manages" your business's "money can match a transfer to an order. You can mark it paid in cash." | Ask an owner, an admin or a shift manager. Do not mark a transfer as cash. |
| "AD-3HZ8YY changed since, so nothing was done." | Look at the order again, then start again. |
| "That can't be undone now: AD-3HZ8YY has moved on, or the cash was taken back already." | Open the order to see where it is. If the money must go back, cancel and refund the order. |

### Undo the match was refused

- The order "went on with this payment": Taskiem has already done things because the order was paid. Cancel or refund the order instead.
- The order "was waiting for its checkout payment, which this payment completed": cancel or refund the order instead.
- The order "has moved on" and "cannot go back to unpaid": it is too late to undo.
- There is no **Undo the match**: it is too late to undo, or your role does not include it.

### The invoice was not made or not sent

- "is not a sale yet": accept the order first.
- "was cancelled" or "is paid in full: there is nothing to invoice": there is nothing to ask for.
- "has its invoice already" and a number: open that invoice.
- "customer has no phone number or email to send an invoice to": ask the customer for one and send the bill yourself.
- "its invoice is raised from your chat with them": it is a linked business's order. Do it in your chat with that business.
- "could not be sent just now: send it from the sale": try **Send invoice** again later.

### The customer could not be saved

- "This customer is saved already as" and a name: nothing to do.
- "That name is taken: choose another.": type a different short name.
- "This customer's details are gone, so there is nothing to save.": the order no longer holds their details.
- "This order is from a business linked with yours: it is in your links, not your saved things.": find them in your linked businesses.

### I can't write to them in the app

"This order was not made in the Taskiem app, so there is no app conversation to open.": call or write to them another way.

## What it does not do

- You cannot change the items, the total or the address of a customer's order on this page.
- The page has no button to mark an order paid. That is done in the chat with Taskiem.
- The web has no button to invoice an order.
- Taskiem cannot tell that you were given cash. Someone has to say so.
- `order` with `paid transfer` cannot use a transfer of a different amount.

## Questions people ask

**How do I get the customer's phone number?** Open the order and press **Show customer's details** (web) or **Show** (phone). If you do not see it, ask an owner.

**Why is the customer's name covered with dots?** To protect their personal details. Showing them is written in the audit log.

**The customer paid me cash. How do I record it?** In the chat with Taskiem, type `order AD-3HZ8YY paid cash` with your order's number, then **Yes**.

**I marked the wrong order paid. What now?** Tap **Undo** under Taskiem's answer, or type `undo cash` and the order number.

**What does "No online payment" mean?** The customer was not asked to pay online, and the order is not marked paid. Once you mark it paid in cash, the line says **Paid in cash**.

**Can my cashier see customers' addresses?** Not with the cashier role. An owner can make a role that may see personal data.

**Can my cashier mark an order paid?** Yes, in cash. Not by transfer.

**Does the customer know when I open their order?** No.

## Related

- Accepting and declining orders (`orders/accepting-and-declining`): answering a new order.
- Moving an order on (`orders/moving-an-order-on`): ready, given to a rider, collected and delivered.
- Cancelling and refunds (`orders/cancelling-and-refunds`): stopping an order and sending money back.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.
- The Orders page (`orders/orders-page`): the lists and filters.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): changing an order and agreeing a price.

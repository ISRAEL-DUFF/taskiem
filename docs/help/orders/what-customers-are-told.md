---
id: orders/what-customers-are-told
title: What customers are told
area: orders
also_called: [customer messages, order messages, order notifications, text messages to customers, SMS to customers, order status page, track my order, where is my order, order updates, customer did not get a message]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [orders]
on: [web, phone, chat]
sources: [api/voice_commands.go, mobile/lib/voice/voice_customers.dart, mobile/lib/screens/you.dart, api/chat_order_steps.go, engine/lang/messages/en.json, engine/storefront/orders.go, engine/storefront/steps.go, engine/storefront/shares.go, engine/storefront/matched.go, engine/storefront/refunds.go, engine/storefront/transfers.go, engine/storefront/refund_payment.go, engine/storefront/removed.go, engine/dispatch/dispatch.go, engine/dispatch/door.go, engine/dispatch/said.go, engine/sender/sender.go, engine/publicweb/status.go, engine/publicweb/changes.go, engine/publicweb/orderrate.go, engine/publicweb/ordertransfer.go, engine/publicweb/templates/kitchen/status.html, engine/publicweb/templates/shared/base.html, engine/publicweb/templates/shared/shop.html, api/order_batch.go, api/pickup_from.go, api/order_drafts.go, api/order_buttons.go, api/order_refund_due.go, api/storefront_bookings.go, api/voice_customers.go, api/ratings.go, api/bills.go, engine/access/access.go, web/src/pages/OrderCard.tsx, web/src/pages/Voice.tsx, mobile/lib/voice/voice_settings.dart, mobile/lib/chat/rating.dart, templates/library/storefront-order.json, templates/library/storefront-one-product.json, templates/library/storefront-quote.json, templates/library/storefront-enquiry.json, templates/library/storefront-callback.json, templates/library/storefront-hire.json, templates/library/storefront-space.json]
verified: 498722b4b
---

# What customers are told

## What it is

Taskiem tells your customers about their order for you: that you accepted it, how to pay, when it is ready, when it is on its way, and if their money is coming back. You do not write these messages. They go when you or a rider moves the order on.

A customer who ordered on your page also has an order page of their own. It opens after they order and shows where the order is.

This page lists each message, word for word in English, with when it goes and how it reaches the customer.

## When to use it

- You want to know what your customer reads when you press a button.
- A customer says they were not told something.
- A customer asks "where is my order?"
- You are a customer and you are waiting for news of your order.

## Words you will see

- **Order number** or **Reference**: the letters and numbers that name an order, such as AD-3HZ8YY.
- **Text message**: an SMS to the customer's phone number. It begins with your business's name.
- **Order page**: the page a customer sees after ordering on your page. It has the order number and where the order is.
- **Pickup**: the customer collects the order. **Delivery**: it is taken to them.
- **Quote**: a price you send for something the customer asked for.
- **Deposit**: part of the price, paid first.
- **I answer in**: the setting for the language customers are told in.

## Where to find it

Taskiem sends these messages by itself. There is no page where you write or change their words, and an order's page does not list the messages that were sent.

- **Web:** for a customer who ordered in a chat, open **Chat** and then the customer's conversation. The messages are there. The language is in **Settings**, **Secrets & settings**, **Voice**, **Languages**.
- **Phone:** for a customer who ordered in a chat, open the customer's conversation in your chats. To choose the language, tap the microphone in the middle of the bar at the bottom, then **Settings**, **Languages**. If you have no microphone there, use the web.
- **Chat:** type `order` and the order number in your chat with Taskiem to see where the order is.

## Who can use it

Every customer with an order is told. Owners, admins, shift managers and cashiers send these messages when they move an order on. So do riders. An owner or an admin can change the language.

How a customer hears depends on how they ordered:

| How they ordered | How they are told |
| --- | --- |
| On your page, and gave an email address | Email. If the email cannot be sent, a text message |
| On your page, with only a phone number | Text message |
| In a WhatsApp chat with you | In that chat |
| In the Taskiem app | On the order's card in their chat with you. It changes as the order moves on. Some news also comes as a message there |
| A business linked with yours | In Taskiem |

Your shop page, text messages, email, WhatsApp and the Taskiem app for customers may not be on yet for every business.

## How to

### Know what a customer was told

**On the web**

1. In the menu, choose **Orders** and press the order's number (on the board, the customer's name).
2. Look at the status at the top.
3. Find that status in the tables under Messages it sends on this page. It gives the words the customer was sent.
4. If the customer ordered in a chat, open their conversation in **Chat** to read the message itself.

**On the phone**

1. Tap the **Orders** tab and tap the order.
2. Look at the status, then find it in the tables under Messages it sends on this page.
3. If the customer ordered in a chat, open their conversation in your chats to read the message itself.

**In chat**

1. In your chat with Taskiem, type `order` and the order number.
2. Taskiem says where the order is. Find it in the tables under Messages it sends on this page.

**What happens next:** looking tells the customer nothing.

**To undo it:** there is nothing to undo.

### Choose the language customers are told in

Only an owner or an admin can do this. Languages other than English may not be on yet for every business. The same setting is the language Taskiem answers your business in. It can be English, or a language you have turned on: Pidgin, Yoruba, Hausa or Igbo.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Voice**.
2. Open **Languages**. Turn on the language if it is not on.
3. Under **I answer in**, choose the language.

**On the phone**

1. Open your **You** page, tap **Voice**, then **Languages**. Turn on the language if it is not on.
2. Tap **I answer in** and choose the language.

**In chat**

You cannot choose the customers' language from chat.

**What happens next:** new messages go in that language.

**To undo it:** choose the old language again. Messages already sent stay as they were.

### If you are a customer: see where your order is

**On the web**

1. Open the order page you saw after you ordered. If you kept the page or its link, use that. It works without an account.
2. Read the line at the top, such as "Your order was accepted". Below it are your order number, what you ordered, the total, and where to collect it or where it is going.
3. To ask something, use **WhatsApp** or **Call** under **Questions?**, if the business gave them.

**On the phone**

If you ordered on the business's page, open the same order page in your phone's browser. If you ordered in the Taskiem app, open your chat with the business. The order's card shows where it is.

**In chat**

If you chat with the business on WhatsApp or in the Taskiem app, ask "Where is my order?" If the business has this turned on, you get an answer at once with where your order is, the total and what is paid, often with a link to track it. If not, the business answers you.

**What happens next:** looking changes nothing.

**To undo it:** there is nothing to undo.

### If you are a customer: pay from your order page

You pay real money here. Check the business's name, the order number and the amount first. Never give anyone your card PIN or a one-time code.

**On the web**

1. Open the link in the message that says your order is accepted, or your order page.
2. To pay by card, press the button that says **Pay** and the amount. The business's payment page opens.
3. To pay by bank transfer, press **Pay by bank transfer** or **Pay by bank transfer instead**, if it is there. You get an account number, a bank, an amount and the time it stops working. Send exactly that amount before that time.
4. If the account number has run out, press **Get a new account number**.

**On the phone**

Open the same link in your phone's browser and follow the same steps.

**In chat**

If you ordered in a chat, the message with your order has the link, or says how you pay.

**What happens next:** the page changes when your payment arrives. If you do not pay before the time on the page, the order closes.

**To undo it:** a payment cannot be undone from the page. Contact the business.

### If you are a customer: answer when prices have changed

Sometimes the business's prices change just as you order. You are asked to say yes or no within a day.

**On the web**

1. Open the link in the message, or your order page. It says "Prices have changed" and gives the new total.
2. Press **Confirm new total** to go on, or **Cancel** to stop the order. If nothing you chose is left, you can only cancel.

**On the phone**

Open the same link in your phone's browser and press **Confirm new total** or **Cancel**.

**In chat**

This is answered on the order page, not by replying.

**What happens next:** if you confirm, your order goes on at the new total. If you cancel, it stops.

**To undo it:** you cannot change your answer. Order again, or contact the business.

### If you are a customer: confirm an order the business wrote for you

When you order by writing in a chat, the business may send your order back to you to check.

**On the web**

1. In your chat with the business in the Taskiem app, read the items, the delivery or pickup, and the total.
2. Press **Confirm**. If you see **Confirm and pay**, it confirms the order and takes you to pay.

**On the phone**

1. Open your chat with the business and read the order.
2. Tap **Confirm** or **Confirm and pay**.

**In chat**

On WhatsApp, tap **Confirm** or **Confirm and pay** under the message, or reply `YES`. If you are asked which shop you will pick up from, reply with the shop's number. If something is wrong, write what to change instead.

**What happens next:** you get your order number, the items, the total and how to pay. If the order changed after it was sent to you, you get "Thanks, we'll get back to you shortly." and the business answers you.

**To undo it:** there is no button to take back your yes. Write to the business.

### If you are a customer: rate your order

**On the web**

- If you ordered on the business's page and a rider brought it, open the link in the message, or your order page. Under **How was the delivery?** press 1 to 5. 1 is poor and 5 is very good. You can do this for 14 days. You can rate once.
- If you ordered in the Taskiem app, press **Rate your order** on the order's card. Give stars to each item and to the business. You can add words. You can do this for 30 days after it arrives.

**On the phone**

Use the same link in your phone's browser, or tap **Rate your order** in your chat with the business in the Taskiem app. In the app you are also asked "How was your order?" about a day after it arrives.

**In chat**

You cannot rate by replying to the message. Open the link.

**What happens next:** the business sees the rating.

**To undo it:** a rating on the order page cannot be changed. A rating in the Taskiem app can be changed for 30 days.

## Every setting

### I answer in

- **What it does:** sets the language of the messages to your customers, and the language Taskiem answers your business in.
- **Choices:** English, and any of Pidgin, Yoruba, Hausa and Igbo that is turned on.
- **Starts as:** English.
- **When you change it:** new messages go in that language. Messages already sent stay as they were.
- **Who can change it:** an owner or an admin.
- **Where:** on the web, **Settings**, **Secrets & settings**, **Voice**, **Languages**. On the phone, your **You** page, **Voice**, **Languages**.

### Answer their own questions at once

- **What it does:** when a customer asks in a chat where their order is or what they owe, Taskiem answers from that customer's own records.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** turned off, a customer's question waits for someone at your business to answer it.
- **Who can change it:** an owner or an admin.
- **Where:** on the web, **Settings**, **Secrets & settings**, **Voice**, under **Customers’ voice notes**. On the phone, your **You** page, **Voice**, **Customers’ voice notes**.

There is no setting to change the words of a message, or to stop one message and keep the others.

## Messages it sends

In these messages AD-3HZ8YY is the order number and the names and amounts are examples. A text message begins with the business's name.

### When the order comes in

A customer who orders on your page is not sent a message then. Their order page says "Order received" and that you will confirm.

| When | What the customer is told |
| --- | --- |
| Prices changed as they ordered | "Prices have changed since you sent AD-3HZ8YY. The total is now ₦11,000. Confirm or cancel within a day:" and a link. If something is gone, it says "No longer available:" and its name |
| They sent a question from your page | "We have your question (AD-3HZ8YY) and will reply soon." |
| They asked you to call them | "Thank you. We will call you back soon (AD-3HZ8YY)." |

### When you accept or decline

| When | What the customer is told |
| --- | --- |
| Accepted, nothing to pay online now, delivery | "Your order AD-3HZ8YY is confirmed. We will deliver it soon." |
| Accepted, nothing to pay online now, pickup | "Your order AD-3HZ8YY is confirmed. We will text you when it is ready to collect." |
| Accepted, and they pay after you accept | "Your order AD-3HZ8YY is accepted. Pay ₦9,500 here within a day:" and a link |
| Declined, or nobody answered within 24 hours | "Sorry, we cannot take your order AD-3HZ8YY." |
| Declined, and they had paid | "Sorry, we cannot take your order AD-3HZ8YY. Your payment of ₦9,500 will be refunded." |

### When they pay, or do not pay

| When | What the customer is told |
| --- | --- |
| Their payment after you accepted came in, delivery | "Payment received for AD-3HZ8YY. We will deliver it soon." |
| Their payment after you accepted came in, pickup | "Payment received for AD-3HZ8YY. We will text you when it is ready to collect." |
| They did not pay the link in time | "The payment link for AD-3HZ8YY has expired, so the order is cancelled. You are welcome to order again." |
| They were to pay while ordering, and did not pay in time | "Your order AD-3HZ8YY was not paid in time, so it is closed. You are welcome to order again." |
| They were to pay online, and you have no way to take the money | "Sorry, AD-3HZ8YY cannot go ahead: we cannot take payment online yet. Contact us directly to pay." |
| They paid only part before the time ran out | "Your order AD-3HZ8YY was not paid in full in time, so it is cancelled. The ₦3,000 you paid will be sent back to you." |

If you mark an accepted order paid in cash and it was not waiting for a payment, no message is sent.


### Receipts

Taskiem makes a receipt for each payment it counts on an order. It sends the receipt only to a customer who ordered in the Taskiem app, or in a chat on WhatsApp.

| When | What the customer is told |
| --- | --- |
| A payment is counted, or you mark the order paid in cash | "✓ Paid. We received" the amount, with a link to the receipt. In the Taskiem app it is a card |
| You undo that payment | "Receipt", its number, "was voided: the payment was undone." |

A customer who ordered on your page is not sent the receipt.

### When it is ready, on its way and delivered

| When | What the customer is told |
| --- | --- |
| You mark a pickup order ready, or press **Tell them it's ready** | "Ada's Kitchen: your order AD-3HZ8YY is ready at 14 Allen Avenue, Ikeja." If you have given no address, only that it is ready |
| You mark a pickup order ready, and only its deposit was paid | The same words, then "₦4,750 is left to pay:" and a link. With no way to pay online: "₦4,750 is left to pay when you collect it." |
| You mark a delivery order ready, and only its deposit was paid | "Your order AD-3HZ8YY is ready to go out. ₦4,750 is left to pay:" and a link |
| You add the address of a place after customers were left without one | "Collect your order AD-3HZ8YY from" and the place |
| You close the place they were to collect an accepted order from | The same words, with your main place's address |
| You deliver it yourself | "Your order AD-3HZ8YY is on its way." |
| A rider picks it up | "Your order AD-3HZ8YY is on its way with Musa (0803 000 0000)." This gives the rider's first name and phone number |
| The rider is at the door and the customer pays there by transfer | "Your rider is at the door with AD-3HZ8YY. Pay ₦9,500 by transfer to" the account number, bank and name, "by" a time |
| That payment came | "Paid, thank you: AD-3HZ8YY." |
| The rider is at the door and cannot reach them | "Your rider Musa is at your door with AD-3HZ8YY and could not reach you: call them on" the rider's number |
| The rider delivers it | "AD-3HZ8YY is delivered. How was your delivery? Rate it here:" and a link |
| You mark a delivery done yourself | "Your order AD-3HZ8YY is delivered. Thank you." |
| You mark a pickup order collected | "Thank you for collecting your order AD-3HZ8YY." |

Marking a delivery order ready sends nothing. The customer hears next when it is on its way. When a rider arrives with an order that needs no payment at the door, no message is sent.

### When you cancel, take an item off or send money back

| When | What the customer is told |
| --- | --- |
| You cancel an order that was not paid | "Sorry, we cannot take your order AD-3HZ8YY." |
| You cancel an order that was paid | The same, and "Your payment of ₦9,500 will be refunded." |
| You take off an item that is sold out | "Sorry, Parfait is sold out today, so we took it off your order AD-3HZ8YY. Your order is now ₦7,000." |
| The same, and they had paid by card | Also "₦2,500 is on its way back to your card; it reaches you in about 5 to 10 working days." |
| The same, and you must send the money yourself | Also "We will send ₦2,500 back to you." |
| You mark that item's money sent | "₦2,500 for Parfait on your order AD-3HZ8YY has been sent back to you." |
| You refund a card payment through Taskiem | "Your refund of ₦9,500 for AD-3HZ8YY has been started. It reaches you in about 5 to 10 working days." |
| You mark the order refunded, or pay it back from Taskiem | "Your payment of ₦9,500 for AD-3HZ8YY has been sent back to you. Contact us if it has not reached you." |

The customer is never told the reason you wrote for declining.

### Quotes, deposits and balances

| When | What the customer is told |
| --- | --- |
| They asked for a price | "We have your request AD-3HZ8YY. We will send you the price, with a link to accept it." |
| You send the price | "Your quote AD-3HZ8YY is ready: ₦80,000. Pay ₦40,000 to go ahead, by" a day, and a link |
| They accept it and their first payment comes | "Thank you: AD-3HZ8YY is accepted and your payment is in. We will tell you when it is ready." |
| They declined the price, or did not accept or pay in time | "Your quote AD-3HZ8YY has closed. Contact us if you still want it." |
| The work is ready | "AD-3HZ8YY is ready. Pay the balance, ₦40,000, here:" and a link |
| The rest of a hire or a space is due | "₦40,000 is left to pay for AD-3HZ8YY. Pay it here:" and a link |

### Orders made in a chat

- To check an order you wrote for them: "Here is your order:", the items, delivery or pickup, the total, and "Reply YES to confirm it, or tell us what to change."
- When it is confirmed: "Your order AD-3HZ8YY:", the items, the total, and how to pay. That is a link to pay by bank transfer, "You pay when it arrives.", "Paid in cash, thank you." or "You pay by bank transfer, as agreed with us."
- When a transfer comes: "Paid, thank you: AD-3HZ8YY. We are getting it ready."
- When it was not paid in time: "Your order AD-3HZ8YY was not paid in time, so it is cancelled. Write to us to order again."

### Orders made in the Taskiem app

The order's card changes instead of a message for accepted, paid, on its way and delivered. A message comes when a pickup order is ready, with where to collect it. News such as a declined order, an item taken off or a refund also comes as a message in the chat.

### Bookings, hires, spaces and tickets

These have messages of their own, such as reminders, which are not listed on this page.

### What your business is told

If a customer paid part of an order and it closed, or a share of the money came after it closed, the people who manage your shop get a notification. For example "Send back ₦3,000 for AD-3HZ8YY". It is in the bell on the web, and in WhatsApp, Telegram or Slack for those who linked them.

## If something goes wrong

### A customer says they got no message

1. Open the order. If it has not moved, no message was sent yet. An order that is still **New** sends nothing.
2. Check the step really has a message. Marking a delivery order ready sends nothing. Nothing is sent to a customer when their order comes in.
3. Ask which way they ordered. If they gave an email address, the message went there, not by text. Ask them to look in spam.
4. Check the phone number on the order with them. If one digit is wrong, the text went to that number or nowhere.
5. If your business has used up its text messages, a text is not sent.
6. Call or write to the customer yourself. Taskiem has no button to send the same message again.

### If you are a customer and no message came

1. Open the order page you saw after you ordered. It shows where your order is even when no message came.
2. If you gave an email address, look in your email and in spam. You are told by email first, not by text.
3. If you ordered in a chat or in the Taskiem app, look in that chat.
4. If your order page says "Order received", the business has not answered yet. A business has 24 hours to answer. After that the order is declined and you are told.
5. If you lost the page, or you are still not sure, contact the business you ordered from and give your order number, your name and what you ordered.

### What your order page says, and what it means

| It says | What it means |
| --- | --- |
| "We have your order" | It has just arrived. Wait a moment. The page changes by itself |
| "Order received" | The business has it and has not answered yet |
| "Prices have changed" | Say yes or no to the new total within a day |
| "Pay for your order" | Accepted, or waiting for you to pay. It says until when |
| "Your order was accepted" | The business is making it |
| "Your order is ready to collect" | Go and collect it. Show the order's number |
| "A rider has your order" | A rider has taken it and has not set out yet |
| "Your order is on its way" | The rider is coming |
| "Your rider is at the door" | Go and collect it. Pay the rider if you pay at the door |
| "Your order is complete" | Collected or delivered |
| "Your order was declined" | The business could not take it |
| "Your order was cancelled" | It was stopped. Contact the business if you do not know why |
| "Your order expired" | It was not paid for in time. You can order again |
| "Your payment will be refunded" | The order was stopped and the business owes you your money |
| "Your payment was refunded" | The business has sent your money back. If you do not see it, contact them |
| "You were marked as not coming" | The business says you did not come. Contact them if that is a mistake |

### If you are a customer and your order page does not open

- "Page not found": the link is not complete. Open the whole link again, with everything after the question mark. If it still fails, contact the business and give your order number.
- "Try again shortly": wait a few minutes and open it again.
- "We could not get an account number just now. Please try again in a few minutes.": wait, then press the button again.
- "Too many account numbers were asked for this order.": wait an hour, or contact the business.

### The customer was told something wrong

A message that has gone cannot be taken back. If you moved the wrong order on, call or write to the customer.

## What it does not do

- You cannot change the words of these messages.
- You cannot turn off one message and keep the others.
- You cannot send the same message again from the order.
- An order's page does not list which messages were sent, or show that a text was delivered.
- It does not tell a customer that their order has come in. Only their order page says so.
- It does not tell a customer why you declined or cancelled.
- A customer cannot ask for the lost link to their order page from Taskiem. They ask the business about the order.

## Questions people ask

**Does the customer get a text when they order?** No. Their order page says "Order received". The first message comes when you accept or decline.

**Will they get both an email and a text?** No. If they gave an email address, the email goes. The text goes only if the email cannot be sent.

**Can I change the words?** No. You can change the language.

**Does the customer get my rider's number?** Yes. When the rider picks up the order, the message gives the rider's first name and phone number.

**Is the customer told when I mark a delivery order ready?** No. They are told when it is on its way.

**I am a customer. Where is my order?** Open your order page, or ask the business in your chat with them.

**I am a customer. My page says Order received. What now?** Wait for the business to answer. It has 24 hours.

**I am a customer and I lost my link. What do I do?** Contact the business and give your name, your phone number and what you ordered.

**Is the customer told when I undo a wrong match, or read the order?** No.

## Related

- Accepting and declining orders (`orders/accepting-and-declining`): the answer that sends the first message.
- Moving an order on (`orders/moving-an-order-on`): the steps that send ready, on its way and delivered.
- Cancelling and refunds (`orders/cancelling-and-refunds`): sending money back.
- One order (`orders/one-order`): seeing where an order is.
- Chatting with customers (`orders/chatting-with-customers`): writing to a customer yourself.
- Orders settings (`orders/orders-settings`): the places customers collect from.

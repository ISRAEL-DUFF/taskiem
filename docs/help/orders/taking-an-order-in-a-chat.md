---
id: orders/taking-an-order-in-a-chat
title: Taking an order in a chat
area: orders
also_called: [order slip, order card, WhatsApp order, order from a message, make the order, start an order, chat order, order draft]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [api/order_drafts.go, api/order_words.go, api/order_zones.go, api/order_drafts_places.go, api/order_buttons.go, api/order_drafts_engine.go, api/item_units.go, api/voice_customers.go, api/customer_chat.go, api/customer_app.go, api/chat_alerts.go, api/areas.go, engine/orders/read/read.go, engine/storefront/chat.go, engine/storefront/orders.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/CustomerOrders.tsx, web/src/lib/customerorders.ts, web/src/pages/CustomerVoice.tsx, web/src/lib/customervoice.ts, web/src/pages/WaitingOrders.tsx, web/src/lib/waitingorders.ts, web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatAlerts.tsx, mobile/lib/chat/customer_orders.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/alerts.dart, mobile/lib/voice/voice_customers.dart]
verified: 498722b4b
---

# Taking an order in a chat

## What it is

When a customer writes what they want to your business's own WhatsApp number, Taskiem reads the message and fills in an **order slip** for you. The slip sits just above the box where you reply. It lists the items, how the customer gets them and the total. You correct what is wrong and press **Confirm**. Only then is it a real order.

You can also open an empty slip yourself with **Start an order**, in any customer's chat.

Example: Amaka writes "I want 2 jollof rice and 1 parfait, deliver to 12 Herbert Macaulay Way, Yaba". The slip already says 2 Jollof rice, 1 Parfait, delivery to Yaba, ₦10,500. You check it and press **Confirm**.

## When to use it

- A customer sent you an order in words and you want it in your orders list.
- A customer agreed an order with you in the chat, a little at a time, and you want to write it down.
- They asked for something unclear, such as "2 rice", and you want to ask which one.
- They asked for something you do not sell.
- A parent at your school promised in the chat to pay in parts.

## Words you will see

- **Order from their message**: a slip Taskiem filled in from the customer's words.
- **Order**: a slip that you or another member of staff started.
- **1 question**, **2 questions**: things to settle before you can confirm.
- **Ready to confirm**: nothing is unclear. Check it all the same.
- **Needs you**: something is missing or not possible, such as an address, a price or enough stock. The slip says what.
- **Waiting for them**: something was sent to the customer and you are waiting for their answer.
- **Changed**: the slip was changed after it was sent to the customer.
- **They wrote**: the customer's own words for that line.
- **On this order only**: an item that is not in your products. It was written for this one order.
- **An order in their words**: a small card under the customer's message, showing what Taskiem read.
- **A promise to pay, in their words**: the same kind of card, for a parent who says when they will pay.
- **Confirmed**, **Waiting for payment**, **Paid**, **On the way**, **Delivered**, **Not paid in time**, **Cancelled**: where the order stands after you confirm it. You see these on the order itself.

## Where to find it

- **Web:** in the menu, choose **Chat**, then the customer, under **Customers**. The slip is above the box where you reply. Press the arrow on the slip to open it.
- **Phone:** tap **Chats** at the bottom, then the customer, under **Customers**. The slip is above the box. Tap **See the order** to see all of it.
- **Chat:** your own chat with Taskiem shows "Order from" and the customer's name when a slip is waiting. Tap **Open the order** to go to that customer's chat. You cannot fill in a slip by typing to Taskiem.

Orders sent to customers who have not answered are listed under **Waiting for their answer**. On the web it is at the top of **Orders**, **All customer orders**. On the phone it is on the **Orders** tab.

## Who can use it

An owner, an admin, a shift manager and a cashier can do everything here except record a parent's promise to pay. So can anyone given a role of your own making that includes looking after orders. Other members of staff do not see customers' chats.

- **Add as a product** also needs a role that can change your products or look after your page. The four roles above can.
- **Record the promise** also needs the right to decide payment plans for the school. The owner has it. An admin does not, unless you give them a role that includes it.

The **Orders** part of Taskiem must be on. An owner turns it on in Settings, under **What your business uses**.

These may not be on yet for every business: WhatsApp, voice notes, and reading a customer's looser words with AI. Without WhatsApp you can still use **Start an order** with customers who write to you in the Taskiem app.

## How to

### Check and confirm an order a customer wrote

Confirming makes a real order and sends the customer a message. You are asked once more before it happens. Confirm only an order the customer has agreed to: to ask them first, see "Send the order to the customer to confirm".

**On the web**

1. In the menu, choose **Chat**, then the customer.
2. On the slip, press the arrow to open it.
3. Compare each line with **They wrote**, then check the address, the delivery fee and the total.
4. If you typed an address or a fee, press **Save**. What you typed is not on the order until you save it.
5. Press **Confirm**, then **Confirm it**. You see "Order confirmed", and the slip leaves the chat. The order is now on the Orders page, and in the customer's **Sales**.

**On the phone**

1. Tap **Chats**, then the customer.
2. On the slip, tap **See the order** and check every line, the address, the delivery fee and the total.
3. Tap **Confirm**. If they are picking up and you have more than one shop, the phone asks "Where will they pick it up?" Choose the shop. Then tap **Confirm it**. The slip then leaves the chat, and the order is in the **Orders** tab.

**In chat**

You cannot confirm an order by typing to Taskiem. Tap **Open the order** on the card there, and it takes you to the customer's chat.

**What happens next:** the customer is sent the order number, the items, the total and how to pay. The order goes to **Preparing** on the Orders page, and the items come off your stock if you count stock. If they pay now by bank transfer, the order says **Waiting for payment** instead, and the stock comes off when they pay.

**To undo it:** a confirmed order cannot go back to a slip. Open the order and cancel it.

### Make the order straight from their message

Under the customer's message is a card, **An order in their words**. Use it when it is right as it stands. Making the order sends the customer a message.

**On the web**

1. In the customer's chat, find the card under their message and read it.
2. If it asks **Pick up from**, choose the shop.
3. Press **Make the order**. A box shows the order. Press **Make it**. You see "Order AD-3HZ8YY made".
4. If something is wrong, press **Change it** instead. The slip opens for you to correct.

**On the phone**

1. In the customer's chat, find the card under their message and read it.
2. Tap **Make the order**. If you have more than one shop for pickup, choose the shop. You see "Order made" and the number.
3. If something is wrong, tap **Change it** instead, and correct the slip above the box.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the same as pressing **Confirm** on the slip. The customer is sent the order.

**To undo it:** open the order and cancel it.

### Start an order yourself

Use this when Taskiem did not make a slip, or you agreed the order in several messages.

**On the web**

1. Open the customer's chat and press **Start an order**, above the box.
2. The slip says **New**. Press **Add items** and choose each thing they want. Press + for more of it.
3. Under **How they get it**, choose **Delivered** or **They pick it up**, and fill in what it asks.
4. Under **How they pay**, choose how.
5. Press **Confirm**, then **Confirm it**. The customer is sent the order.

**On the phone**

1. Open the customer's chat and tap **Start an order**, above the box.
2. The slip says **New**. Tap **Add items** and choose the first thing they want. The whole order then opens, for you to add the rest.
3. Choose how they get it and how they pay.
4. Tap **Confirm**, then **Confirm it**. The customer is sent the order.

You can also use **New order** on the phone. It has your whole product list on one page.

**In chat**

You cannot start an order by typing to Taskiem.

**What happens next:** the slip stays in that chat until you confirm it or drop it. Everyone who can see the chat sees the same slip.

**To undo it:** press **Drop** before you confirm.

### Settle a line Taskiem is not sure about

**On the web**

Open the slip. Each unclear line says what is wrong. Do what fits:

- **Two items could be meant**, such as "2 rice": press the right one.
- **Not in your products yet**, but you do sell it under another name: choose it from **Pick the item…**.
- **You sell it, but it is not in your list**: press **Add as a product**, type its name and the price for one, and press **Add**. It goes into your products and onto this order.
- **You do not sell it**: press **We don't sell it**. The line comes off, and the customer is told when you confirm.
- **How many?**, such as "2 cartons" of something you sell by the piece: type the number of pieces and press **Set**.
- **No price in your catalogue**: type the price for one and press **Set**. The price is for this order only.

**On the phone**

The slip shows one unclear line at a time. Tap **Next** to see the others, or **See the order** for all of them. You have the same answers: tap the right item, **Pick the item**, **Add as a product**, **We don't sell it**, or type a number or a price and tap **Set**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** Taskiem remembers the item you picked for those words. The next time a customer writes them, it uses that item by itself. If you say how many pieces are in a carton, it remembers that too.

**To undo it:** pick a different item, or remove the line with the bin. To make Taskiem forget what it learnt, see "Make Taskiem forget what it learnt" on this page. A product you added stays in your products until you take it out there.

### Change how many, or add or remove an item

**On the web**

1. Open the slip.
2. Press − or + beside an item. Press the bin to take it off.
3. To add one, choose it from **Add an item…**.

**On the phone**

1. Tap **See the order**.
2. Tap − or + beside an item. Tap the bin to take it off.
3. To add one, tap **Add an item** and choose it.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the total changes at once. The customer is not told until you send or confirm the order.

**To undo it:** change it back the same way.

### Choose a size, extras or other choices

Some items have choices, such as Regular or Large, or extras.

**On the web**

1. Open the slip. The choices are under the item.
2. Press the ones the customer wants. Each shows what it adds to the price, such as "Large · +₦1,000.00".
3. Check the item's name and price: your choices show in brackets after the name.

**On the phone**

1. Tap **See the order**. The choices an item has are under it. Until you choose, the first of each kind, such as Regular, is used.
2. Tap **Change the choices** under the item.
3. Tap the ones the customer wants, then **Save**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the price of the line changes. The message sent when you confirm gives the item with its choices, such as "Jollof rice (Large, Beef)".

**To undo it:** press the other choice, or press an extra again to take it off.

### Set the delivery or the pickup

**On the web**

1. Open the slip. Under **How they get it**, choose **Delivered** or **They pick it up**.
2. For delivery, type the address under **Deliver to**. Choose the **Delivery area** if you have areas, and its fee is filled in. To charge something else, type it under **Delivery fee, ₦**.
3. Press **Save** after typing an address or a fee, to see the new total. If you do not, **Confirm** saves it for you first.
4. For pickup, if you have more than one shop, choose it under **Pick up from**.

**On the phone**

1. Tap **See the order**. Under **How they get it**, choose **Delivered** or **They pick it up**.
2. For delivery, fill in **Deliver to**, **Delivery area** and **Delivery fee, ₦**.
3. For pickup, if you have more than one shop, choose it under **Pick up from**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** if the address names a place that is one of your areas, the area and the fee are filled in by themselves. If it is in none of your areas, you are asked for the fee, and you cannot confirm until you give one: type 0 if delivery is free. If you have no areas, the fee starts at ₦0, which tells the customer delivery is free. When you pick the area yourself, Taskiem remembers it for that place next time.

**To undo it:** choose again before you confirm. A confirmed order cannot be changed: cancel it and write a new one.

### Choose how they pay

**On the web**

1. Open the slip.
2. Under **How they pay**, choose one of the three below.

**On the phone**

1. Tap **See the order**.
2. Under **How they pay**, choose one of the three below.

The choices are:

- **They pay now, by bank transfer (we send them the page)**. This shows only if your business can take transfers on its page. The customer gets a link when the order is confirmed.
- **They pay when it arrives**. This is only for deliveries.
- **I'll arrange payment with them**. Taskiem tells them nothing about paying. You agree it yourself.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the customer has 48 hours to pay by the link. If they do not, the order is cancelled and they are told.

**To undo it:** choose another before you confirm.

### Ask the customer what they meant

This sends the customer a message.

**On the web**

1. Open the slip that has questions.
2. Press **Ask them**. You see "Asked them", and the slip says **Waiting for them**.

**On the phone**

1. In the customer's chat, tap **Ask them** on the slip.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** they get one message with every question numbered, for example "How many Malt?" and "2 rice: Jollof rice (₦3,500) or Fried rice (₦3,000)?" With AI on, Taskiem fills in what they answer. Without it, read their answer in the chat and settle each line yourself. Look at the slip again before you confirm.

**To undo it:** a message that was sent cannot be taken back. You can still settle the lines without waiting.

### Write a note on the order

The customer sees this note on the order, so write nothing private in it.

**On the web**

1. Open the slip and type in **Note, they see it on the order**, up to 500 letters.
2. Press **Save the note**. If you do not, **Confirm** saves it for you first.

**On the phone**

1. Tap **See the order**.
2. Type in **Note, they see it on the order**, then tap **Save** beside it.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the slip shows "Note:" and the words. If the customer gave a note in their own message, it is in the same box. What you type takes its place.

**To undo it:** clear the box and save it again, before you confirm.

### Send the order to the customer to confirm

Use this when you wrote the order and want the customer to say yes before it is made. It sends the customer a message. The button shows when nothing on the slip is unclear.

**On the web**

1. In the customer's chat, open the slip and check it.
2. Press **Send to them to confirm**. You see "Sent to them to confirm".

**On the phone**

1. In the customer's chat, tap **See the order** and check it.
2. Tap **Send to confirm**. You see "Sent to them to confirm".

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** they get the items, the total and "Reply YES to confirm it, or tell us what to change." Their yes makes the order. Until then the slip says **Waiting for them**.

**To undo it:** a message that was sent cannot be taken back. Change the slip and send it again, or drop it.

### Send the order again after changing it

Only an order that was already sent to the customer to confirm can be sent again. Sending again messages the customer.

**On the web**

1. In the customer's chat, open the slip marked **Changed** and check it.
2. Press **Send again**. You see "Sent again".

You can also do it from **Orders**, **All customer orders**, under **Waiting for their answer**. There the web asks you to confirm first.

**On the phone**

1. In the customer's chat, tap **Send again** on the slip. Or tap the **Orders** tab, and **Send again** beside their name under **Waiting for their answer**. There the phone asks you to confirm first.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** they get the order as it is now. Their yes confirms this one, not the one before.

**To undo it:** a message that was sent cannot be taken back. Change the slip and send it again, or drop it.

### Drop a slip

Dropping cannot be undone. You are asked before it happens.

**On the web**

1. In the customer's chat, press **Drop** on the slip, then **Drop it**. You see "Order dropped".

**On the phone**

1. In the customer's chat, tap **Drop** on the slip, then **Drop it**. To stop, tap **Keep it**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the slip goes away. The customer is not told, so write to them if they are expecting the order.

**To undo it:** it cannot be undone. Press **Start an order** and write it again.

### Record a parent's promise to pay

This is for schools. When a parent writes or says something like "I will pay half on Friday and the rest at month end", a card may show **A promise to pay, in their words**. Recording it makes a payment plan, approves it, and tells the family.

**On the web**

1. In the parent's chat, read the card under their message. Check the student, the amounts and the dates.
2. Press **Record the promise**. You see "Promise recorded: a payment plan for" and the student's name.
3. If it is not right, press **Reply** and ask them.

**On the phone**

1. In the parent's chat, read the card under their message.
2. Tap **Record the promise**, or **Reply** to ask them. You see "Promise recorded as a payment plan".

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the card says "Recorded as a payment plan", and the family is told of the plan.

**To undo it:** it cannot be undone from the chat.

### Make Taskiem forget what it learnt

Use this if you picked the wrong item or area once and Taskiem keeps using it.

**On the web**

There is no button for this. Choose **Chat**, then **Taskiem**, and type the words below.

**On the phone**

There is no button for this. Tap **Chats**, then **Taskiem**, and type the words below.

**In chat**

1. In your chat with Taskiem, type `forget order words` and the customer's words, for example `forget order words zobo`.
2. For a delivery area, type `forget zone` and the place, for example `forget zone Yaba`.

**What happens next:** you see "Done: orders that say zobo are matched by your products' names again." or "Done: addresses in Yaba get their delivery area from your areas' names again."

**To undo it:** pick the right item or area on the next slip, and Taskiem learns that one.

### For customers: order by writing in a chat

These steps are for the person ordering.

**On the web**

Sign in to Taskiem, go to your own side, **You**, and open your chat with the business. Then follow the steps under **In chat** below.

**On the phone**

Open your chat with the business in the Taskiem app. Then follow the steps under **In chat** below.

**In chat**

You can write to the business's WhatsApp number, or in the Taskiem app. In the app, someone at the business reads your message and writes the order down.

1. Write what you want, how many, and where to bring it. For example: "I want 2 jollof rice and 1 parfait, deliver to 12 Herbert Macaulay Way, Yaba".
2. If they ask you a question, answer it in the chat.
3. If they send "Here is your order", check it. Tap **Confirm**, or reply YES. If there is also a **Confirm and pay** button, it confirms and gives you the way to pay. If something is wrong, write what to change instead.
4. If they ask which shop you will pick up from, reply with the shop's number.

**What happens next:** you get a message with your order number, the items, the total and how to pay.

**To undo it:** once it is confirmed, write to the business and ask them to cancel it. Before that, tell them you no longer want it.

## Every setting

There are no settings on the slip itself. These, set elsewhere, change what it shows:

- **Your products and their prices**: a customer's words are matched to the names in your products. An item with no price asks you for one.
- **Your stock counts**: if you count an item, the slip says when there is not enough.
- **Your delivery areas**: they fill in the area and the fee.
- **Your pickup shops**: with two or more, you must choose one for a pickup.
- **A way to take transfers on your page**: without it, the customer cannot pay by link.

## Messages it sends

All of these go to the customer in the same chat.

- **Ask them**: "To get your order right:" and the questions, numbered.
- **Send to them to confirm** or **Send again**: "Here is your order:", the items and the total, then "Reply YES to confirm it, or tell us what to change." A **Confirm** button may come with it.
- **Confirm** or **Make the order**: "Your order AD-3HZ8YY:", the items, the delivery or the pickup address, and the total. If you marked something as not sold, it says "Sorry, we don't sell:" and what they asked for. It ends with how they pay, except when you said you would arrange payment.
- **Their yes to an order that has changed or cannot be made now**: "Thanks, we'll get back to you shortly."
- **Not paid in 48 hours**: "Your order AD-3HZ8YY was not paid in time, so it is cancelled. Write to us to order again."

You get a notification, "A customer confirmed their order", when they say yes.

**Drop**, and changing a slip, send nothing. You cannot turn off the message that goes when you confirm.

If a WhatsApp customer last wrote more than a day ago, the message goes to them in WhatsApp's own form for late replies.

## If something goes wrong

### A customer wrote an order and there is no slip

- They wrote in the Taskiem app, not on WhatsApp. Their typed messages are not read into a slip. Press **Start an order**.
- They wrote to a WhatsApp number that is not your business's own.
- You have nothing in your products, or the words were too loose to read. Press **Start an order**.
- They are the parent of a student at your school. Parents' messages are not read as orders.
- A slip is already open in that chat. What they add later may not be put on it. Add it yourself.

### I cannot press Confirm

The slip says why:

| What it says | What to do |
| --- | --- |
| "Answer its questions first." | Settle each unclear line, or press **Ask them**. |
| "Every line needs an item from your catalogue, how many, and a price." | Pick the item, add it as a product, say you do not sell it, or remove the line. |
| "Say whether it is delivered or picked up." | Choose one under **How they get it**. |
| "Say where to deliver it." | Type the address and save it, or choose the area. |
| "Choose the shop they pick it up from." | Choose it under **Pick up from**. |
| "Only 10 Parfait left: change how many, or remove it." | Lower the number, or correct your stock count. |
| An item "is not available now: remove it, or pick another." | It is off sale. Remove it or choose another. |
| "The order has no items." | Add an item. |
| "A line waits on a question: change it before it is made." | Press **Change it** on the card, then settle the line. |

### It refuses when I press something

| What it says | What it means and what to do |
| --- | --- |
| "someone changed this order since you opened it; look at it again" | Another member of staff changed it. Check it and press again. |
| "The order was changed since you saw it. Look at it again, then make it." | The same, on the card under the message. |
| "this customer already has an order being worked on; finish or drop it first" | One slip at a time for each customer. Confirm or drop the open one. |
| "an order has up to 30 lines" | Make a second order for the rest. |
| "A price is at most ₦10,000,000." | The price for one is too high. Type it again. |
| "only someone who looks after your page can add products" | Your role cannot add products. Ask an owner, or pick another item. |
| "your shop cannot take this payment by transfer now; choose pay when it arrives, or arrange payment yourself" | The link to pay is not available. Choose another way under **How they pay**. |
| "this customer asked not to get messages (they sent STOP); the order cannot be sent to them" | Nothing can be sent until they send START. Call them. |
| "This promise is recorded already." | Someone recorded it before you. There is nothing more to do. |

### The order was confirmed but the customer was not told

The slip says "Not sent to them:" and why. The order is made all the same. Press **Send it again**. If you left the chat, that button is gone, so write to the customer yourself.

### The customer said yes and it was not confirmed

You changed the order after it was sent, or an item has run out since. Open the slip, check it, then press **Confirm**, or **Send again** if it is there.

### There is no Start an order button

You cannot write to this customer now, so you cannot start an order. The chat says why, for example "They asked not to get messages (they sent STOP). Nothing can be sent until they send START."

### The wrong delivery address is on the order

A confirmed order cannot be changed. Tell whoever is delivering, or cancel the order and write a new one. Check the address on the slip before you confirm.

## What it does not do

- It does not confirm an order by itself. Either you press **Confirm** or the customer says yes.
- It does not read orders that customers type in the Taskiem app.
- It cannot change the price of an item that has a price. Change it in your products.
- It cannot give a discount.
- One slip holds up to 30 lines, a product name up to 120 letters, an address up to 300 letters and a note up to 500 letters.
- It does not tell the customer when you drop a slip.

## Questions people ask

**Does Taskiem confirm the order without me?** No. It only fills in the slip. You confirm it, or the customer does by saying yes to an order you sent them.

**Can the customer say yes before the order is made?** Yes. Press **Send to them to confirm** on the slip. Their yes makes it.

**Must I pay for AI to use this?** No. A plain order such as "I want 2 jollof rice and 1 parfait" is read without it. AI helps with looser words and with answers to your questions.

**Can my cashier confirm orders here?** Yes. Owners, admins, shift managers and cashiers can.

**The customer sent a voice note. Will it be read?** Yes, if voice is on for your business. The card under it shows what was heard.

**A customer asked for something I don't sell. What do I do?** Press **We don't sell it**. They are told when you confirm the rest.

**Can I change the order after I confirm it?** No. Open the order, cancel it, and write a new one.

**When is my stock reduced?** When you confirm. If they pay by the link, when they pay.

**What if they never pay the link?** After 48 hours the order is cancelled and they are told.

**Why is the delivery free?** The fee was 0. Choose the area or type the fee before you confirm.

**Why can't I confirm this delivery?** It says "this address is in none of your delivery areas". Choose an area or type the fee. Type 0 if it is free.

**Can I have two slips open for one customer?** No. Finish or drop the first.

## Related

- New order (`orders/new-order`): writing an order on the phone and sending it to the customer to confirm.
- Chatting with customers (`orders/chatting-with-customers`): replying, files and everything else in a customer's chat.
- One order (`orders/one-order`): what you can do after it is confirmed.
- Moving an order on (`orders/moving-an-order-on`): from preparing to delivered.
- Cancelling and refunds (`orders/cancelling-and-refunds`): stopping a confirmed order.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.

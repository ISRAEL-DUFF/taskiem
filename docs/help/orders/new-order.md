---
id: orders/new-order
title: New order
area: orders
also_called: [make an order, create an order, write an order, add an order, order for a customer, manual order, phone order, telephone order, send an order to confirm]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [phone]
sources: [mobile/lib/chat/new_order.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/option_groups.dart, mobile/lib/chat/customer_orders.dart, mobile/lib/chat/stock_page.dart, mobile/lib/chat/storefront_orders_page.dart, api/order_drafts.go, api/order_drafts_places.go, api/order_buttons.go, api/order_zones.go, api/customer_chat.go, api/areas.go, engine/storefront/chat.go, engine/storefront/orders.go, engine/storefront/matched.go, engine/orders/read/read.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/CustomerOrders.tsx, web/src/pages/ChatTools.tsx, web/src/pages/WaitingOrders.tsx]
verified: 6f1f8d59d
---

# New order

## What it is

**New order** lets you write an order for a customer yourself, on your phone. You choose the customer, pick what they are buying, and say how it gets to them. Then you either send it to their chat for them to confirm, or confirm it at once because they have already agreed.

It is on the phone app only. On the web you use **Start an order** in the customer's chat instead. The steps are on this page.

Example: Mama Tunde calls and asks for 3 crates of eggs. You write the order, add ₦2,500 for delivery and send it. She replies YES in her chat, and the order is confirmed.

## When to use it

- A customer called you, or told you in person, what they want delivered later.
- You want the customer to see the items and the total and say yes before you start.
- You declined an order by mistake and must write it again.
- The order has something that is not in your products, such as special packaging.

If someone is paying in front of you and taking the things away, use **Record a sale** instead.

## Words you will see

- **Who is it for?**: the first page, where you choose the customer.
- **Recent**: the customers who chatted with you, newest first.
- **Add something not in the list**: put something on this order that is not in your products.
- **On this order only**: the item or the price you typed is used for this order. Your products do not change.
- **No price yet**: the product has no price. You must give one before you can send the order.
- **How it gets to them**: **They pick it up** or **Delivery**.
- **Note to them**: words the customer sees with the order.
- **Send to Amaka to confirm**: the button that sends it. It shows your customer's name.
- **They've already agreed**: confirm the order now, without waiting for a yes.
- **How are they paying?**: asked after **They've already agreed**.

## Where to find it

- **Web:** there is no New order page for customers. Use **Chat**, the customer, **Start an order**. A **New order** button in the chat's purchases tool on the web is for buying from your suppliers, not for this.
- **Phone:** tap the **Orders** tab, then the round **+** at the bottom, then **New order**.
- **Chat:** you cannot make one by typing to Taskiem.

## Who can use it

An owner, an admin, a shift manager and a cashier can use it. So can anyone given a role of your own making that includes looking after orders. For anyone else, **New order** is not under the **+**.

The **Orders** part of Taskiem must be on. An owner turns it on in Settings, under **What your business uses**.

The customer must already have a chat with your business, on your own WhatsApp number or in the Taskiem app. WhatsApp may not be on yet for every business.

## How to

### Write an order and send it to the customer to confirm

Sending it messages the customer.

**On the web**

The web cannot send a new order for the customer to confirm. You can confirm it for them:

1. Choose **Chat**, then the customer.
2. Press **Start an order**, above the box.
3. Add each item under **Add an item…**, and choose how they get it and how they pay.
4. Agree the total with them in the chat.
5. Press **Confirm**. This makes the order and tells the customer. You are not asked "are you sure?".

**On the phone**

1. Tap the **Orders** tab, then **+**, then **New order**.
2. Under **Who is it for?**, tap the customer. To find one, type their name in **Search customers**.
3. Under **Products**, tap + beside each thing they want, and + again for more. If you have many products, type in **Search your products**.
4. Under **How it gets to them**, tap **Delivery** or **They pick it up**.
5. For delivery, check **Deliver to** and the **Delivery fee**. If the address is in one of your delivery areas, that area's fee is filled in, and you can change it. If it is in none of them, you are asked for the fee: type 0 if delivery is free.
6. If you want, write a **Note to them**.
7. Check the total at the bottom.
8. Tap the button that says **Send to**, the customer's name, **to confirm**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the customer's chat opens, and you see "Sent to Amaka to confirm" with your customer's name. They get the items, the total, the delivery, your note, and "Reply YES to confirm it, or tell us what to change." When they say yes, the order goes to **Preparing**. If they are to pay by a link, it waits for the payment first. You get a notification that they confirmed. Until then it is on the **Orders** tab under **Waiting for the customer**. It is not yet an order, and it does not take anything off your stock.

**To undo it:** a message that was sent cannot be taken back. Before they say yes, open their chat and tap **Drop** on the order. Write to them too, because dropping tells them nothing. After they say yes, cancel the order.

### Confirm at once because they have already agreed

This makes a real order and messages the customer. A confirmed order cannot go back to being unwritten.

**On the web**

1. Choose **Chat**, then the customer.
2. Press **Start an order**, add the items, and choose how they get it and how they pay.
3. Press **Confirm**.

The web does not ask about cash or your own bank account here. If they paid you in cash, open your chat with Taskiem afterwards and type `order`, the order number and `paid cash`, for example `order AD-3HZ8YY paid cash`.

**On the phone**

1. Tap the **Orders** tab, then **+**, then **New order**, and choose the customer.
2. Add the items, how it gets to them, and the fee.
3. Tap **They've already agreed**, under the main button.
4. The phone asks "How are they paying?" Tap one. The order is confirmed as soon as you tap:
   - **Send them a pay link**: they get a link to pay on your page. This shows only if your business can take transfers on its page.
   - **Paid in cash**: you have the money. It is counted in Money now.
   - **Paying by transfer**: they will send it to your bank account. It is matched when it comes in.
   - **They pay on delivery**: they pay at the door. This shows only for a delivery.
   - **I'll arrange it with them**: nothing is said to them about paying.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** you see "Order confirmed". The customer is sent the order number, the items and the total. The order goes to **Preparing**, and the items come off your stock if you count stock. With a pay link, it waits for the payment first, for up to 48 hours.

**To undo it:** cancel the order from its own page. If the only mistake was **Paid in cash**, see the next task.

### Undo "Paid in cash"

**On the web**

There is no **Undo** button like the phone's. An owner, an admin or a shift manager can open the order and, under **Money matched**, press **Undo the match**. The order goes back to not paid, and the cash is taken out of your money records.

**On the phone**

1. Right after you confirm, the message "Order confirmed, paid in cash" shows on the **Orders** tab with **Undo**.
2. Tap **Undo** at once. The message goes away after about 3 seconds. You see "Cash payment undone. The order is waiting for its money".

**In chat**

In your chat with Taskiem, type `undo cash` and the order number, for example `undo cash AD-3HZ8YY`.

**What happens next:** the order stays, not paid, and the cash is taken out of Money. The customer gets a message that their receipt was voided because the payment was undone. The message they got before still says "Paid in cash, thank you.", so write to them if it may confuse them.

**To undo it:** in your chat with Taskiem, type `order`, the order number and `paid cash`.

### Add something that is not in your products

**On the web**

The web can only put something on the order by adding it to your products. When the order came from the customer's words, press **Add as a product** beside the line.

**On the phone**

1. On **New order**, tap **Add something not in the list**, under your products.
2. Type **What** it is, such as Crate packaging, and its **Price**.
3. Tap **Add to the order**.
4. Tap + if they want more than one.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** it is on this order only. It does not go into your products, and no stock is counted for it.

**To undo it:** tap − until it is 0.

### Give a price to a product that has none

You can only do this for a product with no price. You cannot change a price that is already set.

**On the web**

1. On the order in the customer's chat, find the item that says "No price in your catalogue: give one."
2. Type the price for one and press **Set**.

**On the phone**

1. On **New order**, add the product. It says "No price yet · Give a price".
2. Tap those words.
3. Type the price for one and tap **Set the price**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the price is used on this order only. The product still has no price in your list.

**To undo it:** remove the item and add it again.

### Choose a size or extras

**On the web**

1. On the order in the customer's chat, press the arrow to open it.
2. Press the choices under the item, such as **Large**.

**On the phone**

1. On **New order**, tap **Add** or + beside the product.
2. If it comes in sizes that are counted one by one, tap the size.
3. If it has choices, tap the ones they want. Each shows what it adds. Then tap **Add**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the choice shows in brackets after the name, and the price includes it.

**To undo it:** tap − until it is 0, then add it again with the right choice.

### Choose pickup or delivery

**On the web**

1. On the order in the customer's chat, under **How they get it**, choose **Delivered** or **They pick it up**.
2. For a delivery, type the address and the fee, then press **Save**.

**On the phone**

1. On **New order**, under **How it gets to them**, tap **They pick it up** or **Delivery**. It starts on **Delivery**.
2. For delivery, fill in **Deliver to**. If they had a delivery before, that address is already there, so check it. Tap **Saved** to use a place you saved.
3. Type the **Delivery fee**.
4. For pickup, if you have more than one shop, tap the shop.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the total at the bottom includes the fee. If you do not choose a shop, the customer is asked which one when you send it. With **They've already agreed**, you must choose it yourself.

**To undo it:** tap the other one before you send.

## Every setting

New order has no settings of its own. These, set elsewhere, change what it shows:

- **Your products**: their names, prices, sizes and choices.
- **Your stock counts**: a counted item shows how many are left, and you cannot add more than that. "None left" cannot be added.
- **Your pickup shops**: with two or more, you choose one for a pickup.
- **A way to take transfers on your page**: it turns on **Send them a pay link**.

Your delivery areas and their fees are not used here. Type the fee yourself.

## Messages it sends

All of these go to the customer in their chat with you.

- **When you send it to confirm:** "Here is your order:", the items, the delivery or the pickup, your note, the total, and "Reply YES to confirm it, or tell us what to change." A **Confirm** button may come with it.
- **When you confirm it, or they say yes:** "Your order AD-3HZ8YY:", the items, the total, and how they pay:
  - pay link: "Pay by bank transfer here:" and the link
  - paid in cash: "Paid in cash, thank you."
  - transfer to your account: "You pay by bank transfer, as agreed with us."
  - on delivery: "You pay when it arrives."
  - arranged: nothing about paying
- **After Paid in cash:** a second message, "✓ Paid. We received" the amount, with a link to the receipt.
- **When you undo that cash:** "Receipt", its number, "was voided: the payment was undone."

You get a notification, "A customer confirmed their order", when they say yes. Leaving New order without sending sends nothing. You cannot turn off the message that goes when an order is confirmed.

## If something goes wrong

### I can't find New order

- You are on the web. It is on the phone only. Use **Chat**, the customer, **Start an order**.
- There is no **New order** under the **+**: your role does not include orders, or Orders is off for your business. Ask an owner.

### My customer is not in the list

- "Customers who write to you show here.": only customers who have a chat with you can be chosen. Ask them to write to you first. If they are paying now, use **Record a sale**.
- "Only your recent chats were searched.": the search does not go back to very old chats. Ask them to write to you again.
- Customers who sent STOP, who are blocked, or whose chat you archived are not shown.

### The buttons at the bottom are grey

Something is missing. Check that there is at least one item, that every item has a price, that the address is filled in for a delivery, and that the fee is a number.

### What the phone says

| What it says | What it means and what to do |
| --- | --- |
| "Amaka has an order being worked on" | One at a time for each customer. Tap **Open their chat**, then confirm that order or drop it. |
| "Someone else changed this order. Here it is as it is now." | Another member of staff changed it. Check it and carry on. |
| "Someone else confirmed this order" | It is in Orders now. Do not write it again. |
| "Someone else dropped this order" | Tap **Close** and start again if it is still wanted. |
| "The order could not be started" | It says why under it. Check your internet, then try again. |
| "Choose where they'll pick it up" | Tap one of your shops, then **They've already agreed** again. |
| "Enter an amount, like 1500." | The delivery fee is not a number. |
| "Not in your delivery areas. Set the fee, 0 if free." | The address is in none of your delivery areas. Type the fee, or 0 if delivery is free. |
| "A price is at most ₦10,000,000." | The price for one is too high. |
| "an order has up to 30 lines" | Make a second order for the rest. |
| "Not in your products: finish it in their chat" | The line came from the customer's words. Settle it on the order in their chat. |
| "Only 3 Zobo left: change how many, or remove it." | There is not enough in stock. Lower the number, or correct your stock count. |
| "your shop cannot take this payment by transfer now; choose pay when it arrives, or arrange payment yourself" | The pay link is not available. Choose another way to pay. |

### It says "Order confirmed, but not sent to" my customer

The order is made. The customer did not get the message, and the phone may say why. Write to them, or call them.

### I left before I finished

If there was something on the order, you see "The order is kept in" the customer's chat. Open their chat to finish it or drop it. If it was empty, it is gone.

### I tapped Undo too late

The message goes away by itself, and the order then stays paid in cash. You can still take it back. In your chat with Taskiem, type `undo cash` and the order number. Or an owner, an admin or a shift manager can open the order and use **Undo the match**, under **Money matched** on the web or **Money** on the phone. Both make the order not paid and take the cash out of your money records. If the order had already moved on when you tapped it, **Undo** is refused.

## What it does not do

- It is not on the web.
- It cannot make an order for someone who has never chatted with you.
- It cannot change the price of a product that has one, and it cannot give a discount.
- It does not make an order that repeats every week.
- An order has up to 30 lines. The name of something not in your list is up to 120 letters, the address up to 300 letters, and the note up to 500 letters.

## Questions people ask

**Can I make an order for a customer on my computer?** Yes, but not with New order. Open their chat and press **Start an order**.

**Can my cashier do this?** Yes. Owners, admins, shift managers and cashiers can.

**Must the customer confirm?** No. If they have agreed already, tap **They've already agreed**.

**What if they never reply?** Nothing happens. It stays under **Waiting for the customer** until they answer or you drop it.

**Can I change it after I send it?** Yes, on the order in their chat, before they confirm. Then tap **Send again**, so they see the change.

**Will the customer see the note?** Yes, when you send it to them to confirm. The message for a confirmed order does not repeat it.

**Why did it say delivery is free?** The fee was 0. If you have not set up delivery areas, an empty fee also means free. Type a fee before you send.

**What is the difference from Record a sale?** Record a sale is for someone paying in front of you. New order is for something you will prepare, deliver or hand over later.

**Is my stock reduced when I send it?** No, only when it is confirmed. With a pay link, when they pay.

## Related

- Taking an order in a chat (`orders/taking-an-order-in-a-chat`): the order slip in a customer's chat, on the web and the phone.
- The Orders page (`orders/orders-page`): where confirmed orders go.
- One order (`orders/one-order`): payments and everything else on a confirmed order.
- Cancelling and refunds (`orders/cancelling-and-refunds`): stopping a confirmed order.
- Selling at the counter (`shop/selling-at-the-counter`): **Record a sale**, for someone paying now.

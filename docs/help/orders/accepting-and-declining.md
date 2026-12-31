---
id: orders/accepting-and-declining
title: Accepting and declining orders
area: orders
also_called: [approve an order, confirm an order, take an order, reject an order, refuse an order, turn down an order, say yes to an order, bulk accept]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/OrderQueue.tsx, web/src/pages/OrderBoard.tsx, web/src/lib/orderBoard.ts, web/src/lib/orderQueue.ts, web/src/lib/orderSettings.ts, web/src/lib/audit.ts, web/src/App.tsx, web/src/pages/Audit.tsx, web/src/pages/StorefrontOrders.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/Approvals.tsx, web/src/pages/ChatPageOrderCard.tsx, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/order_decide.dart, mobile/lib/chat/order_view.dart, mobile/lib/chat/trade_orders_page.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, api/areas.go, api/order_batch.go, api/order_auto_accept.go, api/approvals.go, api/whatsapp_approvals.go, api/chat_page_order.go, api/chat_order_steps.go, api/chat_named_find.go, api/chat_alerts.go, api/link_orders.go, engine/storefront/orders.go, engine/storefront/steps.go, engine/storefront/stock.go, engine/orderqueue/orderqueue.go, engine/links/orders.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-order.json]
verified: 498722b4b
---

# Accepting and declining orders

## What it is

When a customer places an order, it waits for your business to say yes or no. **Accept** says you will make it, and the order moves to **Preparing**. **Decline** says you cannot take it, and the order ends.

You can answer one order at a time or many together. If nobody answers a customer's order within 24 hours, Taskiem declines it for you and the customer is told.

## When to use it

- A new order has come in and you want to confirm it.
- Ten orders came in while you were busy and you want to accept them all at once.
- You have run out of something, you are closed, or you cannot deliver to the customer's area, so you want to refuse an order.
- Another business you are linked with on Taskiem has ordered from you.

## Words you will see

- **To accept**: the list of new orders waiting for your yes or no.
- **Accept**: say yes to the order.
- **Decline**: say no to the order. It ends.
- **Preparing**: where an order goes after you accept it, if there is nothing to pay first.
- **Waiting for the customer**: you accepted, and the customer still has to do something, usually pay.
- **Cancelled**: where declined orders are kept, together with cancelled ones.
- **Accepted by itself**: nobody pressed Accept. Your business has auto-accept turned on.
- **I'm on it** and **Sam is on it**: the person dealing with that order now. Others cannot accept it until they let go.
- **Linked businesses**: other businesses on Taskiem that you are connected to and that order from you.
- **Refund due**: the customer had already paid for an order you did not take, so you owe them their money.
- **Order number**: the letters and numbers that name an order, such as AD-3HZ8YY. An order from a linked business starts with P, such as P-7KM2QX.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**. On the board, **To accept** is the first column. In the list, choose **To accept**. The list opens there when orders are waiting.
- **Phone:** tap the **Orders** tab at the bottom, then **To accept** along the top.
- **Chat:** in your chat with Taskiem, type `accept order` or `decline order` and the order number.

## Who can use it

An owner, an admin, a shift manager and a cashier can accept and decline orders. So can anyone given a role of your own making that includes looking after orders. Someone who works only at certain places (branches) sees and answers only those places' orders.

Other members of staff cannot. On the web they see "You cannot work the orders here. Ask an owner or a manager for the access." On the phone they see "No orders for you here".

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**.

Some ways an order reaches you, or an answer reaches your customer, may not be on yet for every business: your shop page, WhatsApp, Telegram, text messages and email.

## How to

### Accept one order

Accepting cannot be undone, and the customer may be told. If something goes wrong later, you cancel the order instead.

**On the web**

The web does not ask "are you sure?" when you accept, so check that it is the right order.

If you see a board, with a column for each step:

1. In the menu, choose **Orders**. Find the order under **To accept**.
2. To read the whole order first, press the customer's name. It opens beside the board.
3. Press **Accept** on the order. You see its number and "Accepted 1".

If you see a list:

1. In the menu, choose **Orders**, then **To accept**. You see the orders waiting, with the customer, the items, the payment and the amount.
2. To read the whole order first, press its order number. Come back to **Orders** when you have read it.
3. Tick the box beside the order. A bar shows "1 selected" and the amount.
4. Press **Accept 1**. You see "Accepted 1".

**On the phone**

1. Tap the **Orders** tab.
2. Tap **To accept** along the top.
3. To read the whole order first, tap it. Go back when you have read it.
4. Tap **Accept** on the order, or swipe the order to the right. The phone asks "Accept this order?" and shows the items and the total.
5. Tap **Accept order**. You see "Accepted" and the order number. If you changed your mind, tap **Not now** instead.

**In chat**

1. In your chat with Taskiem, type `accept order` and the order number, for example `accept order AD-3HZ8YY`. You can also use the customer's name: `accept Amaka's order`.
2. Taskiem repeats the order and asks you to confirm. Tap **Yes**, or reply `yes`. You see "Order AD-3HZ8YY is accepted." To stop, tap **Cancel**.

If you get the request in WhatsApp or Telegram, it comes with two buttons. **Approve** accepts the order and **Reject** declines it. These buttons do not ask again.

**What happens next:** the order moves to **Preparing**. If the customer has to pay after you accept, they are sent a link to pay within a day, and the order moves to **Waiting for the customer**. The items are taken off your stock, if you count stock. The customer is told their order is confirmed, except when they ordered in the Taskiem app, where they see it on the order itself.

**To undo it:** an accepted order cannot go back to **To accept**. If you can no longer make it, cancel it.

### Accept many orders at once

Accepting cannot be undone, and each customer may be told.

**On the web**

The web does not ask "are you sure?" when you accept, so check what is ticked first.

1. In the menu, choose **Orders**. If you see **Board** and **List** at the top, press **List**. Then choose **To accept**.
2. Tick each order you want. To tick every order on the screen, tick the box at the top of the list. The page shows 50 at first; press **Show more** for the rest.
3. Check the bar. It shows how many you chose and their total. Press **Clear** to start again.
4. Press **Accept**. The button shows the number, such as **Accept 12**. You see "Accepted 12".

**On the phone**

1. Tap the **Orders** tab, then **To accept**.
2. Tap **Select**, or press and hold an order.
3. Tap each order you want, or tap **Select all**.
4. Tap **Accept** in the bar at the bottom. It shows the number, such as **Accept 3**. The phone asks "Accept 3 orders?" and shows the total.
5. Tap **Accept 3 orders**. You see "Accepted 3".

**In chat**

You cannot accept many orders at once in chat. Do them one at a time, or use the Orders page.

**What happens next:** the orders that could be accepted are accepted. If some could not, you are told how many and why, for example "Accepted 2. 1 not: Sam is on it."

**To undo it:** accepted orders cannot go back to **To accept**. Cancel the ones you cannot make, one by one.

### Decline one order

Declining cannot be undone, and the customer is told. If they had already paid, you will owe them their money.

**On the web**

1. In the menu, choose **Orders**.
2. On the board, press the customer's name under **To accept**, so that the order opens beside the board. In the list, choose **To accept** and tick the box beside the order.
3. Press **Decline**. A box asks "Decline this order?"
4. If you want, write your reason under **Why (if you want to say)**. A linked business sees it. A customer does not.
5. Press **Decline**. You see "Declined 1". If you changed your mind, press **Cancel** instead.

**On the phone**

1. Tap the **Orders** tab, then **To accept**.
2. Swipe the order to the left. A list of actions opens.
3. Tap **Decline**. The phone asks "Decline this order?"
4. Tap **Decline order**. You see "Declined 1". If you changed your mind, tap **Not now** instead.

**In chat**

1. In your chat with Taskiem, type `decline order` and the order number, for example `decline order AD-5XDSH2`. You can also use the customer's name: `decline Efe's order`.
2. Taskiem repeats the order, says the customer will be told, and asks you to confirm. Tap **Yes**, or reply `yes`. You see "Order AD-5XDSH2 is declined." To stop, tap **Cancel**.

**What happens next:** the order moves to **Cancelled** and the customer is told you cannot take it. If they had paid, the order says **Refund due** until you send the money back.

**To undo it:** a declined order cannot be brought back. The customer has to order again, or you make a new order for them on the phone: **Orders** tab, **+**, **New order**.

### Decline many orders at once

Declining cannot be undone, and every customer is told.

**On the web**

1. In the menu, choose **Orders**. If you see **Board** and **List** at the top, press **List**. Then choose **To accept**.
2. Tick each order, or tick the box at the top of the list for every order on the screen.
3. Press **Decline**. A box asks, for example, "Decline these 2 orders?"
4. If you want, write one reason under **Why (if you want to say)**. It is kept with every order you are declining. Linked businesses see it. Customers do not.
5. Press the button that shows the number, such as **Decline 2**. You see "Declined 2".

**On the phone**

1. Tap the **Orders** tab, then **To accept**.
2. Tap **Select**, or press and hold an order.
3. Tap each order, or tap **Select all**.
4. Tap **Decline** in the bar at the bottom. The phone asks you to confirm.
5. Tap the button that shows the number, such as **Decline 2 orders**. You see "Declined 2".

**In chat**

You cannot decline many orders at once in chat. Do them one at a time, or use the Orders page.

**What happens next:** every order that could be declined moves to **Cancelled** and its customer is told. If some could not, you are told how many and why.

**To undo it:** declined orders cannot be brought back.

### Accept or decline an order from a linked business

Your answer cannot be undone, and the other business is told. You can also change their order instead of refusing it.

**On the web**

The web does not ask "are you sure?" when you accept.

1. In the menu, choose **Orders**. In the list, choose **To accept**. To see only these orders, press **Linked businesses**.
2. Press the order number (on the board, the business's name) to open it.
3. If you count stock, look under **Your items** and choose which of your items each line is. Accepting takes it off your stock.
4. Press **Accept** to take it, **Change** to offer something different, or **Decline** to refuse it. The page then says **Accepted** or **Declined**.
5. If you decline, write your reason under **Why (they are told)** if you want, then press **Decline the order**.

**On the phone**

1. Tap the **Orders** tab, then **To accept**.
2. Tap the order to open it.
3. If you count stock, look under **Your items** and choose which of your items each line is. Accepting takes it off your stock.
4. Tap **Accept** to take it, **Change** to offer something different, or **Decline** to refuse it.
5. If you accept, the phone asks you to confirm. Tap **Accept order**.
6. If you decline, write your reason under **Why (they are told)** if you want, then tap **Decline the order**. If you changed your mind, tap **Keep it**.

**In chat**

If the order comes to you in WhatsApp or Telegram, tap **Accept** or **Decline** under the message. You see "Accepted" or "Declined", the order number, and "They are told."

**What happens next:** the other business gets a notification in Taskiem with your answer, and with your reason if you wrote one. If you accept, it is asked to pay at once, unless you let it pay later. An order that is not paid in a day cancels itself.

**To undo it:** you cannot take your answer back. You can cancel an order you accepted.

### Accept or decline from the Approvals page

Each customer's order also waits on the web's **Approvals** page, where accepting is called **Approve** and declining is called **Reject**. It is shown to the people your business chose to accept orders: the owner, unless that was changed. Your answer there cannot be undone.

**On the web**

1. In the menu, choose **Approvals**.
2. Find the card that says "Accept or decline the order".
3. Press **Approve** to accept the order, or **Reject** to decline it. A box asks you to be sure.
4. If you want, write a comment. It is kept in your business's records and the customer does not see it.
5. Press **Confirm**. You see "Decision recorded". If you changed your mind, press **Cancel** instead.

**On the phone**

The phone has no Approvals page. Use the **Orders** tab.

**In chat**

In WhatsApp or Telegram, type `approvals`. Taskiem sends what is waiting for you, at most three at a time, each with **Approve** and **Reject**.

**What happens next:** the same as accepting or declining on the Orders page. The customer is told.

**To undo it:** it cannot be undone.

## Every setting

There is nothing to set up for accepting and declining. Two settings on other pages change how it works:

- **Auto-accept**, on the Orders settings page, accepts new orders without anyone pressing Accept. Only someone who may change Orders settings, such as an owner or an admin, can turn it on. Taskiem asks first, because the orders waiting are accepted too.
- **Who can pay later**, on the Orders settings page, is the list of connected businesses that may get the goods first and pay after, and up to how much. Every other business pays as soon as you accept its order. With auto-accept on, an order that goes over a business's limit still waits for you.

## Messages it sends

**When you accept a customer's order**

- Nothing left to pay: the customer is told "Your order AD-3HZ8YY is confirmed." and whether you will deliver it or text them when it is ready to collect.
- Payment comes after you accept: the customer is told the order is accepted and gets a link to pay within a day.
- A customer who ordered in the Taskiem app gets no separate message. They see it on the order.

**When you decline a customer's order**

- Not paid: the customer is told "Sorry, we cannot take your order AD-5XDSH2."
- Already paid: the same, and that their payment will be refunded.

**How customers get it:** someone who ordered on your page is sent an email if they gave one, and a text message if they did not or if the email fails. Someone who ordered in a chat is told in that chat.

**When you answer a linked business:** they get a notification in Taskiem. They are not sent a text message.

You cannot turn off these messages when you accept or decline.

## If something goes wrong

### I can't see the Orders page, or it is empty

- "You cannot work the orders here. Ask an owner or a manager for the access." (web) or "No orders for you here" (phone): your role does not include orders. Ask an owner to change it.
- "Orders is not turned on for your business.": an owner turns it on in Settings, under **What your business uses**.
- "Nothing in To accept right now." (web) or "Nothing here now" (phone): no order is waiting. Look in the other lists, because someone may have answered already. On the web, also check that a filter such as **Paid** is not pressed. On the phone, check **Filter**.
- "Nothing to accept. Auto-accept is on.": orders are being accepted without you. Look in **Preparing**.
- You work at certain places only: orders of other places are not shown to you.

### Some orders were not accepted or declined

Taskiem says how many did not go through and why. The rest are done.

| What it says | What it means and what to do |
| --- | --- |
| "Sam is on it." or "Someone else is on it." | That person is dealing with the order. Ask them to answer it or to let it go. |
| "It is already accepted." | Someone accepted it before you. Nothing to do. |
| "It is waiting for the customer." | It was accepted, and the customer has to pay or answer. |
| "It is cancelled.", or "It is" and another step | The order has moved on. Open it to see where it is. |
| "It is another place's order." | It belongs to a place you do not work at. |
| "There is no such order." | The number is wrong, or the order is not your business's. |
| "It is still being set up. Try again in a minute." | The order has just come in. Wait a minute, then accept or decline it. |
| "It is on the Desk with Bisi, who calls the customer. Answer it there." | The order came from a form on your order desk. A sales person calls the buyer first. See the order desk (`desk/order-desk`). |
| "It waits for the owner to agree the price." | A linked business offered less than your lowest price. An owner decides. |
| "The buyer priced some lines; someone who sets prices accepts it." | A linked business wrote its own prices. Someone who may set prices has to accept it. |
| An item "has no price; change the order to give it yours." | Open the linked business's order, press **Change** and add your price. |
| "Their offer on" an item "has lapsed; send them your price instead." | The linked business's price offer ran out. Send them your price. |
| "It cannot be done now." | The order cannot take that step now. Open it to see why. |
| "Something went wrong; try it alone." | Try that one order by itself. |

### Nothing went through at all

- **Web:** you see the problem and a **Try again** button. Press it. No order is accepted or declined twice.
- **Phone:** you see the problem. Check your internet, then do it again. No order is accepted or declined twice.
- "That batch is still being done.": wait a moment, then look at the list again.
- "1 to 500 orders at a time": you chose more than 500. Choose fewer.
- "A note is at most 500 letters": shorten your reason.

### Taskiem refuses in chat

- "Order AD-3HZ8YY is accepted: there is nothing to accept.", or it "can't be declined now": the order was already answered. To stop an accepted order, cancel it.
- "There is no order" and the number: check the number.
- "Which order do you mean?": more than one order fits. Tap the one you mean.
- "No order is waiting for you to accept.": every order has been answered.
- "Order AD-3HZ8YY was not changed." and a reason: nothing happened. Follow the reason.
- "Sorry, I did not understand that.": your role may not include orders, or the words were not clear. Write `accept order` and the number. If it still fails, ask an owner to check your role.
- "That request is already closed." or "That order has moved on; open it in Taskiem to see where it is.": someone answered before you tapped the button.
- "Only someone who manages orders for" your business "can answer that.": your role does not include orders.

### The order was declined and nobody declined it

If nobody answers a customer's order within 24 hours, Taskiem declines it. The order's note says "No answer within a day", and the customer is told. If they had paid, the order says **Refund due**.

### The customer had already paid for an order I declined

The money does not go back by itself. Open the order. It says how much is due back and how they paid. Send the money back, then press **Mark refunded** if you sent it yourself.

### The order has a note after I accepted it

- "Accepted with too little stock of" an item: the order is accepted, but your stock count is lower than what they ordered. Check that you can make it, and correct your count.
- "Your customer could not be sent a way to pay": your business has no way to take money online. Connect Paystack, set up your Taskiem wallet to receive money, take the money another way, or cancel the order.

## What it does not do

- It cannot put an accepted or declined order back to **To accept**.
- It does not send your reason for declining to a customer. Only a linked business sees the reason. For a customer, it is kept in your business's **Audit log**, so call or write to the customer if they should know why.
- The phone has no place to write a reason when you decline a customer's order.
- It does not send refunds by itself.
- It cannot take more than 500 orders at once, or more than one at a time in chat.
- It cannot accept part of a customer's order. You accept all of it or decline all of it.
- The web does not ask you to confirm before accepting, and neither do the buttons under a request in WhatsApp or Telegram. The phone asks, and so does typing `accept order` in chat.

## Questions people ask

**How long do I have to accept an order?** 24 hours for a customer's order. After that it is declined and the customer is told.

**Can I undo it if I accept by mistake?** No. Cancel the order instead.

**I declined the wrong order. Can I bring it back?** No. Ask the customer to order again, or make a new order for them on the phone.

**Will the customer know I declined?** Yes, always.

**Will the customer see the reason I wrote?** No. Only a linked business sees it.

**Can my cashier accept orders?** Yes. Owners, admins, shift managers and cashiers can.

**Can I accept all my orders at once?** Yes, on the web and on the phone, up to 500 at a time. Not in chat.

**Why was this order accepted when I didn't touch it?** If the order says **Accepted by itself**, auto-accept is on. If it does not say so, another member of staff accepted it.

**How do I stop orders being accepted by themselves?** Turn off **Auto-accept** in Orders settings.

**I ran out of rice after accepting. What do I do?** You cannot decline an accepted order. Cancel it, or agree a change with the customer.

## Related

- The Orders page (`orders/orders-page`): the lists, the filters and working with the keyboard.
- New order (`orders/new-order`): making an order for a customer yourself, on the phone.
- Moving an order on (`orders/moving-an-order-on`): what to do after you accept.
- Cancelling and refunds (`orders/cancelling-and-refunds`): stopping an accepted order and sending money back.
- Orders settings (`orders/orders-settings`): turning auto-accept on or off.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): changing an order and agreeing a price.

---
id: orders/all-customer-orders
title: All customer orders
area: orders
also_called: [order history, old orders, past orders, older orders, order list, completed orders, declined orders, orders from customers, find an old order]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: []
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontOrders.tsx, web/src/lib/orders.ts, web/src/pages/WaitingOrders.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/OrderQueue.tsx, web/src/App.tsx, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/orders_tab.dart, api/storefront_orders.go, api/chat_fronts.go, api/chat_order_steps.go, api/whatsapp_storefront.go, api/order_places.go, api/auth.go, api/server.go, engine/storefront/orders.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 983da2648
---

# All customer orders

## What it is

All customer orders is the list of what customers sent you, new and old, newest first. It holds orders from your shop page, from chats and from the Taskiem app, and also bookings, questions, call-back requests and more.

The Orders page is for the work of today. This list is for looking back: an order that was finished, declined or called off is still here.

## When to use it

- A customer says "I ordered last week" and you need to find it.
- You want to see which orders you declined, or which ones ran out of time.
- You owe a customer a refund and want to see who.
- You want to see only what came from your Snacks page.
- Someone asked a question or for a call back on your page, and you want to find it.

## Words you will see

- **Open**: everything that is not finished yet.
- **Front**: one of the pages of your shop, such as your home page or a Snacks page.
- **Every front**: all your pages together.
- **New**: it waits for your answer.
- **Reference**: the order's number, such as AD-3HZ8YY.
- **Not paid yet**: a linked business's order that is still to be paid, on the terms you agreed with them.
- **No online payment**: the customer was not asked to pay on the page or in the app, and the order is not marked paid. One marked paid says **Paid in cash** or **Paid**. One paid in part says how much, such as "₦5,000 paid, ₦2,500 still to pay".
- **Pays before you prepare it · paid** (or **not paid**): an order from a business you are connected to, which pays as soon as you accept.
- **Waiting for their answer**: orders you sent to a customer, who has not said yes yet.

### What each row shows

| Part | On the web | On the phone |
| --- | --- | --- |
| Who | The first letter of the name, and the end of the phone number | The first letter of the name |
| What came in | In words, such as "Order from a chat" | Not in words. A question and a call-back have their own icon |
| Reference | Yes | No, open the order to see it |
| Items, or the service and time of a booking | Yes | Yes |
| Total | Yes | Yes |
| How it is paid | Yes | Yes |
| When it came in | Yes | Yes |
| Status | Yes | Yes |

### What came in

| On the web it says | What it is |
| --- | --- |
| Order | An order from your shop page |
| Order in the app | An order from a customer in the Taskiem app |
| Order from a chat | An order made from a customer's chat |
| From a linked business | An order from a business you are linked with |
| Question | Someone asked something on your page |
| Call-back | Someone asked you to call |
| Booking | A booking for a service |
| Hire | Something hired from you |
| Space booking | A hall or other space booked |
| Tickets | Tickets for an event |
| Enrolment | A place in a class |
| Quote | Someone asked for a price |

### What each status means

| Status | What it means |
| --- | --- |
| New | It waits for your answer |
| Waiting for payment | You accepted, and the customer has not paid yet |
| Paid | The customer paid |
| Accepted | You accepted it, and it is not finished |
| With a rider, On the way, At the door | It is out for delivery |
| Waiting for the customer to confirm new prices | The price changed, and the customer must say yes. In the filter it is called **New prices to confirm** |
| Completed | It is finished |
| Declined | You said no |
| Expired | Time ran out |
| Cancelled | It was called off |
| Refund due | Money must go back to the customer |
| Refunded | The money was given back |
| No-show | The customer did not come for a booking |

**Open** shows every status that is not finished, and also **Refund due**.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**, then **All customer orders**.
- **Phone:** tap the **Orders** tab, go down to **Older orders**, then tap **From customers**.
- **Chat:** in your chat with Taskiem, type `orders`. It lists open orders only.

## Who can use it

An owner, an admin, a shift manager and a cashier can see the list. So can anyone given a role of your own making that includes working the orders.

Staff who are limited to some places see only those places' orders in this list. It is the same when they type `orders` in chat.

Only an owner, an admin, or a role of your own that manages the shop can show the orders of one page. A shift manager and a cashier do not see **From** or **Every front**.

Names and phone numbers are partly hidden for everyone, such as "Z•••" and "•••2277".

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**. Shop pages, WhatsApp and Telegram may not be on yet for every business.

## How to

### Find an old order

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Beside **Show**, choose **All**, or the status you think it has, such as **Completed**.
3. Look for the reference, the items, or the end of the phone number.
4. Press the order to open it. It opens beside the list, or on its own page on a smaller screen.

**On the phone**

1. Tap the **Orders** tab, then **From customers** under **Older orders**.
2. At the top, tap **All**, or the status you think it has.
3. Look for the items, the time and the amount. The reference is not in this list. It is on the order's own page.
4. Tap the order to open it.

**In chat**

1. In your chat with Taskiem, type `orders` for the open ones, newest first. It shows up to 10.
2. For a time, type `orders today`, `orders yesterday`, `orders this week`, `orders last week`, `orders this month` or `orders last month`. You see how many came in, how many are still open, the total, and up to 10 of the newest. Bookings and questions are not counted, nor orders that were declined, cancelled or expired.
3. For one order, type `order` and its reference, such as `order AD-3HZ8YY`.

**What happens next:** you see the order. Looking changes nothing, and nobody is told.

**To undo it:** there is nothing to undo.

### Show only orders with one status

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Beside **Show**, choose a status: **Open**, **All**, **Completed**, **Declined**, **Expired**, **Refund due**, **New prices to confirm**, **Cancelled**, **No-show** or **Refunded**.

**On the phone**

1. Tap the **Orders** tab, then **From customers** under **Older orders**.
2. Tap a status at the top. Slide the row sideways to see them all.

**In chat**

You cannot choose a status in chat. Typing `orders` always shows the open ones.

**What happens next:** the list shows only the newest orders with that status, 50 at first. Press **Show more** under them for up to 200.

**To undo it:** choose **Open** again. The list always starts on **Open**.

### Show only orders from one of your pages

You need two or more pages, and a role that manages the shop.

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Beside **From**, choose the page.

**On the phone**

1. Tap the **Orders** tab, then **From customers** under **Older orders**.
2. Tap **Every front**.
3. Tap the page.

**In chat**

1. In your chat with Taskiem, type `orders for` and the page's name, such as `orders for Snacks`. It shows that page's open orders, up to 10.

**What happens next:** the list shows only what came from that page. The status you chose stays.

**To undo it:** choose **Every front**. In chat, type `orders`.

### Load the newest orders now

The list on the web and the phone refreshes itself while it is open, so you rarely need this.

**On the web**

1. On the All customer orders page, press **Refresh**.

**On the phone**

1. On the From customers page, pull the list down and let go.

**In chat**

1. Type `orders` again. An old answer in the chat does not change.

**What happens next:** new orders show at the top.

**To undo it:** there is nothing to undo.

## Every setting

There is nothing to set up here. What you choose in **Show** and **From** is only for your own look at the list, and does not change what others see.

## Messages it sends

None. Looking at the list, choosing a status or pressing **Refresh** does not message anyone.

## If something goes wrong

### I can't find an order

- The list starts on **Open**. Choose **All**, or **Completed**.
- The list shows the newest 50 for what you chose. Press **Show more** under it for up to 200. For an older order, choose its status or its page, so that fewer orders come before it. In chat, type `order` and its reference.
- It may be an order you sent to a customer who has not said yes yet. On the web those are above the list, under **Waiting for their answer**.
- You may be limited to some places. Ask an owner or an admin.

### "Nothing with this status."

You have no orders with the status you chose. Choose another one, or **All**.

### "No orders yet."

Nothing is open, or nothing came from the page you chose. Choose **All** and **Every front** to be sure. If you have never had an order, share your page.

### I can't see "From", or "Every front"

You have only one page, or your role does not include managing the shop.

### Chat says "No front is called Snacks. Your fronts: ..."

The name does not match one of your pages. Use a name from the list in the answer.

### Chat says "Your role in Ada's Kitchen does not include this"

You typed `orders for` and a page. That needs a role that manages the shop. Type `orders` instead to see all open orders.

### The total shows a dash

Hires, space bookings, tickets, enrolments, quotes, questions and call-backs show a dash for the total here. Open one to see what it holds.

## What it does not do

- It has no search box, and you cannot choose dates on the web or the phone. In chat you can ask for a day, a week or a month.
- It shows at most the newest 200 orders for what you chose.
- You cannot accept, decline or move on an order from the list. Open the order, or use the Orders page.
- It has no button to download or print the list.
- It does not show the customer's full name or phone number.

## Questions people ask

**Where are my completed orders?** On the web, choose **Orders**, **All customer orders**, then **Completed** beside **Show**. On the phone, tap the **Orders** tab, **From customers**, then **Completed**.

**What is the difference between this and the Orders page?** The Orders page shows orders by the step they are at, for working on them. This list shows everything customers sent, also what is long finished.

**How far back does it go?** It shows the newest 50 orders for the status and page you chose, and up to 200 when you press **Show more**.

**Can I see last month's orders?** Yes, in chat. Type `orders last month`. You see how many there were, the total, and up to 10 of them. Those declined, cancelled or expired are left out.

**Why is a customer's name only one letter?** Names and phone numbers are partly hidden in lists. Open the order to see what your role allows.

**Can my cashier see this list?** Yes. If you limited them to some places, they see only those places' orders here.

**Does it show orders from businesses I am linked with?** Yes, they are among the others. **Orders from linked businesses** shows theirs alone.

**Does looking at an order tell the customer?** No.

## Related

- The Orders page (`orders/orders-page`): working today's orders, step by step.
- One order (`orders/one-order`): everything on an order's own page.
- Accepting and declining orders (`orders/accepting-and-declining`): answering a new order.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): the list of theirs alone.
- Places you sell from (`orders/places`): limiting staff to some places.

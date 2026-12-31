---
id: orders/orders-page
title: The Orders page
area: orders
also_called: [order list, orders tab, order queue, order board, see my orders, find an order, today's orders, orders this week, old orders, pending orders, order stages]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/OrderQueue.tsx, web/src/pages/OrderBoard.tsx, web/src/lib/orderBoard.ts, web/src/lib/orderQueue.ts, web/src/lib/orderSettings.ts, web/src/lib/orderPlaces.ts, web/src/pages/WaitingOrders.tsx, web/src/lib/waitingorders.ts, web/src/pages/StorefrontOrders.tsx, web/src/lib/orders.ts, web/src/pages/Areas.tsx, web/src/pages/ChatTools.tsx, web/src/lib/tools.ts, web/src/pages/ChatOrderDay.tsx, web/src/lib/orderDay.ts, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/order_pickers.dart, mobile/lib/chat/order_places.dart, mobile/lib/chat/order_day_card.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/tool_sheet.dart, api/order_queue.go, api/order_places.go, api/order_drafts.go, api/areas.go, api/whatsapp_storefront.go, api/whatsapp_riders.go, api/chat_order_steps.go, api/chat_spending.go, api/chat_actions.go, engine/storefront/queue.go, engine/storefront/orders.go, engine/orderqueue/orderqueue.go, engine/areas/areas.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 983da2648
---

# The Orders page

## What it is

The Orders page shows every order that still needs work, sorted by the step it has reached: **To accept**, **Waiting for the customer**, **Preparing**, **Ready** and **On the way**. **Done** and **Cancelled** hold today's finished orders.

It holds orders from your customers and orders from other businesses you are linked with, in one list. On the web it is a page called **Orders**, shown as a board or as a list. On the phone it is the **Orders** tab. In your chat with Taskiem you can ask for the same orders by typing.

This page is about finding and reading orders. Accepting them, moving them on and cancelling them have their own pages.

## When to use it

- You want to know what to cook, pack or send next.
- You want to see how many orders are at each step.
- You want only the paid orders, only the ones to be paid on delivery, or only one branch's orders.
- You sent an order to a customer to confirm and want to know if they have answered.
- You want to see orders from yesterday, last week or last month.
- You want to work through many orders quickly with the keyboard.

## Words you will see

- **To accept**: new orders waiting for your yes or no.
- **Waiting for the customer**, as a step: you accepted, and the customer still has to do something, usually pay.
- **Waiting for their answer**: orders you wrote for a customer and sent to them in a chat, which they have not confirmed yet.
- **Preparing**: accepted orders being made or packed. Your business may have given it another name, and may have added a second step after it.
- **Ready**: made, and waiting to be collected or sent out.
- **On the way**: out for delivery.
- **Done**: finished today. **Cancelled**: declined or cancelled today.
- **Paid**: the money is in.
- **Part-paid**: some of the money is in, such as a deposit.
- **Pay on delivery**: the customer pays when they get it.
- **On credit** (web) or **Credit** (phone): a linked business you let pay later will pay after it gets the goods.
- **Not paid**: no money recorded yet. Web only. On the phone, an unpaid order shows no payment word.
- **I'm on it**, or **Sam is on it**: who is dealing with the order now.
- **Accepted by itself**: auto-accept took the order. Nobody pressed Accept.
- **Note**: the customer wrote something. Open the order to read it.
- **Place**: one of your branches or shops.
- **Board**: on the web, a column for each step, with a card for each order. It shows only on a wide screen.
- **List**: on the web, one step at a time, with boxes to tick.
- **Linked businesses**: other businesses on Taskiem that you are connected to and that order from you.
- **Order number**: the letters and numbers that name an order, such as AD-3HZ8YY. An order from a linked business starts with P, such as P-7KM2QX.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**. On a wide screen it opens as a board, until you choose **List**. On a smaller screen it is always the list.
- **Phone:** tap the **Orders** tab at the bottom.
- **Chat:** in your chat with Taskiem, type `orders`.

## Who can use it

An owner, an admin, a shift manager and a cashier can see and work the Orders page. So can anyone given a role of your own making that includes looking after orders. The **Settings** link on the page (a gear on the phone) shows only for an owner, an admin, or a role that manages the shop.

Someone who works only at certain places sees only those places' orders on the Orders page.

Other members of staff cannot use it. On the web they see "You cannot work the orders here. Ask an owner or a manager for the access." On the phone they see "No orders for you here".

The **Orders** part of Taskiem must be on for your business. Asking for orders by typing in chat also needs the **Online shop** part to be on.

WhatsApp and Telegram may not be on yet for every business. Your chat with Taskiem inside the app works the same way.

## How to

### See the orders at each step

**On the web**

1. In the menu, choose **Orders**.
2. If you see a board, each step has its own column, with the number of orders in it. Press a customer's name to open the order beside the board.
3. If you see a list, choose a step, such as **Preparing**. The steps are in a row at the top of the page. The number above each step is how many orders are in it. Press an order's number to open it.
4. Read the orders. Each shows its number, the customer, the items, the payment, the amount and how long it has waited. The oldest order is at the top.

The list opens on **To accept** when orders are waiting there. If none are, it opens on the first step that has orders. The board shows **Waiting for the customer** only while an order waits there.

**On the phone**

1. Tap the **Orders** tab.
2. Tap a step along the top, such as **Preparing**. The number above each step is how many orders are in it.
3. Tap an order to open it.
4. Pull the list down to refresh it.

The phone has no **Cancelled** step at the top. Find cancelled orders under **Older orders**, **From customers**. **Waiting for the customer** shows at the top only when it holds orders.

**In chat**

1. In your chat with Taskiem, type `orders`. You see "Open orders, newest first:" and up to 10 orders, each with its number, items, total and where it is.
2. To see one order, type `order` and its number, for example `order AD-3HZ8YY`.

**What happens next:** the list on the web and the phone reads itself again every 30 seconds, so new orders appear without you doing anything. **Done** and **Cancelled** empty when your business's day ends. The other steps keep an order until it is finished, however many days that takes.

**To undo it:** nothing changes when you look.

### Use the board, or change to the list

The board and the list show the same orders. Use the board to see every step at once and move one order at a time. Use the list to tick many orders, or to work with the keyboard keys.

**On the web**

1. In the menu, choose **Orders**. You see **Board** and **List** at the top only when your screen is wide enough.
2. Press **Board** or **List**.
3. On the board, each order that you can move has one button for its next step, such as **Accept**, **Mark ready**, **I'll deliver it**, **Collected** or **Delivered**. Press it to move the order. It does not ask "are you sure?", and the customer may be told.
4. To read an order first, press the customer's name. The order opens beside the board. Press **Close** to put it away.
5. For finished orders, press **Done** or **Cancelled** above the columns. They open in the list.

A column shows its 50 oldest orders. Press **See all in the list** under it for the rest. An order has no button while its rider has it, or while the customer still has to pay.

**On the phone**

The phone has no board. Tap the **Orders** tab, then a step along the top.

**In chat**

There is no board in chat. Type `orders` to see the open orders.

**What happens next:** the browser remembers what you chose for the next time. When you move an order on the board, the page says what was done, such as "AD-3HZ8YY: Accepted 1", and the order goes to its next column. If it fails, press **Try again**.

**To undo it:** press **Board** or **List** again to change the view. An order you moved on the board cannot be put back a step on the web.

### Show only one place's orders

You see this only if your business has two or more places and you work at more than one of them.

**On the web**

1. In the menu, choose **Orders**.
2. Beside **Place:**, choose a place. In the list, the number beside each name is how many orders it has at this step.
3. To see them all again, choose **All places**. Each order then shows the name of its place.

**On the phone**

1. Tap the **Orders** tab.
2. Tap **Place: All places**.
3. Tap a place. The list says how many orders each place has to accept.

**In chat**

You cannot choose one place in chat. Use the web or the phone.

**What happens next:** the steps and their numbers are for that place only.

**To undo it:** choose **All places**.

### Show only paid orders, or only pay on delivery

**On the web**

1. In the menu, choose **Orders**. In the list, choose a step.
2. Above the orders, press **Paid** or **Pay on delivery**. Only one of the two can be on.
3. Press it again to see every order.

**On the phone**

1. Tap the **Orders** tab, then a step.
2. Tap **Filter**.
3. Under **How they pay**, tap **Paid** or **Pay on delivery**.
4. Tap **Show orders**. The word **Filter** then shows how many choices are on, such as **Filter · 1**.

**In chat**

You cannot filter orders by payment in chat. Use the web or the phone.

**What happens next:** only those orders are listed. **Paid** also shows orders that are part-paid. They are marked **Part-paid**: open the order to see what is left. **Pay on delivery** shows only the ones still to be paid. On the web, the number beside the step's name does not change: it still counts every order at that step.

**To undo it:** on the web, press the same button again. On the phone, tap **Filter**, then **Clear**.

### Show only customers' orders, or only linked businesses' orders

**On the web**

1. In the menu, choose **Orders**. In the list, choose a step.
2. Above the orders, press **Customers** or **Linked businesses**. Only one of the two can be on.

**On the phone**

1. Tap the **Orders** tab, then a step.
2. Tap **Filter**.
3. Under **Who from**, tap **Customers** or **Linked businesses**.
4. Tap **Show orders**.

**In chat**

On the web and on the phone, in your chat with Taskiem, open **Tools** and choose **Orders**. This tool lists orders from linked businesses only. You cannot list only customers' orders in chat.

**What happens next:** only those orders are listed.

**To undo it:** on the web, press the same button again. On the phone, tap **Filter**, then **Clear**.

### See the rest of a long list

**On the web**

1. On the board, press **See all in the list** under the column.
2. In the list, go to the bottom. It shows 50 orders at first.
3. Press **Show more** for the next 50.

**On the phone**

1. Go to the bottom of the list. It shows 50 orders at first.
2. Tap **Show more**.

**In chat**

Chat shows 10 orders at most. Use the web or the phone for the rest.

**What happens next:** the next orders are added under the ones you have.

**To undo it:** nothing changes when you look.

### See how many orders came today, and how much money

**On the web**

The Orders page does not show the day's total. Your chat with Taskiem does.

1. In the menu, choose **Chat**, then **Taskiem**.
2. Read the bar at the top, such as "7 orders today · 3 need you". It shows while there are orders still open.
3. For the money, find the card called **Today's orders** in the same chat, or type `orders today`.

**On the phone**

1. Tap the **Orders** tab.
2. Read the line under the title, such as "214 today · ₦1,284,000".

**In chat**

1. In your chat with Taskiem, type `orders today`. You see, for example, "Today: 12 orders, 3 still open, ₦96,500 in all." and the newest orders.

**What happens next:** the total is what the orders come to, not the money you have received. Cancelled, declined and expired orders are left out. In chat, today starts at midnight. On the phone and on the card, the day ends at the time set in Orders settings, which is 10pm unless you changed it, so the two numbers can differ late at night.

**To undo it:** nothing changes when you look.

### See orders for a day, a week or a month

**On the web**

The web has no list by date. You can look through older orders.

1. In the menu, choose **Orders**, then **All customer orders**. The newest order is first.
2. Beside **Show**, choose which orders: **Open**, **All**, **Completed**, **Declined**, **Expired**, **Refund due**, **New prices to confirm**, **Cancelled**, **No-show** or **Refunded**.
3. For orders from linked businesses, go back and choose **All linked orders**.

**All customer orders** shows the 50 newest for each choice. Press **Show more** for up to 200. For an older one, type `order` and its number in chat.

**On the phone**

The phone has no list by date either.

1. Tap the **Orders** tab and go down to **Older orders**.
2. Tap **From customers** or **From linked businesses**.
3. Under **From customers**, tap a group along the top, such as **Completed**. It shows the 50 newest in each group, and up to 200 when you tap **Show more**.

**In chat**

1. In your chat with Taskiem, type one of these: `orders today`, `orders yesterday`, `orders this week`, `orders last week`, `orders this month` or `orders last month`. A week starts on Monday.

You see how many orders there were, how many are still open, what they come to, and the 10 newest. Declined, cancelled and expired orders are left out.

**What happens next:** you can open any order to read it.

**To undo it:** nothing changes when you look.

### See orders waiting for a rider

This list is for orders that are to be delivered, are accepted, and have no rider yet. It needs at least one active rider in your business.

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. When an order needs a rider and no order is waiting to be accepted, the bar at the top says so, such as "7 orders today · 1 needs a rider". Press the bar.
3. The Orders page opens on **Needs a rider**. Press an order's number to open it and give it to a rider.

You can also press **Needs a rider** at the top of the Orders page. It shows how many there are, and only when there are some.

**On the phone**

1. In your chat with Taskiem, tap the bar at the top when it says an order needs a rider and nothing needs accepting. Or type `menu`, tap **Riders**, then tap **Give an order to a rider**.
2. The page **Give to a rider** opens. **Ready** shows the orders that can go. **With a rider** shows the ones a rider has.
3. Tap an order to choose its rider.

**In chat**

1. In your chat with Taskiem, type `deliveries`. You see today's deliveries, with each one's rider and step, such as picked up or delivered. It lists orders already offered to a rider, not the ones still waiting for one.

**What happens next:** an order leaves this list as soon as a rider is asked to take it, or you say you will deliver it yourself. Orders older than 14 days are not listed.

**To undo it:** nothing changes when you look.

### See orders waiting for the customer to say yes

These are orders you wrote for a customer and sent to them in a chat to confirm. They are not real orders yet.

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Look under **Waiting for their answer**, above the list. It shows when **Show** is on **Open** or **All**, and only if something is waiting.
3. Each one shows the customer, the total, how many items, when it was sent, and **Waiting** or **Changed since you sent it**.
4. Press one to open your chat with that customer.

**On the phone**

1. Tap the **Orders** tab and go down to **Waiting for their answer**. It shows only if something is waiting.
2. Tap one to open your chat with that customer.

**In chat**

You cannot list these in your chat with Taskiem. Use the web or the phone.

**What happens next:** when the customer confirms, it becomes an order and leaves this list.

**To undo it:** nothing changes when you look.

### Send an order to the customer again after you changed it

This sends the customer a message. Do it when the order says **Changed since you sent it**, because the customer still has the old version.

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Under **Waiting for their answer**, find the order that says **Changed since you sent it**.
3. Press **Send again**. A box asks, for example, "Send the order to Amaka again?" and shows how many items and the total.
4. Press **Send again**. You see "Sent again to Amaka". If you changed your mind, press **Cancel** instead.

**On the phone**

1. Tap the **Orders** tab and go down to **Waiting for their answer**.
2. Find the order that says **Changed since you sent it**.
3. Tap **Send again**, and confirm.

**In chat**

You cannot send it again from your chat with Taskiem. Use the web or the phone.

**What happens next:** the customer gets the order as it is now, in the chat you have with them. Their yes confirms it.

**To undo it:** a message that has been sent cannot be taken back. Change the order and send it again, or write to the customer.

### Work through orders with the keyboard

Take care with **A**: it accepts at once and does not ask "are you sure?".

**On the web**

1. In the menu, choose **Orders**. If you see **Board** and **List** at the top, press **List**. Then choose a step. The keys are listed at the bottom of the page.
2. Press the down and up arrows to move from order to order.
3. Press **X** to tick the order you are on. Press it again to take the tick off.
4. Press one of these:
   - **A**: accept.
   - **D**: decline. It asks you first.
   - **R**: ready. It moves the order to its next step. It does nothing in **To accept**.
   - **T**: I'm on it. If you are already on it, it lets go.
   - **Enter**: open the order.

If any orders are ticked, A, D, R and T work on all the ticked ones. If none are ticked, they work on the order you are on.

On the board, the arrow keys only move from card to card. Press **Enter** to open the order. The letter keys do nothing there.

**On the phone**

The phone has no keyboard keys for orders. Swipe an order instead: to the right to accept it or move it on, to the left for everything else.

**In chat**

There are no keyboard keys in chat.

**What happens next:** the page says what was done, such as "Accepted 2".

**To undo it:** pressing **T** again lets the order go. An accepted or declined order cannot be put back.

### Start something new from the Orders tab

**On the web**

The Orders page has no button for this.

**On the phone**

1. Tap the **Orders** tab.
2. Tap the round **+** at the bottom right.
3. Choose **New order**, **Record a sale**, **Stock in** or **Booking**.

You see only what your role allows and what your business has turned on. If there is only one, it opens at once.

**In chat**

The **+** is only on the phone.

**What happens next:** the page or form for what you chose opens. Nothing is saved until you finish it.

**To undo it:** go back before you finish.

### Open the Orders tool in chat

The tool called **Orders** lists orders from businesses you are linked with. It does not show customers' orders.

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Press the button with four squares beside the message box, then **Orders**. Or type `/orders` and choose **Orders**.
3. Choose an order to see it, or press **Open orders** for the full page.

**On the phone**

1. Open your chat with Taskiem.
2. Tap the button with four squares in the message box, then **Orders**.
3. Tap an order to see it.

**In chat**

The Tools panel is part of the Taskiem app. It is not in WhatsApp or Telegram. Type `orders` there instead.

**What happens next:** the tool opens over the chat. Close it to go back.

**To undo it:** nothing changes when you look.

### Turn the Orders part of Taskiem on or off

Only an owner can do this. Turning it off hides orders for everyone in the business. Nothing is deleted.

**On the web**

1. In the menu, choose **Settings**, then **What your business uses**.
2. Find **Orders** and use its switch.
3. To turn it off, you must first turn off anything that needs it. If it says "Online shop needs it.", turn off **Online shop** first. Your shop page then goes too.
4. The page asks "Turn off Orders?" Press **Turn off**, or **Keep it on** if you changed your mind. If some of your business's automatic steps use it, the page lists them and the button says **Turn off anyway**.

To turn it on, use the same switch. It does not ask again.

**On the phone**

You cannot do this on the phone. An owner does it on the web.

**In chat**

You cannot turn it on or off in chat.

**What happens next:** when it is off, **Orders** leaves the menu, and anyone who opens the page sees "Orders is not turned on for your business."

**To undo it:** use the switch again. Everything comes back. If you turned off **Online shop** too, turn that back on as well.

## Every setting

### Orders

- **What it does:** turns the whole Orders part of Taskiem on or off for your business: orders from your shop, refunds and quotes, and orders to and from linked businesses.
- **Choices:** on or off.
- **Starts as:** on if you said, when you joined, that you sell things or deliver for businesses. Off if you chose only billing customers for a service, or running a school.
- **When you change it:** off hides orders from everyone. Nothing is deleted. It cannot be off while **Online shop** is on.
- **Who can change it:** an owner. Others can see it but have no switch.
- **Where:** on the web, **Settings**, **What your business uses**. Not on the phone or in chat.

The names of the steps, and which steps you use, are set in Orders settings.

## Messages it sends

Looking at orders sends nothing. One button here sends a message: **Send again** sends the customer the order as it is now, in the chat you have with them, and asks them to confirm it.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "You cannot work the orders here. Ask an owner or a manager for the access." (web) or "No orders for you here" (phone) | Your role does not include orders. Ask an owner to change it. |
| "Orders is not turned on for your business." | An owner turns it on, on the web, in **Settings**, **What your business uses**. |
| "Nothing in Preparing right now.", or another step's name, or "Nothing here." on the board (web), or "Nothing here now" (phone) | No order is at that step. Look at the other steps. |
| "None like this here now" (phone) or "None of these." on the board (web) | Your filter hides the orders. On the phone, tap **Filter**, then **Clear**. On the web, press the filter again. |
| "Nothing to accept. Auto-accept is on." | Orders are accepted without you. Look in **Preparing**. |
| "No order needs a rider now." | Every delivery has a rider, or no order is ready for one. |
| "The orders waiting for customers could not be loaded." | Check your internet, then press **Try again**. |
| "No open orders." (chat) | No order is waiting for work. |
| "There is no order" and the number (chat) | The number is wrong, or the order belongs to a place you do not work at. |
| "someone changed this order since you opened it; look at it again" | Another person changed the order before you sent it. Open it again, then send it. |

**I typed `orders` in chat and only got a menu.** The Orders or Online shop part of Taskiem may be off for your business. Ask an owner.

**An order I am looking for is not on the page.** On the web, check that no filter is pressed and **Place:** is on **All places**. If it was finished or cancelled before today, look in **All customer orders** on the web, or **Older orders** on the phone.

**The customer's name is hidden, such as "B•••".** Taskiem hides customers' names and phone numbers in the lists. An owner can open the order and choose **Show customer's details**, and so can someone whose role lets them see personal details. Taskiem records that they looked.

**I cannot see Board and List on the web.** Your window is not wide enough for the board, so you have the list. Make the window wider, or use a bigger screen.

**I cannot tick orders on the web.** You are on the board. Press **List** at the top.

**I cannot find Needs a rider on the web.** It is a link at the top of the Orders page. It shows only while an order needs a rider.

## What it does not do

- **All customer orders** shows at most the 200 newest for each choice.
- It has no search box and no list by date. For dates, type `orders last week` or a similar line in chat.
- The web page does not show the day's total. The phone does.
- It does not show how much money you have received. The totals are what the orders come to.
- It does not keep old **Done** and **Cancelled** orders on the page. They move to **All customer orders** on the web and **Older orders** on the phone.
- It cannot print the list or save it as a file.
- It cannot filter by item, by customer or by rider.
- The phone has no keyboard keys, and the web has no **+** button.

## Questions people ask

**Why is an order from last week still in Preparing?** Nobody has marked it ready or done. An order stays at its step until someone moves it on.

**Where did yesterday's finished orders go?** On the web, choose **All customer orders**. On the phone, go down to **Older orders**. **Done** shows only today's.

**Which order should I do first?** The one at the top. The oldest is first.

**Why does the number not change when I press Paid?** The number beside the step counts every order at that step. The filter changes only the list.

**Can I see how many orders I got last month?** Yes. Type `orders last month` in your chat with Taskiem.

**Why does my cashier see fewer orders than me?** They may be set to work only at certain places. They see only those places' orders.

**What is the difference between Waiting for the customer and Waiting for their answer?** **Waiting for the customer** is a step on the Orders page. It holds orders you accepted that the customer still has to pay for or agree to. **Waiting for their answer** is a list under **All customer orders**. It holds orders you wrote and sent to a customer who has not said yes.

**Do I have to refresh the page?** No. It reads itself again every 30 seconds.

**Can I rename Preparing?** Yes, in Orders settings.

**If I turn Orders off, will I lose my orders?** No. They are hidden until you turn it on again.

## Related

- Accepting and declining orders (`orders/accepting-and-declining`): saying yes or no to a new order.
- Moving an order on (`orders/moving-an-order-on`): **I'm on it**, ready, on the way and delivered.
- One order (`orders/one-order`): what an order's own page shows.
- All customer orders (`orders/all-customer-orders`): older and finished orders.
- Orders settings (`orders/orders-settings`): the steps you use, their names, and when the day ends.
- Order notifications (`orders/order-notifications`): how you hear about new orders.
- New order (`orders/new-order`): writing an order for a customer and sending it to them.
- To make today (`stock/made-daily`): what to make for the day's orders.
- Orders to suppliers (`stock/orders-to-suppliers`): what your business is buying.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): working with another business's order.

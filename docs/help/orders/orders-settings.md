---
id: orders/orders-settings
title: Orders settings
area: orders
also_called: [order stages, order steps, kitchen steps, auto-accept, accept orders automatically, rename Preparing, second step, closing time, end of day, how orders move, usual wait, waiting time for customers]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [orders]
on: [web, phone]
sources: [web/src/pages/OrderSettings.tsx, web/src/lib/orderSettings.ts, web/src/pages/OrderPlaces.tsx, web/src/pages/OrderQueue.tsx, web/src/pages/StorefrontOrders.tsx, web/src/lib/orderCard.ts, web/src/App.tsx, mobile/lib/chat/orders_settings.dart, mobile/lib/chat/order_places.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/door.dart, mobile/lib/kit/open_settings.dart, api/order_queue.go, api/order_auto_accept.go, api/order_batch.go, api/order_card.go, api/order_finish.go, api/order_days.go, api/order_made_daily.go, api/areas.go, api/auth.go, api/whatsapp_approvals.go, engine/orderqueue/orderqueue.go, engine/storefront/steps.go, engine/storefront/queue.go, engine/storefront/made_daily.go, engine/access/access.go, engine/lang/messages/en.json, engine/db/migrations/01509_order_stages.sql, engine/db/migrations/01514_auto_accept.sql, engine/db/migrations/01518_order_card.sql]
verified: 498722b4b
---

# Orders settings

## What it is

Orders settings is where you decide how orders move through your business. You choose whether new orders are accepted without anyone pressing Accept, which steps an order goes through, what you call each step, when your day ends, and whether customers see how long orders usually take.

Every change is saved at once. There is no Save button for the whole page.

## When to use it

- You accept every order anyway, and you are tired of pressing **Accept**.
- Your kitchen says "Cooking", not "Preparing", and you want Taskiem to say the same.
- Your work has two parts, such as cutting and then sewing, and you want to see which part each order is in.
- You never deliver, so you do not need **On the way**.
- You close at 2am, and orders at 1am are counting for the wrong day.
- A worker took an order and left, and you want it to go back to everyone sooner.
- Customers keep asking "how long will it take?"

## Words you will see

- **Stage** or **step**: where an order has reached, such as **Preparing** or **Ready**. Each one is a list on the Orders page.
- **Auto-accept**: new orders are accepted without anyone pressing Accept.
- **Accepted by itself**: what an order says when auto-accept took it.
- **Second step**: one more step of your own, between **Preparing** and **Ready**.
- **The day ends at**: the time your business day stops and the next one starts.
- **Let go of an order after**: how long an order stays with the person who pressed **I'm on it**, when they do nothing with it.
- **I'm on it**: what a member of staff presses to say they are dealing with an order.
- **Place**: a shop, kitchen or pickup point you sell from. Many businesses have only one.
- **How an order moves here**: on the phone, the green picture at the top of Orders settings. It shows your steps in order.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**, then **Settings**, beside **All customer orders** near the top of the page.
- **Phone:** tap the **Orders** tab, then the gear at the top.
- **Chat:** Orders settings is not in chat. Typing `orders settings` does not open it. Use the web or the phone.

## Who can use it

An owner and an admin can open Orders settings and change it. So can anyone given a role of your own making that includes managing the shop.

A shift manager and a cashier work the orders but cannot change these settings. They do not see **Settings** on the web's Orders page, or the gear on the phone. If they open the address on the web, they read "Only an owner or a manager can change how orders are worked."

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**.

## How to

### Turn auto-accept on or off

Turning it on also accepts the orders already waiting, within a few seconds. Their customers are told, and accepting cannot be undone. Look at **To accept** first and decline what you cannot make.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Find **Auto-accept**. With one place, the switch is called **Accept every order by itself**. With several places, there is one switch for each place, with its name.
3. Press the switch. Before it turns on, a box asks "Turn on auto-accept?" Press **OK**, or **Cancel** to stop. You see "Auto-accept on" or "Auto-accept off".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. With one place, find **Accepting** and tap the switch beside **Accept every order by itself**. Before it turns on, the phone asks "Turn on auto-accept?" Tap **Turn on**. You see "Auto-accept on" or "Auto-accept off".
3. With several places, tap **Places**, then the place, and use **Accept orders by itself** there.

**In chat**

You cannot change auto-accept in chat. Use the web or the phone.

**What happens next:** with it on, each new order skips **To accept** and says **Accepted by itself**. The customer is told it is confirmed, or is sent how to pay, as if you had pressed Accept. With it off, new orders wait in **To accept** for someone.

**To undo it:** turn the switch the other way. Orders already accepted stay accepted. If you cannot make one, cancel it.

### Change what a step is called

You can rename **Preparing**, **Ready** and **On the way**. You cannot rename **To accept**, **Waiting for the customer**, **Done** or **Cancelled**. Customers who order in the Taskiem app see your names on their order, so choose words they will understand.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Stages you use**, find the box named **What you call** and the step, such as **What you call Preparing**. A step that is turned off has no box. Turn it on first.
3. Type the new name, up to 30 letters, such as Cooking.
4. Press **Save** beside it. You see "Name saved".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Stages you use**, tap the step, such as **Preparing**. **Rename** is written under it.
3. Type the new name, up to 30 letters.
4. Tap **Save**. The new name shows on the page. To leave it as it was, tap **Cancel**.

**In chat**

You cannot rename a step in chat. Use the web or the phone.

**What happens next:** the new name shows at once on the Orders page, for orders already there too, and on the order of a customer who ordered in the Taskiem app.

**To undo it:** type the old name and save it again.

### Add a second step

A tailor may want Cutting and then Sewing. A caterer may want Cooking and then Packing. You can add one step of your own, after **Preparing** and before **Ready**.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Stages you use**, make sure **Preparing** is on. **Second step** is just under it.
3. In **Second step's name**, type a name of up to 30 letters, such as Packing.
4. Press **Save**. You see "Second step: Packing".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Stages you use**, tap **Add a second step**. You see it only while **Preparing** is on.
3. Type a name of up to 30 letters, such as Packing.
4. Tap **Save**. The step now shows under **Preparing**.

**In chat**

You cannot add a step in chat. Use the web or the phone.

**What happens next:** the Orders page has a new list with your step's name. An order goes from **Preparing** to your step, then to **Ready**.

**To undo it:** remove the second step on the same page.

### Remove the second step

Move the orders out of the second step first. Orders still in it move to **Ready** when you remove it, even if they are not finished. You are asked before it happens.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Second step**, clear the box **Second step's name**.
3. Press **Save**. A box asks "Stop using Packing?" and says where its unfinished orders go. Press **Stop using it**, or **Keep it**. You then see "No second step".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Stages you use**, tap your second step.
3. Tap **Remove**. The phone asks "Stop using Packing?" Tap **Stop using it**, or **Keep it**.

**In chat**

You cannot remove a step in chat. Use the web or the phone.

**What happens next:** the list goes from the Orders page. Orders go from **Preparing** straight to **Ready**.

**To undo it:** add the second step again with the same name.

### Stop using a step, or use it again

You can turn off **Preparing**, **Ready** and **On the way**, but at least one of them must stay on. If you have a second step, remove it before you turn off **Preparing**.

A customer who will collect is told that their order is ready even if you do not use **Ready** or **Preparing**. You press **Tell them it's ready** instead of moving the order to a step.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Stages you use**, press the switch beside the step. You see, for example, "On the way is not used" or "On the way is used".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Stages you use**, tap the switch beside the step. Under its name it says "Not used", and the step leaves the green picture at the top.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the step's list goes from the Orders page. Orders that were in it are not lost. They show in the next step you use, or in the step before it if there is none after.

**To undo it:** turn the switch on again. Orders that have not moved since go back to that step.

### Change when your day ends

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Your day**, open **The day ends at** and choose a time. You see, for example, "The day ends at Midnight".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Your day**, tap **The day ends at**.
3. Tap a time. It is saved, and the new time shows on the page.

**In chat**

You cannot change it in chat. Use the web or the phone.

**What happens next:** new orders are counted by the new time. Orders already in keep the day they had.

**To undo it:** choose the old time again. Orders that came in between keep the day they were given.

### Change how long an order stays with someone

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Your day**, open **Let go of an order after** and choose a time. You see, for example, "Orders are let go after 1 hour".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. Under **Your day**, tap **Let go of an order after**.
3. Tap a time. It is saved, and the new time shows on the page.

**In chat**

You cannot change it in chat. Use the web or the phone.

**What happens next:** the new time counts at once, also for orders someone is on now. If you choose 15 minutes, an order left alone for 20 minutes is free for anyone at once.

**To undo it:** choose the old time again.

### Show customers how long orders usually take

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Find **Customers**. With one place, the switch is called **Show how long orders usually take**. With several places, there is one switch for each place, with its name.
3. Press the switch. You see "Customers now see how long orders usually take" or "Customers now see the stage only".

**On the phone**

1. Tap the **Orders** tab, then the gear.
2. With one place, find **Customers** and tap the switch beside **Show how long orders usually take**. You see "Customers see how long it usually takes" or "Customers see the stage only".
3. With several places, tap **Places**, then the place, and use **Show customers the usual wait** there.

**In chat**

You cannot change it in chat. Use the web or the phone.

**What happens next:** a customer who ordered in the Taskiem app sees a line on their order such as "Usually ready in about 40 minutes", until it is ready. Nothing shows until enough of your orders have been marked ready.

**To undo it:** turn the switch off. The line goes from customers' orders.

## Every setting

### Auto-accept

- **What it does:** accepts new orders from customers and from businesses you are connected to, without anyone pressing Accept, at any hour of any day. For a customer's order, it does not check whether you have enough stock or enough staff. A business's order still waits when it goes over the limit you gave them, suggests another price, has an item with no price, or asks for more than you have left.
- **Choices:** on or off. With several places, each place has its own switch.
- **Starts as:** off. Every order waits for someone.
- **When you change it:** turning it on accepts new orders and the ones already waiting in **To accept**, within seconds. The orders say **Accepted by itself**. Turning it off affects only orders that come in after. If you once turned on a switch for one business alone, it stops on the date shown on that business's page. After that, this switch does it for everyone.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone. On the phone, with several places, it is on each place's own page and is called **Accept orders by itself**.

### Preparing

- **What it does:** a step for orders you have accepted and are working on.
- **Choices:** used or not used, and its name, from 1 to 30 letters.
- **Starts as:** used, and called Preparing.
- **When you change it:** if you stop using it, accepted orders go straight to the next step you use, usually **Ready**, and so do orders that were in it. Taskiem does not tell customers that these orders are ready, because nobody pressed anything. When an order to be collected is really ready, press **Tell them it's ready**, or open it and press **It's ready**. A customer who ordered in the Taskiem app still sees the step's name on their order until then. You cannot stop using it while you have a second step.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone.

### Second step

- **What it does:** adds one more step of your own after **Preparing** and before **Ready**.
- **Choices:** no second step, or a name of up to 30 letters. You can have only one.
- **Starts as:** none.
- **When you change it:** the list appears on the Orders page at once. If you remove it, orders still in it show under the next step, usually **Ready**.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web, where it is called **Second step**, and phone, where it is **Add a second step** until you have one. It shows only while **Preparing** is on.

### Ready

- **What it does:** a step for orders that are finished and waiting to be collected or taken out.
- **Choices:** used or not used, and its name, from 1 to 30 letters.
- **Starts as:** used, and called Ready.
- **When you change it:** moving an order to this step is what tells a customer who will collect that it is ready. If you stop using it, an order to be collected stays in the step before until it is collected. To tell the customer it is ready, press **Tell them it's ready**. After that you can mark it collected.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone.

### On the way

- **What it does:** a step for orders that have left your place for the customer. Orders to be collected always skip it.
- **Choices:** used or not used, and its name, from 1 to 30 letters.
- **Starts as:** used, and called On the way.
- **When you change it:** if you stop using it, an order that is out for delivery stays in the list before it, usually **Ready**, until it is delivered.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone.

### The day ends at

- **What it does:** says when one business day stops and the next begins. **Done** and **Cancelled** on the Orders page show only today's orders, so they start again at this time. So do the day's order count in your Taskiem chat and the daily limits on things you make each day.
- **Choices:** each hour from 6pm to 3am: 6pm, 7pm, 8pm, 9pm, 10pm, 11pm, Midnight, 1am, 2am and 3am. The phone writes them as 6:00 pm, 12:00 am and so on.
- **Starts as:** 10pm. An order at 10:30pm on Monday counts for Tuesday.
- **When you change it:** new orders are counted by the new time. Orders already in keep their day. If your day ends after midnight, say at 2am, an order at 1am on Saturday counts for Friday. It does not open or close your shop. Opening hours are a different setting.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone.

### Let go of an order after

- **What it does:** when someone presses **I'm on it** and then does nothing with the order for this long, the order goes back to everyone.
- **Choices:** 15 minutes, 30 minutes, 45 minutes, 1 hour, 1 hour 30 minutes, or 2 hours. The phone writes 1 hour 30 minutes as 90 minutes. You cannot turn it off.
- **Starts as:** 30 minutes.
- **When you change it:** the new time counts at once, also for orders someone is on now. The order keeps its step. Only the name of the person on it goes.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone.

### Show how long orders usually take

- **What it does:** shows customers who ordered in the Taskiem app a line on their order, such as "Usually ready in about 40 minutes". The time is the middle one of your own orders over the last 30 days, from when they were placed to when they were ready, to the nearest 5 minutes. You do not type it.
- **Choices:** on or off. With several places, each place has its own switch and its own time.
- **Starts as:** off. Customers see the step only.
- **When you change it:** it shows at once on orders that are not ready yet. If fewer than 5 orders at that place became ready in the last 30 days, nothing shows.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone. On the phone, with several places, it is on each place's own page and is called **Show customers the usual wait**.

## Messages it sends

Changing a setting sends no message, with one exception: turning on auto-accept accepts the orders already waiting, and each of those customers is told.

The steps you use decide one message that customers get. When you move an order to **Ready**, or press **It's ready** on it, a customer who will collect is told that it is ready. If you do not use **Ready**, press **Tell them it's ready** on the order. The customer gets the same message.

Your changes are kept in your business's **Audit log**, so an owner can see that Orders settings were changed.

## If something goes wrong

### I can't see Orders settings

- There is no **Settings** on the web's Orders page, or no gear on the phone's Orders tab: your role cannot change Orders settings. Ask an owner or an admin.
- "Only an owner or a manager can change how orders are worked.": the same. Here "a manager" means an admin, or a role that manages the shop. A shift manager is not one.
- "Orders is not turned on for your business.": an owner turns it on in Settings, under **What your business uses**.

### Taskiem will not save my change

When a change is refused, the page goes back to how it was and shows why.

| What it says | What to do |
| --- | --- |
| "Use at least one stage between accepting and done." | You are turning off the last step. Turn another one on first. |
| "A second step needs the first." | You are turning off **Preparing** while you have a second step. Remove the second step, then turn off **Preparing**. |
| "The working stage's name is 1 to 30 letters.", or the same for the ready stage or the on-the-way stage | Type a name, and make it shorter than 31 letters. |
| "The second step's name is at most 30 letters" | Make the name shorter. |

If **Save** cannot be pressed on the web, the box is empty or the name has not changed.

### Couldn't load your settings

The phone says this when it cannot reach Taskiem. Check your internet, then tap **Try again**.

### Auto-accept is on, but an order is still in To accept

- It is from a business you are connected to; its order number starts with P. A business's order still waits when it goes over the limit you gave them, suggests another price, has an item with no price, or asks for more than you have left. Open the order: it says why it waits.
- It is at another of your places, where auto-accept is off.

### My customers do not see how long orders take

- The switch is off for the place their order is at.
- Fewer than 5 orders at that place became ready in the last 30 days.
- They did not order in the Taskiem app. The line shows only on an order in the app.
- The order is already ready.

### An order shows under Ready, but nobody finished it

You do not use **Preparing**, or you removed the second step while the order was in it. If the customer will collect it, they have not been told yet. Press **Tell them it's ready** when it is.

### The phone has no auto-accept switch

You have more than one place. Tap **Places**, then the place. Each place has its own switches there.

## What it does not do

- It cannot be changed in chat.
- It cannot rename **To accept**, **Waiting for the customer**, **Done** or **Cancelled**.
- It cannot add more than one step of your own, or change the order of the steps.
- It cannot give each place its own steps, names or day end. Those are the same for the whole business. Only auto-accept and the usual wait are set for each place.
- Auto-accept cannot be set for some hours, some items or some amounts. It takes every customer's order or none.
- You cannot type your own waiting time. Taskiem works it out.
- It does not set opening hours, delivery areas or prices.

## Questions people ask

**How do I make Taskiem accept orders by itself?** Turn on **Auto-accept** in Orders settings.

**If I turn on auto-accept now, what happens to the orders waiting?** They are accepted too, within seconds, and the customers are told.

**Can I set auto-accept for only one branch?** Yes. Each place has its own switch.

**Can I call Preparing "Cooking"?** Yes. Change **What you call Preparing** on the web, or tap **Preparing** in Orders settings on the phone.

**Can I have three steps between accepting and ready?** No. You can have **Preparing** and one second step.

**We do not deliver. Can I remove On the way?** Yes. Turn it off under **Stages you use**.

**Will I lose orders if I turn off a step?** No. They show under another step.

**We close at 2am. What should I choose?** Choose 2am for **The day ends at**. Orders after midnight then count for the night before.

**Can my shift manager change these settings?** No. An owner or an admin can.

**Does the end of the day close my shop?** No. It only decides which day an order counts for.

**Do customers see the names I give the steps?** Yes, when they ordered in the Taskiem app.

## Related

- Accepting and declining orders (`orders/accepting-and-declining`): doing it yourself, one by one or many at once.
- Places you sell from (`orders/places`): adding a branch, and each place's own switches.
- The Orders page (`orders/orders-page`): the lists these steps make.
- Moving an order on (`orders/moving-an-order-on`): taking an order through the steps, and **I'm on it**.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.

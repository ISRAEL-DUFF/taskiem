---
id: orders/moving-an-order-on
title: Moving an order on
area: orders
also_called: [mark an order ready, mark as delivered, mark as collected, order on the way, dispatch an order, complete an order, finish an order, update an order, order status, take an order to work on, claim an order, let go of an order, move an order to another branch]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/OrderQueue.tsx, web/src/pages/OrderBoard.tsx, web/src/lib/orderBoard.ts, web/src/lib/orderQueue.ts, web/src/pages/OrderNext.tsx, web/src/lib/pageorder.ts, web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatPageOrderCard.tsx, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/order_take.dart, mobile/lib/chat/order_pickers.dart, mobile/lib/chat/order_places.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, api/order_queue.go, api/order_batch.go, api/order_finish.go, api/order_places.go, api/areas.go, api/auth.go, api/staff_clock.go, api/whatsapp_storefront.go, api/chat_order_steps.go, api/chat_actions.go, engine/orderqueue/orderqueue.go, engine/storefront/steps.go, engine/storefront/finish.go, engine/storefront/orders.go, engine/dispatch/dispatch.go, engine/links/orders.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Moving an order on

## What it is

After you accept an order, you move it from step to step until the customer has it: **Preparing**, then **Ready**, then **On the way** if you deliver it, then **Done**.

You can also press **I'm on it**, so the others know you are dealing with an order and leave it to you.

An order to be collected goes from **Ready** straight to **Done**. An order to be delivered must go out with a rider, or with you, before it can be marked delivered.

## When to use it

- You are starting to cook or pack an order and do not want someone else to do it too.
- The food is ready.
- You are taking the order to the customer yourself.
- The customer has collected the order, or it has reached them.
- The rider delivered it but did not say so in Taskiem.
- The order came to the wrong branch.

## Words you will see

- **Preparing**: accepted, and being made or packed. Your business may have given it another name, or added a second step after it.
- **Ready**: made, and waiting to be collected or sent out.
- **On the way**: out for delivery.
- **Done**: the customer has it. The order is finished.
- **I'm on it**: you are dealing with this order. Others cannot move it.
- **Let go**: you are no longer dealing with it. Anyone may take it.
- **Sam is on it**: Sam is dealing with it now.
- **Asked Musa**: the rider Musa has been asked to deliver it and has not answered.
- **Musa has it**: Musa has agreed to deliver it.
- **You're delivering it**: someone in your business said they would deliver it themselves.
- **Place**: one of your branches or shops.
- **Order number**: the letters and numbers that name an order, such as AD-3HZ8YY.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**. On the board, each step has a column. In the list, choose a step such as **Preparing**. You can also open an order and work from there: press its number, or the customer's name on the board.
- **Phone:** tap the **Orders** tab, then a step along the top. You can also tap an order to open it.
- **Chat:** in your chat with Taskiem, type `order`, the order number and where it is, such as `order AD-3HZ8YY ready`. Each accepted order from a customer also has a card in that chat, with a button for what it needs next.

## Who can use it

An owner, an admin, a shift manager and a cashier can move orders on. So can anyone given a role of your own making that includes looking after orders. Someone who works only at certain places can move only those places' orders.

If someone else is on an order, you cannot move it until they let go. This is so for an owner too.

The **Orders** part of Taskiem must be on for your business. Doing it in chat also needs the **Online shop** part.

Text messages, email, WhatsApp and Telegram may not be on yet for every business.

## How to

### Say you are working on an order (I'm on it)

**On the web**

1. In the menu, choose **Orders**. Find the order under **Preparing**.
2. Press the order's number (on the board, the customer's name) to open it.
3. Press **I'm on it**. The page says "You are on it."

In the list you can also do it without opening the order: use the arrow keys to reach the order, then press **T**.

**On the phone**

1. Tap the **Orders** tab.
2. Swipe the order to the left, then tap **I'm on it**. Or open the order and tap **I'm on it** there.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the others see your first name on the order, such as "Ada is on it", and cannot move it, accept it or decline it. The customer is not told.

**To undo it:** let go of the order.

### Let go of an order

**On the web**

1. Open the order.
2. Press **Let go**. The page says "You let it go; anyone may take it."

In the list, you can move to the order with the arrow keys and press **T**.

**On the phone**

1. Swipe the order to the left, then tap **Let go**. Or open the order and tap **Let go** there.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** anyone who works orders can take it. You also let go without pressing anything when you:

- sign out of Taskiem on any device, or end your shift. This lets go of every order you are on.
- finish the order.
- leave the order alone too long. It is 30 minutes unless your business changed it. The time starts again each time you move the order.

**To undo it:** press **I'm on it** again, if nobody else has taken it.

### Take several orders at once

**On the web**

1. In the menu, choose **Orders**. If you see **Board** and **List** at the top, press **List**. Then choose **Preparing**.
2. Tick the orders you want.
3. Press **Take**. The button shows the number, such as **Take 3**. You see "You're on 3".

**On the phone**

1. Tap the **Orders** tab, then **Preparing**.
2. To take the next ones in line, tap **Take** and the number beside it, such as **Take 10**. It takes the first orders nobody is on, 10 at most.
3. To choose them yourself, tap **Select**, tap the orders, then tap **Take** in the bar at the bottom.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** you are on all of them. Any that someone else is already on are left out, and you are told, for example "1 not: Sam is on it."

**To undo it:** let go of them. On the web, tick them in the list and press **T** on your keyboard. On the phone, let go of them one by one.

### See who is on an order

**On the web**

1. In the menu, choose **Orders**. In the list, choose a step.
2. Look at the order's row, or its card on the board. It shows **I'm on it**, or a name, such as "Sam is on it". For a delivery it can also show "Asked Musa", "Musa has it" or "You're delivering it".

**On the phone**

1. Tap the **Orders** tab, then a step.
2. Look at the order's row for **I'm on it** or a name. Open the order to see its rider.

**In chat**

Chat does not show who is on an order. The order's card shows its rider.

**What happens next:** if nobody is shown, nobody is on it. You can take it.

**To undo it:** nothing changes when you look.

### Mark an order ready

For an order the customer will collect, this tells the customer, so do it only when it is really ready. For a delivery, the customer is not told yet.

**On the web**

1. In the menu, choose **Orders**.
2. On the board, find the order under **Preparing**. In the list, choose **Preparing** and tick the order, or several.
3. Press **Mark ready**. On the board the button is on the order's card. You see "Moved 1 to ready".

If your business has a second step, the button shows that step's name first, such as **Mark packing**. Do it again for ready.

You can also open an order to be collected and press **It's ready**.

If your business does not use **Ready**, or an order to be collected is in **Ready** but the customer has not been told, the button says **Tell them it's ready**. Press it, and you see "The customer is told it's ready". Then you can mark the order collected.

**On the phone**

1. Tap the **Orders** tab, then **Preparing**.
2. Swipe the order to the right. It moves at once, and you see "Moved to Ready". Or swipe it to the left and tap **Move to Ready**.
3. For several, tap **Select**, tap the orders, then tap **Mark Ready** at the bottom.

If your business does not use **Ready**, or the customer has not been told yet, swiping the order to the right tells them. You can also swipe it to the left and tap **Tell them it's ready**.

**In chat**

1. In your chat with Taskiem, type `order` and its number, then `ready`, for example `order AD-3HZ8YY ready`.
2. Taskiem asks if you are sure. Tap **Yes**, or reply `yes`. To stop, tap **Cancel**.

You can also type `menu`, choose **Orders**, then **Mark ready or delivered**, and pick the order.

If someone else is on the order, chat says who, and nothing is changed. Ask them to finish it or let it go.

For a delivery, chat then tells you what comes next: give it to a rider, or say it is on the way if you take it yourself.

**What happens next:** the order moves to **Ready**. For an order to be collected, the customer gets a message that it is ready, with the place to collect it if your business has given its address.

**To undo it:** on the phone, tap **Undo** in the message that appears just after you swipe. The web and chat cannot move an order back. A message already sent to the customer cannot be taken back.

### Undo the last move

This works only on the phone, and only for a moment.

**On the web**

You cannot move an order back on the web.

**On the phone**

1. Swipe an order to the right to move it on, or swipe it to the left and tap **Move to** and the step. A message appears, such as "Moved to Ready", with **Undo**.
2. Tap **Undo** before the message goes. You see "Back in Preparing".

There is no **Undo** after you accept an order, after you mark it delivered or collected, or after you move several with **Select**.

**In chat**

You cannot move an order back in chat.

**What happens next:** the order goes back one step. The customer is not told that it went back. If they were already told it is ready or on the way, write to them.

**To undo it:** move the order on again.

### Deliver an order yourself

Use this when you, or someone from your business who is not one of your riders, takes the order to the customer. The customer is told it is on the way, and this cannot be taken back.

**On the web**

1. In the menu, choose **Orders** and press the order's number (on the board, the customer's name).
2. Press **I'll deliver it myself**. You see "You have" the order number, and "The customer is told it's on the way".

On the board, you can press **I'll deliver it** on the order's card. In the list, choose **Ready**, tick the order and press **On the way**. The customer is told in the same way. If your business does not use the **On the way** step, the button says **I'll deliver** and the number of orders instead.

**On the phone**

1. Open the order and tap **I'll deliver it myself**. Or tap **Ready** in the **Orders** tab, tick the order with **Select**, and tap **On the way**.

**In chat**

1. On the order's card in your chat with Taskiem, tap **I'll deliver it myself**.
2. Or type `order` and its number, then `on the way`, for example `order AD-3HZ8YY on the way`. Taskiem asks if you are taking it out yourself. Tap **Yes**.

**What happens next:** the order moves to **On the way**, and the customer gets "Your order AD-3HZ8YY is on its way." A customer who ordered in the Taskiem app sees it on the order instead. When you have delivered it, mark it delivered.

**To undo it:** if a rider will go after all, open the order and give it to a rider. The customer has already been told it is on the way.

### Mark an order delivered or collected

This finishes the order and tells the customer. It cannot be undone.

**On the web**

1. In the menu, choose **Orders**. Look under **Ready** for an order being collected, or **On the way** for a delivery.
2. On the board, press **Collected** or **Delivered** on the order's card. In the list, tick the order and press **Delivered**. It is called **Delivered** there for collected orders too. You see "Delivered 1".

You can also open the order and press **They've collected it** or **I've delivered it**.

**On the phone**

1. Tap the **Orders** tab, then **Ready** or **On the way**.
2. Swipe the order to the left and tap **Collected** or **Delivered**. Or open the order and tap **They've collected it** or **I've delivered it**.
3. For several, tap **Select**, tap the orders, then tap **Delivered**.

**In chat**

1. In your chat with Taskiem, type `order` and its number, then `delivered` or `collected`, for example `order AD-3HZ8YY collected`.
2. Taskiem says "This completes it." and asks if you are sure. Tap **Yes**. You see "Order AD-3HZ8YY is completed."

The order must be accepted first. If it is not, Taskiem says so and tells you what to type.

On an order's card, tap **They've collected it** or **I've delivered it**.

**What happens next:** the order moves to **Done**. The customer gets "Your order AD-3HZ8YY is delivered. Thank you." or "Thank you for collecting your order AD-3HZ8YY." A customer who ordered in the Taskiem app sees it on the order instead.

**To undo it:** it cannot be undone.

### Mark an order delivered for the rider

Do this when a rider picked up the order and delivered it, but did not tell Taskiem. Do it only when it has really reached the customer: they are told, and the order is finished. It cannot be undone.

**On the web**

1. In the menu, choose **Orders**. Under **On the way**, press the order's number (on the board, the customer's name).
2. Press **Mark delivered for the rider**.
3. A box asks if you are sure. Press **OK**.

**On the phone**

1. Open the order.
2. Tap the three dots at the top, then **Mark delivered for** and the rider's name.
3. Tap **It's delivered**. If you changed your mind, tap **Not yet**.

**In chat**

1. On the order's card in your chat with Taskiem, open the three dots.
2. Choose **Mark delivered for** and the rider's name, and confirm.

**What happens next:** the order moves to **Done**. The customer is told within a few minutes that it is delivered.

**To undo it:** it cannot be undone.

### Move an order to another of your places

Use this when the wrong branch got the order, or the customer will collect somewhere else. You see it only if your business has two or more places. Taskiem does not tell the customer, so tell them yourself if they are collecting.

**On the web**

1. In the menu, choose **Orders** and press the order's number (on the board, the customer's name).
2. Beside **Move to another place:**, choose the place.
3. Press **Move**. You see, for example, "Moved to Lekki shop. Those who work there see it now."

**On the phone**

1. Tap the **Orders** tab.
2. Swipe the order to the left and tap **Move to another place**. Or open the order and tap it there.
3. Tap the place. You see, for example, "Moved AD-3HZ8YY to Lekki shop".

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the order leaves this place's list and joins the other's, at the same step. If you do not work at that place, you no longer see it.

**To undo it:** move it back the same way. If you do not work at the new place, ask someone who does.

## Every setting

There is nothing to set up here. These settings, on the Orders settings page, change how it works:

- **Let go of an order after** is how long an order can be left alone before others may take it. It can be 15, 30, 45, 60, 90 or 120 minutes, and starts as 30 minutes.
- **Stages you use** are the steps your orders go through. If a step is off, you cannot move orders to it.

## Messages it sends

| When | What the customer is told |
| --- | --- |
| You mark an order to be collected ready, or press **Tell them it's ready** | It is ready, and where to collect it. |
| You mark a delivery ready | Nothing. |
| You take a delivery out yourself | "Your order AD-3HZ8YY is on its way." |
| A delivery is marked delivered | "Your order AD-3HZ8YY is delivered. Thank you." |
| An order is marked collected | "Thank you for collecting your order AD-3HZ8YY." |

Each message is sent once for each order, even if you move the order back and on again.

**How they get it:** someone who ordered on your page gets an email if they gave one, and a text message if not. Someone who ordered in a chat is told in that chat. Someone who ordered in the Taskiem app gets a message only when an order to collect is ready. They see the other steps on the order.

A linked business is not sent these messages. It sees the change on the order.

**I'm on it**, **Let go** and moving to another place tell the customer nothing. You cannot turn off the other messages while moving an order.

## If something goes wrong

When some orders could not be moved, Taskiem says how many and why, such as "Moved 2 to ready. 1 not: Sam is on it." The rest are done.

| What it says | What it means and what to do |
| --- | --- |
| "Sam is on it." or "Someone else is on this order." | Ask Sam to finish it or let go. It also comes free when Sam signs out, or leaves it alone too long. |
| "Accept it first." | The order is still new, or waiting for the customer. |
| "It is already ready.", or another step | It is already at that step, or further on. |
| "It is for pickup." | The customer is collecting it. Mark it collected instead. |
| "Give it to a rider first, or say you will deliver it yourself." | A delivery must go out before it can be delivered. |
| "Musa has been asked to take it: take it back first." | A rider was asked. Take the order back from the rider before you deliver it yourself. |
| "Musa has it: take it back first." | A rider agreed to deliver it. Take it back from the rider first. |
| "Musa has been asked to take it and has not accepted yet." | Wait for the rider, or take the order back and give it to someone else. |
| "Musa has not picked it up yet." | It cannot be delivered before the rider picks it up. |
| "It is not paid yet." | The customer has to pay before it goes out. |
| "You do not use on the way." | Your business turned that step off. |
| "It is a linked business's order: mark it on the way instead." | Use **On the way**, not **I'll deliver**. |
| "It is another place's order." | It belongs to a place you do not work at. |
| "This order is done or cancelled." | It is finished. Nothing more can be done to it here. |
| "It is no longer among your orders." | You moved it to a place you do not work at. |
| "There is no such order." or "There is no order" and the number | Check the number. |
| "Something went wrong; try it alone." | Try that one order by itself. |

In chat you may see:

- "Order AD-3HZ8YY is waiting for you to accept: only an accepted or paid order can be marked ready.": accept it first.
- "Order AD-3HZ8YY has not gone out yet.": give it to a rider, or say it is on the way with you.
- "Ada is on order AD-3HZ8YY, so nothing was changed.": ask that person to finish it or let it go.
- "Order AD-3HZ8YY is accepted and cannot go out now.": look at the order on the web or the phone to see why.
- "Order AD-3HZ8YY is not accepted yet.": accept it first. Type `accept order AD-3HZ8YY`.
- "Reply yes to go ahead, or cancel.": Taskiem is waiting for your answer, and shows its question again with the order's number. Say `yes` only if that is the order you mean.
- "Order AD-3HZ8YY is left as it was.": you typed about another order before you answered. The first order was not changed. Taskiem now asks about the new one.

**Everyone is waiting for an order someone left.** It comes free after the time set in Orders settings, which is 30 minutes unless changed. If that person signs out or ends their shift, it comes free at once.

## What it does not do

- Nobody can give an order to another member of staff, or take it away from them. The person lets go, and the other takes it.
- The web and chat cannot move an order back a step. The phone can, for a moment.
- A finished order cannot be opened again.
- It cannot mark part of a customer's order ready or delivered.
- Chat has no words for **I'm on it**, **Let go**, or moving an order to another place.
- It does not tell the customer when you move their order to another place.
- It does not send anything when a delivery is only marked ready.

## Questions people ask

**Do I have to press I'm on it?** No. You can move an order without it. It only stops two people doing the same order.

**Sam went home and his orders still say "Sam is on it". What do I do?** They come free when Sam signs out, ends the shift, or leaves them alone for the time set in Orders settings.

**Can I, as the owner, take an order from Sam?** Not while Sam is on it. Ask Sam to let go, or wait for the time to pass.

**Why can I not press Delivered on this order?** It is a delivery that has not gone out. Give it to a rider, or press **I'll deliver it myself** first.

**Will the customer know when I mark it ready?** Yes, if they are collecting it. No, if it is to be delivered.

**I marked the wrong order delivered. Can I bring it back?** No. Write to the customer and explain.

**Can I skip Ready?** Yes for a delivery: open it and press **I'll deliver it myself**.

**I marked it ready by mistake on my computer. What now?** The web cannot put it back. Leave it, finish making the order, and carry on from **Ready**. If the customer was told, write to them.

**The rider delivered it but it still says On the way.** Open the order and press **Mark delivered for the rider**.

**Does moving it to another branch change the price?** No. Only the place changes.

## Related

- The Orders page (`orders/orders-page`): the lists, the filters and the keyboard keys.
- Accepting and declining orders (`orders/accepting-and-declining`): saying yes or no to a new order.
- One order (`orders/one-order`): what an order's own page and its card show.
- Cancelling and refunds (`orders/cancelling-and-refunds`): stopping an order you accepted.
- Orders settings (`orders/orders-settings`): the steps you use, and when an order is let go.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.
- Places you sell from (`orders/places`): adding a branch and choosing who works there.

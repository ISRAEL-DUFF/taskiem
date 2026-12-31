---
id: stock/made-daily
title: Made daily and made to order
area: stock
also_called: [daily limit, how many a day, cook daily, food finished, sold out today, out for today, we have run out, finished for today, back on sale, most a day, orders a day, made to order, to make today, kitchen list, production list, how it is sold, not limited, money to send back, refund an item, take an item off orders]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [orders, stock]
on: [web, phone]
sources: [web/src/pages/MadeDaily.tsx, web/src/lib/madeDaily.ts, web/src/pages/ChatToolForms.tsx, web/src/pages/StorefrontStock.tsx, web/src/pages/OrderQueue.tsx, mobile/lib/chat/made_daily.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/orders_tab.dart, api/order_made_daily.go, api/order_queue.go, api/order_batch.go, api/storefront_bookings.go, api/areas.go, engine/orderqueue/orderqueue.go, engine/storefront/removed.go, engine/storefront/made_daily.go, engine/db/migrations/01521_places_fixes.sql, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Made daily and made to order

## What it is

Some things are not kept on a shelf. A kitchen cooks 40 plates of jollof each morning. A baker takes 5 birthday cakes a day. Here you tell Taskiem how each product is sold and the most you can sell in a day. When that number is reached, your shop page says "Sold out today." and it comes back the next day by itself.

You can also say that something is finished for today, see what still has to be made, and see money you owe customers for items you took off their orders.

## When to use it

- You make a fixed number of something each day.
- You can take only so many special orders in a day.
- The food finished before you closed.
- You want one list of what the kitchen still has to make.
- You took a finished item off a paid order and must send some money back.

## Words you will see

- **Counted stock**: a count goes down with each sale.
- **Made daily**: you sell up to a number each day, and it is back tomorrow.
- **Made to order**: you take up to a number each day, and make each one after it is ordered.
- **Not limited**: it has no daily number.
- **Daily limit**: the most you sell in a day of something made daily. With more than one place, each has its own.
- **Most a day**: the most you take in a day of something made to order.
- **Out for today**: you said it is finished. It shows as sold out.
- **Tomorrow**: when your next business day starts. That depends on **The day ends at**, in **Orders settings**. It starts as 10pm.

## Where to find it

For one product:

- **Web:** open **Chat**, then **Taskiem**, type `/` and choose **Products**. Press the product, then **Open** beside **How it is sold**. An owner or an admin can also open **Storefront**, then **Stock**, press the item's name, and press **How it is sold**. On a small screen, the button is beside the item.
- **Phone:** in your chat with Taskiem, open the **Products** tool and tap the product. Find **How it is sold**.

For the day's list, once something is made daily or made to order:

- **Web:** open **Orders** in the menu and press **To make today**.
- **Phone:** open the **Orders** tab and tap **To make today**.

It is not in chat. You cannot do these things by typing.

## Who can use it

- **An owner or an admin** can do everything here.
- **A shift manager or a cashier** can see how a product is sold, mark it out for today, put it back on sale, say how many were made, and see **To make today**. They cannot change how it is sold or its limit. When they mark it out, the orders keep it. Taking it off orders, declining them and the money to send back are for an owner or an admin. The page says "an owner or a manager", but a shift manager cannot.
- **Everyone else** sees "You cannot work the orders here. Ask an owner or a manager for the access."

Staff who work in one place see only that place. The **Orders** part must be on, and the **Stock** part to open the product. An owner turns both on, on the web, in **Settings**, **What your business uses**.

## How to

### Set how a product is sold

A product with sizes or colours keeps a count for each one, so you cannot set its **Counted by** to none. A size is sold out when its own count is 0.

An owner or an admin does this.

**On the web**

1. Open the product in the **Products** tool and press **Open** beside **How it is sold**.
2. Choose **Counted stock**, **Made daily**, **Made to order** or **Not limited**.
3. For **Made daily**, type the **Daily limit**. For **Made to order**, type **Most a day**. Leave it empty for no limit.
4. Press **Save how it is sold**.
5. If you did not choose **Counted stock** and the product still has a count, go back to the product. Beside **Counted by**, press **Change**, choose **None** and press **Save changes**.

**On the phone**

1. Open the product in the **Products** tool. Under **How it is sold**, tap the one you want. It saves at once.
2. Tap **Change** beside **Daily limit** or **Most a day**, set the number, and save.
3. If you did not choose **Counted stock** and the product still has a count, tap **Change** beside **Counted by**, then **Count by none**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** orders of the day count toward the number, those not paid yet too. A declined or cancelled order no longer counts. When it is reached, your shop page says "Sold out today." and refuses more. This can take a minute to show. A product that still has a count shows as sold out when the count is 0, whichever way you choose. That is why the last step matters.

**To undo it:** choose the old way again and save. If you set **Counted by** to none, choose its stock item again too.

### Say something is finished for today

If you take it off orders or decline them, each customer gets a message, and you cannot bring those orders back. Check the list first.

**On the web**

1. Open the product, then **How it is sold**. With more than one place, choose the **Place**.
2. Press **We're out for today**.
3. Look at the orders that have it. They are only those not made yet. If there are none, press **Mark out for today**.
4. If there are orders, choose one:
   - **Remove Parfait from all 4** takes only that item off. The rest of each order stays.
   - **Decline all 4** declines or cancels the whole orders. Press **Yes, decline all 4** to go on.
   - **Only mark it out; keep the orders** leaves the orders as they are.

A shift manager or a cashier sees only **Mark out for today**.

**On the phone**

1. Open the product in the **Products** tool. Under **Today**, tap **We're out for today**.
2. Look at the orders. **See all** shows every one.
3. Tap **Remove**, **Decline all**, **Only mark it out; keep the orders** or **Mark out for today**.

**In chat**

You cannot do this by typing. If an owner or an admin types `sold out jollof rice`, Taskiem asks to hide the product, and it stays hidden until you show it again. For today only, use the web or the phone.

**What happens next:** the product shows as sold out until tomorrow, then comes back by itself. If you removed it, each customer is told, and their total goes down. An order that had nothing else is declined. An order from a linked business that has other things in it stays as it is. The page shows any order it could not change, and why. When you take an item off a paid order, the money for it goes back. If it cannot go back to their card by itself, it waits in **Money to send back**. Money paid on a whole order you declined is given back from that order's own page.

For a product with sizes or colours, this list does not show the orders that have them, even when there are some. Look for them on the **Orders** page and deal with each one there.

**To undo it:** press **Back on sale today**. Items you took off and orders you declined do not come back.

### Say how many you have made

**On the web**

1. Open **Orders**, then **To make today**. With more than one place, choose the **Place**. You cannot do it with all places chosen.
2. Press **+10 made** beside the product, once for every 10.

You cannot type an exact number or correct a mistake on the web. Use the phone.

**On the phone**

1. Open the **Orders** tab, then **To make today**. With more than one place, tap **Place** and choose one.
2. Tap **+10 made**. Or tap the product to set the exact number under **Made today**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** the list shows how many are made and how many are still to make. It does not change your daily limit or your stock count. Customers do not see it.

**To undo it:** on the phone, tap the product and set the right number.

### See what is still to make

**On the web**

1. Open **Orders** in the menu.
2. Press **To make today**.

**On the phone**

1. Open the **Orders** tab.
2. Tap **To make today**.

**In chat**

You cannot ask for this list by typing. Use the web or the phone.

**What happens next:** for each product made daily you see, on the web, "10 made · 5 to make · 15 of 40 sold". The phone says "10 of 15 made". For each made to order you see how many today and the next order. Other products ordered today show how many are left. Orders waiting for a customer to pay online count as sold, but not as to make.

**To undo it:** there is nothing to undo. Looking changes nothing.

### Send money back for an item you took off

An owner or an admin does this. Mark it only after you have sent the money, because the customer is told, and you cannot take the mark back.

**On the web**

1. Open **Orders**. Press the line that says how much there is, such as "₦2,500 to send back to 1 customer".
2. Press the order's number to see the customer. Send the money yourself, by transfer or cash.
3. Come back, press **Sent** beside it, then **Yes, I sent it**.

**On the phone**

1. Open the **Orders** tab and tap the line that says how much there is to send back.
2. Send the money yourself.
3. Tap **Mark sent**, then **Yes, it's sent**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** it leaves the list, and the customer is told the money was sent. Taskiem does not send this money for you, and marking it does not record money going out in **Money**. On the phone, one that says it is going back to their card needs nothing from you.

**To undo it:** you cannot. If you marked it by mistake, send the money now, because the customer has been told.

## Every setting

### How it is sold

- **What it does:** says what stops the product from selling in a day.
- **Choices:** **Counted stock**, **Made daily**, **Made to order** or **Not limited**.
- **Starts as:** **Counted stock** if the product has a count, else **Not limited**.
- **When you change it:** it applies at once. Any daily limit from the old way is removed. The count, if there is one, still applies.
- **Who can change it:** an owner or an admin.
- **Where:** the product, **How it is sold**.

### Daily limit

- **What it does:** the most you sell in a day of something made daily.
- **Choices:** a whole number from 1 to 1,000,000, or empty for no limit. Each place has its own.
- **Starts as:** no limit.
- **When you change it:** orders already in today count toward it. If they are more than the new number, it shows as sold out, and the orders stay.
- **Who can change it:** an owner or an admin.
- **Where:** the product, **How it is sold**, with **Made daily** chosen.

### Most a day

- **What it does:** the most you take in a day of something made to order. It counts pieces, so an order for 2 cakes counts as 2.
- **Choices:** a whole number from 1 to 1,000,000, or empty for no limit.
- **Starts as:** no limit.
- **When you change it:** orders already in today count toward it, and stay.
- **Who can change it:** an owner or an admin.
- **Where:** the product, **How it is sold**, with **Made to order** chosen.

### Made today

- **What it does:** keeps how many you have made today, for the list of what to make.
- **Choices:** a whole number. You can add up to 10,000 at a time.
- **Starts as:** 0 each day.
- **When you change it:** the number still to make changes.
- **Who can change it:** an owner, admin, shift manager or cashier.
- **Where:** the web, **+10 made** only. The phone, **Made today** on the product or on **To make today**.

## Messages it sends

- **You take an item off an order.** The customer gets "Sorry, Parfait is sold out today, so we took it off your order AD-3HZ8YY. Your order is now ₦7,000." If they paid too much, it goes on with "₦2,500 is on its way back to your card" or "We will send ₦2,500 back to you."
- **You decline the orders.** The customer gets "Sorry, we cannot take your order AD-3HZ8YY." If they had paid, it adds that their payment will be refunded. It does not say what was sold out, though the page says it does. Write to them if you want them to know.
- **You mark money as sent.** The customer gets "₦2,500 for Parfait on your order AD-3HZ8YY has been sent back to you."

Nothing is sent when you only mark a product out, when a limit is reached, or when you put it back on sale. How customers get these messages is on the page What customers are told.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "Type a whole number from 1, or leave it empty for no limit." | The limit has 0, a letter or a point. To stop selling today, use **We're out for today**. |
| "The orders changed while you looked. Check them again." | A new order came, or one changed. Nothing was done. Look at the list again. |
| "The customer is paying or deciding on it now; decline it instead." | That order kept the item. Open the order and decline it, or wait. |
| "It was invoiced; change or void its invoice instead." | That order kept the item. Change its invoice first. |
| "It is part of a package; decline it instead." | The item was sold inside a package and cannot be taken out alone. |
| "A linked business's order: change it from the order." | Open that order and change it there. |
| "The card refund did not go", or "card refund failed" | Read the reason beside it first. If it says the refund may already be on its way, check with Paystack before you send anything, or you may pay twice. Else send it yourself, then mark it sent. |
| "Paystack is still making this refund" | The money is on its way to the customer's card. Do not send it again. |
| "No order waiting has it.", but you know there is one | The product has sizes or colours. Find the order on the **Orders** page. |
| "Only an owner or a manager can change how it is sold." | Your role cannot change it. Ask an owner or an admin. |

**It says Not limited or Made daily, but my shop shows it sold out.** The product still has a stock count, and the count is 0. Set **Counted by** to none for that product.

**It came back on sale at 10pm.** Your business day ended. Change **The day ends at** in **Orders settings** if you sell later than that.

**There is no To make today.** It shows only when a product is made daily or made to order.

## What it does not do

- It does not take rice, oil or other things you cook with off your stock.
- It cannot set a different limit for each day of the week.
- It does not tell customers when a product is back.
- It cannot limit one size or colour. The number is for the whole product.
- It does not plan orders for another day. Each order counts on the day it came in.
- It does not mark orders as ready. Move them on from the **Orders** page.

## Questions people ask

**Must I put it back on sale every morning?** No. It comes back by itself when your next business day starts.

**Does +10 made let me sell 10 more?** No. To sell more, raise the **Daily limit**.

**Can my cashier say the food is finished?** Yes. The orders already in keep it, and an owner or an admin decides what to do with them.

**What is the difference between hiding a product and marking it out?** Marking it out ends by itself tomorrow. A hidden product stays hidden until you show it again. Typing `sold out` in chat hides it.

## Related

- Items you count (`stock/items`): hide a product, or add one.
- Sizes and colours (`stock/sizes-and-colours`): sizes, and what a product is counted by.
- The Orders page (`orders/orders-page`): accept orders and move them on.
- Cancelling and refunds (`orders/cancelling-and-refunds`): give back money for a whole order.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.
- Orders settings (`orders/orders-settings`): when your day ends.
- Places (`orders/places`): sell from more than one place.

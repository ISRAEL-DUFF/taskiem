---
id: stock/orders-to-suppliers
title: Orders to suppliers
area: stock
also_called: [purchase order, supplies, restock, reorder, order what is low, order from a supplier, buy stock, goods came in, goods received, pay a supplier, record a payment to a supplier, approve an order, approving orders, second person sends orders, buying from suppliers, P- number]
for: [owner, staff, person]
who_can_see: [owner, admin, cashier, shift_manager, builder, operator, auditor, viewer]
who_can_change: [owner, admin, cashier, shift_manager, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StockPurchases.tsx, web/src/pages/StorefrontSuppliers.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatBuyer.tsx, web/src/pages/ChatStockCard.tsx, web/src/lib/purchases.ts, web/src/lib/tools.ts, web/src/lib/treat.ts, mobile/lib/chat/purchases_page.dart, mobile/lib/chat/stock_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/tools.dart, api/server.go, api/stock_purchases.go, api/datatables_rows.go, api/whatsapp_purchases.go, api/supplier_lines.go, api/chat_order_send.go, api/chat_actions.go, api/saved_deliver.go, engine/stock/purchases.go, engine/stock/watch.go, engine/links/orders.go, engine/spend/purchase.go, engine/moneylog/undo.go, engine/alerts/alerts.go, engine/alerts/people.go, engine/access/access.go, engine/lang/messages/en.json, api/stock_undo.go, engine/stock/undo.go, web/src/lib/onceKey.ts]
verified: 983da2648
---

# Orders to suppliers

## What it is

This is where you order goods from the people you buy from. Taskiem writes the order, you approve it, and the supplier gets it by text message, or on WhatsApp or Telegram. When the goods come, you record how many came, and your stock goes up. When you pay, you record that too.

This page is about suppliers who are not on Taskiem. If your supplier has their own business on Taskiem, see "Orders to a linked supplier".

## When to use it

- Some items are running low and you want to order them.
- Goods arrived, all of them or only some.
- You paid a supplier, in cash or by transfer.
- A supplier said yes on the phone, or asked for a change.
- You want a second person to check big orders before they go.
- You no longer want an order.

## Words you will see

- **P-7QX4KD**: an order's number. Each order has its own.
- **Draft**: written, but the supplier has not got it.
- **Sent**: it went to the supplier. They have not said yes in Taskiem.
- **Confirmed**: the supplier said yes, or you marked that they did.
- **Part received**: some of the goods came.
- **Received**: everything on the order came.
- **Cancelled**: you called it off.
- **Owed**: the value of the goods that came, less what you recorded as paid. Goods still to come are not counted.
- **Supplies**: the phone's name for your orders to suppliers.
- **Low**: an item at or below the level you set for it.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top. Go down to **Orders to suppliers**. If your menu has no Storefront, choose **Stock** under Selling.
- **Phone:** tap the **Orders** tab, tap the round **+**, then **Stock in**. Beside **Orders to suppliers** tap **Supplies**. Or, on the **Orders** tab, find **Buying from suppliers** and choose to see all.
- **Chat:** type what you want, such as `order 5 bags of rice from Dangote`. To look at your orders in the Taskiem app, open **Tools** in your chat with Taskiem and choose **Your orders**, or type `/purchases` and choose it.

## Who can use it

| What | Who can do it |
| --- | --- |
| See orders | Owner, admin, cashier, shift manager, builder, operator, auditor, viewer |
| Draft what is low, record goods that came, say how an item is treated | Owner, admin, cashier, shift manager, builder |
| Order by typing in chat, approve and send, mark confirmed, cancel, record a payment, set the limit | Owner, admin |

Each person sees only the buttons they may use.

The **Stock** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**. Text messages must be set up too: without them the orders do not show. Text messages, WhatsApp and Telegram may not be on yet for every business.

## How to

### Order everything that is low

Taskiem writes one order for each supplier. Each order asks for enough to reach the item's order-up-to level. Nothing goes to a supplier yet.

First check that each item has a supplier and a cost price. An item with no cost price goes on the order at ₦0, and nothing is owed for it until you give it one. See "Set a price that was missing" on this page.

**On the web**

1. On the Stock page, go to **Orders to suppliers**.
2. Press **Order what is low**.
3. Look at the drafts in the list.

**On the phone**

1. Open **Supplies**.
2. Beside the line about low items, tap **Order**.
3. The drafts show under **Needs you**.

**In chat**

1. Type `order from Dangote`, with your supplier's name. This does one supplier at a time.
2. Taskiem shows the order. Press **Send order** to send it, or **Cancel**.

**What happens next:** you see "Drafted what is low". An item whose supplier is not on your list is left out, and its name is shown: "Garri has no supplier on your list". An item already on an open order is not ordered again.

**To undo it:** cancel the draft.

### Order an item yourself

**On the web**

1. On the Stock page, go to **Orders to suppliers** and press **New order**.
2. Choose the **Supplier**. Only suppliers who are not on Taskiem are listed.
3. Type **What 1**, **How many 1** and **Price of one 1 (₦)**. It can be something you do not count, such as diesel.
4. For another item, press **Add another**.
5. Under **How should we treat each?**, choose what happens when it comes: **Just record it**, **Add to stock** or **Keep track of it**.
6. Press **Draft the order**. You see "Order drafted". Then approve and send it, as in the next steps.

**On the phone**

There is no form for this on the phone. Order in chat instead.

**In chat**

1. Type the order, such as `order 5 kegs of vegetable oil from Dangote`. For more than one item, put "and" between them.
2. Check the items and the total. The price is the cost price you keep for each item.
3. Press **Send order** to send it to the supplier.

Only an owner or an admin can do this. Only things you count in stock can be on it. For anything else Taskiem says "Not counted yet, so not on the order", with its name. To order something you do not count, such as diesel or a freezer, use **New order** on the web.

**What happens next:** the supplier gets the order. If you press **Cancel** here instead, the order is not sent, but it stays in your list as a **Draft**. Cancel it there too if you do not want it.

**To undo it:** cancel the order. If it was sent, tell the supplier yourself.

### Approve and send an order

This sends the order to the supplier at once. You cannot call it back, and you cannot change it after. Check the items, the numbers and the prices first. You cannot change a draft either: cancel it and write a new one.

**On the web**

1. On the Stock page, go to **Orders to suppliers** and find the draft.
2. Press **Approve and send**. It goes at once, with no question.

**On the phone**

1. Open **Supplies** and find the draft under **Needs you**.
2. Tap **Approve and send**. It goes at once.

**In chat**

1. Type `send` and the order's number, like `send P-7QX4KD`. It goes at once.

**What happens next:** the order becomes **Sent**, and you see that it was sent to the supplier. They get it on WhatsApp or Telegram if they joined there, or else as a text message.

If your text messages for the month are used up, the order is approved but the supplier is not told. Taskiem says so: "Dangote Depot was not told". The words stay on the order. Call the supplier with it, then press **Mark confirmed**.

**To undo it:** you can cancel the order in Taskiem. The supplier is not told, so call them.

### Send an order that is above the limit

If your business set a limit, the person who drafted a bigger order cannot send it. They see "is above your limit of ₦500,000, and you drafted it". Another owner or admin must send it. Taskiem tells the other owners and admins that it waits for them.

**On the web**

1. The other person signs in and opens **Orders to suppliers** on the Stock page.
2. They check the order and press **Approve and send**.

**On the phone**

1. The other person opens **Supplies** and finds the order under **Needs you**.
2. They check it and tap **Approve and send**.

**In chat**

1. The other person types `send` and the order's number.

**What happens next:** the order goes to the supplier.

**To undo it:** cancel the order and tell the supplier yourself.

### Set a price that was missing

Use this when an item was ordered with no cost price. The order says "No price yet for Pepper, so nothing is owed for it." An owner or an admin does this. It works only for a supplier who is not on Taskiem.

**On the web**

1. In **Orders to suppliers**, open the order.
2. Beside the item, press **Set the price**.
3. Type **Price of one (₦)** and press **Set the price**.

**On the phone**

1. Open **Supplies** and tap the order.
2. Under the item, tap **Set the price**.
3. Type **Price of one** and tap **Set the price**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** you see "Price set". The order's total goes up, and you owe for what has come. The supplier is not told.

**To undo it:** you cannot change a price once it is set. Check it before you save.

### Mark an order confirmed

Use this when the supplier told you yes by phone or in person.

**On the web**

1. In **Orders to suppliers**, find the order. It must be **Sent**.
2. Press **Mark confirmed**.

**On the phone**

1. Open **Supplies** and find the order.
2. Tap **Mark confirmed**.

**In chat**

1. Type `confirmed` and the order's number, like `confirmed P-7QX4KD`.

**What happens next:** the order becomes **Confirmed**. The supplier is not told. If nothing has come in 3 days, the owners get a message in the bell. You cannot change the 3 days.

**To undo it:** you cannot take **Confirmed** off. You can cancel the order while no goods have come.

### Record goods that came in

Count the goods before you record. You cannot undo this.

**On the web**

1. In **Orders to suppliers**, find the order and press **Goods came in**.
2. For each item, type how many came. It starts with all that is still to come. Type 0 for what did not come.
3. Press **Record**.

**On the phone**

1. Open **Supplies** and tap **Goods came in** on the order.
2. For each item, use **-** and **+** to set how many came.
3. Tap **Record**.

**In chat**

1. Type what came, like `received 3 kegs of vegetable oil from Dangote`. One item at a time.
2. Check that Taskiem names the right order, then reply **Yes**.

If no open order from that supplier has the item, Taskiem offers to add the goods to your stock on their own instead.

**What happens next:** items you add to stock go up, and their cost price becomes the price on the order. Things you keep track of go on **Things we have**. The order becomes **Part received** or **Received**. What came is now owed to the supplier.

**To undo it:** you cannot take back goods you recorded. If you typed too many, correct the item's count on the Stock page. The order still shows the number you recorded, and still counts it as owed.

### Record what you paid a supplier

Taskiem does not send the money. You pay the supplier first, then record it here. For a linked supplier who bills you on Taskiem, pay the bill in **Bills** instead. The button does not show on those orders.

**On the web**

1. In **Orders to suppliers**, find the order and press **Record a payment**. The button shows only when goods came and something is owed.
2. Check **Amount paid (₦)**. It starts with all that is owed. You can type less.
3. Under **How you paid**, choose **Transfer** or **Cash**.
4. Press **Record the payment**.

**On the phone**

1. Open **Supplies** and tap **Record a payment** on the order.
2. Check **Amount paid**.
3. Choose **Transfer** or **Cash**.
4. Tap **Record the payment**.

**In chat**

1. Type `paid Dangote 425,000 transfer`, or put `cash` at the end. If you say neither, it is recorded as a transfer.
2. Check the order's number in the question, then reply **Yes**.

Taskiem picks the supplier's oldest unpaid order that the amount fits. In chat you can also record a payment before the goods come, up to the order's total.

**What happens next:** what you owe goes down. The payment goes into your money record as an expense. If the items on the order have different labels, the payment is shared between those labels. The supplier is not told.

**To undo it:** open **Money**, then **Transactions**, and open the payment. Press **Added by mistake? Take it out**. The whole payment comes out, with every part of it, and you owe it again. Then record the right one. An owner, an admin or a shift manager can do this.

### Cancel an order

You can cancel while no goods have come. A supplier who is not on Taskiem gets no message, even if the order was sent. Taskiem says so before you cancel. Call them.

**On the web**

1. In **Orders to suppliers**, press **Cancel** on the order.
2. Press **OK** when it asks.

**On the phone**

1. Open **Supplies** and tap **Cancel** on the order.
2. Tap **Cancel the order**. **Keep it** leaves it.

**In chat**

You can press **Cancel** only on an order Taskiem has just shown you. It is not sent, and it stays a draft. In your chat with Taskiem in the app, the order's card then says **Not sent**. In WhatsApp or Telegram, or if you type `cancel`, Taskiem answers "Not sent. P-7QX4KD stays a draft in Orders to suppliers on the Stock page". To cancel it fully, use the web or the phone.

**What happens next:** the order becomes **Cancelled**. If the supplier taps **Confirm** later, they are told the order can no longer be answered.

**To undo it:** a cancelled order cannot be opened again. Write a new one.

### Look at one order

**On the web**

1. In **Orders to suppliers**, press **Open** on the order. You see the total, what came, what is owed, each item, and **How each is treated**.

The buttons to send, confirm, record goods, pay and cancel are under **What to do**, and on the list too. The list shows your newest 20 orders, and every older one that is still open.

**On the phone**

1. Open **Supplies** and tap the order. Tap **Received** or **Cancelled** at the top of Supplies for old ones, and **Show more** for the rest.

**In chat**

1. In the Taskiem app, type `/purchases`, choose **Your orders**, then tap the order. You can only look at it there.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### Set a limit so a second person sends big orders

**On the web**

1. Open **Suppliers** and find **Approving orders**.
2. Type the amount under **A second person sends orders above (₦)**.
3. Press **Save**.

**On the phone**

1. Open **Suppliers** and go down to **Settings**.
2. On the first line, tap **Set** or **Change**.
3. Type the amount and tap **Save the limit**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** from now on, an order above that amount cannot be sent by the person who drafted it. Drafts already waiting follow it too.

**To undo it:** clear the amount and save.

### If you are the supplier: answer an order

You get the order on WhatsApp or Telegram if you tapped the business's link before. If not, it comes as a text message with the items and a link to join. The text message does not show the total.

**On the web**

There is nothing for you to open on the web unless your own business is on Taskiem and linked with theirs.

**On the phone**

If the order came as a text message, call the business to say yes or no. To answer in a chat, tap the link and join. Then send `confirm`.

**In chat**

1. Read the items and the total.
2. If you can supply it all, press **Confirm**, or type `confirm`.
3. If you cannot, press **Change**. Then type what you can supply, like `change P-7QX4KD only 10 bags of rice this week`.
4. If you have more than one open order, put the order's number in your message.

**What happens next:** the business is told. After **Change** you see "they will answer you about" the order. Your change does not alter the order by itself.

**To undo it:** you cannot take back a **Confirm**. You can still send a change until goods are recorded.

## Every setting

### A second person sends orders above (₦)

- **What it does:** stops the person who drafted a big order from sending it. Another owner or admin must.
- **Choices:** empty, or an amount from ₦0 to ₦100,000,000. An order of exactly the amount can still be sent by the person who drafted it.
- **Starts as:** empty. Whoever drafts an order can send it, if they are an owner or an admin.
- **When you change it:** it counts for every order not sent yet.
- **Who can change it:** an owner or an admin.
- **Where:** on the web, **Suppliers**, **Approving orders**. On the phone, **Suppliers**, under **Settings**.

If you are the only owner or admin, nobody else can send an order above the limit you set.

## Messages it sends

**To the supplier**

- On WhatsApp or Telegram: the order's number, the items, the total and "Can you supply it?", with **Confirm** and **Change**.
- By text message, when they have not joined: "Order P-7QX4KD: 50 cartons Indomie, 20 bags Rice. Tap to confirm it on WhatsApp:" and a link.
- Nothing when you mark an order confirmed, record goods, record a payment or cancel.

If your text messages are used up, the order does not go, and Taskiem says the supplier was not told. Call them.

**To the owners, in the bell**

- The supplier confirmed the order.
- The supplier asks to change the order, with their words. The words also show on the order. If you agree, call them, and record only what comes. If you do not, cancel the order and write a new one.
- A confirmed order has not come after 3 days: "Order P-7QX4KD from Dangote Depot has not come". This comes once for each order.

Admins, cashiers and shift managers do not get these.

**To the other owners and admins, in the bell and in the chat app they linked**

- An order above the limit waits for one of them: "P-7QX4KD waits for you to approve it". It comes once for each order, when the person who drafted it tries to send it.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "was not told: your text messages for this month are used up" | The order is approved, but nothing went to the supplier. Call them with it. |
| "No price yet for Pepper, so nothing is owed for it" | It was ordered with no cost price. Open the order and use **Set the price**. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot do this step. Ask an owner or an admin. |
| "Suppliers and orders at Ada's Kitchen are kept by its owners and admins." (chat) | The same, in chat. |
| "P-7QX4KD is above your limit of ₦500,000, and you drafted it" | Another owner or admin must send it. |
| "Garri has no supplier on your list." | The item has no supplier, or names one you retired. Open the item, choose **Change** and give it one of your suppliers. |
| "only 1 of Vegetable oil are still to come on P-7QX4KD; record 1 here, and the rest as goods received on their own" | You typed more than was ordered. Record the number it says. Then, on the Stock page, use **Record stock** on the item and **Goods came in** for the extra. |
| "all the Vegetable oil on P-7QX4KD has come already; record more as goods received on their own" | The order is complete for that item. Add the extra on the Stock page. |
| "only ₦88,000 is left to pay on P-7QX4KD" | You typed more than is left on this order. Record the rest on another order. |
| "P-7QX4KD is paid in full already" | Nothing is left to pay on it. An order of ₦0 says this too: set the price of its items first. |
| "P-7QX4KD is a draft" | Send it first. |
| "P-7QX4KD is part received; goods came in on it" | It is too late to cancel. |
| "Nothing from Dangote Depot is low and waiting to be ordered." (chat) | No low item names that supplier, or it is ordered already. |
| "No supplier is called Kola. Send suppliers for the list." (chat) | Check the name. |
| "More than one supplier matches" (chat) | Type more of the name. |
| "No order to Dangote Depot is waiting to be paid." (chat) | You have no sent order with that supplier that is still unpaid. |
| "No order has that number. The Stock page lists them." (chat) | Check the order's number. |
| "Stock is not turned on for your business." | An owner turns it on, on the web, in **Settings**, **What your business uses**. |

**I can't see Orders to suppliers.** The Stock part may be off, your stock may not be started yet, or text messages may not be set up.

**I can't find an old order on the web.** The list has the newest 20, and older ones only while they are open. Use **Supplies** on the phone, or **Your orders** in the chat's Tools.

**Only some of the goods came, and the rest never will.** The order stays **Part received**. You cannot close it. You owe only for what came.

## What it does not do

- It cannot change the items, numbers or prices on an order, even a draft. Only a price that was missing can be set.
- It does not pay the supplier. You pay them yourself, then record it.
- It cannot undo goods you recorded.
- It does not tell a supplier that you cancelled.
- It cannot send an order to a delivery address for a supplier who is not on Taskiem. `deliver P-7QX4KD to @warehouse` works only for linked suppliers.
- An order holds 1 to 50 items and at most ₦100,000,000.

## Questions people ask

**How do I order rice from my supplier?** In chat, type `order 20 bags of rice from Dangote`. Or, when rice is low, use **Order what is low** and then **Approve and send**.

**The supplier brought 15 bags, not 20. What do I do?** Record 15 with **Goods came in**. The order becomes **Part received**, and you can record the other 5 when they come.

**Does recording a payment send money?** No. It only writes down what you already paid.

**Can I pay before the goods come?** Yes. Only the chat can record it before goods come: type `paid Dangote 200,000 transfer`.

**The price changed. Can I edit the order?** No. Cancel it, change the item's cost price (on the Stock page, **Change** on the item), and order again. If it was sent, tell the supplier.

**Can my cashier receive goods?** Yes. A cashier or a shift manager can record what came, but cannot pay or cancel.

**My supplier says they never got the order.** Check their number on **Suppliers**. Call them, and use **Mark confirmed** when they agree.

## Related

- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): when the supplier has their own business on Taskiem.
- Suppliers (`stock/suppliers`): add the people you buy from.
- How to treat something you buy (`stock/treat-what-you-buy`): add to stock, keep track, or just record.
- Running out (`stock/running-out`): set when an item is low and how many to order.
- Goods in and corrections (`stock/goods-in-and-corrections`): add goods with no order, and fix a count.
- Things we have (`money/things-we-have`): machines and tools you keep track of.
- Expenses (`money/expenses`): money you spent on other things.

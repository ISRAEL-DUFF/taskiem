---
id: stock/treat-what-you-buy
title: How to treat something you buy
area: stock
also_called: [how should we treat it, how each is treated, just record it, add to stock, keep track of it, treatment, treat, remember for next time, which stock item, do you sell it, on things we have, what happens when goods come]
for: [owner, staff]
who_can_see: [owner, admin, cashier, shift_manager, builder, operator, auditor, viewer]
who_can_change: [owner, admin, cashier, shift_manager, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/TreatLine.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/ChatBuyer.tsx, web/src/pages/PriceLists.tsx, web/src/pages/StorefrontSuppliers.tsx, web/src/pages/StockPurchases.tsx, web/src/lib/treat.ts, mobile/lib/chat/treat_line.dart, mobile/lib/chat/purchases_page.dart, mobile/lib/chat/purchase_view.dart, mobile/lib/chat/order_sheet.dart, mobile/lib/chat/supplier_items.dart, api/chat_purchase_treat.go, api/supplier_lines.go, api/stock.go, api/stock_purchases.go, engine/stock/purchaselines.go, engine/stock/purchases_lines.go, engine/spend/purchase.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 983da2648
---

# How to treat something you buy

## What it is

When you order something from a supplier, Taskiem asks "How should we treat it?" Your answer says what happens when the goods come. There are three answers: **Just record it**, **Add to stock** and **Keep track of it**.

You answer once for each item from a supplier. Taskiem remembers it for the next order.

## When to use it

- You ordered something new and Taskiem asks about it.
- You buy goods to sell, and want your stock to go up by itself when they come.
- You buy a machine, a phone or a chair, and want it on your list of things you have.
- You buy fuel or cleaning things, and do not want to count them.
- You gave the wrong answer and the goods have not come yet.

## Words you will see

- **Just record it**: nothing is counted. For things you use up, such as diesel. Whichever you choose, what you pay goes into your spending.
- **Add to stock**: your stock goes up when it comes. For things you sell, or use to make what you sell, such as flour.
- **Keep track of it**: each one gets its own row on **Things we have** when it comes. For things you keep, such as a generator.
- **Label**: your own name for a kind of spending, such as Packaging.
- **Not labelled**: no label was chosen.
- **As remembered**: go back to what Taskiem remembers.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top. In **Orders to suppliers** press **Open** on the order. Go down to **How each is treated**. If you have no Storefront in the menu, choose **Stock** under Selling.
- **Phone:** tap the **Orders** tab, the round **+**, then **Stock in**. Tap **Supplies**, then tap the order. Go down to **How each is treated**.
- **Chat:** Taskiem asks by itself when you order something new from a supplier who is on Taskiem. From a supplier who is not on Taskiem, chat orders only what you already count in stock, so it has nothing to ask.

You are also asked when you order from the price list of a supplier who is on Taskiem.

## Who can use it

**To answer or change it on the web or the phone:** an owner, an admin, a cashier, a shift manager and a builder.

**In chat:** an owner or an admin, because only they can order by typing.

**To change what is remembered, in What you buy:** an owner or an admin.

**What others see:** an operator, an auditor or a viewer can open the order. On the web they do not see **How each is treated**. On the phone they see it but cannot change it.

The **Stock** part must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Answer for a new item

You can do this until the item starts to come. After that the answer stays.

**On the web**

1. Open the order and go to **How each is treated**. An answer is already chosen for each new item. It is only Taskiem's guess, so check it.
2. Choose **Just record it**, **Add to stock** or **Keep track of it**.
3. For **Add to stock**, choose the item under **Which stock item?**
4. Under **Label**, type a label or pick one. You can leave it empty.
5. Press **Save**.

**On the phone**

1. Open the order and go to **How each is treated**.
2. Tap **Just record it**, **Add to stock** or **Keep track of it**.
3. For **Add to stock**, tap **Stock item** and pick one.
4. Tap **Label** to pick or type one.
5. Tap **Confirm**. Do this for each item.

**In chat**

1. When Taskiem asks "how should we treat it?", press **Just record it**, **Add to stock** or **Keep track of it**.
2. For **Add to stock**, press the stock item, or type its name.
3. Press a label, **Another** to type one, or **No label**.

You can also type the answer and the label together, like `keep track of it, Machines`. After the last item, Taskiem shows the order for you to send.

**What happens next:** Taskiem remembers the answer for this item from this supplier. Nothing moves until you record that the goods came.

**To undo it:** change it on the order before any of it comes.

### Put what you buy into a new stock item

Do this when you do not count the item yet.

**On the web**

1. On the order, choose **Add to stock**.
2. Under **Which stock item?**, choose **A new stock item…**
3. Check **Its name**.
4. Under **Do you sell it?**, choose **Yes, customers buy it** or **No, we use it to make or pack things**.
5. If you sell it, you can type a **Selling price**.
6. Press **Save**.

**On the phone**

1. On the order, tap **Add to stock**, then **Stock item**.
2. Tap **Make a new one**.
3. Choose **Yes, I sell it** or **No, I don't**.
4. Check the **Name**, and type the **Unit**, such as carton.
5. Tap **Make it**. Then tap **Confirm** on the item.

**In chat**

1. After **Add to stock**, press **A new one**.
2. Press **Yes, I sell it** or **No, I don't**.
3. Choose a label.

The new item takes the name on the order. You cannot type another name in chat.

**What happens next:** the new item is on your Stock page with a count of 0, and goes up when the goods come. If you said you sell it, it is also in your products. Without a selling price, it is not for sale yet.

**To undo it:** choose another stock item on the order before the goods come. The new item stays on your Stock page.

### Say how many of your stock item is in one

You may buy in bags but count in grams. Then Taskiem asks, for example, "How many g is one bag?"

**On the web**

1. Choose **Add to stock** and the stock item.
2. Type the number in the box under the question. For a bag of 50 kg, counted in grams, type 50000.
3. Press **Save**.

**On the phone**

1. Choose **Add to stock** and the stock item.
2. Type the number in the box under the question.
3. Tap **Confirm** or **Save**.

**In chat**

1. When Taskiem asks "How many g is one bag?", type the number, like `50000`.

**What happens next:** when 2 bags come, your stock goes up by 100,000 g. The cost of one bag is shared the same way. The number is remembered.

**To undo it:** change the number on the order before the goods come. After that, correct the item's count on the Stock page.

### Change the answer for one order

**On the web**

1. Open the order. Under **How each is treated**, press **Change for this order** on the item.
2. Choose the new answer.
3. Tick **Remember for next time** if you want it for later orders too.
4. Press **Save**. To leave it as it was, press **As remembered** instead.

**On the phone**

1. Open the order. Under **How each is treated**, tap **Change** on the item.
2. Choose the new answer.
3. Turn on **Remember for next time** if you want it for later orders too.
4. Tap **Save**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** this order uses the new answer. If you did not choose to remember it, the next order uses the old one.

**To undo it:** change it again before any of the item comes.

### Keep track of many of one thing

**On the web**

1. Choose **Keep track of it** and press **Save**.
2. For more than 50, Taskiem asks if you want one row for each. Press **Yes, one row each** or **Just record them**.

**On the phone**

1. Choose **Keep track of it** and tap **Confirm** or **Save**.
2. For more than 50, tap **Put them on** or **Just record them**.

**In chat**

1. Press **Keep track of it**.
2. For more than 50, press **Yes, one row each** or **Just record them**.

More than 200 cannot be kept track of one by one. Choose **Just record it**, then add one row for all of them on **Things we have**.

**What happens next:** when the goods come, each piece gets its own row on **Things we have**, with what it cost and the supplier.

**To undo it:** change the answer before any come. After that, the rows stay, and you can mark them **Gone** on **Things we have**.

## Every setting

### How should we treat it?

- **What it does:** says what happens when the goods come.
- **Choices:** **Just record it**, **Add to stock**, **Keep track of it**.
- **Starts as:** what Taskiem remembers. For a new item, Taskiem guesses. It guesses **Add to stock** when you have a stock item of the same name, **Keep track of it** when you kept one before, and **Just record it** for anything else.
- **When you change it:** goods that came already do not move.
- **Who can change it:** an owner, an admin, a cashier, a shift manager or a builder.
- **Where:** the order, **How each is treated**.

### Which stock item?

- **What it does:** says which item on your Stock page goes up. The phone calls it **Stock item**.
- **Choices:** one of your items, or a new one.
- **Starts as:** the item with the same name, if you have one.
- **When you change it:** you may be asked again how many of it is in one.
- **Who can change it:** an owner, an admin, a cashier, a shift manager or a builder.
- **Where:** shows when you choose **Add to stock**.

### How many is in one

- **What it does:** turns what you buy into what you count, such as bags into grams.
- **Choices:** a whole number from 1 to 1,000,000.
- **Starts as:** empty. It is asked only when the two are counted differently.
- **When you change it:** goods that came already do not move.
- **Who can change it:** an owner, an admin, a cashier, a shift manager or a builder.
- **Where:** under the stock item you chose.

### Label

- **What it does:** groups what you pay for this item in your spending.
- **Choices:** one of your labels, a new one of up to 60 characters, or none.
- **Starts as:** what is remembered, or a label that fits the item, or empty.
- **When you change it:** payments you recorded already keep the label they had.
- **Who can change it:** an owner, an admin, a cashier, a shift manager or a builder.
- **Where:** below the three answers.

If you choose **Add to stock** and no label, the label **Stock bought** is put on it when you record a payment.

### Remember for next time

- **What it does:** keeps your change for later orders of the item from this supplier.
- **Choices:** on or off.
- **Starts as:** off. A first answer is always remembered, so it is not shown then.
- **When you change it:** orders you made already do not change.
- **Who can change it:** an owner, an admin, a cashier, a shift manager or a builder.
- **Where:** shows on an item you change.

## Messages it sends

None. The supplier does not see your answers. In chat, Taskiem only asks you the questions.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "It came, so it stays as it is." or, on the phone, "Something on this line came already, so how it is treated stays." | Some of it came. Correct the count on the Stock page, or the row on **Things we have**. |
| "Say whether you sell it." | Answer **Do you sell it?** for the new stock item. |
| "Give the new stock item a name." or "Give it a name." | Type its name. |
| "A selling price in naira, like 25,000." | Type only a number, or leave it empty. |
| "How many is a whole number, like 1000." or "A whole number, like 1000." | Type a whole number from 1 to 1,000,000. |
| "A label is up to 60 characters." | Make the label shorter. |
| "250 Side plates are too many to keep track of one by one. Just record them, and add one row for the lot on Things we have." | More than 200 cannot each have a row. Choose **Just record it**. |
| "Garri goes into that stock item already on P-7QX4KD" | Two items on one order cannot go into the same stock item. Choose another. |
| "None of your stock items is called sugar." (chat) | Press one of the items shown, or **A new one**. |
| **Save** or **Confirm** cannot be pressed | An answer is missing. Look for the line that says what. |

**Taskiem did not ask me.** It remembers the item, or the item was on your Stock page already when you ordered it, so it goes to stock. Look under **How each is treated** on the order.

**I never answered, and the goods came.** Taskiem used the answer that was already chosen on the order.

**I can't see it.** Someone who may not see orders to suppliers cannot see this. The Stock part may also be off.

## What it does not do

- It does not move anything before the goods are recorded as come.
- It does not change goods that came already.
- It does not record a payment. Whichever answer you choose, the cost goes into your spending when you record that you paid the supplier.
- It does not lower your stock when you use something up. Record that on the Stock page.
- It does not work for an expense you type by hand, such as money for fuel. You choose only a label there.

## Questions people ask

**I buy bags of rice to sell. Which one do I choose?** **Add to stock**. Your stock goes up when you record that the bags came.

**I bought a freezer for the shop. Which one?** **Keep track of it**. It goes on **Things we have** with what it cost.

**Diesel for the generator?** **Just record it**, with a label such as Diesel. You can then see what you spend on it.

**Does Just record it mean I did not pay?** No. It only means nothing is counted. You still record the payment on the order.

**Will it ask me every time?** No. It asks once for each item from each supplier. The same item from another supplier is asked again.

**How do I make it ask again?** An owner or an admin opens **What you buy** on the supplier and presses **Forget** on the item. If the item is on your Stock page already, it still goes to stock without a question.

## Related

- Orders to suppliers (`stock/orders-to-suppliers`): order, record goods that came, and record what you paid.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): when the supplier is on Taskiem.
- Suppliers (`stock/suppliers`): see and change what Taskiem remembers for each item.
- Things we have (`money/things-we-have`): the list that **Keep track of it** fills.
- Labels (`money/labels`): rename a label, or join two.
- Spending (`money/spending`): see what you spent by label.
- Goods in and corrections (`stock/goods-in-and-corrections`): fix a count.

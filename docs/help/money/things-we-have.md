---
id: money/things-we-have
title: Things we have
area: money
also_called: [assets, asset register, what we own, equipment, machines, tools, furniture, inventory of equipment, kept not counted, keep track of it, generator, serial numbers, warranty, sell old equipment]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer, builder]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [money]
on: [web, phone]
sources: [api/stock_purchases_u1.go, api/money_labels.go, api/server.go, engine/stock/purchases_things.go, engine/stock/purchases_lines.go, engine/stock/purchases.go, engine/moneyreport/spending.go, engine/access/access.go, web/src/pages/Things.tsx, web/src/pages/TreatLine.tsx, web/src/pages/StorefrontStock.tsx, web/src/pages/Money.tsx, web/src/lib/things.ts, web/src/App.tsx, mobile/lib/chat/things_page.dart, mobile/lib/chat/stock_page.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/purchases_page.dart]
verified: 498722b4b
---

# Things we have

## What it is

**Things we have** is a list of what the business bought to keep and use, one row for each: a generator, a freezer, a laptop, a sewing machine. Each row keeps what it cost, when it came, who it came from, its serial number and when its warranty ends.

The total at the top is what the things you still have cost you. It is not what they are worth today.

## When to use it

- You want to know what the business owns and what it paid.
- A machine breaks and you need its serial number or the day its warranty ends.
- You sell, lose or give away something the business used.

Do not use it for goods you sell or cook with. Those are counted in **Stock**.

## Words you will see

- **Have**: it is still with the business.
- **Sold**, **Broken**, **Given away**, **Gone**: you no longer have it, or it is out of use. It leaves the total and stays in the history. The phone explains **Gone** as "Lost, stolen or thrown away".
- **Keep track of it**: the choice on an order to a supplier that puts each piece on Things we have when it comes.
- **Added by hand**: you typed the row yourself; it did not come from an order.
- **Label**: a name your spending and your things are grouped by, such as Machines.
- **Sale of things we had**: what money is called when you sell one of these things.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Things we have** at the top. Or, on the **Stock** page, press **See Things we have**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Things we have**. Or, on the **Stock** page, find **Kept, not counted** and tap **Things we have**.
- **Chat:** Taskiem does not open or change this list from words in chat.

## Who can use it

Everybody in these roles can see the list: owner, admin, shift manager, operator, cashier, auditor, viewer and builder. A builder cannot see the rest of your money, so **Things we have** is all they see of it.

An owner, an admin, a shift manager, a cashier and a builder can add a thing, change its details and say what happened to it.

Writing down what a thing **sold for** also needs someone who manages money: an owner, an admin or a shift manager. A cashier or a builder can mark it sold, but without a price.

An operator, an auditor and a viewer can only look. On the web they do not see **Add something we have**. On the phone the thing says "You can see this, not change it".

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Add something you have

Use this for things you bought before Taskiem, or without an order in Taskiem. You can correct any of it afterwards.

**On the web**

1. In the menu, under Money, choose **Money**, then **Things we have**.
2. Press **Add something we have**.
3. Under **What is it?**, type its name, such as "Yamaha generator".
4. Look at **Label**. Taskiem fills one in when one of your labels goes with the name, and it may be wrong. Type or choose the right one, or empty the box.
5. If you like, fill in **From whom**, **What it cost**, **When it came**, **Serial number**, **Warranty ends** and **Note**.
6. Press **Add it**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have** under **Go to**.
2. Tap **+** at the top.
3. Type its **Name**.
4. Look at **Label**. If it says "Suggested from its name" and it is wrong, tap it and choose another.
5. If you like, fill in **What it cost**, **When it came**, **From whom**, **Serial number**, **Warranty ends** and **Note**.
6. Tap **Add it**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** Taskiem says "Yamaha generator is on Things we have". Its cost joins the total. No money is written down: adding a thing by hand does not count as spending. The supplier is not told.

**To undo it:** take it off, as in "Take off a thing added by mistake" on this page.

### Put what you order on the list by itself

When you order from a supplier in Taskiem, each thing can go on the list as it comes.

**On the web**

1. On the order to the supplier, find the item under **How each is treated**.
2. Choose **Keep track of it**.
3. When the goods come, record what came on the order.

**On the phone**

1. On the order to the supplier, find the item under **How each is treated**.
2. Choose **Keep track of it**.
3. When the goods come, record what came on the order.

**In chat**

When you write the order in chat, Taskiem asks how to treat an item it does not know. Choose **Keep track of it**.

**What happens next:** each piece that comes gets its own row, with its cost, the day, the supplier, the label and the order's number. Two blenders make two rows. To see only those, open the order: on the web press **On Things we have** beside the item, and on the phone look under **On Things we have**. If more than 50 pieces are coming, Taskiem first asks whether you want a row for each. An item of more than 200 pieces cannot be kept track of one by one, so it is only recorded. Add one row by hand for all of them.

**To undo it:** you can change how an item is treated until any of it has come. After that the rows stay, and you can mark them **Gone**.

### Find something on the list

**On the web**

1. In the menu, under Money, choose **Money**, then **Things we have**.
2. Type part of its name, label, supplier or serial number in the search box.
3. To see sold, broken, given away and gone things too, tick **Show those no longer had**.
4. Press a thing to open it. It opens beside the list, or on its own page on a smaller screen.

The web always groups the list by label.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have**.
2. Type in "Search name, label, supplier or serial". Or choose **Newest first** or **By label**.
3. To see the others too, tap **Show those no longer had** at the bottom. **Hide those no longer had** puts them away again.
4. Tap a thing to open it.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the thing's page shows its cost, whether you have it, its details, and the order it came on or **Added by hand**. The total at the top of the list does not change when you search.

**To undo it:** empty the search box.

### Change its details

You can change its name, what it cost, when it came, the label, who it came from, the serial number, the warranty and the note. What a thing from an order cost belongs to the order, so you change it there.

**On the web**

1. Open the thing in **Money**, **Things we have**.
2. Press **Change the details**.
3. Change what you need and press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have**. Open the thing.
2. Tap **Change** or **Add** beside **Name**, **What it cost**, **When it came**, **Label**, **Serial number**, **Warranty ends**, **Note** or **From**.
3. Choose, or type and tap **Save**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the row shows the new details. No one is told.

**To undo it:** change it back the same way. To clear a serial number or a note, empty the box and save.

### Take off a thing added by mistake

You can do this for a thing you added by hand, and not sold with a price. For something you had and no longer have, choose **Sold**, **Broken**, **Given away** or **Gone** instead, so its history stays.

**On the web**

1. Open the thing in **Money**, **Things we have**.
2. Press **Added by mistake? Take it off**.
3. Read the question and press **Take it off**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have**. Open the thing.
2. Go down and tap **Added by mistake? Take it off**, then **Take it off**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the row is gone from the list, and its history too. No one is told.

**To undo it:** you cannot bring it back. Add it again.

### Say it is broken, given away or gone

**On the web**

1. Open the thing in **Money**, **Things we have**.
2. Under **What happened to it**, choose **Broken**, **Given away** or **Gone**.
3. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have**. Open the thing.
2. Under **Status**, tap **Broken**, **Given away** or **Gone**. It is saved at once.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the thing leaves the total and the list. It stays in the history with the day you marked it. Your money and your profit do not change.

**To undo it:** open it again and choose **Have**. To find it, use **Show those no longer had**.

### Say you sold it, and for how much

With a price, the money is written down and the thing stays **Sold** for good. Check the price first. You cannot change it.

**On the web**

1. Open the thing in **Money**, **Things we have**.
2. Under **What happened to it**, choose **Sold**.
3. Type **What it sold for (optional)**. Leave it empty if you only want the thing off the list.
4. If you typed a price, choose **In cash** or **By transfer** under **Paid**.
5. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Things we have**. Open the thing.
2. Under **Status**, tap **Sold**.
3. Type **Sold for**, or leave it empty.
4. If you typed a price, choose **In cash** or **By transfer**.
5. Tap **Mark it sold**, or **Sold for** and the amount.

**In chat**

You cannot do this in chat. Do not type "I sold the old freezer for 80,000" there. Taskiem takes that as a sale of goods. The thing stays on the list, and if you mark it sold with a price too, the money is counted twice.

**What happens next:** the thing leaves the total. With a price, the money counts in **Money in** today, and your profit goes up by the price less what the thing cost. A freezer that cost ₦120,000 and sold for ₦80,000 lowers your profit by ₦40,000. The buyer is not told, and no invoice or receipt is made.

The money is written down as "Sale of things we had", with the thing's name. You do not need to match it to anything. To see it, press **See money in** on the web, or tap **See the money in** on the phone.

If you marked it sold without a price, someone who manages money can add the price later. On the web, open the thing, type the price and press **Save**. On the phone, tap **Add what it sold for**.

**To undo it:** without a price, choose **Have** again. With a price, you cannot: the thing stays sold and the money stays in.

## Every setting

These belong to one thing. They change nothing else.

### Label

- **What it does:** groups the thing with others of its kind in the list.
- **Choices:** one of your labels, a new one of up to 60 characters, or none.
- **Starts as:** a label of yours that shares a word with the thing's name, or a new one made from its name. Your most used label is offered, but not filled in.
- **When you change it:** the thing moves to that group. A new label is made if you typed one.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

### From whom

- **What it does:** says which supplier it came from.
- **Choices:** one of your suppliers in Taskiem, or **Not said**. You cannot type a new name here.
- **Starts as:** **Not said**. From an order, the order's supplier.
- **When you change it:** the row shows the new supplier. The supplier is not told.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and as **From** on the thing.

### What it cost

- **What it does:** counts in the total, and in your profit when you sell the thing.
- **Choices:** ₦0 to ₦100,000,000, or empty.
- **Starts as:** empty. The web then shows "Not said" and the phone shows "Not known". From an order, the price on the order.
- **When you change it:** the total changes. If the thing is sold already, your profit from it changes too.
- **Who can change it:** owner, admin, shift manager, cashier and builder. For a thing from an order, change it on the order.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

### When it came

- **What it does:** keeps the day you got it.
- **Choices:** today or an earlier day.
- **Starts as:** today. From an order, the day it was recorded as come.
- **When you change it:** the row shows the new day.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

### Serial number

- **What it does:** keeps the number on the thing, so that you can search for it.
- **Choices:** up to 100 characters.
- **Starts as:** empty.
- **When you change it:** the row shows the new number.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

### Warranty ends

- **What it does:** keeps the last day of the seller's promise to repair or replace it.
- **Choices:** any day, or none.
- **Starts as:** none.
- **When you change it:** the row shows the new day. Taskiem does not remind you when it is near.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

### Note

- **What it does:** keeps anything else you want to remember, such as who holds it.
- **Choices:** up to 500 characters.
- **Starts as:** empty.
- **When you change it:** the thing's page shows it.
- **Who can change it:** owner, admin, shift manager, cashier and builder.
- **Where:** web, in the form and under **Change the details**. Phone, in the form and on the thing.

## Messages it sends

None. Suppliers, buyers and customers are not told anything about this list.

## If something goes wrong

### It was refused

| What it says | What to do |
| --- | --- |
| "Say what it is." | Type a name. |
| "Give it a name." (on the phone) | Type a name. |
| "A name is up to 200 characters.", "A serial number is up to 100 characters.", "A note is up to 500 characters." or "A label is up to 60 characters." | Use fewer words. |
| "What it cost is an amount, like 250,000." or, on the phone, "The cost is an amount, like 450,000." | Type only a number. |
| "what it cost is from ₦0 to ₦100,000,000" | Check for too many zeros. |
| "When it came cannot be after today." | Choose today or an earlier day. |
| "What it sold for is an amount more than ₦0, like 150,000." or, on the phone, "An amount, like 85,000." | Type a price above zero, or leave it empty. |
| "Only someone who manages money can record what it sold for, since it is money in. You can mark it sold without a price." | Mark it sold, and ask an owner, an admin or a shift manager to add the price. |
| "What it sold for is recorded, as money in, so it stays sold." or, on the phone, "was sold with its money recorded, so it stays sold" | It cannot go back to **Have**. If you still have it, add it again. |
| "the sale of", the thing's name, and "was recorded already" | Somebody saved the price before you. Do nothing. |

### I typed the wrong name, cost or day

Open the thing and correct it. See "Change its details" on this page.

### I cannot take a thing off

There is no **Take it off** on a thing that came on an order, or was sold with a price. Mark what happened to it instead.

### I cannot find the list

Money may be off for your business, or your role may not see it. Without it the page says "Someone who may see your stock can see Things we have." Ask an owner.

## What it does not do

- It does not lower a thing's value as it gets old.
- It does not remind you about a warranty, a repair or a service.
- It does not keep pictures or papers of the thing.
- It does not take off a thing that came on an order, or was sold with a price.
- It does not make an invoice or a receipt for the buyer when you sell.
- It does not count things you sell or cook with.

## Questions people ask

**How much is everything we own?** The number at the top is what the things you still have cost. It is not today's price.

**We get 40 chairs. I go add am one by one?** No. Add one row, such as "40 plastic chairs", with what they all cost.

**Can my cashier add things?** Yes. A cashier can add and change them, but cannot write down what one sold for.

**Does adding my generator count as spending this month?** No. Only the money you record as spent counts.

**My laptop was stolen. What do I choose?** **Gone**.

## Related

- Money (`money/money`): your money in and out.
- Transactions (`money/transactions`): finding the money from a sale.
- What you spent (`money/spending`): spending on things you keep, and your profit.
- Labels (`money/labels`): renaming and joining labels.
- Cash and expenses (`money/expenses`): writing down what you spent.
- Money not for an invoice (`money/money-not-for-an-invoice`): saying what the money from a sale was.

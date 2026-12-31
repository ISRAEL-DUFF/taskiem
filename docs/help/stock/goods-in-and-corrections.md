---
id: stock/goods-in-and-corrections
title: Goods in and corrections
area: stock
also_called: [stock in, goods received, new delivery, restock, top up stock, add quantity, spoilt goods, damaged goods, lost goods, expired goods, wrong count, correct stock, adjust stock, remove stock, move stock, transfer stock, undo stock]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontStock.tsx, web/src/lib/stock.ts, web/src/pages/ChatTools.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/SizesForms.tsx, web/src/lib/tools.ts, mobile/lib/chat/stock_page.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/products_page.dart, mobile/lib/chat/sizes_forms.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_forms.dart, api/stock.go, api/stock_variants.go, api/stock_counts.go, api/whatsapp_stock.go, api/whatsapp_storefront.go, api/stock_words.go, api/chat_actions.go, api/voice_undo.go, api/server.go, engine/stock/stock.go, engine/stock/counts.go, engine/stock/words.go, engine/leaks/leaks.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Goods in and corrections

## What it is

The number of each item goes up when goods come in, and down when some are spoilt, lost or used. You record these changes yourself. Sales and customer orders change the number without you.

Each change is kept in the item's history with its reason. A change cannot be edited or deleted. To put a mistake right, you record another change.

## When to use it

- A delivery arrived and you want to add it.
- Some goods got spoilt, broken, lost or used.
- You found more than Taskiem says, or somebody gave you some.
- You counted one item and the number is wrong.
- You typed the wrong number earlier.

## Words you will see

- **Goods came in**: more of the item arrived.
- **Some were spoilt, lost or found** (web) or **Spoilt, lost or found** (phone): a change that is not a delivery, a sale or a count.
- **I counted what is on the shelf** (web) or **I counted the shelf** (phone): you type the real number, and Taskiem works out the difference.
- **Take them off** and **Add them**: whether the number goes down or up.
- **Came in**: how many arrived, in the short form in chat.
- **Received**, **Adjusted** and **Counted**: the names of these three changes in the history.

## Where to find it

- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top. Press the item's name, then **Record stock**. On a small screen, **Record stock** is beside the item.
- **Web, everyone else:** open **Chat**, then **Taskiem**, type `/`, choose **Stock**, then **Open stock**. An owner whose **Online shop** part is off uses this way too.
- **Phone:** on the **Orders** tab, tap **+**, then **Stock in**. Tap the item, then **Record stock**.
- **Chat:** in your chat with Taskiem, type what happened, such as `add 50 cartons of Indomie at 8,500`.

## Who can use it

An owner, admin, shift manager, cashier and builder can record these changes. An operator, auditor and viewer can only see them. When they try, the web says "You do not have access to this. An owner can give it to you, under Team."

The **Stock** part of Taskiem must be on. An owner turns it on in Settings, under **What your business uses**. WhatsApp and Telegram may not be on yet for every business.

## How to

### Record goods that came in

If you ordered the goods from a supplier in Taskiem, record them on that order. Do not also record them here, or they are counted twice.

**On the web**

1. Open the Stock page and press the item's name under **What you count**. Press **Record stock**. On a small screen, **Record stock** is beside the item.
2. Leave **Goods came in** chosen.
3. Type how many. Add a note if you like, such as who brought them.
4. Check the line that says what the count goes from and to. Press **Record**.

A shorter way is the **Stock** tool in your chat with Taskiem. Press the item, set **Came in**, and press **Record stock in**.

**On the phone**

1. Open the Stock page, tap the item, then **Record stock**.
2. Leave **Goods came in** chosen.
3. Set how many, and add a note if you like.
4. Tap the button at the bottom, such as **5 bags came in**.

You can also open the **Stock** tool in your chat with Taskiem, tap the item, and tap **Record stock in**.

**In chat**

1. Type how many, the unit and the item: `add 50 cartons of Indomie`. Add what you paid for one if it has changed: `add 50 cartons of Indomie at 8,500`.
2. Taskiem shows the old and new numbers. Reply `yes`, or `cancel`.

If you buy in cartons but count in bottles, Taskiem asks how many bottles are in a carton. Answer with `1 carton of zobo is 24 bottles`, then send the first message again. It remembers this.

**What happens next:** the count goes up at once. If you gave a cost in chat, it becomes the item's cost price. The web and phone forms do not change the cost. No supplier or customer is told, and nothing is recorded as money spent.

**To undo it:** there is no undo button. Take the same number off with **Take them off**, and say why, such as "typed wrong".

### Record goods in for many sizes and colours at once

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Stock**.
2. Press the product. You see a box for each size and colour, with how many you have now.
3. Type how many of each came in. Leave the others empty.
4. Press the button at the bottom.

**On the phone**

1. In your chat with Taskiem, open the **Stock** tool and tap the product.
2. Fill in how many of each came in.
3. Tap the button at the bottom.

**In chat**

You cannot do many at once by typing. Name one size at a time.

**What happens next:** each size and colour you filled in goes up, with its own line in the history.

**To undo it:** open the Stock page and take the wrong number off each size.

### Take off what was spoilt, lost or used

Do not take off more than there is. The count stops at 0, and the rest may show in **Leaks** as sold beyond your stock.

**On the web**

1. Open the Stock page and press the item's name under **What you count**. Press **Record stock**. On a small screen, **Record stock** is beside the item.
2. Choose **Some were spoilt, lost or found**, then **Take them off**.
3. Type how many, and why. The reason is needed.
4. Press **Record**.

**On the phone**

1. Open the Stock page, tap the item, then **Record stock**.
2. Choose **Spoilt, lost or found**, then **Take them off**.
3. Set how many, and type why.
4. Tap the button, such as **Take 2 bags off**.

**In chat**

Type `adjust rice -2 spoilt`, or `used 3 bags of flour`. Check the numbers, then reply `yes`.

**What happens next:** the count goes down at once. What you took off is added to the month's losses under **Counts and losses**, valued at cost. This is true for things you used too. No money moves.

**To undo it:** add the same number back with **Add them**. The count is then right, but the month's losses still include what you took off.

### Add what was found or given

**On the web**

1. Open the Stock page and press the item's name under **What you count**. Press **Record stock**. On a small screen, **Record stock** is beside the item.
2. Choose **Some were spoilt, lost or found**, then **Add them**.
3. Type how many, and why. Press **Record**.

**On the phone**

1. Open the Stock page, tap the item, then **Record stock**.
2. Choose **Spoilt, lost or found**, then **Add them**.
3. Set how many, type why, and tap the button at the bottom.

**In chat**

Type `adjust rice 2 found`, then `yes`.

**What happens next:** the count goes up at once. Nobody is told.

**To undo it:** take the same number off. That number is then added to the month's losses.

### Set an item to the number on the shelf

This is for one item. To count many items together, use **Count the shelf**.

**On the web**

1. Open the Stock page and press the item's name under **What you count**. Press **Record stock**. On a small screen, **Record stock** is beside the item.
2. Choose **I counted what is on the shelf**.
3. Type the number you counted. Press **Record**.

For something you sell, an owner or an admin can also use the **Products** tool in the chat with Taskiem. Press the product, change **In stock**, and press **Save changes**.

**On the phone**

1. Open the Stock page, tap the item, then **Record stock**.
2. Choose **I counted the shelf**.
3. Set the number you counted and tap the button, such as **Counted 12 bags**.

You can also open the menu in your chat with Taskiem, choose **Stock**, then **Correct a count**. Choose the item, set the number, choose **Counted wrong**, **Spoilt**, **Missing** or **Used**, and tap the button at the bottom.

**In chat**

Type `count rice 12`, then `yes`. Taskiem first shows the old and new numbers.

**What happens next:** the count becomes the number you typed. If it is lower than before, the difference is added to the month's losses. If the loss is worth more than your limit, which is ₦5,000 unless you changed it, it also shows in **Leaks**. If the item has no cost price, any loss shows there.

**To undo it:** record another count with the right number. A loss already shown in **Leaks** stays there until somebody closes it.

## Every setting

There are no settings for these changes. The amount above which a loss shows in **Leaks** is set on the Stock page, under **Counts and losses**, by an owner or an admin.

## Messages it sends

Recording stock sends nothing to customers or suppliers. If the chat tools are on, a short line appears in the chat with Taskiem of the person who did it, such as "Stock in: Rice +20 bags (now 24 bags)".

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Enter how many, like 5." or "Enter how many, more than 0." | The number is missing, or it is 0. | Type a whole number of 1 or more. |
| "Say why, like spoilt or found." | A reason is needed for this kind of change. | Type a short reason. |
| "The reason is up to 200 characters." | The reason is too long. | Make it shorter. |
| "That is more than Taskiem keeps for one item." | You typed more than 1,000,000. | Check the number. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role can see stock but not change it. | Ask an owner. |
| In chat, "Changing Ada's Kitchen's stock needs table.edit, which your role does not include." | It means the same: your role cannot change stock. | Ask an owner. |
| In chat, "Write it like *adjust rice -2 spoilt*: the item, the change, and why." | Taskiem did not find a number in your message. | Type the item, then the number with a minus for less, then why. |
| In chat, "Nothing in your catalogue is called jolof rice." | The name does not match. | Check the spelling, or look on the Stock page. |
| In chat, `stock rice 12` says "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." or cannot find the item | Those words are for an owner or admin, and only for things you sell. | Type `count rice 12`. |
| In chat, "*Zobo* is counted in bottles. How many bottles is 1 carton?" | You used a different unit from the one you count in. | Answer as it shows, then send the first message again. |
| In chat, "I can't undo by typing." | Typing `undo` does not take a change back. | Record the opposite change. |
| **Leaks** says you sold more than the stock held, but you only typed a wrong number | You took off more than there was. | Correct the count, then close the leak in **Money**, **Leaks**. |

## What it does not do

- It does not move stock between branches or shops. There is one count for the whole business. If you use the **E-commerce** part, stock you send to delivery agents has its own page.
- It does not have an undo button for a change to stock. If you made the change by voice, you can press **Undo** in your voice list. Voice may not be on yet for every business.
- It does not record what you paid for the goods as an expense.
- It does not take half of an item. Numbers are whole.
- It does not let you put an earlier date on a change.

## Questions people ask

**Do I pay the supplier from here?** No. This only counts the goods. To write down what you paid, record the expense or use an order to the supplier.

**I typed 500 in place of 50. What do I do?** Press **Record stock**, choose the shelf count, and type all that is on the shelf now, not only the 50. Or take the extra 450 off and say "typed wrong". Both ways the count is right, but the 450 is added to this month's losses, and it may show in Leaks. If it does, close the leak as **Not a leak**.

**Can I see who took the goods off?** Not on the Stock page. It shows the reason and the time, not the person.

**Must I record what I sold here?** No. Use **Record a sale**, so the money is written too.

**What if I have no reason?** The web and the phone need one. In chat you can leave it out, and Taskiem writes no reason.

## Related

- The Stock page (`stock/stock-page`): see counts and the history of every change.
- Items you count (`stock/items`): add something new, or change its cost and unit.
- Counting the shelf (`stock/counting-the-shelf`): count many items and see what is missing.
- Orders to suppliers (`stock/orders-to-suppliers`): record goods that came on an order.
- Recording sales (`stock/recording-sales`): write down what you sold.
- Treat what you buy (`stock/treat-what-you-buy`): record what you paid when you buy goods.
- Leaks (`money/leaks`): losses Taskiem found.
- Agents (`desk/agents`): stock held by people who deliver for you.

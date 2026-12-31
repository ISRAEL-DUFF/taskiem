---
id: stock/stock-page
title: The Stock page
area: stock
also_called: [stock list, inventory, what is left, what is low, low stock, stock balance, stock level, store page, goods in the shop, what remains, stock history, how many remain]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontStock.tsx, web/src/lib/stock.ts, web/src/pages/Storefront.tsx, web/src/App.tsx, web/src/pages/Areas.tsx, web/src/pages/SearchEverywhere.tsx, web/src/pages/ChatTools.tsx, web/src/lib/tools.ts, mobile/lib/chat/stock_page.dart, mobile/lib/chat/stock_items.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/search_everywhere.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, api/stock.go, api/stock_stockitems.go, api/whatsapp_stock.go, api/chat_briefing.go, api/chat_actions.go, api/stock_variants.go, api/areas.go, api/server.go, web/src/lib/buyer.ts, engine/storefront/oneproduct.go, engine/storefront/store.go, engine/stock/stock.go, engine/stock/items.go, engine/stock/words.go, engine/areas/areas.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# The Stock page

## What it is

The Stock page shows what your business counts and how many of each are left. It counts what you sell, such as bags of rice, and what you only use, such as takeaway packs.

It also shows today's sales, what is running low, and every change to every count. You can ask for the main numbers by typing in chat too.

This page is about finding and reading your stock. Adding items, recording goods that came in, sales and counting the shelf have their own pages.

## When to use it

- You want to know how many of something are left.
- You want to know what to buy before it finishes.
- You want to know what your goods are worth.
- A number looks wrong and you want to see what changed it.
- You are starting to keep your stock in Taskiem.

## Words you will see

- **Low**: the count has reached the number you set for that item, or gone below it. On the web that number is called **reorder at**. On the phone it is **low at**.
- **up to**: how many you want to have after buying more.
- **order 20 bags**: how many to buy to get back to that number.
- **at cost**: what you paid for one, times how many are left, added up. It is not what you would sell them for.
- **Sold** and **Not sold**: things you sell, and things you only use.
- **Sold as Parfait**: the item is counted under one name and sold under another.
- **waiting for money**: a sale is written down, but Taskiem has not yet seen its transfer or terminal payment.
- **Reasons for a change:**
  - **Order**: a customer's order changed the count.
  - **Sold**: a sale was recorded.
  - **Received**: goods came in.
  - **Adjusted**: somebody took some off or added some, such as spoilt goods.
  - **Counted**: somebody counted the shelf and set the number.
  - **Moved**: one count was shared among an item's sizes and colours.

## Where to find it

- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top.
- **Web, everyone else:** there is no Stock in your menu. Open **Chat**, then **Taskiem**, type `/`, choose **Stock**, then **Open stock**. An owner whose **Online shop** part is off uses this way too.
- **Phone:** on the **Orders** tab, tap **+**, then **Stock in**. Or, in your chat with Taskiem, open the **Stock** tool and tap **Open stock**.
- **Chat:** in your chat with Taskiem, type `stock` to see what is low, or `stock rice` for one item.

## Who can use it

- **Owner, admin, shift manager, cashier and builder** can see stock and change it.
- **Operator, auditor and viewer** can see stock but not change it. On the web they still see the buttons, but pressing one ends with "You do not have access to this. An owner can give it to you, under Team."
- **Only an owner or an admin** can turn stock on the first time with **Keep my stock**.

The **Stock** part of Taskiem must be on for your business. WhatsApp and Telegram may not be on yet for every business. Your chat with Taskiem inside the app answers the same words.

## How to

### Start keeping your stock

An owner or an admin does this once.

**On the web**

1. In the menu, choose **Storefront**, then **Stock**.
2. Press **Keep my stock**.

**On the phone**

1. On the **Orders** tab, tap **+**, then **Stock in**.
2. Tap **Keep my stock**.

**In chat**

Type your first item, such as `add 50 cartons of Indomie at 8,500`, and answer the question. That starts your stock and adds the item together.

**What happens next:** you see "Stock is on", and the page opens with nothing counted yet. Taskiem makes a list of products for you if you have none. Nothing is shown to customers.

**To undo it:** there is no button to stop. An owner can hide stock by turning off the **Stock** part in Settings.

### See how many are left

**On the web**

1. Open the Stock page and go down to **What you count**.
2. Choose **All**, **Sold** or **Not sold**.
3. Read the row: what it is sold as, the cost, the low number under **Reorder at**, and how many are left.
4. Press an item's name to open it. You see the number to buy up to, how many to order now, what it is worth, the supplier, and its history. It opens beside the list, or on its own page on a smaller screen.

The line above the list says how many items you count, what they are worth at cost, and how many are low.

On a small screen, such as a phone's browser, the row says all of this itself, and has buttons in place of a page to open.

**On the phone**

1. Open the Stock page and go down to **What you count**.
2. Choose **All**, **Sold** or **Not sold**.
3. Tap an item to see its count, its cost, its selling price and how many to order.

**In chat**

- One item: type `stock rice` or `how many rice`. If you have more than one kind of rice, Taskiem lists them. Reply with the number.
- A group of items: type the category's name, such as `soft drinks`, or `show me soft drinks`. This works if you gave your products categories. It shows 10 at a time. Send `more` for the rest.

**What happens next:** nothing changes. In chat, the answer for one item also says what last changed it, such as "Last: received 6 bags, 20:50."

**To undo it:** nothing to undo when you look.

### Find one item in a long list

**On the web**

1. Open the Stock page and go down to **What you count**.
2. In the search box, type part of the item's name, its category, its supplier, or what it is sold as.

The box shows only when the window is wide, as on most computers. On a small screen, open the **Stock** tool in your chat with Taskiem and use **Search stock**.

**On the phone**

Open the **Stock** tool in your chat with Taskiem and use the search box there. The Stock page itself has none.

**In chat**

Type `stock` and part of the name, such as `stock rice`.

**What happens next:** the list shows only what matches. On the web, if nothing does, it says "Nothing you count matches" and what you typed.

**To undo it:** empty the search box.

### See what is low

An item shows as low only if you gave it a low number.

**On the web**

Open the Stock page and look at **Low on stock**. Each row says how many are left and how many to order.

**On the phone**

Open the Stock page. **Needs a look** says how many items are low, and **Running low** lists them. Tap **Order them** to order from your suppliers.

**In chat**

Type `stock`, `low stock` or `what is low`. Taskiem lists up to 10 low items, each with how many to order.

**What happens next:** nothing is ordered until you order it.

**To undo it:** nothing to undo when you look.

### See today's sales

**On the web**

Open the Stock page. **Today's sales** is at the top, with the total, how much came by cash, transfer, terminal and credit, and how many sales are waiting for money. The total includes the ones still waiting. The sales are listed under **Sold today**.

**On the phone**

Open the Stock page. **Today's sales** is at the top, with a bar for each hour. The sales are listed under **Sold today**.

**In chat**

Type `how did we do today`. The total in chat can be bigger than the one on the Stock page. Chat also adds customer orders you accepted and invoices you sent today. The Stock page counts only sales recorded in Stock.

**What happens next:** nothing changes.

**To undo it:** nothing to undo when you look.

### See why a count changed

**On the web**

1. Open the Stock page and press the item's name under **What you count**. It opens beside the list, or on its own page on a smaller screen.
2. Its changes are under **History**.
3. To see the changes of every item, close it and go down to **Every change**. To see one kind of change, choose it where it says **Every reason**.

On a small screen, such as a phone's browser, press **History** beside the item. The list at the end of the page then shows only that item's changes. Press **Every item** to see them all again.

**On the phone**

1. Open the Stock page and tap the item.
2. Tap **History**. The page moves to that item's changes.
3. To see one kind of change, tap **Every reason** and choose.
4. Tap **Every item** to see all items again.

**In chat**

You cannot see the history in chat. `stock rice` tells you only the last change.

**What happens next:** each line says what changed, the reason, the date and time, the number after it, and any note. The list shows the latest 50 changes. It does not say who made the change.

**To undo it:** nothing to undo when you look. A line in the history cannot be edited or deleted. To correct a count, record another change.

### Turn the Stock part of Taskiem on or off

Only an owner can do this. Turning it off hides stock for everyone in the business. Nothing is deleted.

**On the web**

1. In the menu, choose **Settings**, then **What your business uses**.
2. Find **Stock** and use its switch.
3. To turn it off, answer "Turn off Stock?" with **Turn off**. Press **Keep it on** if you changed your mind.

To turn it on, use the same switch. It does not ask again.

**On the phone**

You cannot do this on the phone. An owner does it on the web.

**In chat**

You cannot turn it on or off in chat.

**What happens next:** when it is off, the Stock page says "Stock is not turned on for your business." An owner sees a **Turn it on** button there. Price lists and your suppliers are hidden with it. Suppliers you are linked with stay if **Linked businesses** is on.

**To undo it:** use the switch again. Your items and counts come back.

## Every setting

### Stock

- **What it does:** shows or hides stock, your suppliers and your price lists for the whole business.
- **Choices:** on or off. It cannot be turned off while the **E-commerce** part is on, because that part needs it.
- **Starts as:** on for a business that said it sells things when it joined. Off for one that chose only another kind of work, such as a school.
- **When you change it:** the pages are hidden or shown at once for everyone. Items and counts are kept.
- **Who can change it:** an owner.
- **Where:** on the web, Settings, **What your business uses**. Not on the phone or in chat.

## Messages it sends

Looking at stock sends nothing to anyone, and customers never see the Stock page. The messages your business gets when an item is low have their own page.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Stock is not turned on for your business. Ask an owner to turn it on." | The Stock part is off. | An owner turns it on in Settings, under **What your business uses**. |
| In chat, `stock` answers "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." although you could see stock before | The Stock part may have been turned off. Chat gives this answer then too. | Open the Stock page to see which it is. If the part is off, an owner turns it on. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role can see stock but not change it. | Ask an owner to change your role. |
| "Give your items a reorder level, and they show here when they run low." | No item has a low number yet. | Change each item and fill in **Reorder at** on the web, or **Low at** on the phone. |
| "Nothing in your catalogue is called garri." | No item has that name. If the item is sold under another name, chat knows only the name it is sold as. | Type the name it is sold as, or look on the Stock page. |
| "More than one matches. Which one?" | Several items have that word in their name. | Reply with the number beside the one you mean, or its full name. |
| "What you count did not load" on the phone | The list could not be read. The reason is under it. | Pull the page down to try again. |
| "You're offline. This shows when you're back online." on the phone | There is no network. | Get back online and pull the page down. |
| "a business keeps at most 5000 stock items", or "the catalogue holds at most 500 items" | You reached the most a business can count, or the most it can sell. | Nothing more of that kind can be added. |

## What it does not do

- It does not keep a separate count for each branch or shop. There is one count for the whole business.
- It does not show who made a change.
- It shows only the latest 50 changes. Older ones are in **Tables**, **Stock movements**, on the web.
- On the phone, the Stock page has no search box of its own. The **Stock** tool in the chat with Taskiem has one.
- It does not order anything by itself.
- A business can count at most 5,000 items. At most 500 of them can be things you sell, with each size and colour as one.

## Questions people ask

**Why does the Stock tool in chat say "No count" for an item?** It is one of your products, but nobody has said how many you have. Tap it to record goods that came in.

**Is "at cost" my profit?** No. It is what you paid for the goods still on your shelves. Items with no cost price add nothing to it.

**Why do I not see Stock in the menu?** It is under **Storefront** on the web, and only an owner or an admin sees that. Everyone else opens it from the **Stock** tool in the chat with Taskiem.

**Do customers see how many I have left?** They never see this page or your cost prices. Some places where people order do show how many are left, such as when a linked business chooses from your shop, or on a page for one product if you turned that on.

**Can I download the list?** Yes, but not from the Stock page. On the web, in the menu under Build, choose **Tables**, then **Stock items** for the list or **Stock movements** for every change. Press **Export CSV**.

## Related

- Items you count (`stock/items`): add an item, or change its cost, unit or low number.
- Goods in and corrections (`stock/goods-in-and-corrections`): record what came in, or correct a wrong count.
- Recording sales (`stock/recording-sales`): write down what was sold and say what a terminal payment was for.
- Counting the shelf (`stock/counting-the-shelf`): count everything and see what is missing.
- Running out (`stock/running-out`): the messages you get when something is low.
- Orders to suppliers (`stock/orders-to-suppliers`): buy what is low.
- Things we have (`money/things-we-have`): machines and furniture you keep but do not count.

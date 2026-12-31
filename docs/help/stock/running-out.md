---
id: stock/running-out
title: Running out
area: stock
also_called: [low stock, stock alert, low stock notification, out of stock, stock is finishing, reorder reminder, days of stock left, how long will my stock last, restock, tell me when stock is low, what to buy, stock finished]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StockDaysLeft.tsx, web/src/lib/daysleft.ts, web/src/pages/StorefrontStock.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatStockCard.tsx, web/src/pages/ChatStaff.tsx, web/src/lib/notifications.ts, web/src/Bell.tsx, mobile/lib/chat/stock_page.dart, mobile/lib/chat/stock_card.dart, mobile/lib/chat/alerts.dart, api/stock_days.go, api/chat_alerts.go, api/chat_stock_cards.go, api/chat_briefing.go, api/stock_sales.go, api/money_digest.go, api/stock_oldcolumns.go, engine/riderstock/days.go, engine/dispatch/lowstock.go, engine/dispatch/dispatch.go, engine/stock/watch.go, engine/stock/items.go, engine/stock/oldcolumns.go, engine/alerts/alerts.go, engine/alerts/owners.go, engine/notices/notices.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Running out

## What it is

Taskiem tells you when goods are finishing, in two ways:

- **By number.** You give an item a low number. When the count is that number or less, the item is **low**.
- **By days.** For goods that your riders deliver, Taskiem works out how many days the stock will last, and tells the owners when it is only a few days.

This page says what you are told, who is told, and when. It does not order anything for you.

## When to use it

- You want to be told before something finishes.
- You want to know what to buy today.
- You got a card or a notice that an item is low or has run out.
- You want fewer of these messages, or you want them earlier.
- You had low stock and nobody told you.

## Words you will see

- **Low**: the count is at your low number, or under it.
- **Reorder at** (web) or **Low at** (phone): the item's low number.
- **Order up to**: how many you want to have after you buy.
- **3 bags left · you reorder at 5**: what is on the shelf now, and the item's low number.
- **On order**: you already ordered it from a supplier and it has not come.
- **How long it lasts**: a list on the web of how many days each delivered item will last.
- **None left**: the count is 0.
- **Later**: hide this card from me for 4 hours.

## Where to find it

- **Chat, on the web and the phone:** cards about low items come in your chat with Taskiem. You can also type `low stock`.
- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top. **Low on stock** and **How long it lasts** are on that page.
- **Web, everyone else:** there is no Stock in your menu. Open **Chat**, then **Taskiem**, type `/`, choose **Stock**, then **Open stock**.
- **Phone:** on the **Orders** tab, tap **+**, then **Stock in**. The Stock page opens. Low items are under **Needs a look** and **Running low**.
- **Web, for owners:** notices about goods running out are also in the bell at the top of the page.

## Who can use it

- **Everyone who can see stock** sees what is low and gets the cards: owner, admin, shift manager, cashier, builder, operator, auditor and viewer.
- **An owner, an admin, a shift manager, a cashier or a builder** can record goods that came in from the card. Others see **Open stock** instead.
- **An owner or an admin** can reorder from the card, and change how many days before the end you are told.
- **Only owners** get the notices that an item will run out in some days, or that it has been low for a week.

**How long it lasts** shows only if the **E-commerce** part of Taskiem is on for your business. WhatsApp and Telegram may not be on yet for every business.

## How to

### Be told when an item is low

Taskiem tells you an item is low only if you gave it a low number.

**On the web**

1. Open the Stock page and press the item's name under **What you count**.
2. Press **Change**. On a small screen, **Change** is beside the item.
3. Under **Reorder at**, type the low number, such as 5.
4. Under **Order up to**, type how many you want to have after you buy, such as 20.
5. Press **Save**.

**On the phone**

1. Open the Stock page and tap the item, then **Change**.
2. Fill in **Low at** and **Order up to**.
3. Tap **Save**.

**In chat**

You cannot set a low number in chat.

**What happens next:** when the count is at that number or less, the item is on the low list, and a card comes in the chat with Taskiem.

**To undo it:** change the number again. To clear it, empty the box on the phone. The web keeps the old number when you empty the box.

### See what is low now

**On the web**

Open the Stock page and look at **Low on stock**. Each row says how many are left and how many to order.

**On the phone**

Open the Stock page. **Running low** lists the items.

**In chat**

Type `low stock` or `what's running low`. Taskiem lists up to 10 low items, with how many to order of each.

**What happens next:** nothing is ordered.

**To undo it:** nothing to undo when you look.

### Answer the low stock card

The card says, for example, "3 items are running low", with a line for each item. It shows at most 5 items at a time, even if more are low. To see all of them, open the Stock page.

**On the web**

1. Open **Chat**, then **Taskiem**, and find the card.
2. If the goods have come, press **Record stock in** under the item. Type how many came in and save.
3. If a linked supplier sells the item, an owner or an admin sees **Reorder** with the supplier's name. Press it, check what is in the order, and send it. **The supplier gets the order when you send it.**
4. To hide the card for now, press **Later**.

**On the phone**

1. Open your chat with Taskiem and find the card.
2. Tap **Record stock in**, **Reorder** or **Later**, as you need.

**In chat**

The card's buttons are in the Taskiem chat on the web and in the phone app. In WhatsApp or Telegram, type `low stock` for the list. When goods come, type it, such as `add 10 bags of rice`.

**What happens next:** an item leaves the card when its count is above the low number, or when it is on an order that is still open. With **Later**, the items come back after 4 hours if they are still low. **Later** hides them only for you.

**To undo it:** you cannot bring a card back after **Later** before 4 hours. The Stock page still shows the items. To cancel an order you sent, see Orders to a linked supplier (`stock/orders-to-a-linked-supplier`).

### See how many days your stock will last

This works only for goods that went out with a delivery. Counter sales, and orders the customer collected, are not counted in it.

**On the web**

1. Open the Stock page and find **How long it lasts**.
2. Read each row, such as "4 days left" and "4 plates now · 12 delivered in the last 14 days". The item that will finish first is at the top.

**On the phone**

It is not on the phone. Use the web.

**In chat**

It is not in chat. An owner gets a notice when an item has only a few days left.

**What happens next:** nothing changes. The days are worked out from the 14 days before today. What your riders hold counts as yours.

**To undo it:** nothing to undo when you look.

### Change how many days before the end you are told

Only an owner or an admin can do this.

**On the web**

1. Open the Stock page and find **How long it lasts**.
2. Press **Change when you are told**.
3. Under **Days of stock left**, type a number from 1 to 60.
4. Press **Save**.

**On the phone**

You cannot change it on the phone. Use the web.

**In chat**

You cannot change it in chat.

**What happens next:** the page says, for example, "You are told when something has fewer than 7 days of stock left." Items that are already under the new number are told to the owners soon after.

**To undo it:** change the number again. It started as 5.

## Every setting

### Reorder at (web), Low at (phone)

- **What it does:** says at which count an item is low.
- **Choices:** a whole number, or empty.
- **Starts as:** empty. An item with no number is never low.
- **When you change it:** the item joins or leaves the low list at once.
- **Who can change it:** an owner, an admin, a shift manager, a cashier and a builder.
- **Where:** on the Stock page, the item, **Change**, on the web and the phone. All about an item is on Items you count (`stock/items`).

### Days of stock left

- **What it does:** says how early the owners are told that delivered goods will finish. It is used for your whole stock and for what each rider holds.
- **Choices:** a whole number from 1 to 60.
- **Starts as:** 5. You are told when fewer than 5 days are left.
- **When you change it:** items already under the new number are told soon after.
- **Who can change it:** an owner or an admin.
- **Where:** on the web only, Stock page, **How long it lasts**, **Change when you are told**. It shows only with the **E-commerce** part on.

## Messages it sends

None of these go to customers. None of them orders anything.

| Message | Who gets it | Where | When |
| --- | --- | --- | --- |
| A card, such as "Chapman is running low" or "3 items are running low" | Everyone who can see stock | The chat with Taskiem, on the web and the phone | While an item is low and not on an order |
| "Low on stock:" with up to 5 items and how many to order | Owners, and others who turned on the **Daily money summary** | WhatsApp or Telegram | In the morning money message, from 8:00 |
| "Low now:" in the day's sales | The same people | WhatsApp or Telegram | At closing time, or 9pm, on a day with sales |
| **Low stock**, with how many items | Owner, admin and shift manager | The morning briefing in the chat with Taskiem | From 8:00 |
| "Jollof rice runs out in 4 days", "runs out today" or "has run out" | Owners | The bell on the web, and WhatsApp or Telegram | Once, when an item that is delivered has fewer days left than your number |
| "Ibrahim's Zobo runs out in 1 day" | Owners | The bell on the web, and WhatsApp or Telegram | Once, when what a rider holds will last fewer days than your number |
| "Palm oil 25L has been low for a week" | Owners | The bell on the web | Once, when an item was low for 7 days and is not on an order |
| "A workflow uses the catalogue's old stock columns" | Owners | The bell on the web, and WhatsApp or Telegram | Once, only if a workflow you built reads stock from the old place in your product table |

- "Once" means you are not told again while it stays that way. If you buy more and it falls again later, you are told again.
- The notices about days come even if the **E-commerce** part is off, as long as your riders deliver and your **Online shop** part is on.
- In the bell, several items that are running out are one line, such as "Coke has run out (3 times)". The line names only the last item. Open the Stock page to see the others.
- **To stop the notices on WhatsApp or Telegram,** an owner opens **Settings**, **Notifications** on the web. Under **Setup problems**, turn off **On WhatsApp or Telegram**. This also stops other notices about things to fix. The bell cannot be turned off.
- **To stop the morning and evening lines,** turn off **Daily money summary** in the same place, under **Money summaries**. The whole message stops, not only the line about stock.
- **The cards do not come** if your business turned chat tools off.
- If your workflow uses the old place, the notice says which step to change. Show it to the person who built the workflow.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| An item finished and nobody was told | It has no low number, and it is not an item your riders deliver. | Give it a low number under **Reorder at** or **Low at**. |
| "Give your items a reorder level, and they show here when they run low." | No item has a low number. | Give each item one. |
| "Nothing is at or below its reorder level." | No item is low now. | Nothing to do. |
| The card shows 5 items, but the Stock page shows more | The card holds at most 5. | Use the Stock page. `low stock` in chat lists up to 10. |
| An item is low but is not on the card | It is on an order that has not come, or you pressed **Later**. | Look on the Stock page. |
| There is no **Reorder** on the card | No linked supplier sells that item to you, or your role cannot order. | An owner or an admin can order it as in Orders to suppliers (`stock/orders-to-suppliers`). |
| There is no **How long it lasts** | The **E-commerce** part is off. | An owner turns it on in Settings, under **What your business uses**, if you sell online. |
| "Nothing you count was delivered in the last 14 days, so there is no pace to tell by yet." | No delivery went out in those days. | Use low numbers instead. |
| The number of days looks too high | Counter sales and collected orders are not counted. | Use a low number for goods you also sell in the shop. |
| "Enter a whole number of days, 1 to 60." | The number is too small, too big or not whole. | Type a number from 1 to 60. |
| No morning message about low stock | You turned the money summary off, you have not linked WhatsApp or Telegram, or no money moved the day before. | Look at the Stock page, or type `low stock`. |

## What it does not do

- It does not buy anything by itself.
- It does not send low stock by email.
- It does not guess a low number for you.
- It does not count shop sales when it works out how many days are left.
- You cannot choose which items send notices, or send them to one chosen person.

## Questions people ask

**What is a good low number?** Think of how many you sell while you wait for your supplier. If rice takes 3 days to come and you sell 2 bags a day, 6 or 8 is a good start.

**Does my cashier get told too?** Yes, by the card in the chat with Taskiem. The notices about days go only to owners.

**I pressed Later. Will the others still see it?** Yes. It hides the items only for you.

**Do customers see that an item is low?** These messages are only for your business.

**Will I get a message each time one is sold?** No. The card stays while the item is low.

## Related

- Items you count (`stock/items`): set the low number, the number to order up to and the supplier.
- The Stock page (`stock/stock-page`): see every item and what is low.
- Orders to suppliers (`stock/orders-to-suppliers`): order everything that is low.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): order from a business you are linked with.
- Goods in and corrections (`stock/goods-in-and-corrections`): record what came in.
- Counting the shelf (`stock/counting-the-shelf`): correct a count that is wrong.
- The Money page (`money/money`): the morning money message and how to turn it off.

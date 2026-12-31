---
id: stock/counting-the-shelf
title: Counting the shelf
area: stock
also_called: [stock count, stocktaking, stock take, stock check, inventory count, missing stock, stock loss, shrinkage, stolen goods, spoilt goods, scan barcode to count, count sheet, month end count, balance stock]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StockCounts.tsx, web/src/pages/StorefrontStock.tsx, web/src/lib/stock.ts, web/src/lib/money.ts, mobile/lib/chat/stock_page.dart, mobile/lib/chat/code_scanner.dart, api/stock_counts.go, api/stock.go, api/stock_purchases.go, api/whatsapp_stock.go, api/chat_leaks.go, engine/stock/counts.go, engine/stock/words.go, engine/stock/purchases.go, engine/leaks/leaks.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 983da2648
---

# Counting the shelf

## What it is

You count what is really on your shelf and tell Taskiem the numbers. Taskiem compares them with what it has, corrects its counts, and tells you what is missing and what that cost you.

A big loss is also shown to you as a leak, so that somebody looks into it.

## When to use it

- At the end of the week or month, to check your stock.
- You think goods are going missing.
- You sold more of an item than Taskiem had, so its number is wrong.
- You want to see what you lost this month, and on which item.
- You are taking over the shop from another person.

## Words you will see

- **Counts and losses**: the part of the Stock page with this month's figures and the last counts.
- **Taskiem has**: the number Taskiem expects on the shelf.
- **15 → 12 cartons (3 fewer)**: Taskiem had 15 and you counted 12.
- **missing**: what the lost goods cost you, at the price you paid for them.
- **at cost**: at what you pay for one, not what you sell it for.
- **This month**: how many came in, how many were sold and how many were lost since the 1st. Goods you took off as spoilt, lost or used are in "lost" too, less what you added back.
- **every item**: that count covered everything you keep.
- **C-DVBNEY**: a count's number. Every count has one.
- **Leak**: money that may be going missing. Taskiem shows it so that you can look into it.

## Where to find it

- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top, and go down to **Counts and losses**.
- **Web, everyone else:** in the menu, under Selling, choose **Stock**, and go down to **Counts and losses**.
- **Phone:** on the **Orders** tab, tap **+**, then **Stock in**. The Stock page opens. Go down to **Counts and losses**.
- **Chat:** in your chat with Taskiem, type `count`.

## Who can use it

- **Owner, admin, shift manager, cashier and builder** can count and see the losses.
- **Operator, auditor and viewer** can see the counts and losses but cannot count.
- **Only an owner or an admin** can change how big a loss must be to become a leak.

The **Stock** part of Taskiem must be on. WhatsApp and Telegram may not be on yet for every business. Your chat with Taskiem inside the app answers the same words.

## How to

### Count what is on the shelf

Count when nobody is selling, or record each sale before you save the count. When you save, Taskiem sets the number to what you typed. A sale made after you counted an item, but before you save, is not taken off that number.

A count cannot be deleted. Check the numbers before you save.

**On the web**

1. Open the Stock page and press **Count the shelf**.
2. Beside each item, type how many are on the shelf. Leave an item empty to skip it. Type 0 if there is none.
3. Read the line under each item. It says what Taskiem has, or how different your number is.
4. Under **Why they differ**, write the reason if you know it, such as spoilt or a miscount.
5. Press **Record the count**. You see "Count recorded".

**On the phone**

1. Open the Stock page. In **Counts and losses**, tap **Count the shelf**.
2. Type how many beside each item, or scan their barcodes. Leave an item empty to skip it.
3. Write the reason under **Why they differ**.
4. Tap **Record the count**.

**In chat**

For a few items, type them with their numbers: `count coke 40, bottled water 12`. To give a reason, add it after a colon: `count parfait 6: two spoilt`. You can also write `we counted 18 plates of jollof rice`.

To be asked about every item:

1. Type `count`.
2. For each item, send how many are on the shelf. Send `skip` to leave one out.
3. Send `done` when you want to stop. The items you did not reach stay as they are.

Then read the list Taskiem shows, such as "Jollof rice: 21 → 18 plates". Reply `yes` to save it, or `cancel`.

**What happens next:** the numbers on your Stock page change to what you counted. Each changed item gets a line, **Counted**, in its history. If something is missing, you see what it cost, such as "Missing: ₦5,400 at cost." No customer is told.

**To undo it:** you cannot undo a count. Count that item again with the right number. The first count stays in the list, and what it said was lost stays in this month's losses. If it became a leak, close the leak as **Not a leak**. Only a count of one item that you made by speaking to Taskiem has an **Undo**, in your list of voice notes. Speaking to Taskiem may not be on yet for every business.

### Count with a file

Use this if you wrote your count in a spreadsheet, such as Excel. Save the sheet as a CSV file first, with two columns: the item's name and how many.

**On the web**

1. Open the Stock page and press **Count the shelf**.
2. Under **Or read a CSV**, choose your file.
3. Look at the numbers that were filled in. Nothing is saved yet.
4. If it says "No item is called" and a name, that row was left out. The name in the file must be the same as on your Stock page.
5. Look for items that are still empty. A row where the number is not a whole number, such as "12 bags" or "two", is left out. Taskiem names those rows, such as "Chapman, two".
6. Correct what is wrong, then press **Record the count**.

**On the phone**

You cannot use a file on the phone. Do it on the web, or scan the barcodes.

**In chat**

You cannot send a file to count. Type the items and their numbers.

**What happens next:** the numbers on your Stock page change to what you counted, as when you type them yourself.

**To undo it:** before you save, press **Cancel**. After you save, count the item again.

### Count by scanning barcodes

**On the web**

You cannot scan on the web. Use the phone app.

**On the phone**

1. Open the Stock page. In **Counts and losses**, tap **Count the shelf**, then **Scan to count**. Your phone may ask to use the camera. Allow it.
2. Point the camera at the barcode of each thing on the shelf, one after another. Each scan adds one, so ten bottles need ten scans.
3. If a barcode is damaged, tap **Type the code instead**, type it and tap **Add**.
4. Tap **Done**. The numbers are added to your count.
5. If you see "Not one of your items yet", tap **Which item?** and choose the item. If you choose the wrong one, change its barcode later on the item, with **Change**. Taskiem adds the scans to the item's count. The list shows only items that have no barcode yet.
6. Tap **Record the count**.

To scan a second time, tap **Scan to count** again. The new scans are added to the numbers already there.

**In chat**

You cannot scan in chat.

**What happens next:** nothing is saved until you tap **Record the count**. The one exception is a barcode you gave to an item with **Which item?**. That is kept at once, even if you cancel the count.

**To undo it:** before you save, change the number beside the item, or tap **Cancel**. To take off a barcode you gave to an item, open the item, choose **Change** and empty **Barcode**.

### See what you lost this month

**On the web**

1. Open the Stock page and go down to **Counts and losses**.
2. Read **This month**: how many came in, how many were sold, how many were lost and what they cost. **Lost most** names the item that lost the most money.
3. Under it are the last five counts, with the date, the reason, and what was missing or how many numbers changed.

**On the phone**

1. Open the Stock page. **Needs a look** shows the last count and what was missing.
2. Go down to **Counts and losses** for this month's figures and the last five counts.

**In chat**

You cannot ask for the month's losses in chat.

**What happens next:** nothing changes when you look.

**To undo it:** nothing to undo.

### Say how big a loss is a leak

Taskiem shows a loss as a leak when one item in a count is missing goods that cost you more than ₦5,000. You can change that amount. Only an owner or an admin can.

**On the web**

1. Open the Stock page and go down to **Counts and losses**.
2. Under **A count missing more than this is a leak (₦)**, type the amount. Leave it empty for ₦5,000.
3. Press **Save the limit**.

**On the phone**

1. Open the Stock page and go down to **Counts and losses**.
2. Beside "A leak is more than ₦5,000 missing", tap **Change**.
3. Type the amount and tap **Save**.

**In chat**

You cannot change it in chat.

**What happens next:** Taskiem uses the new amount from its next look, within about 15 minutes. Older counts are compared with it too.

**To undo it:** type the old amount again and save, or leave it empty for ₦5,000.

## Every setting

### A count missing more than this is a leak

- **What it does:** keeps small losses out of your leaks. Taskiem looks at each item in a count by itself. It does not add the items together.
- **Choices:** an amount in naira. Type 0 to see every loss. The loss is counted at what you pay for the item. An item with no cost price is always shown, however small the loss.
- **Starts as:** ₦5,000.
- **When you change it:** it is used from Taskiem's next look, for older counts too.
- **Who can change it:** an owner or an admin. Others do not see it.
- **Where:** on the Stock page, under **Counts and losses**, on the web and the phone.

## Messages it sends

Nothing is sent to customers.

- **A leak card.** When the loss of an item is above your limit, a card comes in the chat with Taskiem of everyone in the business who can see leaks, cashiers too. The leak is called **Missing at a count**. It is also under **Money**, **Leaks**. No card comes if your business turned chat tools off.
- **The next morning.** If something was lost, the daily money message on WhatsApp or Telegram has a line such as "Stock lost: 3 items, ₦5,400 at cost; most Jollof rice (3)." Owners get this message, and others who turned it on.
- **On the 1st of the month.** The monthly money email has a part called Stock: how many you received, sold and lost, and the item you lost most of.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| **Count the shelf** cannot be pressed | You have no items yet. | Add an item first. |
| "Enter how many of at least one item." | Every box is empty. | Type at least one number. |
| "How many is a whole number, like 12." | You typed letters, or a part such as 2.5. | Type a whole number. Use 0 for none. |
| "No item is called Garri: those rows were left out." | A name in your file is not on your Stock page. | Write the name as it is on the Stock page, or type that number yourself. |
| In chat: "Nothing in your catalogue is called rice." | No item has that name. | Check the name on the Stock page. |
| In chat: "More than one item matches *rice*" and their names | More than one item has that word in its name. Nothing was counted. | Send the count again with the full name. If its name has a comma in it, count it on the Stock page. |
| In chat: "Write it like *count rice 12, indomie 40*" | An item or a number was missing. | Send each item with its number, with commas between. |
| In chat: "Send a whole number, like 12, or *skip*." | You sent something else during a count. | Send the number, `skip`, `done` or `cancel`. |
| "Your role in Ada's Kitchen can't change the stock. Ask an owner or an admin." | Your role can see stock but not count it. | Ask an owner to change your role. |
| "Taskiem isn’t allowed to use the camera. Allow it in your phone’s settings." | You did not allow the camera. | Allow it in your phone's settings, or type the code. |
| "Not taken" when you scan | The code is a kind Taskiem cannot use here. | Type the number beside the item. |
| "a count has 1 to 1000 items" | There are too many items in one count. | Make two counts. |
| "Missing" shows nothing, but goods are missing | The item has no cost price, so Taskiem cannot say what it is worth. | Give the item a cost. |

## What it does not do

- It does not say who took the goods, or why they are missing. The history shows who recorded each change.
- It does not undo or delete a count.
- It does not remind you to count.
- It does not count each branch or shop apart. There is one number for the whole business.
- It does not open an old count to show each item. The history of an item shows its own changes.
- One count has at most 1,000 items.

## Questions people ask

**Must I count everything?** No. Count only the items you want. The rest stay as they are.

**I counted more than Taskiem has. Is that a problem?** No. The number goes up, and nothing is shown as missing.

**Five items were each missing ₦3,000. Why is there no leak?** Each item is compared with the limit by itself. None of them is above ₦5,000. The whole ₦15,000 still shows beside the count and in this month's losses.

**I found the missing goods. What do I do?** Count the item again. Then an owner, an admin, a shift manager or an operator opens the leak under **Money**, **Leaks**, and closes it as **Not a leak**. It does not close by itself. The steps are in Leaks (`money/leaks`).

**Goods got spoilt. Must I count to take them off?** No. Open the item and use **Record stock**, or type `2 plates of jollof rice spoilt`. That is not a count, so it does not become a leak.

## Related

- The Stock page (`stock/stock-page`): see each item and its history.
- Goods in and corrections (`stock/goods-in-and-corrections`): take off spoilt goods, or add what came in.
- Items you count (`stock/items`): give an item its cost price or barcode.
- Leaks (`money/leaks`): look into a leak, give it to someone and close it.
- Recording sales (`stock/recording-sales`): why selling more than you have makes the count wrong.
- Running out (`stock/running-out`): what you are told when an item is low.

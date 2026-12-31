---
id: stock/items
title: Items you count
area: stock
also_called: [add stock item, new item, add product to stock, inventory item, materials, raw materials, packaging, cost price, reorder level, low number, unit, supplier of an item, barcode, delete item, remove item, import stock, upload stock list, excel stock]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontStock.tsx, web/src/lib/stock.ts, web/src/pages/ChatTools.tsx, web/src/pages/ChatToolForms.tsx, web/src/lib/tools.ts, web/src/pages/Storefront.tsx, web/src/pages/Tables.tsx, mobile/lib/chat/stock_page.dart, mobile/lib/chat/stock_items.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/chat/table_tool.dart, api/stock.go, api/stock_counted.go, api/stock_variants.go, api/whatsapp_stock.go, api/whatsapp_storefront.go, api/chat_tables_files.go, api/server.go, engine/stock/items.go, engine/stock/stock.go, engine/stock/words.go, engine/storefront/store.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Items you count

## What it is

An item is one thing your business counts, such as Indomie in cartons or ankara fabric in yards. For each item Taskiem keeps how many you have, what one costs you, when it is low, and who supplies it.

Some items are things you sell. Others are things you only use, such as packaging. Taskiem asks which one it is when you add it.

## When to use it

- You bought something new and want to count it.
- The price you pay your supplier has gone up.
- You want to be told when an item is low.
- You have a long list of products in a file and want to bring them in.
- You no longer sell something.

## Words you will see

- **Sold**: customers buy it. It is also one of your products.
- **Not sold**: you only use it. Customers never see it.
- **Unit**: what you count in, such as bag, carton or yard. Empty means pieces.
- **Cost price**, or **Cost of one**: what you pay for one.
- **Selling price**: what a customer pays for one.
- **Reorder at** (web) or **Low at** (phone): the number at which the item is low.
- **Order up to**: how many you want to have after buying more.
- **Sold as Garri**: the product this item is sold as.
- **Barcode**: the lines printed on a packet that a camera can read.

## Where to find it

- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top.
- **Web, everyone else:** open **Chat**, then **Taskiem**, type `/`, choose **Stock**, then **Open stock**. An owner whose **Online shop** part is off uses this way too.
- **Phone:** on the **Orders** tab, tap **+**, then **Stock in**.
- **Chat:** in your chat with Taskiem, type `add 20 yards of ankara fabric`.

## Who can use it

An owner, admin, shift manager, cashier and builder can add and change items. An operator, auditor and viewer can see them but not change them. When they try, the web says "You do not have access to this. An owner can give it to you, under Team."

Only an owner or an admin can change what an item sells for, hide a product or remove one. A cashier and a shift manager have the **Stock** tool in the chat in place of **Products**. Everyone else who can see items can open **Products**.

The **Stock** part of Taskiem must be on. An owner turns it on in Settings, under **What your business uses**. WhatsApp and Telegram may not be on yet for every business.

## How to

### Add something to count

If you sell it and give it a selling price, it goes on your shop page at once when that page is online.

**On the web**

1. Open the Stock page and press **Add something to count**.
2. Type what it is.
3. Choose **Yes, I sell it** or **No, I don't**. You cannot change this answer later.
4. Fill in how many you have. The rest can stay empty.
5. Press **Add it**.

You can also add it from the **Stock** tool in your chat with Taskiem. That short form has no cost, low number or supplier.

**On the phone**

1. Open the Stock page and tap **+** at the top.
2. Choose **Yes, I sell it** or **No, I don't**. You cannot change this answer later.
3. Type the name and how many you have. The rest can stay empty.
4. Tap **Add it**.

**In chat**

1. Type how many, the unit and the name, such as `add 20 yards of ankara fabric`. Add what you paid for one if you like: `add 50 cartons of Milo at 8,500`.
2. Taskiem asks "Do you sell it?" Choose **Yes, I sell it**, **No, I don't** or **Cancel**.
3. If you sell it, set the price: `price milo 9500`, then `yes`. An owner or an admin does this.
4. It shows on your shop page once it has a price.

**What happens next:** the item is on your Stock page, and its first number is written in its history as goods received. No customer or supplier is told. The cost is not recorded as money spent.

**To undo it:** an item cannot be deleted from stock. If you sell it, you can take it off sale. If the name is wrong, change the name.

### Change an item

If you change the unit, the number stays the same. 50 cartons becomes 50 boxes, so correct the count too if it is now wrong.

**On the web**

1. Open the Stock page and press the item's name under **What you count**.
2. Press **Change**. On a small screen, **Change** is beside the item.
3. Change what you need and press **Save**.

On the web, a box you empty for a price, **Reorder at** or **Order up to** keeps its old number. To clear the cost or those two numbers, use the phone.

**On the phone**

1. Open the Stock page and tap the item.
2. Tap **Change**.
3. Change what you need and tap **Save**. To clear the cost, the low number or the order up to number, empty its box first.

**In chat**

You can change only two things in chat. To change the selling price, type `price jollof rice 3600`, then `yes`. An owner or an admin does this. To change the cost, type it when goods come in: `add 10 cartons of milo at 9,000`.

**What happens next:** you see "Saved". A new name or selling price shows on your shop page. Customers are not told. Old lines in the history keep the old name.

**To undo it:** change it back in the same place.

### Stop selling an item

On the web and in chat, an owner or an admin does this.

**On the web**

1. To hide it for now, open **Chat**, then **Taskiem**, type `/` and choose **Products**. Press the product, turn off **Show on your storefront**, and press **Save changes**. Your shop page then says it is unavailable.
2. To take it off for good, open **Storefront** in the menu. Under **Catalogue**, press **Remove** beside it and confirm.

**On the phone**

1. In your chat with Taskiem, open the **Products** tool and tap the product.
2. Turn off **Show on your storefront** and save.

You cannot remove a product for good on the phone. Use the web.

**In chat**

Type `hide jollof rice`, then `yes`.

**What happens next:** a hidden product keeps its count. A removed product leaves your products, but its item stays on the Stock page as **Not sold**, with the same count. If you no longer have any, record a count of 0.

**To undo it:** turn **Show on your storefront** on again, or type `show jollof rice`. A removed product cannot be brought back. Add it again as a new product.

### Start selling something you only counted

On the web, an owner or an admin does this.

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Products**.
2. Press **Add product**. Give it a name and a price, and add it.
3. Open the new product. Beside **Counted by**, press **Change** and choose the item you already count.
4. Press **Save changes**.

**On the phone**

1. In your chat with Taskiem, open the **Products** tool and add the product.
2. Open it, tap **Counted by**, and choose the item you already count.
3. Save.

**In chat**

You cannot do this in chat.

**What happens next:** each sale of the product takes from the item you chose. An extra line with the product's name and 0 may stay in your stock list as **Not sold**. You can leave it.

**To undo it:** change **Counted by** back, or take the product off sale.

### Bring in many products from a file

This is for things you sell. It brings in names and prices, not how many you have. If your shop page is online, products in the file go on it at once.

**On the web**

1. Save your list as a CSV file. Excel and Google Sheets can both do this. The first row must hold the headings, such as Name and Price.
2. In the menu, under Build, choose **Tables**, then **Products**. This table is there once stock is on.
3. Beside **Import CSV**, choose your file.
4. If a heading does not match, choose where it goes, or choose **Leave it out**. Leave out a column for how many you have.
5. Press **Import**.

**On the phone**

1. In your chat with Taskiem, open the **Tables** tool, then **Products**.
2. Tap the three dots at the top, then **Import CSV**. Do not tap **Delete table** beside it. That removes every product and cannot be undone.
3. Choose the file, match its headings, and tap **Import**.

**In chat**

On WhatsApp or Telegram, send the file and choose **Add to table**. This does not work in the chat with Taskiem inside the app.

**What happens next:** you see "Imported". Each row is a new product, even if you already have one with that name. The new products have no count and are not under **What you count** yet. To count one, type how many you have, such as `add 24 tins of peak milk`, then `yes`.

**To undo it:** there is no single button. Remove each product you did not want, on the web under **Storefront**, **Catalogue**.

## Every setting

### Name

- **What it does:** names the item on the Stock page and in chat. For a product, it is also the name customers see.
- **Choices:** up to 120 characters.
- **Starts as:** what you typed when you added it.
- **When you change it:** the shop page shows the new name. If the item is sold as more than one product, or more than one goes in each sale, the web has no name box. Change those names in Products.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, the item, **Change**, on the web and the phone.

### Do you sell it?

- **What it does:** says whether the item is also one of your products.
- **Choices:** **Yes, I sell it** or **No, I don't**.
- **Starts as:** nothing. You must choose.
- **When you change it:** you cannot change it after adding the item.
- **Who can change it:** whoever adds the item chooses.
- **Where:** the form for adding an item, on the web, the phone and in chat.

### How many you have

- **What it does:** gives the item its first count.
- **Choices:** a whole number from 0 to 1,000,000.
- **Starts as:** 0 if you leave it empty.
- **When you change it:** after adding, the number changes only when you record stock, a sale or a count.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** the form for adding an item, on the web, the phone and in chat.

### Unit

- **What it does:** says what you count in.
- **Choices:** one word, such as bag, carton, yard or piece. Up to 30 characters.
- **Starts as:** empty, which means pieces.
- **When you change it:** the word changes and the number does not.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, when you add or change an item. In chat, the word you type when you first add it.

### Cost price

- **What it does:** gives what your stock is worth, and what you lose when some is missing.
- **Choices:** an amount in naira for one, or empty.
- **Starts as:** empty, or the price you typed in chat.
- **When you change it:** everything you have left is now valued at the new cost. No money is recorded.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, when you add or change an item. On the phone it is **Cost of one** when adding. In chat, `at 9,000` when goods come in.

### Selling price

- **What it does:** the price customers pay for one. Only items you sell have it.
- **Choices:** an amount in naira, or empty when you add the item.
- **Starts as:** empty.
- **When you change it:** your shop page shows the new price. An item you added without a price goes on your shop page when you give it one. An item you hid stays hidden.
- **Who can change it:** owner and admin. Others who add an item can leave the price for them.
- **Where:** Stock, when you add or change an item. In chat, `price milo 9500`, for an owner or an admin.

### Reorder at (web), Low at (phone)

- **What it does:** the item is low when its count is this number or less.
- **Choices:** a whole number, or empty for never.
- **Starts as:** empty.
- **When you change it:** the item joins or leaves the low list at once.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, when you add or change an item, on the web and the phone. Not in chat.

### Order up to

- **What it does:** helps Taskiem say how many to buy when the item is low.
- **Choices:** a whole number bigger than the low number, or empty.
- **Starts as:** empty. Taskiem then tells you to order enough to have twice the low number.
- **When you change it:** the number to order changes.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, when you add or change an item, on the web and the phone. Not in chat.

### Supplier

- **What it does:** says who you buy the item from, so that ordering what is low goes to them.
- **Choices:** the name of one of your suppliers, or empty. The supplier must be on your Suppliers page already.
- **Starts as:** empty.
- **When you change it:** the next order for this item goes to the new supplier. The supplier is not told.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** Stock, when you add or change an item. On the phone you can type the name, and an owner or admin can also tap **Choose**. Not in chat.

### Barcode

- **What it does:** lets the phone's camera know the item when you count the shelf.
- **Choices:** the code on the packet. Two items cannot have the same one.
- **Starts as:** empty.
- **When you change it:** once an item has a barcode, no screen can change or remove it.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** only on the phone. On the Stock page, tap **Count the shelf**, then **Scan to count**. When Taskiem does not know a code, tap it and choose the item.

## Messages it sends

Adding or changing an item sends nothing to customers or suppliers. If the chat tools are on, a short line about it appears in the chat with Taskiem of the person who did it, such as "Now counting: Nylon bags".

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Say whether you sell it." | You have not chosen yes or no. | Choose one. |
| "an item named Indomie is there already: record goods received on it instead" | You already count something with that name. | Find it on the Stock page and press **Record stock**. |
| "How many there are is a whole number, like 50." | You typed a part, such as 2.5. | Use a whole number, or a smaller unit, such as cups in place of bags. |
| "Order up to more than the reorder level." On the phone, "Order up to more than the low level." | The number to buy up to is not bigger than the low number. | Make it bigger. |
| "Dangote is not one of your suppliers yet: add them on the Suppliers page first" | No supplier of yours has that name. | Add the supplier first, or leave the box empty. |
| "Write the selling price. To stop selling it, take it off your storefront." on the phone | You emptied the price of something you sell. | Put the price back, or hide the product. |
| "An owner or an admin changes what things sell for." | Your role can count stock but not set selling prices. | Ask an owner or an admin. |
| The shop page says "Unavailable" | The product is hidden, or it has no price. | Give it a price, or turn on **Show on your storefront** in Products, or type `show` and its name. |
| You cleared a number on the web, it said "Saved", and the old number is still there | The web does not clear prices or the two low numbers. | Clear it on the phone, or type a new number. |
| "No data table matches..." after typing `add jollof rice 5` | The number must come first. | Type `add 5 plates of jollof rice`. |
| "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | Only an owner or an admin can change a price or hide a product by typing. | Ask one of them. |
| "That barcode is X's already. Clear it there first, or scan another." | Another item has that code. No screen can clear it. | Count this item by typing its number. |

## What it does not do

- It cannot delete an item from stock. A count of 0 is the most you can do.
- It does not keep a photo for something you only use. Photos belong to products.
- It does not count parts, such as half a bag.
- It does not bring counts, costs or low numbers in from a file.
- It does not keep expiry dates or batch numbers.
- It does not let you add a barcode on the web or in chat.

## Questions people ask

**Must I fill in everything?** No. Only the name, and whether you sell it. The cost, the low number and the supplier can come later.

**My supplier raised the price. What do I change?** The cost price. Or type the new price when the goods come in, such as `add 10 cartons of milo at 9,000`. All the milo you have is then valued at the new cost.

**How do I put a picture on an item?** If you sell it, open the product in the **Products** tool and add a photo there.

**Can I add by typing on WhatsApp?** Yes, with the same words, where WhatsApp is on for your business.

**Is what I paid for the goods recorded as an expense?** No. The cost price only values your stock.

## Related

- The Stock page (`stock/stock-page`): see how many are left and what is low.
- Goods in and corrections (`stock/goods-in-and-corrections`): record more of an item, or correct its number.
- Sizes and colours (`stock/sizes-and-colours`): one product in many sizes, and packs that use several of an item.
- Counting the shelf (`stock/counting-the-shelf`): scan barcodes and count everything.
- Running out (`stock/running-out`): the messages you get when something is low.
- Suppliers (`stock/suppliers`): add the people you buy from.
- Products (`shop/products`): photos, categories and what customers see.

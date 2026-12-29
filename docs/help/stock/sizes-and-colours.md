---
id: stock/sizes-and-colours
title: Sizes and colours
area: stock
also_called: [variants, variations, size chart, shoe sizes, small medium large, colour options, one product many sizes, different sizes, group items, merge products, join products, counted by, pack of 6, bundle, one sale uses, share one count, size finished, color]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/SizesForms.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/ChatTools.tsx, web/src/lib/variants.ts, web/src/lib/tools.ts, mobile/lib/chat/sizes_forms.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/stock_items.dart, mobile/lib/chat/tool_sheet.dart, api/stock_variants.go, api/stock_group.go, api/stock_counted.go, api/whatsapp_sizes.go, api/whatsapp_stock.go, engine/variants/variants.go, engine/productstock/productstock.go, engine/access/access.go]
verified: d0eac6019
---

# Sizes and colours

## What it is

You can sell one product in many sizes, colours or other choices, such as sandals in 40 to 43, black and brown. Each size and colour has its own count, and can have its own price. On your shop page the product shows once, and the customer picks the size and colour.

This page also explains **Counted by**, for a product that uses up something else you count. An example is a pack of 6 drinks that takes 6 bottles.

## When to use it

- You sell shoes, clothes or drinks in more than one size.
- You want to know which size or colour is finished.
- One size costs more than the others.
- You already added each size as a separate product and want one product.
- You sell packs and single pieces from the same shelf.

## Words you will see

- **Choice**: a way the product differs, such as Size or Colour.
- **Values**: what a customer can pick in a choice, such as 40, 41, 42.
- **On sale**: a size and colour you sell, even if you have none left now.
- **Counted by**: the stock item whose count goes down when the product is sold.
- **One sale uses**: how many of that stock item one sale takes.

**Choices** with **Add choices**, on the product's form, is another thing. It is for extras, and has no count of its own.

## Where to find it

- **Web:** open **Chat**, then **Taskiem**, type `/` and choose **Products**. Press the product and find **Sizes and colours** or **Counted by**.
- **Phone:** in your chat with Taskiem, open the **Products** tool and tap the product. Find **Sizes and colours** or **Counted by**.
- **Chat:** in your chat with Taskiem, type `stock ankara sandals` to see the count of each size and colour.

## Who can use it

- **An owner, an admin, a shift manager, a cashier or a builder** can set up and change sizes and colours, and what a product is counted by.
- **An owner or an admin** can also put a photo on each colour. Anyone else who tries sees "You do not have access to this. An owner can give it to you, under Team."
- **An operator, an auditor or a viewer** can only look.

The **Stock** part must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Give a product sizes and colours

Count what you have of each size before you start.

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Products**. Press the product.
2. Beside **Sizes and colours**, press **Set up**.
3. In **Its name**, type the choice, such as Size. In **Its values**, type the sizes with commas between them. Or press a ready-made list, such as **Shoe sizes (EU)**.
4. For colours too, press **Add a choice** and fill it in the same way.
5. In each box, type how many you have. Empty the box of one you do not sell. A box with 0 is still on sale, but finished.
6. If some sizes cost more or less, tick **Some cost more or less than** and type those prices. Leave the others empty.
7. Read the line about what is on the shelf. If it says some "will be recorded as missing", your boxes come to less than your count. Check them.
8. Press **Save changes**.

**On the phone**

1. In your chat with Taskiem, open the **Products** tool and tap the product.
2. Beside **Sizes and colours**, tap **Set up**.
3. Tap **Set up** beside the choice, type its name and values, or pick a ready-made list.
4. For colours too, tap **Add a choice**.
5. Under **How many of each**, type how many you have. Empty the box of one you do not sell.
6. If some cost more or less, turn on **Some cost more or less than** and type those prices.
7. Save.

**In chat**

You cannot set this up by typing. Use the web or the phone.

**What happens next:** each size and colour has its own count, and the product itself keeps none. The count you had moves into the sizes. On your shop page the product says **Choose**, and a finished colour says "(none left)". On a price list, the sizes come with the product.

**To undo it:** stop selling the product in sizes and colours. Its total does not go back by itself, so count it again.

### Add or change a size or colour

**On the web**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, press **Change**.
2. To add a size, type it at the end of **Its values**, then type how many you have.
3. To correct a size, change it in its place in the list. It stays the same size, with its count and history.
4. To stop selling one size and colour, empty its box.
5. Look through all the boxes. One you never sold can show 0 again. Empty it again, or it goes on sale.
6. Press **Save changes**.

**On the phone**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, tap **Change**.
2. Tap **Change** beside the choice to add or correct its values.
3. Change the numbers under **How many of each**. Empty a box to stop selling that one.
4. Look through all the boxes. One you never sold can show 0 again. Empty it again.
5. Save.

**In chat**

You cannot add or remove a size by typing. You can work with the ones you have:

- `add 3 ankara sandals 42 black` for goods that came in.
- `sold 1 ankara sandals 40 black` for a sale.
- `price ankara sandals 42 black 9800` to give one its own price. An owner or an admin does this.

If you leave out the size or colour, Taskiem asks which one.

**What happens next:** a number you change is saved as a new count of that size. One you stop selling leaves your shop page, and its past sales stay in your records.

**To undo it:** open **Sizes and colours** again and type the number back.

### Put a photo on each colour

An owner or an admin does this, after the colours are saved. The choice must be named Colour or Color.

**On the web**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, press **Change**.
2. Under **A photo for each colour**, beside the colour, press **Take a photo**, **From your computer** or **Paste a link**.

**On the phone**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, tap **Change**.
2. Under **A photo for each colour**, add the photo beside the colour.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** the photo is saved at once, before you press Save. Your shop page shows it when a customer picks that colour.

**To undo it:** press **Remove** beside the colour.

### Turn separate products into one with sizes

Use this when each size is already its own product. It cannot be undone, so check the products you pick.

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Products**.
2. Press **Make one product with sizes and colours**.
3. Pick each product. Then press **Make one product of 3**, or the number you picked.
4. Check the product's name, the choice, and the size of each. Taskiem fills these in from the names. Correct any that are wrong.
5. Press **Make one product**.

**On the phone**

1. In your chat with Taskiem, open the **Products** tool.
2. Tap **Make one product with sizes and colours**.
3. Tap each product. Then tap **Make one product of 3**, or the number you picked.
4. Check the name, the choice and the size of each, then tap **Make one product**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** your shop page shows one product. Each size keeps its count, its history and its price. Its name changes, for example from "Chef cap large" to "Chef cap – large". The new product takes the price most of them have.

**To undo it:** you cannot split them again. You can stop selling the product in sizes, and add the separate products as new ones.

### Stop selling a product in sizes and colours

**On the web**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, press **Change**.
2. Press **Stop selling it in sizes and colours**, then **Yes, take them off sale**.
3. Open the product again and set **In stock** to how many you have in all.

**On the phone**

1. Open the product in the **Products** tool. Beside **Sizes and colours**, tap **Change**.
2. Tap **Stop selling it in sizes and colours**, then **Yes, take them off sale**.
3. Open the product again and set **In stock**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** the product stays on your shop page as one thing, at its own price. It has no count until you set one, so customers can go on ordering it even when you have none.

**To undo it:** press **Set up** beside **Sizes and colours**, type the same sizes, and type how many of each. They come back with their history. Type any price of their own again.

### Sell packs and pieces from one count

**On the web**

1. Open the pack in the **Products** tool. Beside **Counted by**, press **Change**.
2. Find the thing on the shelf and choose it, such as Malt bottle.
3. Set **One sale uses** to how many are in a pack, such as 6.
4. Press **Save changes**.

**On the phone**

1. Open the pack in the **Products** tool. Beside **Counted by**, tap **Change**.
2. Choose the **Stock item**, and set **How many one sale uses**.
3. Tap **Save**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** each sale of the pack takes that many off the shelf. If the single piece is counted by the same stock item, both use one count.

**To undo it:** choose the old stock item again, or **None** on the web, **Count by none** on the phone. With none, selling it changes no count.

## Every setting

### Choice

- **What it does:** names a way the product differs, and lists what a customer can pick.
- **Choices:** any words, up to 30 letters each. Up to 3 choices, 20 values in each, and 100 sizes and colours in all.
- **Starts as:** one choice named Size, with no values.
- **When you change it:** the boxes below show each size and colour these values make.
- **Who can change it:** an owner, admin, shift manager, cashier or builder.
- **Where:** the **Products** tool, the product, **Sizes and colours**.

### How many of each

- **What it does:** the count of each size and colour, and whether you sell it.
- **Choices:** a whole number, or empty for one you do not sell. **Same number for all** with **Fill** puts one number in every box.
- **Starts as:** 0.
- **When you change it:** the new number is saved as a count of that size.
- **Who can change it:** an owner, admin, shift manager, cashier or builder.
- **Where:** the **Products** tool, the product, **Sizes and colours**.

### Some cost more or less than

- **What it does:** lets a size or colour have its own price.
- **Choices:** off, or on with a price for each one that differs.
- **Starts as:** off. Every size has the product's price.
- **When you change it:** your shop page shows the price of the size the customer picks. If you turn it off and save, every size goes back to the product's price.
- **Who can change it:** an owner, admin, shift manager, cashier or builder.
- **Where:** the **Products** tool, the product, **Sizes and colours**.

### A photo for each colour

- **What it does:** shows the customer the colour they pick.
- **Choices:** one photo for each colour, or none.
- **Starts as:** none. The product's own photos show.
- **When you change it:** it is saved at once.
- **Who can change it:** an owner or an admin.
- **Where:** the **Products** tool, the product, **Sizes and colours**, after the colours are saved.

### Counted by

- **What it does:** says which stock item goes down when the product is sold.
- **Choices:** any one of your stock items, or none. A product in sizes and colours has no choice here. Each size is counted by its own.
- **Starts as:** the product's own count.
- **When you change it:** the product shows the count of the item you chose.
- **Who can change it:** an owner, admin, shift manager, cashier or builder.
- **Where:** the **Products** tool, the product, **Counted by**.

### One sale uses

- **What it does:** says how many of the stock item one sale takes.
- **Choices:** a whole number from 1 to 1,000,000.
- **Starts as:** 1.
- **When you change it:** the next sale takes the new number. Past sales do not change.
- **Who can change it:** an owner, admin, shift manager, cashier or builder.
- **Where:** the **Products** tool, the product, **Counted by**. The phone calls it **How many one sale uses**.

## Messages it sends

Setting up or changing sizes and colours sends no message to anyone. A line about it shows in your own chat with Taskiem.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "A box holds how many there are: a whole number, or empty for one you do not sell." | A box has letters or a point in it. Type a whole number. |
| "A choice has up to 20 values." | Take some out, or make another product. |
| "Up to 100 sizes and colours in all: clear the boxes of those you do not sell." | Empty boxes until 100 or fewer are left. |
| "Two items have the same size and colour: change one." | You are making one product. Give each item a different size or colour. |
| "is already the name of one of your items: give the product another" | Type another name for the new product. |
| "its sizes and colours are being saved by someone else: try again in a moment" | Wait a moment and save again. |
| "Ankara sandals has none on sale in 45 Black. It comes in 40, 41, 42 · Black, Brown." (chat) | You do not sell that size. Add it on the web or the phone first. |
| "Which size of Ankara sandals? Say it: 40, 41, 42" (chat) | You left the size out. Type it. |
| "the catalogue holds at most 500 items, each size and colour counted" | You have too many products. Remove some, or use fewer sizes. |
| "Sold in sizes and colours: each is counted by its own" | You cannot change **Counted by** for this product. |

**A size I do not sell is back on my shop page.** Open **Sizes and colours**, empty its box, and save. This can happen after someone else saved a change there.

**My count dropped when I set up sizes.** The boxes came to less than your old count, and the rest was recorded as missing. Open **Sizes and colours** and type the right numbers.

## What it does not do

- It cannot split a product with sizes back into separate products.
- It has no more than 3 choices for a product.
- One sale takes from one stock item only. A plate of rice cannot take rice and oil at once.
- It does not read sizes in from a file.
- It does not tell a customer when their size is back.

## Questions people ask

**Can my cashier add a new size?** Yes. A cashier can add sizes and counts, but cannot put a photo on a colour.

**Can I be told when one size is low?** Yes. Each size is counted by its own stock item, with its own low number on the Stock page.

**Should I use a size or a separate product?** Use sizes when it is the same thing in another size or colour. Use separate products when customers think of them as different things.

**Can a size have its own price for businesses that buy from me?** Yes. Set it on the price list.

**How do I record goods that came in many sizes?** Open the **Stock** tool, choose the product, and fill in a box for each size.

## Related

- Items you count (`stock/items`): add a product and its price, and hide or remove it.
- Goods in and corrections (`stock/goods-in-and-corrections`): record goods in for many sizes at once.
- Counting the shelf (`stock/counting-the-shelf`): count everything and correct it.
- Running out (`stock/running-out`): be told when a size is low.
- Price lists (`stock/price-lists`): prices for businesses that buy from you.
- Products (`shop/products`): photos, extras and what your shop page shows.

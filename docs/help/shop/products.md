---
id: shop/products
title: Products
area: shop
also_called: [catalogue, menu, price list on my page, what I sell, add product, add item, goods, change price, hide product, take off sale, remove product, delete product, product photo, product picture, category, section of my menu, use my own table]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin]
needs: [storefront, stock]
on: [web, phone, chat]
sources: [web/src/pages/Storefront.tsx, web/src/pages/PhotoStrip.tsx, web/src/pages/PhotoAdd.tsx, web/src/pages/ProductPhotos.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatToolForms.tsx, web/src/lib/tools.ts, web/src/lib/photos.ts, web/src/lib/storefront.ts, mobile/lib/chat/products_page.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/chat/tool_forms.dart, mobile/lib/chat/today_tab.dart, api/storefront.go, api/stock.go, api/whatsapp_storefront.go, api/chat_actions.go, api/areas.go, api/moderation.go, engine/storefront/store.go, engine/storefront/words.go, engine/storefront/price_history.go, engine/access/access.go, engine/publicweb/publicweb.go, engine/publicweb/templates/shared/shop.html, engine/publicweb/templates/kitchen/storefront.html, engine/lang/messages/en.json]
verified: 21ea06e43
---

# Products

## What it is

Products are the things you sell: Jollof rice, a bag of rice, a pair of sandals. Each one has a name and usually a price, photos and a category. Customers see them on your shop page. Your staff use the same list when they record a sale.

All your products together are called your **Catalogue**.

## When to use it

- You are putting what you sell on your shop page for the first time.
- A price has gone up or down.
- Something is finished for now, and you want customers to stop ordering it.
- You want better photos, or you want to group your menu into sections.
- You no longer sell something.

## Words you will see

- **Catalogue**: the list of everything you sell.
- **Category**: a group, such as Rice or Drinks. Each category is a section on your shop page.
- **Main photo**: the first photo, the one customers see in the list.
- **Show on your storefront**: customers can order it. When it is off, the product is hidden.
- **Hidden**: your own word for a product that is off. Customers still see its name and price, marked **Unavailable**, and cannot order it.
- **Sold out** or **Out**: you count this product and the count is 0.
- **Storefront price**: the price on your shop page, when the product also has a price on a price list.
- **Refresh**: read the list again and update your shop page now.

## Where to find it

- **Web, the Products tool:** open **Chat** in the menu, then **Taskiem**. Type `/` and choose **Products**.
- **Web, the Catalogue:** in the menu, under Selling, choose **Storefront**, then scroll to **Catalogue**. Only an owner or an admin can open it.
- **Phone:** on the **Today** tab, tap **Products**, then **Your products**. You can also open your chat with Taskiem, tap the tools button beside the message box, and tap **Products**.
- **Chat:** in your chat with Taskiem, type `/products` to open the tool. To act straight away, type `add product Jollof rice 2000`.

## Who can use it

- **An owner or an admin** does everything on this page.
- **A cashier or a shift manager** has the **Stock** tool in the chat in place of **Products**. On the phone they can also open **Your products** from the **Today** tab. They cannot change a price, hide a product or change photos, but they can change a name or a category.
- **Everyone else on the team** can look at the list.

Someone else who opens **Storefront** on the web reads "You do not have access to this. An owner can give it to you, under Team."

An owner turns parts on, on the web, in **Settings**, **What your business uses**. The **Catalogue** and typing need **Online shop**. The **Products** tool, and the products page on the phone, need **Stock**. A shop page open to the public, WhatsApp and Telegram may not be on yet for every business.

## How to

### Start your list of products

**On the web**

1. Open **Storefront** in the menu. If this is new, fill in your business name and press **Save draft**. If you already sell products with sizes or extras, do not press it: today it takes them off every product.
2. Scroll to **Catalogue** and press **Make my catalogue**.

**On the phone**

There is no button for this on the phone. In your chat with Taskiem, type your first product, such as `add product Jollof rice 2000`, then `yes`.

**In chat**

Type your first product, such as `add product Jollof rice 2000`, then `yes`. That starts the list.

**What happens next:** the web says "Your catalogue is ready: add what you sell below." Nobody is told.

**To undo it:** you cannot delete the list here. While it is empty, customers see no products.

### Add a product

When your shop page is live, a new product shows there within about a minute. You do not press **Publish** again.

**On the web**

The full way, with the **Products** tool:

1. Open **Chat**, then **Taskiem**, type `/` and choose **Products**.
2. Press **Add product**.
3. Add photos if you have them: **Take a photo**, **From your computer** or **Paste a link**.
4. Type the **Name** and the **Price**. You can also fill in **Category** and **Sold by the**, such as bag or plate.
5. Set **In stock now** to how many you have. If you leave it at 0, customers see **Sold out** and cannot order.
6. Press **Add product**.

The quick way: open **Storefront**, go to **Catalogue**, type what you sell and its price, and press **Add**. It is added with no count, so it does not sell out.

**On the phone**

1. Open **Today**, tap **Products**, then **Your products**.
2. Tap **+** at the top.
3. Add a photo with **Camera**, **Gallery** or **Link** if you have one.
4. Fill in **Name** and **Price**. **Sold by the** and **Category** can stay empty.
5. Set **In stock now** to how many you have. If you leave it at 0, customers see **Sold out**.
6. Tap **Add product**.

**In chat**

1. Type `add product` with the name and the price, such as `add product Jollof rice 2000`. You can write the price as 2000, ₦2,000 or 2k.
2. To add a photo at the same time, send the photo with the name and price as its message: `Jollof rice 2000`.
3. Taskiem asks "Add this product?" Reply `yes`.

A product added by typing has no count and no category. Add them later in the **Products** tool.

**What happens next:** the product is on your list. In chat you read "Added Jollof rice at ₦2,000. It is on your page now." Customers are not sent anything.

**To undo it:** hide the product, or remove it on the web.

### Change a price

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Type the new **Price**. It is called **Storefront price** when the product is also on a price list.
3. Press **Save changes**.

If you empty the price box, the product keeps its old price.

**On the phone**

1. Open **Today**, **Products**, then **Your products**.
2. Tap the three dots, then **Change a price**.
3. Tap the product and type the **New price**. You see how it compares, such as "₦500 more than now (25%)".
4. Tap the button, such as **Change to ₦2,500**.

**In chat**

Type `price jollof rice 2500`. Taskiem shows the old and the new price. Reply `yes`.

**What happens next:** your shop page shows the new price within about a minute. Orders already placed keep their price. A customer who opened your page before the change can still be charged the price they saw, for up to 2 hours. A price on a price list does not change, and a size with a price of its own keeps it.

**To undo it:** change the price back the same way.

### Change a product's name or category

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Change **Name** or **Category**. For the category, type a new one or press one you already use.
3. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Tap the name or the category, and change it.
3. Tap **Save**.

**In chat**

You cannot change a name or a category by typing. Type `/products` to open the **Products** tool and do it there.

**What happens next:** your shop page shows the change within about a minute. A new category becomes a new section on the page. Customers are not told.

**To undo it:** change it back in the same place.

### Hide a product, or show it again

Hide a product that you will sell again. Customers still see it on your page, marked **Unavailable**, but cannot order it.

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Turn **Show on your storefront** off to hide it, or on to show it.
3. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**.
2. Tap the three dots, then **Hide or show products**.
3. Turn the switch beside the product off or on. It is saved at once.

**In chat**

Type `hide jollof rice` or `show jollof rice`, then `yes`.

**What happens next:** your shop page changes within about a minute. Orders you already have are not touched, and customers are not told. The product keeps its photos, price and count.

**To undo it:** show it again the same way. On the phone you can also tap **Undo** in the message that appears.

### Add photos to a product

A product can have up to 6 photos.

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Press **Take a photo**, **From your computer** or **Paste a link**. For a link, paste it into **Link to a picture** and press **Add this photo**.

You can also open **Storefront**, go to **Catalogue** and press **Add photo** or **Add another photo** beside the product. There, **Change photo** puts a new picture in place of the main photo.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Tap **Camera**, **Gallery** or **Link**.

**In chat**

A photo can go in only while you add a new product: send it with the name and price as its message, such as `Jollof rice 2000`. For a product you already have, use the web or the phone.

**What happens next:** the photo is saved at once and shows on your page within about a minute.

**To undo it:** remove the photo.

### Choose the main photo, or remove a photo

A removed photo cannot be brought back. You are not asked to confirm. Keep your own copy.

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Under the photo, press **Make main** or **Remove**.

The same two buttons are under each extra photo in **Storefront**, **Catalogue**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Under the photo, tap **Make main** or **Remove**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** it is saved at once. When you remove the main photo, the next one takes its place.

**To undo it:** make another photo the main one, or add the removed photo again from your own copy.

### Find a product

**On the web**

1. Open the **Products** tool in your chat with Taskiem.
2. Type in **Search products**, or press **Low stock**, **Hidden** or one of your categories.

**On the phone**

1. Open **Today**, **Products**, then **Your products**.
2. Type in the search box, or tap **Hidden**, **Low** or **Category**.

**In chat**

Type `/products` to open the **Products** tool, then search there.

**What happens next:** the list shows only what matches.

**To undo it:** clear the search, or choose **All**.

### Remove a product for good

This cannot be undone. If you may sell it again, hide it. An owner or an admin does this, and only on the web.

**On the web**

1. Open **Storefront** in the menu and go to **Catalogue**.
2. Beside the product, press the last **Remove**.
3. Answer yes to "Remove Jollof rice from your catalogue?"

**On the phone**

You cannot remove a product on the phone. Hide it there, or remove it on the web.

**In chat**

You cannot remove a product by typing. Type `hide jollof rice`, or remove it on the web.

**What happens next:** it leaves your shop page and the **Sell** tool. Orders and sales you already have keep it. If you counted it, it stays on your Stock page as **Not sold**.

**To undo it:** it cannot be undone. Add it again as a new product.

### Use a table you already have

If your products are already in a table on Taskiem, your page can read them from it. Most people do not need this: press **Make my catalogue** and Taskiem makes the table for you.

**On the web**

1. Open **Storefront** in the menu and go to **Catalogue**.
2. Open **Use a table you already have**. Once you have a catalogue, it is called **Catalogue settings**.
3. Choose the table under **Catalogue table**.
4. Say which column holds the name. The other columns are optional.
5. Press **Save draft** at the top, then **Publish**.

**On the phone**

You cannot choose a table on the phone. Use the web.

**In chat**

You cannot choose a table by typing. Use the web.

**What happens next:** each row of the table is a product on your page. If your products have choices, or sizes and colours, look at your shop page after you press **Save draft**: for now, that button can take them off.

**To undo it:** choose the old table again and save. Nothing in either table is deleted.

### Update your page after changing the table

You need this only after you change products on the **Tables** page. A change made in **Products**, in **Catalogue** or by typing reaches your page by itself.

**On the web**

1. Open **Storefront** in the menu and go to **Catalogue**.
2. Press **Refresh**.

**On the phone**

There is no **Refresh** on the phone. A change to the table reaches your page by itself, within about 15 minutes.

**In chat**

There is no word for this. Wait about 15 minutes, or press **Refresh** on the web.

**What happens next:** the time beside "Copied" changes, and customers see the new list.

**To undo it:** change the table back and press **Refresh** again.

### See what a customer sees (for customers)

You do not need a Taskiem account to look at a shop.

**On the web**

1. Open the shop's link in your browser.
2. Press a product to see its photos, price and choices.
3. **Sold out** means none is left. **Unavailable** means the shop is not selling it now.

**On the phone**

Open the shop's link in your phone's browser. It is the same page.

**In chat**

Some shops also take orders in a chat. Ask the shop.

**What happens next:** looking at a product tells the shop nothing about you.

**To undo it:** there is nothing to undo.

## Every setting

### Show on your storefront

- **What it does:** lets customers order the product, and shows it on price lists you share.
- **Choices:** on or off.
- **Starts as:** on, for a product you add with a price.
- **When you change it:** your page changes within about a minute. Off, customers see **Unavailable**. Orders already placed are not touched.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the product. On the phone also under **Hide or show products**. In chat, type `hide` or `show` and the name.

### Price

- **What it does:** what a customer pays for one.
- **Choices:** any amount in naira. By typing in chat, more than ₦0 and at most ₦100,000,000.
- **Starts as:** what you type when you add the product.
- **When you change it:** new orders use it. Orders already placed keep the old price.
- **Who can change it:** owner, admin.
- **Where:** web, phone and chat.

### Category

- **What it does:** groups products into sections on your shop page, and helps you find them.
- **Choices:** any words, up to 60 letters. One category for each product.
- **Starts as:** empty. A product with no category shows outside the sections.
- **When you change it:** the product moves to that section within about a minute.
- **Who can change it:** owner, admin, shift manager, cashier, builder.
- **Where:** web and phone, in the product.

### Catalogue table

- **What it does:** says which of your tables your products are read from.
- **Choices:** **No catalogue**, or one of your tables that can be used.
- **Starts as:** the table Taskiem makes when you press **Make my catalogue**.
- **When you change it:** save the draft and publish. Your page then shows the rows of the new table.
- **Who can change it:** owner, admin.
- **Where:** only on the web: **Storefront**, **Catalogue**, **Catalogue settings**.

### Which column holds what

- **What it does:** tells your page where to read each part of a product: **Name**, **Price**, **Description** (a line about it), **Category**, **Photo**, **Available** (No makes it unavailable), **Stock** (how many are left) and **Sort** (its place on the page).
- **Choices:** the table's own columns that hold the right kind of thing. A column marked as personal data is never offered.
- **Starts as:** chosen for you when Taskiem makes the table. **Description**, **Stock** and **Sort** start as **None**. Only **Name** is needed.
- **When you change it:** save the draft and publish. A part you set to **None** no longer shows.
- **Who can change it:** owner, admin.
- **Where:** only on the web: **Storefront**, **Catalogue**, **Catalogue settings**.

### Prices in the table are in

- **What it does:** says whether 2500 in your table means ₦2,500 or 2,500 kobo, which is ₦25.
- **Choices:** Naira or Kobo.
- **Starts as:** Naira. You see this setting only when your price column was read as kobo.
- **When you change it:** every price on your page changes, 100 times bigger or smaller. Check your page after you publish.
- **Who can change it:** owner, admin.
- **Where:** only on the web: **Storefront**, **Catalogue**, **Catalogue settings**.

## Messages it sends

None to customers or suppliers. When you change a product in the **Products** tool, a short line about it appears in your own chat with Taskiem, such as "Parfait is hidden from your storefront".

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| Customers see **Sold out** on a product you just added | **In stock now** was left at 0. | Open the product, set **In stock** to how many you have, and save. |
| The page still shows the old price or an old product | The page takes about a minute to change. | Wait a minute and open it again. |
| "Saved, but your shop still shows the old price. It will update within 15 minutes." | The price is saved, but the page could not be updated just then. | Wait, or press **Refresh** in **Catalogue**. |
| The **Products** tool says "Could not load" | The **Stock** part is off. | An owner turns on **Stock** in **Settings**, **What your business uses**. Or use **Storefront**, **Catalogue**. |
| "Save your page first, then add what you sell." | Your shop page has never been saved. | Fill in your business name and press **Save draft**. |
| "Ada's Kitchen has no page yet. Reply make my page to set one up." | You typed a product but have no shop page. | Type `make my page`, or set it up on the web. |
| "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | Only an owner or an admin can do this by typing. | Ask one of them. |
| "your role here does not include changing what things sell for. Ask an owner or an admin" | Your role cannot set prices or hide products. | Ask an owner or an admin. |
| "Ask whoever runs the business to let you change products" on the phone | Your role can look but not change. | Ask an owner or an admin. |
| "Suya is already in your catalogue at ₦700. Change its price with price and its name." | You already have a product with that name. | Type `price suya 800`, or use another name. |
| "an item named Suya is there already: record goods received on it instead" | You already count something with that name. | Find it in **Products** or **Stock** and change it. |
| "Nothing in your catalogue is called zobo." | No product has that name. | Check the spelling, or look in **Products**. |
| "More than one matches. Which one?" | The name fits several products. | Reply with the number of the one you mean. |
| "Write it like add product Jollof rice 2000: the name, then the price (2000, ₦2,000 or 2k)." | The name or the price is missing. | Type both, the name first. |
| "Write it like price Jollof rice 2500: the name, then the new price." | The name or the new price is missing. | Type both. |
| "Write the product's name after the command, like hide Jollof rice." | You typed `hide` or `show` alone. | Add the name. |
| "Write its price. To stop selling it, turn off Show on your storefront." on the phone | You emptied the price. | Put a price, or turn the switch off. |
| "To add a product with this photo, send it again with the name and price as its caption, like Jollof rice 2000." | The photo had no words with it. | Send it again with the name and price. |
| "I cannot take a photo now. Finish what we were doing, or reply cancel." | Taskiem is waiting for another answer. | Answer it, or type `cancel`. |
| "That photo could not be stored just now. Try again in a minute." | The photo did not save. | Send it again in a minute. |
| "X is added, but a photo did not go. Press Send the photos again, or close: the product stays." | The product is saved without that photo. | Press **Send the photos again**. |
| "Choose a JPEG, PNG or WebP photo." | The file is another kind. | Use a normal photo or a screenshot. |
| "That photo is larger than 10 MB, even made smaller. Choose a smaller one." or "that picture is over 10 MB" | The photo is too big. | Choose a smaller one. |
| "This product has all the photos it can hold. Remove one to add another." | It has 6 photos. | Remove one first. |
| "we could not open that link" | The link is wrong or private. | Save the picture and add it from your phone or computer. |
| "paste a link that starts with https://" | The link is not complete. | Copy the whole link of the picture. |
| "that link is a page, not a picture: open the picture itself and copy its address" | The link opens a web page. | Copy the link of the picture itself. |
| "too many photos from links at once: wait a minute" | You added about 20 from links in a minute. | Wait a minute. |
| "this image was not accepted for a public page", or "That photo was not accepted for a public page. Nothing was added." | Taskiem's check did not accept it. | Use another photo. |
| "an item's name is 1 to 120 characters", or "a category is up to 60 characters" | It is too long, or the name is empty. | Shorten it. |
| "the catalogue holds at most 500 items" | You have 500 products. | Remove what you no longer sell. |
| "your plan shows up to ... products and services, and the page has ...: hide some, or change plan" | Your plan has a lower limit. You see it when you publish. | Remove some, or change plan. |
| "Your products table has as many columns as your plan allows: remove one you do not use on the Tables page, then set the category again." | Your table is full, so the category could not be kept. | Remove a column you do not use on the **Tables** page. |
| "Add a category column to use categories: on the Tables page, open your products table and add a text column called category." | Your own table has nowhere to keep a category. | Add that column on the **Tables** page. |
| "None of your tables can be a catalogue yet" | No table has a column for a name. | Press **Make my catalogue**. |

## What it does not do

- It cannot remove a product on the phone or by typing. Only the web can.
- It cannot fully take a hidden product off your page. Customers see it as **Unavailable**. To take it off, remove it on the web.
- It holds at most 500 products, and 6 photos for each, of 10 MB each. A name has at most 120 letters.
- It takes no videos.
- It puts a product in one category only.
- It does not set a sale price with the old price crossed out.
- It does not change many prices at once. Change them one by one.

## Questions people ask

**Must I press Publish after I change a price?** No. When your page is live, a change to a product shows by itself within about a minute.

**I hid it but people can still see it. Why?** Hiding stops orders. The name and price stay on the page, marked **Unavailable**. Remove it on the web to take it off.

**Why does my new product say Sold out?** Its count is 0. Open it, set **In stock** to how many you have, and save.

**Can my cashier change prices?** No. Only an owner or an admin can.

**Can I bring back a product I removed?** No. Add it again.

**In what order do products show?** In the order you added them, inside each category. To choose the order, keep a number for each product in your table and pick that column under **Sort**.

**Will customers be told that a price changed?** No. Taskiem sends them nothing.

## Related

- Choices and extras (`shop/choices-and-extras`): let customers pick a size, or add plantain.
- Services (`shop/services`): sell your time, such as a haircut.
- Selling in packages (`shop/selling-in-packages`): one product at 1, 2 or 3 for a price.
- Set up your shop (`shop/set-up-your-shop`): make your page and put it online.
- Checks by Taskiem (`shop/checks-by-taskiem`): what is looked at before a page is public.
- Items you count (`stock/items`): the same products, seen as stock.
- Sizes and colours (`stock/sizes-and-colours`): one product in many sizes, each with a count.
- Made daily (`stock/made-daily`): food you make each day.
- Price lists (`stock/price-lists`): other prices for businesses you are linked with.

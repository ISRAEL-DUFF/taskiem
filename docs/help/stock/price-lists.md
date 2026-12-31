---
id: stock/price-lists
title: Price lists
area: stock
also_called: [trade prices, wholesale prices, reseller prices, bulk price, price for more, quantity price, discount for buying plenty, special price for a customer business, their prices, lowest price, floor price, discount limit, largest discount, offers from buyers, haggle limit, minimum order, share my prices, price list for shops]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [stock, links]
on: [web, phone, chat]
sources: [web/src/pages/PriceLists.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/ChatDeal.tsx, web/src/pages/ChatAlerts.tsx, web/src/lib/pricelists.ts, web/src/lib/deals.ts, web/src/lib/tools.ts, mobile/lib/chat/price_lists_page.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/service_form.dart, mobile/lib/chat/products_page.dart, mobile/lib/chat/deal.dart, mobile/lib/chat/tool_sheet.dart, api/price_lists.go, api/trade_deals.go, api/link_orders.go, api/areas.go, engine/links/prices.go, engine/links/deals.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Price lists

## What it is

A price list holds the prices you give to other businesses that buy from you on Taskiem. It is separate from the prices on your shop page. You pick the products, set a price for each, and share the list with the businesses you are linked with. They see your prices in their chat with you and order at them.

You can also set how low your staff may go when a business offers you a lower price.

## When to use it

- You sell to shops or restaurants at a lower price than to walk-in customers.
- You want the price to drop when a business buys more.
- You want a business to buy at least a certain number.
- You want to give one business a special price.
- You want staff to agree offers, but not below a price you choose.

## Words you will see

- **Items**: the products on a list.
- **At least**: the fewest a business can order.
- **Lower price for more** (web) or **Price for more** (phone): the price of each one once they buy a certain number.
- **Their prices**: one business's own prices, in place of the list's.
- **Lowest price**: the least your staff may agree to for one product. Buyers never see it.
- **Largest discount staff can agree (%)**: the most your staff may take off a whole order.
- **Trade price**: another name for a product's price on a list.
- **Storefront prices**: what a linked business sees when you share no list with it. These are the prices on your shop page.

## Where to find it

- **Web:** open **Storefront** in the menu, then the **Price lists** tab at the top.
- **Phone:** in your chat with Taskiem, open the **Price lists** tool and tap **Open price lists**. Or open the **Products** page, tap the three dots, then **Price lists**.
- **Chat:** on the web, in your chat with Taskiem, type `/prices` to open the **Price lists** tool.

## Who can use it

- **An owner or an admin** can see and change price lists, one business's own prices, the lowest prices and the discount limit.
- **Everyone else** cannot open price lists. On the web they see "You do not have access to this. An owner can give it to you, under Team."
- **A shift manager or a cashier** can still accept an offer from a business, or answer it with another price, down to the lowest prices and the discount limit.

The **Stock** part must be on for price lists. The **Linked businesses** part must be on to share them. An owner turns both on, on the web, in **Settings**, **What your business uses**.

## How to

### Make a price list

**On the web**

1. Open **Storefront**, then **Price lists**.
2. Under **Your price lists**, type a name, such as Trade prices.
3. Press **Make a price list**.

The buttons of a list are beside its name. On a wide screen, press the list's name: it opens beside the others, with its buttons, its prices and who sees it.

**On the phone**

1. Open **Price lists**.
2. Tap **New price list**.
3. Type its name and tap **Make**.

**In chat**

You cannot make a list by typing. Use the web or the phone.

**What happens next:** you see "Price list made". The list is empty and nobody else sees it. Add products next, then share it.

**To undo it:** delete the list.

### Choose the products and their prices

**On the web**

1. On the **Price lists** page, press **Items** beside the list. On a wide screen, press the list's name, then **Change its items**.
2. Tick each product you want on it. Tick only things you sell. If you tick something you only use, such as packaging, the list is not saved.
3. Type its **Price (₦)**. It starts at the price on your shop page.
4. Under **At least**, type the fewest a business can order. It starts at 1.
5. If the product has sizes or colours, open the line that says "some cost more or less" to give one size its own price. Leave a box empty to use the price above.
6. Press **Save**.

**On the phone**

1. On the **Price lists** page, tap the list.
2. Tap each product you want on it.
3. Type its **Price** and **At least**.
4. If it has sizes or colours, tap **Change** beside "Some cost more or less" to give one size its own price.
5. Tap **Save**.

**In chat**

On the web, open the **Price lists** tool in the chat with Taskiem and press the list to change prices already on it. You cannot add a product there. It keeps the lower prices for more, but you change those under **Items** on the **Price lists** page.

**What happens next:** you see "Saved. The businesses it is shared with see it now." They get no message about it. Orders already sent keep their prices. Your shop page prices do not change, and changing a shop page price does not change the list.

**To undo it:** open **Items** again, change the price or take the tick off, and save.

### Give a lower price for buying more

**On the web**

1. On the **Price lists** page, press **Items** beside the list. On a wide screen, press the list's name, then **Change its items**.
2. Under the product, press **+ Lower price for more**.
3. In **From**, type how many they must buy. In **Price (₦)**, type the price of each one from that number up.
4. Add more steps if you want, up to 5. Each step needs a bigger number and a lower price than the one before.
5. Press **Save**.

**On the phone**

1. On the **Price lists** page, tap the list.
2. Under the product, tap **Add a lower price for more**.
3. Fill in **From** and **Price for more**.
4. Tap **Save**.

**In chat**

You cannot set this in chat. Use the web or the phone.

**What happens next:** the buyer sees each step on the product, such as "50 plates and more, ₦3,300 each". The lower price is for every one in the order, not only the extra ones.

**To undo it:** open **Items** again, press **Remove** beside the step (the X on the phone), and save.

### Share a list with a business

You must be linked with the business first, and it must buy from you.

**On the web**

1. On the **Price lists** page, press **Share** beside the list. On a wide screen, press the list's name first.
2. Tick each business that should see it.
3. Press **Save**.

**On the phone**

1. On the **Price lists** page, tap the share button beside the list.
2. Tap each business.
3. Tap **Save**.

**In chat**

You cannot share a list by typing. Use the web or the phone.

**What happens next:** you see "Shared". The business sees these prices in its chat with you, and no longer sees your shop page prices there. It gets no message, so tell it. A business has one list from you at a time. Sharing a second list with it takes the place of the first.

**To undo it:** take the tick off and save. The business then sees your shop page prices again.

### Give one business its own price

The business must have a price list from you first.

**On the web**

1. On the **Price lists** page, find **A business's own prices**.
2. Press **Their prices** beside the business.
3. Type a price beside a product. Leave it empty to use the list's price.
4. Press **Save**.

**On the phone**

1. On the **Price lists** page, find **A business's own prices**.
2. Tap **Their prices** beside the business.
3. Type the price, or leave it empty for the list's.
4. Tap **Save**.

**In chat**

You cannot set this by typing. Use the web or the phone.

**What happens next:** only that business sees the price. It pays that price for any number it buys, so lower prices for more no longer apply to it for that product. All sizes and colours of the product cost it the same. It gets no message.

If you agreed an offer and kept its price for some days, that price also shows here, with the day it ends: "Until Fri, 20 Nov, then the list's." Saving leaves it to end on that day. If you type another price there, that one stays until you change it.

**To undo it:** open **Their prices** again, clear the box, and save.

### Set how low staff can go

There are two limits, and you can use one or both. A lowest price is for one product. The discount limit is for a whole order.

**On the web**

1. For one product, open **Chat**, then **Taskiem**, type `/` and choose **Products**. Press the product, type its **Lowest price**, and press **Save changes**. You see this box only when you have a price list.
2. For whole orders, open the **Price lists** page. Under **Offers from buyers**, type the **Largest discount staff can agree (%)** and press **Save**.

**On the phone**

1. For one product, open the **Products** tool in your chat with Taskiem and tap the product. Type its **Lowest price** and save. You see this box only when you have a price list.
2. For whole orders, open the **Price lists** page. Under **Offers from buyers**, tap **Change**, type the number, and tap **Save**.

**In chat**

You cannot set these by typing. Use the web or the phone.

**What happens next:** when a shift manager or a cashier accepts an offer below a limit, it is not accepted yet. It waits for you. They cannot send back a price below it either. Your own answers, and an admin's, have no limit.

**To undo it:** clear the box and save.

### Answer an offer that waits for you

This is for an owner or an admin, when staff wanted to accept an offer below your limit.

**On the web**

1. Open **Chat**, then **Taskiem**. Find the card, such as "Sam would agree ₦50,000 with Rivers Foods Ltd".
2. Press **Agree ₦50,000** to accept it. **Later** puts the card away without an answer.
3. To decline it, or send another price, open the chat with that business and use **Decline** or **Counter** on the order's card.
4. To let the business keep buying at this price, use the order's card. Choose 7, 14 or 30 days under **Keep this price for them**, then press **Accept**.

**On the phone**

1. In your chat with Taskiem, find the card that says who would agree the price. Tap **Agree** and the amount to accept it.
2. To decline it or send another price, open the chat with that business and tap **Decline** or **Counter** on the order's card.
3. To keep the price for longer, use the order's card too. Tap **Keep this price for them**, choose 7, 14 or 30 days, then tap **Accept**.

**In chat**

Use the card. The steps are the same as on the web.

**What happens next:** the business is told your answer. If you do nothing, the offer ends 48 hours after it was made.

**To undo it:** you cannot take back an accepted price. You can cancel the order from its own page.

### Stop a list, or stop selling one product on it

**On the web**

1. To stop one product, press **Items** beside the list. On a wide screen, press the list's name, then **Change its items**. Take the tick off **Available** to show it as sold out, or take the tick off the product to remove it. Press **Save**.
2. To delete the whole list, press **Delete** beside it, or in the open list, and confirm.

**On the phone**

1. To stop one product, tap the list, then turn off **Available** or take the product off. Tap **Save**.
2. To delete the list, tap the three dots beside it, tap **Delete**, then **Delete list**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** businesses cannot order it from that list any more. You can also turn off **Show on your storefront** for the product: it then leaves your shop page and every price list together, and comes back with its prices when you turn it on. A product you remove for good leaves your price lists too. When you delete a list, the businesses see your shop page prices. Open orders keep their prices.

**To undo it:** turn **Available** on again. A deleted list cannot be brought back. Make it again.

## Every setting

### Price

- **What it does:** what a business with this list pays for one.
- **Choices:** any amount above ₦0.
- **Starts as:** the product's price on your shop page.
- **When you change it:** the businesses see it at once. Orders already sent keep their price.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, a list, **Items**. Also in the **Price lists** and **Products** tools.

### At least

- **What it does:** the fewest a business can order. For a product with sizes or colours, they are counted together.
- **Choices:** a whole number, 1 or more.
- **Starts as:** 1.
- **When you change it:** a smaller order is refused with "order at least 20 of Jollof rice".
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, a list, **Items**.

### Available

- **What it does:** says whether businesses can order the product now.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, it shows as **Sold out** and cannot be ordered. It also shows as **Sold out** by itself when your count is 0.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, a list, **Items**.

### Lower price for more

- **What it does:** a lower price for each one, from a number you choose.
- **Choices:** up to 5 steps for each product. Each step has a bigger number and a lower price than the one before.
- **Starts as:** none.
- **When you change it:** the businesses see the new steps at once.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, a list, **Items**.

### Shared with

- **What it does:** says which linked businesses see the list.
- **Choices:** any business you are linked with that buys from you.
- **Starts as:** no one.
- **When you change it:** a business you add sees this list in place of any other. One you take off sees your shop page prices.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, a list, **Share**. Also **Shared with** on the product, in the **Products** tool.

### Their prices

- **What it does:** gives one business its own price for a product.
- **Choices:** any amount above ₦0, or empty for the list's price.
- **Starts as:** empty.
- **When you change it:** only that business sees it. It stays when you share a different list with the business, for any product that is also on that list.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, **A business's own prices**, **Their prices**.

### Lowest price

- **What it does:** the least your staff may agree to for one of this product. For a product with sizes or colours, it is for each of them.
- **Choices:** any amount, or empty for none.
- **Starts as:** empty.
- **When you change it:** it applies to the next answer staff give. If it is higher than the trade price, every offer waits for you.
- **Who can change it:** an owner or an admin.
- **Where:** the **Products** tool, the product, **Lowest price**.

### Largest discount staff can agree (%)

- **What it does:** the most staff may take off a whole order, against your prices for that business.
- **Choices:** a whole number from 1 to 90, or empty for no limit.
- **Starts as:** no limit.
- **When you change it:** it applies to the next answer staff give.
- **Who can change it:** an owner or an admin.
- **Where:** Price lists, **Offers from buyers**.

### Keep this price for them

- **What it does:** after you accept an offer, gives that business the same price on its next orders.
- **Choices:** **This order only**, **7 days**, **14 days** or **30 days**.
- **Starts as:** **This order only**.
- **When you change it:** the price shows on the list the business sees, then ends by itself.
- **Who can change it:** an owner or an admin.
- **Where:** the order's card in the chat with the business, before you press **Accept**.

## Messages it sends

- When staff accept an offer below your limit, owners and admins are told: "Sam would agree ₦50,000 with Rivers Foods Ltd". It also says which limit was passed.
- The business that made the offer is told when you accept it, decline it or send another price.
- Nothing is sent when you make, change, share or delete a list, or change one business's price.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "there is a price list called Trade prices already" | Choose another name. |
| "Rice, 25kg bag is not sold: only products go on a price list" | You ticked something you only use. Take that tick off and save. |
| "Jollof rice needs a price and a whole number for “At least”." | Fill in both boxes. Save stays off until you do. |
| "Each price is lower than the one before it." or "Each quantity is more than the one before it." | Correct the steps under that product. The first step must also be below the main price. |
| "Bayo Rice Mills does not buy from you on Taskiem" | You are linked with them only as your supplier. Take the tick off to save the others. |
| "Not offered: it does not show on your storefront." | The product is hidden, so businesses do not see it on this list. Turn on **Show on your storefront** for it. |
| "No linked businesses yet. Link with them on the Chat page." | Link with a business first, then share. |
| "Keep your stock on Taskiem first: its items are what a price list sells." | Start keeping stock, then add your products. |
| "A whole number from 1 to 90." | The discount limit has another number or a sign in it. Type only the number, or leave it empty. |
| "Under your lowest price: P-7QX4KD waits for the owner's OK" | You are staff and the offer is too low. The owners and admins have been told. Wait, or send back a higher price. |
| "₦51,000 is more than 5% off ₦60,000; the owner can go lower" | You are staff and your price is too low. Send a higher one, or ask an owner or an admin. |

**A business says it does not see my new price.** Check that the list is shared with it, and that it does not have its own price for that product under **Their prices**.

## What it does not do

- It does not change your shop page prices, or what walk-in customers pay.
- You cannot rename a list. Make a new one, add the products, share it, and delete the old one.
- It cannot give prices to a business you are not linked with. That business sees your shop page prices.
- A list cannot have a start or end date.
- It has no discount code or percentage off a list. You type each price.
- It cannot be read in from a file.
- A list holds up to 500 products. Its name is up to 80 letters.

## Questions people ask

**Can a business see the prices I give to others?** No. It sees only the list you share with it, with its own prices.

**Do customers on my shop page see a price list?** No. They see your shop page prices.

**Can one business have two lists?** No. The last one you share is the one it sees.

**I changed the price on my shop page. Must I change the list too?** Yes, if you want it changed there. They are separate.

**I hid a product. Can a business still order it?** No. Hiding it takes it off your price lists too. A product with no shop page price, sold only from a price list, stays on the list: turn off **Available** there.

**Can my cashier see the lowest price?** Not on any page. If they send back a price that is too low, the answer tells them the limit.

**What if I set no limits?** Staff who can handle orders can accept any offer.

## Related

- Items you count (`stock/items`): add the products that go on a list.
- Sizes and colours (`stock/sizes-and-colours`): sell one product in many sizes or colours.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): what the business that buys from you sees and does.
- Linking with a business (`linked/linking-with-a-business`): become linked first.
- Agreeing a price (`linked/agreeing-a-price`): offers and counters, from both sides.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): accept, prepare and deliver what they order.
- Products (`shop/products`): the prices on your shop page.

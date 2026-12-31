---
id: shop/more-pages
title: More pages
area: shop
also_called: [fronts, front, other pages, menu page, second page, snacks page, food menu, landing page, ask us page, add a page, another shop page, page for one product]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontFronts.tsx, web/src/pages/FrontItems.tsx, web/src/pages/FoodHours.tsx, web/src/pages/OneProductFront.tsx, web/src/pages/PhotoStrip.tsx, web/src/lib/fronts.ts, mobile/lib/chat/front_items_page.dart, mobile/lib/chat/products_page.dart, api/storefront_fronts.go, api/storefront_front_items.go, api/storefront_oneproduct.go, api/chat_fronts.go, api/chat_oneproduct.go, engine/storefront/fronts.go, engine/storefront/oneproduct.go, engine/storefront/store.go, engine/storefront/kinds/shop.json, engine/storefront/kinds/one-product.json, engine/storefront/kinds/food.json, engine/storefront/kinds/hire.json, engine/storefront/kinds/spaces.json, engine/storefront/kinds/tickets.json, engine/storefront/kinds/classes.json, engine/storefront/kinds/quotes.json, engine/storefront/kinds/questions.json, engine/storefront/kinds/callbacks.json, engine/storefront/kinds/custom.json, engine/publicweb/storefront.go, engine/publicweb/forms.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# More pages

## What it is

Beside your shop page, you can have more pages: a food menu, a page of things you hire out, tickets for an event, one product on its own, or a page where people ask questions. Each has its own name, its own link, and most have their own list of items and their own prices.

Taskiem calls each one a **front** on the web and in chat, and **Other pages** on the phone. Your main shop page is your **home page**.

## When to use it

- You sell two kinds of things, such as provisions and cooked food, and want them apart.
- You want one link that shows only your menu.
- You are running an advert for one product and want a page for it alone.
- You hire out chairs, sell tickets, run classes, or make things to order.
- You want a page where people ask you to call them.

## Words you will see

- **Front**: one page of your shop.
- **Home page**: your main shop page. It is always on.
- **What is it for?**: the kind of page. It decides what the page can do.
- **Items**: what is on the page's own list.
- **Forms**: what customers press on the page, such as **Order now** or **Request a quote**.
- **Turn on orders**: make the page's form work, so that customers can order from it.
- **Notes on items**: customers can write a short note on each item, such as "No pepper".
- **Off**: customers cannot see the page.

## Where to find it

- **Web:** in the menu, under **Selling**, choose **Storefront**, then the **Fronts** tab. Press a page's name to open it.
- **Phone:** open your chat with **Taskiem**, then **Tools**, **Ask Taskiem**, **Your page**, **Other pages**.
- **Chat:** type `fronts` to Taskiem.

## Who can use it

An owner and an admin, and anyone given a role of your own making that includes managing the shop. Everyone else is told in chat: "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

To make a page with a list, or to turn on orders, a role of your own making must also include changing tables and automations. An owner and an admin have both.

**Online shop** must be on, and your main shop page must be made first. Customers see your other pages only when your shop page is published. Shop pages open to the public may not be on yet for every business.

## How to

### Add a page

**On the web**

1. Choose **Storefront**, then **Fronts**.
2. Press **Add a front**.
3. Type a **Name**, as customers will see it, such as Snacks.
4. Under **What is it for?**, choose one. You cannot change this later.
5. For **One product**, choose **The product** and its **Packages**.
6. Press **Add the front**. The new page opens.

**On the phone**

There is no button for this. In your chat with Taskiem, type `add food front Snacks`, then choose **Yes**.

**In chat**

1. Type `add front Snacks` to Taskiem. It lists what a page can be for. Reply with the number.
2. Or say the kind too, such as `add food front Snacks`. Choose Food for anything you cook or make to order, and Shop for things you sell from a shelf.
3. Reply `yes`.

For a page that sells one product from your list, type `sell Ear cleaner on a page 1 for 25000, 2 for 45000`, then `yes`.

**What happens next:** the page is made, but it is off, so customers do not see it. A page with items starts with an empty list. Add items, turn on its form, then turn the page on. A page made in chat with `sell … on a page` is different: its order form is set up and it is turned on for you.

**To undo it:** on the web, open the page and press **Remove this front**.

### Add an item to a page

Your home page has no list here. Its items are your products.

**On the web**

1. Choose **Storefront**, **Fronts**, and open the page.
2. Under **Items**, press **Add an item**.
3. Type the **Name** and the **Price (₦)**. Add a **Description**, **Category**, **Choices** or **Photo** if you want.
4. Press **Add the item**.

**On the phone**

1. Open **Other pages** and tap the page.
2. Tap **+**.
3. Fill in the name and price, and what else you want.
4. Tap **Add this item**.

**In chat**

Type `add dish Jollof rice 2500 to Snacks`, or `add item Chin chin 500 to Snacks`, then reply `yes`.

**What happens next:** it shows on the page within about a minute, if the page is on. Its price here is its own. It does not change the price of the same thing on your home page.

**To undo it:** remove the item.

### Change, hide or remove an item

**On the web**

1. Open the page and find the item under **Items**.
2. Press **Change** to change its name, price, words or category, then **Save**.
3. Press **Hide** to hide it from customers, or **Show** to bring it back.
4. Press **Remove** to take it off for good. You are asked first.

**On the phone**

1. Open **Other pages** and tap the page.
2. Use the switch beside an item to hide or show it.
3. Tap the item to change it, then tap **Save**. **Remove this item** takes it off.

**In chat**

- `price Puff puff 600` changes a price.
- `sold out Puff puff` hides an item. `show Puff puff` brings it back.

Reply `yes` each time. You cannot change the other details or remove an item in chat.

**What happens next:** customers see it within about a minute. Orders you already have are not changed.

**To undo it:** show the item again, or change it back. An item you removed must be added again.

### Add photos to an item

**On the web**

1. Open the page and find the item.
2. Press **Add photo** and choose a picture. **Add another photo** adds more, up to 5.
3. Use the small pictures to choose the main photo or to remove one.

**On the phone**

1. Open the item.
2. Tap **Camera**, **Gallery** or **Link**.

**In chat**

Send the photo to Taskiem with the words as its caption, such as `add dish Jollof rice 2500 to Snacks`. This adds a new item with the photo. You cannot change a photo in chat.

**What happens next:** the main photo shows in the list, and all of them on the item's own page.

**To undo it:** remove the photo.

### Let customers order from a page

**On the web**

1. Open the page.
2. If you see "Customers cannot order from this front yet", press **Turn on orders**.
3. For other kinds, find the form under **Forms** and press **Set up**, then turn it on.

**On the phone**

There is no button for this. In your chat with Taskiem, type `turn on orders for Snacks`, then choose **Yes**.

**In chat**

Type `turn on orders for Snacks`, then reply `yes`. Instead of orders you can say `hire`, `bookings`, `tickets`, `enrolment`, `quotes`, `questions`, `call-backs` or `deliveries`.

**What happens next:** you see "Customers can order now." If your shop page is not published, it says "Customers can order once you publish your page." Orders come to you with your other orders. A customer can put things from your home page, a **Shop** page and a **Food** page in one bag and send one order.

**To undo it:** open the page on the web and turn the form off, under **Forms**.

### Turn a page on or off

**On the web**

1. Choose **Storefront**, then **Fronts**.
2. Press **Turn on** or **Turn off** beside the page.

**On the phone**

There is no button for this. In your chat with Taskiem, type `front Snacks on` or `front Snacks off`, then choose **Yes**.

**In chat**

Type `front Snacks on` or `front Snacks off`, then reply `yes`.

**What happens next:** when it is on, your home page links to it under "More from" your business's name. When it is off, its link says "Page not found". Its items and orders are kept. If your shop page is live and you had saved changes to it without publishing, those changes go live too.

**To undo it:** turn it back.

### Change a page's name, line or link

**On the web**

1. Open the page. Find **About this front**.
2. Change the **Name**, the **Line under the name** or the **Address**.
3. Press **Save**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** customers see it within about a minute. If you change the address, the old link stops working.

**To undo it:** change it back and save.

### Give a food page its own hours

**On the web**

1. Open the page and find **Opening hours**.
2. Tick **Its own hours, not the business's**.
3. Tick each day and set the times.
4. Press **Save the hours**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. `hours` changes your business's hours, not the page's.

**What happens next:** the page shows its own hours. Customers can still order when it is closed. They are told "We are closed now. Orders sent now are made when we open", with the time.

**To undo it:** take the tick away and press **Save the hours**.

### Remove a page

**On the web**

1. Open the page and press **Remove this front** at the bottom.
2. Confirm.

**On the phone**

You cannot do this on the phone. Use the web, or type `front Snacks off` to hide it.

**In chat**

You cannot do this by typing. Type `front Snacks off` to hide it.

**What happens next:** the page is gone and its link stops working. A page that had orders, or whose form was ever set up, cannot be removed: "this front has orders or a workflow: turn it off instead".

**To undo it:** you cannot get a removed page back. Add a new one.

## Every setting

### What is it for?

- **What it does:** decides what the page shows and what customers can press.
- **Choices:**
  - **Shop**: products to order. It can also take questions.
  - **One product**: one product from your list, with packages, delivered and paid for at the door.
  - **Food**: a menu, with choices and its own hours.
  - **Hire**: things hired out by the day, with a deposit, and returned.
  - **Spaces**: halls and rooms, booked by the day or the hour.
  - **Tickets**: events, with one code for each seat.
  - **Classes**: courses and lessons, paid in full or in parts.
  - **Quotes**: things made to order. Customers ask, and you send a price.
  - **Questions**: customers ask you about anything.
  - **Call-backs**: customers ask you to call them.
  - **Custom**: nothing to start with. You add forms yourself.
- **Starts as:** **Shop**.
- **When you change it:** you cannot change it after the page is made. Make a new page instead.
- **Who can change it:** an owner and an admin.
- **Where:** web, in **Add a front**. In chat, in the words you type.

### On or off

- **What it does:** shows the page to customers, or hides it.
- **Choices:** on or off. The home page is always on.
- **Starts as:** off.
- **When you change it:** customers see the change within about a minute. Orders already made are kept.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Fronts**. In chat, with `front Snacks on`.

### Name

- **What it does:** the page's name, as customers see it.
- **Choices:** 1 to 80 characters, with no links.
- **Starts as:** what you typed when you added it.
- **When you change it:** the link does not change with it.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **About this front**.

### Line under the name

- **What it does:** says what customers find on the page.
- **Choices:** up to 120 characters, with no links.
- **Starts as:** empty.
- **When you change it:** customers see it within about a minute.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **About this front**.

### Address

- **What it does:** the last part of the page's link, such as `/snacks`.
- **Choices:** up to 40 lower-case letters and digits, with hyphens between words. Two pages cannot have the same one.
- **Starts as:** made from the name.
- **When you change it:** the old link stops working.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **About this front**. The home page has none.

### Opening hours

- **What it does:** gives a **Food** page hours of its own.
- **Choices:** your business's hours, or its own, with up to 3 openings a day.
- **Starts as:** your business's hours.
- **When you change it:** outside the hours, orders still come, to be made when the page opens.
- **Who can change it:** an owner and an admin.
- **Where:** web, on a **Food** page.

### Notes on items

- **What it does:** lets customers write a short note on each item, such as "No pepper" or "Write Happy birthday Tolu".
- **Choices:** on or off.
- **Starts as:** on for a **Food** page. Off for your home page and a **Shop** page. Other kinds do not have it.
- **When you change it:** new orders have the notes. Old orders keep theirs.
- **Who can change it:** an owner and an admin.
- **Where:** web, on the page. On the phone, in **Other pages**: on the page itself, or under **Your shop's own page** for the home page.

### An item's details

- **What it does:** says what one item is.
- **Choices:** a **Name** of up to 120 characters; a **Price** from ₦0 to ₦100,000,000, or none; a **Description** of up to 1,000; a **Category** of up to 60, which groups items together; up to 5 photos.
- **Starts as:** empty, and shown to customers.
- **When you change it:** the page shows it within about a minute.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Items**. Phone, by tapping the item.

## Messages it sends

Making, changing or turning a page on or off sends no message to customers. When an order or a question comes from the page, you are told in the same way as for your other orders.

## If something goes wrong

### Customers can't see my page

- The page is off. Turn it on.
- Your shop page is not published, or Taskiem is still checking it.
- Wait a minute, then open the link again.

### Customers see the items but cannot order

The page's form is off. Open the page and press **Turn on orders**, or type `turn on orders for Snacks`.

### "The form's workflow waits for a second person to publish it"

Your business asks for a second person before an automation goes live. Ask somebody who may approve to open **Approvals**. Then come back and turn it on.

### It was refused

| What it says | What to do |
| --- | --- |
| "Set up your page first, under Page." or "make your page first" | Make your shop page first. |
| "Give the front a name." | Type a name. |
| "You have a front called" the name "already." or "you have a page called" the name "already" | Choose another name. |
| "a front's name is 1 to 80 characters, with no links" or "a front's line is up to 120 characters, with no links" | Make it shorter, or take the link out. |
| "a front's address is lower-case letters and digits, with hyphens between words, up to 40" | Take out spaces, capitals and other signs. |
| An address "is an address the page uses itself: choose another" | Choose another one. |
| "another front has the address" and the address | Choose another one. |
| "this front has orders or a workflow: turn it off instead" | Turn it off. It cannot be removed. |
| "give at least one day its opening hours, or use the business's hours" | Tick a day, or take the tick away from **Its own hours**. |
| "Type the price in naira, such as 1,500 or 1500.50." | Type only the number. |
| "a price is 0 to 100,000,000 naira" | Type a smaller price. |
| "add your products first: a One product page sells one of them" | Add a product with a price to your products. |
| "Say which front it is for" (in chat) | Add the page's name: `add item Chin chin 500 to Snacks`. |
| "No front is called" the name | Type `fronts` to see the names. |

### I have two pages with the same name

New pages cannot have a name you use already. If you made two before, chat cannot tell them apart: open one on the web and change its name.

## What it does not do

- On the phone there are no buttons to add, remove, rename or turn a page on or off, or to give it hours. Type to Taskiem, or use the web.
- Items on these pages do not keep stock. Only your home page's products do. A **One product** page uses a product from your home page, so its stock counts.
- You cannot copy a page, or move an item from one page to another.
- A page cannot have its own theme or colour.
- It does not make the pages your staff use inside Taskiem. Those are under **Build**, in **Pages**.

## Questions people ask

**What is a front?** One page of your shop. The phone calls them **Other pages**.

**How many can I have?** Taskiem does not set a number of pages.

**Can each page have its own link?** Yes. It is your shop's link with the page's name after it, such as `/snacks`. To copy it on the web, press **Open** beside the page on **Fronts**, and copy the address at the top of your browser.

**Can a customer order from two pages at once?** Yes, from your home page and your **Shop** and **Food** pages. They share one bag. The other kinds each have their own form.

**If I turn off my snacks page, do I lose the items?** No. They are kept.

**Can I turn off the home page?** No. Close your shop instead.

**Does the same product on two pages share its price?** No. Each page's list is its own, apart from a **One product** page, which sells a product from your home page.

## Related

- Set up your shop page (`shop/set-up-your-shop`): the home page, which you make first.
- Products (`shop/products`): what is on the home page.
- Choices and extras (`shop/choices-and-extras`): sizes and extras on an item.
- Selling in packages (`shop/selling-in-packages`): a **One product** page's packages, promise and chips.
- Order forms (`shop/order-forms`): what customers press, and each form's settings.
- Events, classes, hire and spaces (`shop/events-classes-hire-and-spaces`): those four kinds of page.
- Quotes and questions (`orders/quotes-and-questions`): answering what comes in.
- Make a page (`building/make-a-page`): pages for your staff, not for customers.

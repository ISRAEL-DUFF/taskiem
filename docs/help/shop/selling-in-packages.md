---
id: shop/selling-in-packages
title: Selling in packages
area: shop
also_called: [bundles, combo, bundle price, buy 2, buy more pay less, one product page, landing page, sales page, funnel, pay on delivery page, promo price, 1 for this 2 for that]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, chat]
sources: [web/src/pages/SellForm.tsx, web/src/pages/OneProductFront.tsx, web/src/pages/StorefrontFronts.tsx, web/src/pages/StorefrontForms.tsx, web/src/lib/sell.ts, api/chat_oneproduct.go, api/storefront_oneproduct.go, engine/storefront/packages.go, engine/storefront/oneproduct.go, engine/publicweb/oneproduct.go, engine/publicweb/templates/shared/oneproduct.html, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Selling in packages

## What it is

You sell one product at a price for each quantity: 1 for ₦25,000, 2 for ₦45,000, 3 for ₦60,000. The customer picks a package, fills in where it goes, and sends the order.

There are two ways to do it:

- **A page for one product.** It has the product's photos, your promise, short lines about it, the packages and the order form, all on one page with its own address. It suits a link you share in an advert.
- **An order form for one product.** It is one more button on a page you already have, such as your shop's home page.

## When to use it

- You advertise one product and want people to order straight from the link.
- You want customers to buy two or three by paying less for each.
- You sell with payment on delivery.

## Words you will see

- **Front**: a page of your shop. Your home page is one. You can have more beside it.
- **One product**: the kind of page that sells a single product.
- **Package**: how many items, and the price for all of them together.
- **Promise line**: the words in your colour at the top of a one product page.
- **Feature chips**: short lines, each with a small picture, such as "Delivered to your door".
- **Line above the button**: a last word to customers before they send the order.

## Where to find it

- **Web:** open **Storefront** in the menu, then the **Fronts** tab. Use **Add a front** for a new page. Open a page and use **Add an order form** for a form on it.
- **Phone:** there is no screen for it. Open your chat with Taskiem in the app and type the words below.
- **Chat:** type `sell`, the product and `on a page`, such as `sell Ear cleaner on a page 1 for 25000, 2 for 45000`.

## Who can use it

An owner or an admin. Anyone else who types it reads "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

The **Online shop** and **Orders** parts must be on. The product must be on your list of products, with a price. A shop page open to the public, WhatsApp, Telegram, and text messages may not be on yet for every business.

## How to

### Make a page for one product

**On the web**

1. Open **Storefront**, then **Fronts**, and press **Add a front**.
2. Type a **Name**, such as `Ear cleaner`. Customers see it as the headline.
3. Under **What is it for?**, choose **One product**.
4. Choose **The product**.
5. Check the **Packages**. Taskiem fills in three for you. Type your own numbers and prices, or press **Remove** on the ones you do not want.
6. Press **Add the front**. The page is made, and it is off.
7. On the page that opens, press **Turn on orders**, then **Turn on** if the page is still off.

**On the phone**

There is no screen for it. Open your chat with Taskiem in the app and type it, as under In chat.

**In chat**

When you reply `yes`, customers can see the page at once. Other changes you saved to your shop page and had not published go live too.

1. Type `sell Ear cleaner on a page 1 for 25000, 2 for 45000`. Without packages, it sells one at the usual price.
2. Taskiem asks "Make a page for Ear cleaner?" and shows the packages and the address. Reply `yes`.

**What happens next:** the page has its own address, such as your shop's address with `/ear-cleaner` at the end. In chat you get the link. Customers get the product delivered and pay at the door. Delivery uses the areas and fees of your main order form. If your shop page is not live yet, the new page waits until it is.

**To undo it:** turn the page off. A page with orders set up cannot be removed.

### Add an order form for one product to a page

Use this to put one more button on your home page or another page.

**On the web**

1. Open **Storefront**, then **Fronts**, and press the page.
2. Under **Forms**, press **Add an order form**.
3. Choose **The product**.
4. Fill in the **Packages**: how many items, the price for all of them and, if you like, your own words, such as `2 bottles + free delivery`.
5. If the product comes in sizes, choose how customers pick under **Sizes and colours**.
6. Type what the **Button** says, and a **Line above the button** if you want one.
7. Press **Add the order form**. You read "Added, off: set it up below, then show it on your page."
8. On the new form, press **Set up**.
9. Check the payment and delivery, tick **Show this form on your page**, and press **Save**.

**On the phone**

This is not on the phone. Do it on the web.

**In chat**

You cannot add a form to a page by typing. You can type `sell Ear cleaner on a page` to make a whole page for the product.

**What happens next:** within about a minute, the button is on that page. Customers press it, choose a package and order.

**To undo it:** untick **Show this form on your page** and press **Save**. The form cannot be removed.

### Change the packages or their prices

You cannot change the packages after you make them. Add a new form and turn the old one off.

**On the web**

1. Open **Storefront**, then **Fronts**, and press the page.
2. Press **Add an order form**. Choose the same product and type the new packages.
3. Press **Add the order form**, then **Set up** on the new form.
4. Tick **Show this form on your page** on the new form, and press **Save**.
5. On the old form, untick **Show this form on your page**, and press **Save**.

**On the phone**

This is not on the phone. Do it on the web.

**In chat**

You cannot do this by typing. Do it on the web.

**What happens next:** the page shows the new packages. Its address stays the same. Orders you already have keep their price.

**To undo it:** show the old form again, and take the new one off.

### Change the promise and the short lines on a one product page

**On the web**

1. Open **Storefront**, then **Fronts**, and press the page.
2. Under **The page**, change the **Promise line**.
3. To show how many remain, tick **Say how many are left**.
4. Under **Feature chips**, choose a picture and type the words. Press **Add a chip** for another.
5. Press **Save the page**.

**On the phone**

This is not on the phone. Do it on the web.

**In chat**

You cannot do this by typing. Do it on the web.

**What happens next:** the page changes within about a minute. The photos and the usual price come from the product, so change those on the product.

**To undo it:** change the words back and save.

### Turn the page off

**On the web**

1. Open **Storefront**, then **Fronts**, and press the page.
2. Press **Turn off**.

**On the phone**

Open your chat with Taskiem in the app and type `front Ear cleaner off`.

**In chat**

1. Type `front Ear cleaner off`, with the page's own name.
2. Taskiem asks "Turn off Ear cleaner? Customers will no longer see it. Its items and orders are kept." Reply `yes`.

**What happens next:** people who open the link read "Page not found". If an advert still points to it, change the advert.

**To undo it:** press **Turn on**, or type `front Ear cleaner on`.

### Order a package (for customers)

You do not need a Taskiem account.

**On the web**

1. Open the link and choose a package.
2. If it asks, choose a size or colour. Some shops ask for each item.
3. Fill in your name and phone number, and where to deliver if it is delivered.
4. Read the line above the button, check the total, and press the button to send your order.

**On the phone**

Open the link in your phone's browser and do the same.

**In chat**

If you see **Order in a chat**, press it to order by message.

**What happens next:** you read "We have your order" with its reference. The shop accepts it or declines it. If you type your phone number and leave, the shop may send you one message with a link to finish.

**To undo it:** you cannot cancel it yourself. Write to the shop and give your reference.

## Every setting

### Packages

- **What it does:** how many items, the price for all of them, and your own words.
- **Choices:** up to 6 packages. Each is 1 to 20 items, from ₦1 to ₦100,000,000, with words up to 60 letters. Two packages cannot have the same number of items. On a new page for one product there is no box for words.
- **Starts as:** 1 at the usual price, 2 at about a tenth off, 3 at about 15 in 100 off, rounded to ₦500, or to less for a cheap product. A package never starts dearer than its items one by one.
- **When you change it:** you cannot, after the form is made. Add a new form.
- **Who can change it:** owner, admin.
- **Where:** web, when you add the page or the form. In chat, when you type the page.

### Sizes and colours

- **What it does:** says how customers choose sizes when a package holds more than one item.
- **Choices:** **One choice for the whole package**, or **A choice for each item in it**.
- **Starts as:** **One choice for the whole package**.
- **When you change it:** it is set when you add an order form to a page, not when you add a whole page. A whole page starts with one choice for the package. You see it only if the product has sizes or colours.
- **Who can change it:** owner, admin.
- **Where:** web, in **Add an order form**.

### Button

- **What it does:** the words on the order button.
- **Choices:** up to 40 letters.
- **Starts as:** Order now.
- **When you change it:** the page shows the new words. On the form it is called **Button label**.
- **Who can change it:** owner, admin.
- **Where:** web, in **Add an order form**, and later on the form.

### Line above the button

- **What it does:** tells customers something to read before they order.
- **Choices:** up to 160 letters. On the form, type - to show nothing.
- **Starts as:** "Please order only when you are ready to receive it." On a page made for one product it is "Do not order if you are not ready to receive it in 2 to 4 days."
- **When you change it:** the page shows the new line.
- **Who can change it:** owner, admin.
- **Where:** web, in **Add an order form**, and later on the form.

### Promise line

- **What it does:** shows your promise at the top of a one product page.
- **Choices:** up to 80 letters, with no links. You may leave it empty.
- **Starts as:** "Pay on delivery". Say where you deliver if you like, such as "Pay on delivery in Lagos".
- **When you change it:** the page shows the new words.
- **Who can change it:** owner, admin.
- **Where:** web, on the page, under **The page**.

### Say how many are left

- **What it does:** shows customers a line such as "Only 14 left", taken from your stock.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** the line shows or goes.
- **Who can change it:** owner, admin.
- **Where:** web, on the page, under **The page**.

### Feature chips

- **What it does:** shows short lines, each with a small picture.
- **Choices:** up to 6, each up to 40 letters with no links. Pictures: Delivery, Money, Guarantee, Star, Time, Tick, Gift, Natural, Phone, Sparkle, Heart, Returns.
- **Starts as:** "Pay when it arrives" and "Delivered to your door".
- **When you change it:** the page shows the new lines.
- **Who can change it:** owner, admin.
- **Where:** web, on the page, under **The page**.

## Messages it sends

Making a page or a form sends customers nothing. Each order comes to you like any other order from your shop, and the customer gets the usual messages about it.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Write it like sell Ear cleaner on a page, with packages if you like" | You left out the product or `on a page`. | Type it again in that shape. |
| "No product called Ear cleaner on your list." | The product is not there, or its name is different. | Add it, or type its name as on your list. |
| "Ear cleaner has no price on your list." | A page needs a price. | Type `price Ear cleaner 25000`, then try again. |
| "More than one product has that name" | Two products look alike. | Type the full name. |
| "Ear cleaner has its own page already" | A product has one page made this way. | Open the link you are given. Change that page on the web. |
| "I did not understand" and some words | The packages are not in the right shape. | Write them as `1 for 25000, 2 for 45000`. |
| "Those packages cannot be used" | A package is not 1 to 20 items, or a number is used twice. | Correct it and send again. |
| "A page that sells takes orders: turn on Orders in Settings first, then try again." | The **Orders** part is off. | An owner turns it on in **Settings**, **What your business uses**. |
| "Made the page for Ear cleaner. It stays off until its orders are set up" | Something must be approved first. | Do what the message says, then turn the page on. |
| "Customers cannot order from this front yet" | The page's form is not set up. | Press **Turn on orders**. |
| "Add a product with a price to your list first: the form sells one of them." | You have no product with a price. | Add one. |
| "Give the package of 2 a price, from ₦1." or "There are two packages of 2: each number of items once." | A price is missing, or a number is used twice. | Correct that package. |
| "The 2-item package costs ₦750 an item, more than Suya stick's own ₦700." | It is dearer than buying one by one. | Lower it, unless it carries something extra. You can still save. |
| A package shows "Not enough in stock" to customers | Your count is less than the package. | Record the stock you have, if there is more. |
| "this front has orders or a workflow: turn it off instead" | You pressed **Remove this front**. | Press **Turn off**. |

## What it does not do

- It cannot change the packages of a form you have made. Add a new form.
- It cannot remove a page or a form once its orders are set up. Turn it off.
- It sells one product. For customers who pick many things, use your shop page.
- It cannot be built on the phone's screens. Type it in chat, or use the web.
- It does not place adverts for you.

## Questions people ask

**Do customers have to pay on delivery?** On a page made for one product, yes, to start with. The form on that page has its own payment and delivery settings, and you can change them on the web.

**Can I write my own headline?** Yes. The headline is the page's name, and the reason to buy is the line under the name. Change both on the page, under **About this front**.

**Where do the photos come from?** From the product.

**Does a package take the right number from my stock?** Yes. A package of 3 counts as 3 items.

**Can I put the form on my own website?** Yes, if you prove the website is yours first. The form has **Code for your website**.

## Related

- More pages (`shop/more-pages`): every kind of page beside your home page.
- Order forms (`shop/order-forms`): payment, delivery areas and paying at the door.
- Products (`shop/products`): the product's photos, words and price.
- Sizes and colours (`stock/sizes-and-colours`): give a product sizes.
- People who left without ordering (`shop/left-without-ordering`): follow them up.
- Your page on your website (`shop/your-page-on-your-website`): prove a website and add the form.

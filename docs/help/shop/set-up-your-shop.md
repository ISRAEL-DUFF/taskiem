---
id: shop/set-up-your-shop
title: Set up your shop page
area: shop
also_called: [storefront, make my page, online shop, shop link, my page, website for my business, opening hours, close my shop, publish my shop, take my page down, shop QR code, page address]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/Storefront.tsx, web/src/pages/StorefrontPreview.tsx, web/src/pages/Areas.tsx, web/src/lib/storefront.ts, web/src/lib/trust.ts, api/storefront.go, api/areas.go, api/moderation.go, api/trust.go, api/whatsapp_storefront.go, api/chat_actions.go, engine/storefront/model.go, engine/storefront/store.go, engine/storefront/words.go, engine/publicnames/publicnames.go, engine/areas/areas.go, engine/access/access.go, engine/publicweb/storefront.go, engine/publicweb/templates/clean/storefront.html, engine/publicweb/templates/clean/setup.html, engine/publicweb/templates/clean/notfound.html, engine/publicweb/templates/clean/embedsetup.html, engine/lang/messages/en.json]
verified: 983da2648
---

# Set up your shop page

## What it is

Your shop page is one web page about your business that anyone can open with a link. It shows your name, what you sell, your opening hours and how to reach you. Customers do not need Taskiem to open it.

You can make it in two ways: fill in a form on the web, or answer five short questions in your chat with Taskiem. Nobody sees it until you publish it. Taskiem calls it your **Storefront** on the web and "your page" in chat.

## When to use it

- You want one link to put on WhatsApp, Instagram or a flyer.
- You want customers to see your prices, your hours and where you are.
- Your hours, phone number or address changed.
- You are travelling, or closing for a holiday.
- You want a QR code for your counter.

## Words you will see

- **Storefront**: your shop page, and the place on the web where you change it.
- **Business card**: the top part of the page: your name, one line about you, your address and phone.
- **Tagline**: one line about what you sell.
- **Catalogue**: the products and services on the page.
- **Save draft**: keep your changes without showing them to customers.
- **Publish**: put the page, or your changes, on the web.
- **Draft**: "Not on the web yet."
- **With Taskiem for a check**: you published for the first time, and Taskiem is looking at the page before it goes live.
- **Live**: "Customers can see your page."
- **Closed for now**: "Your card shows, with your message instead of the catalogue."
- **Suspended**: "Your page is hidden from customers until Taskiem restores it."

## Where to find it

- **Web:** in the menu, under **Selling**, choose **Storefront**. You start on the **Page** tab.
- **Phone:** there is no screen for the page. Open your chat with **Taskiem** and type. Or open **Tools** there, then **Ask Taskiem**, then **Your page**.
- **Chat:** type `my page`. On the web, you can also open **Chat**, **Taskiem**, **Tools**, **What would you like to do?**, then **Your page**. It has **See your page**, **Opening hours**, **Close or open the shop** and **Other pages**.

Customers open the page's link in any browser.

## Who can use it

An owner and an admin. So can anyone given a role of your own making that includes managing the shop.

Everyone else does not see **Storefront** in the menu. In chat they are told: "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

The **Online shop** part must be on. Only an owner turns it on, on the web.

Shop pages open to the public may not be on yet for every business. The same is true of WhatsApp and Telegram.

## How to

### Turn the Online shop on or off

**On the web**

1. In the menu, choose **Settings**, then **What your business uses**.
2. Turn **Online shop** on or off. It needs **Orders**, so Orders must stay on with it.
3. If something of yours uses it, Taskiem names it and asks you to confirm.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing to Taskiem. Use the web.

**What happens next:** when it is on, **Storefront** shows in the menu. When you turn it off, a live page stays on the web but stops selling: it says "This shop is not taking orders at the moment." instead of your products. Nothing is deleted.

**To undo it:** turn it on again. The page opens by itself, unless you had closed it before.

### Make your page

**On the web**

1. In the menu, choose **Storefront**.
2. Type your **Business name**. Your **Page address** fills in from it. Change it if you want.
3. Fill in what you want under **Business card**: **Tagline**, **About**, **Area**, **Address**, **Phone** and **WhatsApp number**. **Preview** at the side shows roughly how it looks.
4. Under **Opening hours**, tick each day you open and set the times.
5. Press **Save draft**. It is above the preview, or at the top of the page on a smaller screen.
6. Under **Catalogue**, press **Make my catalogue** and add what you sell.

**On the phone**

1. Open your chat with **Taskiem** and type `make my page`.
2. Answer the five questions, one at a time: your business's name, one line about what you sell, your area or address, your opening hours, and a photo or logo.
3. Type `skip` to leave a question out. You cannot skip the name. Type `cancel` to stop.
4. Check what it shows you, then choose **Yes, publish**, or **Cancel** to keep it as a draft.

The photo you send is your logo at the top of the page. Change it on the web, on **Look**.

**In chat**

Do the same as on the phone: type `make my page` to Taskiem and answer the questions. If you type `my page` and have no page yet, the questions start too, so your next message is taken as the name.

**What happens next:** the page is saved as a draft. In chat, Taskiem picks a free address from your name, and makes an empty list for your products. No customer is told anything.

**To undo it:** you cannot delete the page. A draft is never seen by customers. You can change everything on it.

### Publish your page

You need a verified phone first. An owner or admin links WhatsApp or Telegram under **Account**, or a Taskiem field agent sets the page up with you.

**On the web**

1. Choose **Storefront**.
2. Press **Publish**. If you have changes that are not saved, the button says **Save and publish**.

**On the phone**

1. In your chat with **Taskiem**, type `publish`.
2. Check the question, such as "Publish Ada's Kitchen as it is now?", and choose **Yes**.

**In chat**

Type `publish` to Taskiem, then reply `yes`.

**What happens next:** if Taskiem has verified your business, the page goes live at once. If not, the first time you publish it goes for a check: "Sent to Taskiem for a quick check. Your page goes live once it is approved, usually within a working day." After that first time, your changes go live when you publish, within about a minute. In chat you also get the link, a QR code, and a line to paste in your status.

**To undo it:** you cannot unpublish. Close the page for now instead.

### Change what the page says

**On the web**

1. Choose **Storefront** and change what you want.
2. Press **Save and publish** to show it to customers now. Press **Save draft** to keep it for later.

If you press **Save draft**, customers keep seeing the old page until you press **Publish**. The status still says **Live**. Under it you read "You have saved changes that customers do not see yet." until you publish them. Turning one of your pages on or off, or changing your page in chat, shows them too, and chat tells you so.

**On the phone**

Only the opening hours can be changed, by typing in your chat with Taskiem. For the rest, use the web.

**In chat**

Only the opening hours can be changed by typing. For the rest, use the web.

**What happens next:** customers see the new page within about a minute. Nobody is sent a message.

**To undo it:** change it back and publish again.

### Set your opening hours

**On the web**

1. Choose **Storefront** and find **Opening hours**.
2. Tick each day you open, and set the two times. If you close after midnight, type the closing time as it is, such as 18:00 to 02:00. It is marked "next day".
3. If you close in the afternoon and open again, press **Opening** on that day to add another one.
4. Press **Same as Monday** on Tuesday to Friday to copy Monday's times.
5. Press **Save and publish**.

**On the phone**

1. In your chat with **Taskiem**, type `hours` and your times, such as `hours mon-sat 8-6`.
2. Check the days it shows, then choose **Yes**.

You can also write `hours daily 9am-9pm`, or `hours mon-fri 9-5, sat 10-2, closed sunday`.

**In chat**

Type the same to Taskiem, then reply `yes`.

**What happens next:** on the web it shows once you publish. In chat, a live page shows it at once, and any other changes you had saved go live with it: Taskiem says so before you answer. While your page waits for Taskiem's check, customers see it once the page is live. Days you leave out in chat become closed days. Your note on the hours stays.

**To undo it:** set the old hours again.

### Close your shop for now

**On the web**

1. Choose **Storefront**. Under **Status**, press **Close for now**.
2. Type a **Message for customers**, such as "Back on Monday. Call us for orders."
3. Press **Close for now**.

It stays closed until you press **Reopen**.

**On the phone**

1. In your chat with **Taskiem**, type one of these:
   - `close shop`: closed until you open it.
   - `close shop Back on Monday`: closed, with your own message.
   - `close shop today`: closed today. It opens by itself at 6 in the morning tomorrow.
   - `close shop till friday`: closed until 6 in the morning on Friday, then it opens by itself. You can say another day, a date such as `till 5 january`, or a time such as `till 4pm`.
2. Read the message customers will see, then choose **Yes**.

**In chat**

Type the same to Taskiem, then reply `yes`.

The shop closes at once when you say yes. You cannot set it to close by itself on a later day.

**What happens next:** your page still opens. Your name, hours and contact buttons show, with your message where the products were. Customers cannot order. Orders you already have are not changed, and no customer is sent a message. The page does not say **Open now**. Say in the message when you are back.

**To undo it:** open the shop again.

### Open your shop again

**On the web**

1. Choose **Storefront**. Under **Status**, press **Reopen**.

**On the phone**

1. In your chat with **Taskiem**, type `open shop`, then choose **Yes**.

**In chat**

Type `open shop` to Taskiem, then reply `yes`.

**What happens next:** the products come back and customers can order. You see "Your storefront is open again." on the web, or "Your shop is open again." in chat.

**To undo it:** close it for now.

### Share your page

**On the web**

1. Choose **Storefront** and find **Share**. It shows only when the page is live.
2. Press **Download PNG** for a picture of the QR code, or **Print card** for a card with your name and the code, to put on your counter.

Your link is under **Status**, beside **Address**.

**On the phone**

1. In your chat with **Taskiem**, type `my page` for the link.
2. Type `qr` for the QR code. Save the picture or send it on.

**In chat**

Type `my page` or `qr` to Taskiem.

**What happens next:** nothing is sent to customers. You paste the link or put up the code yourself.

**To undo it:** there is nothing to undo.

### If you are a customer: use a shop's page

**On the web**

1. Open the link, or scan the code with your phone's camera.
2. See what they sell, their hours and where they are.
3. Press **Order now** if it is there, or a button such as **Chat with us**, **WhatsApp**, **Call** or **Directions**.

**On the phone**

Do the same in your phone's browser. You do not need the Taskiem app or an account to look.

**In chat**

You cannot open the page inside a chat. Press the link the shop sent you.

**What happens next:** the page opens. If a message is in place of the products, the shop is closed for now: call or write to ask. "Coming soon" means the page is not ready yet: ask the shop. "Page not found" means the address is wrong, or the shop has not published it.

**To undo it:** there is nothing to undo. Looking does not order anything.

## Every setting

All of these are on the web, in **Storefront**. None is on the phone app. You can open the web version in your phone's browser, but a computer is easier. Those marked "Also in chat" are asked by `make my page`, the first time only.

### Page address

- **What it does:** the name of your page on the web, in its link.
- **Choices:** 3 to 30 lower-case letters, digits and hyphens, such as `mama-put-kitchen`. It may not start or end with a hyphen, or have two together. It must be free.
- **Starts as:** your business name, until you type your own.
- **When you change it:** the new link works after you publish. The old link stops working, and your old QR codes and flyers with it.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Address**.

### Business name

- **What it does:** the name at the top of your page.
- **Choices:** 1 to 80 characters. No web links and no email addresses. You cannot use the name of a bank or another big company.
- **Starts as:** empty.
- **When you change it:** the page shows it after you publish. The page address does not change once it is saved.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**. Also in chat.

### Tagline

- **What it does:** one line about what you sell, under your name.
- **Choices:** up to 120 characters. No links or email addresses.
- **Starts as:** empty. Nothing shows.
- **When you change it:** the page shows it after you publish.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**. Also in chat.

### About

- **What it does:** a longer piece about your business, lower on the page.
- **Choices:** up to 1,000 characters. No links or email addresses.
- **Starts as:** empty. Nothing shows.
- **When you change it:** the page shows it after you publish.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**.

### Area

- **What it does:** where you are, or where you deliver to.
- **Choices:** up to 80 characters, such as Yaba, Lagos.
- **Starts as:** empty.
- **When you change it:** the page shows it after you publish. An area alone does not give customers a **Directions** button.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**. Also in chat.

### Address

- **What it does:** your street address. It gives customers a **Directions** button that opens a map.
- **Choices:** up to 200 characters.
- **Starts as:** empty.
- **When you change it:** the page shows it after you publish. If you work from home and do not want visitors, leave it empty.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**. In chat, a long answer to the area question is put here.

### Map search

- **What it does:** the words the map looks for when a customer presses **Directions**.
- **Choices:** up to 200 characters, such as "Ada's Kitchen, Herbert Macaulay Way, Yaba".
- **Starts as:** empty. Then your name and address are used. With no address either, there is no **Directions** button.
- **When you change it:** the button uses the new words after you publish.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**.

### Phone

- **What it does:** the number the **Call** button calls.
- **Choices:** a Nigerian number, such as 0803 123 4567.
- **Starts as:** empty. There is no **Call** button.
- **When you change it:** the button uses it after you publish. Anyone who opens the page can see it.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**.

### WhatsApp number

- **What it does:** the number the **WhatsApp** button writes to.
- **Choices:** a Nigerian number.
- **Starts as:** empty. There is no **WhatsApp** button.
- **When you change it:** the button uses it after you publish. Which chat buttons show is chosen in Customer chats settings.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Business card**.

### Opening hours

- **What it does:** shows your days and times, and says **Open now** or **Closed now**.
- **Choices:** for each day, closed, or up to 3 openings. Times are Lagos time.
- **Starts as:** every day closed, which shows no hours at all. A day you tick starts as 09:00 to 17:00.
- **When you change it:** the page shows it after you publish. In chat, at once.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Opening hours**. Also in chat, at any time, with `hours`.

### Note on the hours

- **What it does:** a line under your hours, such as "Closed on public holidays."
- **Choices:** up to 120 characters.
- **Starts as:** empty.
- **When you change it:** the page shows it after you publish.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Opening hours**.

### Message for customers

- **What it does:** what a closed page says in place of your products.
- **Choices:** up to 200 characters, with no links.
- **Starts as:** empty. Then the page says "We are closed for now. Please check back soon."
- **When you change it:** it shows as soon as you close the shop. To change it while closed, reopen and close again.
- **Who can change it:** an owner and an admin.
- **Where:** web, in **Close for now**. Also in chat, after the words `close shop`.

### Online shop

- **What it does:** turns the whole shop part of Taskiem on or off: your page, its look, other pages, bookings, riders and deliveries.
- **Choices:** on or off.
- **Starts as:** on, if you said "I sell things" when your business joined Taskiem. Off for the other kinds.
- **When you change it:** off hides **Storefront** for everyone and stops the live page selling. Nothing is deleted.
- **Who can change it:** an owner only.
- **Where:** web only, in **Settings**, **What your business uses**.

## Messages it sends

- When Taskiem finishes the first check, owners and admins who linked WhatsApp or Telegram are told there. If nobody linked either, look at **Status** on the web, or type `my page`.
- If Taskiem hides or brings back the page, the same people are told the same way.
- Customers are never sent a message when you make, change, close or open the page.

You cannot turn these messages off.

## If something goes wrong

### I can't see Storefront

- You are not an owner or an admin. Ask one of them.
- The part is off. The page says "Online shop is not turned on for your business." An owner turns it on in **Settings**, **What your business uses**.
- You are on the phone. It is on the web only. On the phone, type `my page` in your chat with Taskiem.

### My changes are not on the page

- You pressed **Save draft** but not **Publish**.
- Wait a minute and open the page again.
- The status is **With Taskiem for a check**. It goes live when it is approved.

### It was refused

| What it says | What to do |
| --- | --- |
| "Publishing needs a verified phone: link your WhatsApp or Telegram (Account), or have a field agent set the page up" | An owner or admin links WhatsApp or Telegram under **Account**, then publishes again. |
| "The address is taken:" and the address | Choose another one, such as with your area added. |
| "Reserved name:" and a word | Taskiem keeps that word, such as "shop", for itself. Choose another. |
| "Protected name:" and a word | It is the name of a bank or a big company. Take it out. |
| "3 to 30 lower-case letters, digits and hyphens." | Take out spaces, capitals and other signs from the page address. |
| "The address may not start or end with a hyphen." or "The address may not have two hyphens together." | Fix the hyphens. |
| "the page has no business name: type one" | Type your business name. |
| "that name cannot be used: it has a link or email address in it" | Take the link out of the name. |
| "The about may not hold links or email addresses" | Take it out. The same is said of the other lines. |
| A line "is longer than" its limit | Make it shorter. |
| It "must be a Nigerian mobile number, such as 0803 123 4567" | Type the number again. Only a Nigerian one can be used. |
| "this cannot go on a public page:" and your words | Taskiem does not allow what it names. Take those words out. |
| "Give Monday's opening and closing times." | Fill in both times for that day. |
| "Monday opens and closes at the same time." | Change one of them. |
| "I could not read those hours" (in chat) | Write them like `hours mon-sat 8-6`. |
| "A closed message is up to 200 characters, with no links." | Make it shorter, or take the link out. |
| "your plan shows up to" a number "products and services" | Take some off your list, or change your plan. Hiding them is not enough. |
| "Your page is not published yet. Reply publish to put it online." | You cannot close or share a page that is not live. Publish it first. While Taskiem checks it, wait: it goes live when it is approved. |
| "Your shop is already open." | There is nothing to do. |
| "the page is suspended; reply to Taskiem's message to appeal" | In your chat with Taskiem, type `APPEAL` and your message. |

### Taskiem did not put my page live

Type `my page` to see the reason. Change what it names and publish again. If you think it is a mistake, type `APPEAL` and your message.

### Everybody still sees the shop as closed

If you closed it on the web, it does not open by itself. Press **Reopen**, or type `open shop`.

## What it does not do

- You cannot delete a page, or take it off the web completely. You can close it.
- You cannot change the words on the page on the phone, apart from the opening hours.
- You cannot plan an opening day on the web. In chat you can, with `close shop till friday`.
- It does not order for your customers, take money or show products by itself. Those are on their own pages.
- It does not tell your customers that you have a page. You share the link.
- It does not promise that people will find you on Google.

## Questions people ask

**Do I need a computer?** No. Type `make my page` in your chat with Taskiem on your phone. For the longer text, the map and the look, you need the web.

**How long is the check?** "Usually within a working day." You can keep changing the draft.

**Can I have two shop pages?** Yes. See More pages.

**Can I use my own address, such as adaskitchen.ng?** Yes. See Your own web address.

**If I change my page address, does the old link still work?** No. Print new QR codes and share the new link.

**Can my cashier close the shop?** No. Only an owner or an admin, or a role you made that includes managing the shop.

**Does closing the shop cancel orders?** No. You still answer the orders you have.

**Will the page close by itself at closing time?** No. It says **Closed now**, but customers can still order. To stop orders, type `close shop today`.

## Related

- The look of your shop (`shop/look`): colours, logo and cover photo.
- Products (`shop/products`): what you sell, with prices and photos.
- Order forms (`shop/order-forms`): letting customers order on the page.
- What customers see (`shop/what-customers-see`): the page from the customer's side.
- More pages (`shop/more-pages`): a menu, a snacks page, or a page for one product.
- Your own web address (`shop/your-own-web-address`): using a name you bought.
- Your page on your website (`shop/your-page-on-your-website`): showing it inside a website you have.
- Checks by Taskiem (`shop/checks-by-taskiem`): the first check, the verified badge and appeals.
- Customer chats settings (`orders/customer-chats`): the chat buttons on the page.

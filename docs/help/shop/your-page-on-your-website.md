---
id: shop/your-page-on-your-website
title: Your page on your website
area: shop
also_called: [embed, order form on my website, put my shop on my website, iframe, code for my website, wordpress, wix, web designer, prove my website is mine, booking form on my website]
for: [owner, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web]
sources: [web/src/pages/StorefrontEmbedSites.tsx, web/src/pages/StorefrontForms.tsx, web/src/pages/SellForm.tsx, web/src/pages/Storefront.tsx, web/src/lib/embedsites.ts, web/src/lib/registrars.ts, api/embedsites.go, api/storefront_quotes.go, api/web_designer.go, engine/embedsites/embedsites.go, engine/publicnames/publicnames.go, engine/runtime/limits.go, engine/alerts/owners.go, engine/publicweb/publicweb.go, engine/publicweb/embednotice.go, engine/publicweb/forms.go, engine/publicweb/templates/clean/embedsetup.html, engine/access/access.go]
verified: bdc756d52
---

# Your page on your website

## What it is

If you already have a website, you can show your whole Taskiem shop page inside it, or only one form, such as your order form or your booking form. Customers order without leaving your website, and the order comes to you in Taskiem as usual.

You do two things: prove that the website is yours, then put a small piece of code on it. If somebody else looks after your website, they can do both for you.

## When to use it

- You have a website and want people to order or book on it.
- Your web designer asks you for "the code".
- Your form stopped showing on your website.
- Your website says "This form can't show here yet".

## Words you will see

- **On your website**: the list of websites that may show your shop page and your forms.
- **Prove it is yours**: show Taskiem that the website belongs to you, with a record or a file.
- **TXT record**: a line you add where you bought your web address. Its name is `_taskiem-verify`.
- **The code**: a few lines you paste into your website where the shop page or the form should show.
- **Plain frame**: a simpler code, for website builders that do not take scripts.
- **Pending**: the proof is not found yet.
- **Live**: the website may show your shop page and your forms.
- **Unverified**: it was live, but the proof was missing for over a day.

## Where to find it

- **Web:** in the menu, under **Selling**, choose **Storefront**. On the **Page** tab, go down to **On your website**. It shows only when your shop page is live.
- **The code for your whole shop page:** in **On your website**, in the box of your website, under **The code for your website**.
- **The code for a form:** in **On your website**, under **One order form**. Or on any form, under **Forms**, press **Code for your website**.
- **Phone:** it is not on the phone. Use the web.
- **Chat:** you cannot do this by typing.

Your website's visitors just open your website.

## Who can use it

An owner and an admin, and anyone given a role of your own making that includes managing the shop. Others do not see **Storefront** in the menu.

You also need somebody who can change your website, and who can add a record to its web address or upload a file to it.

Shop pages open to the public, and email from Taskiem, may not be on yet for every business.

## How to

### Prove a website is yours

**On the web**

1. Choose **Storefront** and find **On your website**.
2. Type **Your website**, such as `adakitchen.ng`. Its address must start with https.
3. Under **How to prove it is yours**, choose one:
   - **I can add a record where I bought the domain**
   - **Whoever built the website can upload a file to it**
4. Press **Add website**.
5. For a record, choose the company under **Where did you buy the domain?** and follow the steps. For a file, give the person who looks after the website the file's address and the line to put in it, as shown.
6. When it is done, press **Check now**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** the website changes from **Pending** to **Live**. A record can take from a few minutes to a few hours to show, so check again later if it is not found. Keep the record or file there. Taskiem looks for it every few hours.

**To undo it:** press **Remove** beside the website.

### Put your whole shop page on your website

Prove the website is yours first. Until then visitors see "This form can't show here yet".

**On the web**

1. Choose **Storefront** and find **On your website**.
2. In the box of your website, copy everything under **The code for your website**.
3. Paste it into your website where your shop should show.
4. Open your website, put something in the bag and send yourself a test order.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** visitors see your products, your other pages and your forms, and order without leaving your website. The bag, the order form and the order's page all show in the same place. WhatsApp, the map and paying online open in a new tab. When you change your shop in Taskiem and publish it, your website changes too. You do not paste the code again.

**To undo it:** take the code out of your website. To stop it at once, remove the website in Taskiem.

### Put an order form on your website

This shows one form alone, not your shop page.

Prove the website is yours first. Until then the code does not show.

**On the web**

1. Choose **Storefront** and find **On your website**.
2. Under **One order form**, choose one in **Which order form**.
3. Press **Code for your website**, then **Copy**.
4. Paste it into your website where the form should show. If your website builder does not take scripts, copy the plain frame below it instead.
5. Open your website and send yourself a test order.

Two things here have almost the same name. The button **Code for your website**, under **One order form**, is for the form alone. The box **The code for your website**, higher up, is for your whole shop page.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** visitors see the form and can send it. The order comes to you with your other orders, and its page shows in the same place on your website. If you change the form or your prices in Taskiem, the website changes too. You do not paste the code again.

**To undo it:** take the code out of your website. To stop it at once, remove the website in Taskiem.

### Put a booking form or another form on your website

**On the web**

1. Prove the website is yours.
2. Choose **Storefront** and find the form under **Forms**. For a form on another of your pages, choose **Fronts**, then the page, then **Forms**.
3. Press **Code for your website** on the form, then **Copy**.
4. Paste it into your website.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** the form shows on your website. It must be turned on, or visitors cannot use it.

**To undo it:** take the code out of your website.

### Send it to your web designer

This sends an email to them. You cannot call it back.

The email has the proof, and the code for your whole shop page. If you want only a form to show, copy the code for the form and send it to them yourself, for example on WhatsApp.

**On the web**

1. Choose **Storefront** and find **On your website**.
2. In the website's box, type their email under **Send to my web designer**.
3. Press **Send**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** they get an email with the subject "Ada's Kitchen: please add our Taskiem page to adakitchen.ng", with your own names. It tells them to reply to your email address with questions. When they finish, press **Check now**.

**To undo it:** you cannot take the email back. Write to them.

### Stop showing your forms on a website

**On the web**

1. Choose **Storefront** and find **On your website**.
2. Press **Remove** beside the website. You are asked, such as "Stop showing your page on https://adakitchen.ng?"

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** within about a minute, visitors see "This form can't show here yet" and a button, **Open the form**, which opens it on your Taskiem page. Orders you already have are not changed. Take the code out of your website too.

**To undo it:** add the website again. The proof has a new value, so it must be put in again.

### If you are a customer: order on a business's website

**On the web**

1. Fill in the form on their website and send it.
2. Keep the reference it shows, such as AD-RWQLQ7.

**On the phone**

Do the same in your phone's browser. You do not need the Taskiem app.

**In chat**

You cannot fill in this form in a chat. Write to the business instead.

**What happens next:** the business gets your order. If you see "This form can't show here yet", press **Open the form** to order on the business's own page.

**To undo it:** ask the business to cancel the order.

## Every setting

### Your website

- **What it does:** a website that may show your forms.
- **Choices:** an address that starts with https. Up to 10, unless your plan says another number. You cannot use a government address, or one with the name of a bank or another big company in it.
- **Starts as:** none. No website can show your forms.
- **When you change it:** you cannot edit one. Remove it and add another.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **On your website**.

### How to prove it is yours

- **What it does:** says how Taskiem checks that the website is yours.
- **Choices:** a record where you bought the web address, or a file on the website.
- **Starts as:** the record.
- **When you change it:** you cannot change it after you add the website. Remove it and add it again.
- **Who can change it:** an owner and an admin.
- **Where:** web, when you add a website.

### Which order form

- **What it does:** chooses the form whose code you copy.
- **Choices:** any order form that is turned on, on any of your pages.
- **Starts as:** the first one.
- **When you change it:** only the code on the screen changes. A form already on your website stays as it is.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **One order form**. It shows when at least one website is **Live**.

## Messages it sends

- **Send to my web designer** sends one email to the address you type.
- If the proof is missing for over a day, owners are told "Your forms stopped showing on" the website. It comes to the bell, and to WhatsApp or Telegram if they linked it. An owner can turn off the WhatsApp or Telegram one in **Settings**, **Notifications**, under **Things to put right**.

Customers are told about their orders in the same way as for orders on your shop page.

## If something goes wrong

### My website shows "Coming soon."

Your shop page is not published yet. Open **Storefront** and press **Publish**.

### My shop page is cut off, or scrolls in a small box

The code for the whole shop page has a fixed height, 720. Whoever looks after your website can change `min-height:720px` in it to a bigger number.

### My website says "This form can't show here yet"

- You have not proved this website is yours, or you removed it.
- The code is on a different website from the one you proved. adakitchen.ng and www.adakitchen.ng are two websites here: add the one people really open.
- The proof was taken away. Put it back and press **Check now**.

### I can't see On your website

- Your shop page is not live. Publish it first.
- You are on the phone. Use the web.

### There is no code, only "First prove your website is yours."

No website of yours is **Live** yet. Add it, put the proof in place and press **Check now**.

### Check now does not find the proof

- "no TXT record" and the name: wait a few hours, then check again. See that the record is on the right web address.
- The record "does not hold" a value: copy the value again and replace the old one.
- The file "could not be opened", or its address "answered 404": the website is down, or the file is not at the exact address shown. Ask whoever looks after the website to check it.

### It was refused

| What it says | What to do |
| --- | --- |
| "that domain cannot be used: type the whole domain, such as adakitchen.com" | Type the whole address, with its ending, such as adakitchen.ng. |
| It "is not a website address" | Take out spaces and other signs. |
| "the site must use https" | Your website must open with https. Ask whoever looks after it. Then type the address without "http://". |
| "protected name:" and a name | The address has the name of a bank or a big company in it. |
| "that domain cannot be used: it is a government domain" | Government addresses cannot be used. |
| "the site is already added" | It is in your list. |
| "too many sites: your plan allows" a number | Remove one, or change your plan. |
| "that is not an email address" | Type your web designer's email again. |
| "this Taskiem cannot send email; copy the code and the record to your web designer instead" | Copy them and send them yourself. |

## What it does not do

- It does not make a website for you, and it cannot change your website.
- It does not make your website's address open your shop page. See Your own web address.
- The form cannot show on a website you have not proved is yours.
- It is not on the phone or in chat.

## Questions people ask

**I don't know how to add code. What do I do?** Ask whoever built your website. Send them the code and the proof.

**Does it work with WordPress or Wix?** It works where you can paste code into the page. If your builder refuses the first code, use the plain frame.

**Do I need this if I have no website?** No. Your shop page is already a web page. Share its link.

**If I close my shop, does the form on my website close too?** Yes. It says you are closed.

**Do I paste the code again when my prices change?** No.

**Can I put it on more than one website?** Yes. Prove each one.

**Can I put the form on Instagram or Facebook?** No. Share your page's link there.

## Related

- Set up your shop page (`shop/set-up-your-shop`): the page must be live first.
- Order forms (`shop/order-forms`): what is on the form.
- Booking settings (`shop/booking-settings`): the booking form.
- Selling in packages (`shop/selling-in-packages`): a form that sells one product.
- Your own web address (`shop/your-own-web-address`): opening your shop page at an address you own.

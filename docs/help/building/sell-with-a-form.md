---
id: building/sell-with-a-form
title: Sell with a form
area: building
also_called: [sell something with this form, order form, form that takes orders, sell on a form, form with payment, form with prices, package prices on a form, landing page order form, turn a form into an order form, "this form sells already", Selling]
for: [owner, staff, customer]
who_can_see: [owner, admin, operator, builder, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web]
sources: [web/src/pages/SellForm.tsx, web/src/pages/FormPage.tsx, web/src/pages/Forms.tsx, web/src/pages/StorefrontForms.tsx, web/src/pages/StorefrontOrders.tsx, web/src/lib/sell.ts, api/forms_sell.go, api/forms.go, engine/storefront/packages.go, engine/publicweb/forms.go, engine/publicweb/templates/clean/form.html, engine/access/access.go]
verified: 98fa5d1ab
---

# Sell with a form

## What it is

You have a form that people already open. You can add one product and its prices to it, and the form then takes orders.

Example: Ada's Kitchen has a form "Christmas small chops". Many people fill it in, then ask for the price. Ada adds parfait to the form: 1 for ₦2,500, 2 for ₦4,500, 3 for ₦6,500. Now people who open the same link choose a package and send an order.

The form's link stays the same, but it now opens an order form on your shop page. The other questions of your form stay on it, such as "Writing on the cake".

**Before you start, know this:** you must accept or decline each of these orders yourself, on **Orders**. How to is below. And you cannot turn the order form back into an ordinary form.

## When to use it

- You shared a form's link in many places, and now you want to sell with it.
- You sell one product at a price for each quantity.

If you are starting fresh, do not make a form first. Make an order form on your shop page: see "Selling in packages" (`shop/selling-in-packages`).

## Words you will see

- **Package**: how many items, and the price for all of them.
- **Front**: a page of your shop. **Fronts** is the place where you change them.
- **Selling**: what the form's status reads once it takes orders.
- **Workflow**: the job Taskiem does by itself when somebody sends the form.
- **Publish**: make a change live.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Forms**, then press the form's name. Go down to **Sell with it**.
- **Phone:** there is no screen for it in the app. Use your phone's browser. You accept the orders in the app, on **Orders**.
- **Chat:** you cannot turn a form into an order form by typing. You can accept the orders there.

**Sell with it** is there only for a form that is live, takes answers now, and is open to **Anyone with the link**.

## Who can use it

**An owner or an admin.** Other staff who can open the form's page do not see the button. After the form sells, they read "This form sells on your page now". A cashier, a shift manager and a sales person do not see **Forms** in the menu.

The **Online shop** and **Orders** parts of your business must be on, and your shop page must be live. Shop pages, text messages, WhatsApp and Telegram may not be on yet for every business.

## How to

### Sell one product with a form

Three things change at once when you finish, and customers see them straight away: the form's link opens an order form, the order form shows as a button on your shop page, and any other change you saved to your shop page and did not publish goes live too.

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **Sell with it**, press **Sell something with this form**.
3. If you have more than one page, choose one under **On which page**.
4. Choose **The product**. Only products on your list with a price are there.
5. Check the **Packages**. Taskiem fills in three for you, a little cheaper for more items. Change the numbers and prices to yours. Press **Remove** or **Add a package** as you need.
6. If the product comes in sizes, choose how people pick under **Sizes and colours**.
7. Type what the **Button** says, and a **Line above the button** if you want your own.
8. Press **Sell with this form**.
9. Under **Sell with it**, press **Open it** and look at the order form as a customer does.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** you see "This form sells on your page now". The form's status reads **Selling**. **What it asks** then says what the order form asks. Your form's questions for a name, phone, email and address become the order form's own. Your other questions stay at the end. Answers you already have are kept. Customers are not told anything.

**To undo it:** you cannot turn it back into an ordinary form. You can stop the orders, and make a new form.

### Accept or decline an order from the form

Taskiem does not ask you about these orders on WhatsApp by itself. You are told of a new one only if your form's workflow has a step that tells you, such as **Tell me about the answer**. So look at your orders often.

**On the web**

1. In the menu, choose **Orders**. The new ones are under **To accept**.
2. Tick the order, such as AD-X2QHLN. You can tick more than one.
3. At the bottom, press **Accept 1**, or **Decline**.

**On the phone**

1. Open **Orders** in the app and tick the order.
2. At the bottom, press **Accept 1**, or **Decline**.

**In chat**

1. Type `orders` to see the open orders and their references.
2. Type `accept AD-X2QHLN`, with your order's reference.
3. Taskiem asks "Accept order AD-X2QHLN: 1 × Parfait, ₦2,500? The customer will be told." Reply `yes`. To refuse one, type `decline order AD-X2QHLN`.

**What happens next:** the order is accepted, and the customer gets a message, such as "Your order AD-X2QHLN is confirmed. We will text you when it is ready to collect." From then on the order's page has its usual buttons, such as **It's ready** and **Cancel order**.

**To undo it:** open the order on the web and press **Cancel order**.

### Stop taking orders with the form

**On the web**

1. Choose **Storefront**, then **Fronts**, and press the page the form is on.
2. Under **Forms**, find the order form with your button's words.
3. Take the tick off **Show this form on your page**, and press **Save**.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** the button leaves your page. People who open the form's link read that your business "is not taking this form right now." Orders you have are kept.

**To undo it:** tick it again and press **Save**.

### If you are a customer: order with the form

**On the web**

1. Open the link. Under **Choose a package**, choose how many you want. The total is under it.
2. Choose **Pickup** or **Delivery**. For delivery, choose your area and type your address.
3. Type your name and phone number, and answer the other questions.
4. Press **Send order**.

**On the phone**: the link opens in your phone's browser, and the steps are the same.

**In chat**, you cannot do this. Press the link in the message to open it.

**What happens next:** you see "Order received" and a reference, such as AD-X2QHLN. Keep that page. The business sends you a message when it accepts.

**To undo it:** write to the business and give the reference.

## Every setting

These are in the window **Sell something with this form**. An owner or an admin fills them in once. After that you change the button's words and the line above it on the web, under **Storefront**, **Fronts**. The product and packages cannot be changed.

### On which page

- **What it does:** the page of your shop that the order form is on.
- **Choices:** **Your home page**, or another page you made. It is there only if you have more than one.
- **Starts as:** your home page.
- **When you change it:** the list of products changes to that page's.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window.

### The product

- **What it does:** the one product the form sells.
- **Choices:** any product on that page's list with a price.
- **Starts as:** the first one on the list.
- **When you change it:** the packages are filled in again from its price.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window.

### Packages

- **What it does:** how many items people can buy, and the price for all of them.
- **Choices:** 1 to 6 packages. Each is 1 to 20 items, at a price from ₦1 to ₦100,000,000, with your own words if you like: up to 60 letters, no links. Two packages cannot have the same number of items.
- **Starts as:** 1, 2 and 3 items, worked out from the product's price.
- **When you change it:** Taskiem tells you if a package costs more for each item than the product does. It does not stop you.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window.

### Sizes and colours

- **What it does:** how people choose when the product has sizes or colours.
- **Choices:** **One choice for the whole package**, or **A choice for each item in it**.
- **Starts as:** **One choice for the whole package**.
- **When you change it:** the order form asks once, or once for each item.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window, only for a product with sizes or colours.

### Button

- **What it does:** the words on the order button of your shop page.
- **Choices:** up to 40 letters.
- **Starts as:** your form's title.
- **When you change it:** customers see the new words.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window. Later **Button label** under **Fronts**.

### Line above the button

- **What it does:** the last words people read before **Send order**.
- **Choices:** up to 160 letters.
- **Starts as:** empty. People then read "Please order only when you are ready to receive it."
- **When you change it:** customers see the new line.
- **Who can change it:** an owner or an admin.
- **Where:** web, in the window. Later under **Fronts**.

Delivery areas, their fees, pickup and how people pay are not in this window. The order form starts with those of your main order form. Change them under **Storefront**, **Fronts**.

## Messages it sends

- **When you make the form sell:** nothing is sent.
- **When an order comes:** your form's workflow does its job, with the same messages as before. Look at it before you sell: a message such as "Thank you for your answers" may sound wrong to a buyer.
- **When you accept:** the customer gets a message from your business.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **Sell something with this form** | The form is a draft, paused, closed, only for staff or for one-time links, or you are not an owner or admin | Publish the form, start it again if it is paused or closed, and open it to **Anyone with the link**. If you are not an owner or admin, ask one |
| "Add a product with a price to your list first: the form sells one of them." | No product on that page has a price | Add the product, or its price |
| "is turned off for this business. Selling needs it" | The online shop or orders part is off | Press the **Turn on** button there |
| "This form's workflow has changes you have not published yet" | Someone saved a change and did not publish it | Press **Open the workflow**, publish, then come back |
| "set up your storefront page first: the order form is on it" | You have no shop page | Make your shop page |
| "publish your storefront page first: the order form is on it" | Your shop page is not live | Publish it |
| "this form asks for a file", and a question's name | An order form cannot take a file, photo, place or signature | Take that question out of the form, publish, and try again |
| "this form has a question called" a name, "which an order form gives itself: rename it first" | The order form already has a question with that name | Take the question out and add it again with another name |
| "this workflow reads who sent the form (trigger.form), which an order does not have: change it first" | A step uses who sent the form | Take that out of the step |
| "with four-eyes publishing, a second person approves each publish" | Two people must agree to each change in your business | Make an order form under **Fronts** instead |
| "Taskiem stopped this form, so it cannot sell" | The form was taken down | Read the notice on the form's page |
| "this form sells already" | Someone did it already | Open the page again |
| "A package is 1 to 20 items." | A number is empty or too big | Type 1 to 20 |
| "There are two packages of 2: each number of items once." | Two packages have the same number | Change or remove one |
| "Give the package of 2 a price, from ₦1." | A price is empty | Type the price |
| "this form sells on your page now: turn its order form off under Fronts, then delete it" | You pressed **Delete** | Stop the orders first, then delete |

## What it does not do

- It does not turn back into an ordinary form.
- It does not let you change the packages or your own questions later. Make a new order form, and turn this one off.
- It does not sell two different products.
- It does not message you to ask about each order. Look on **Orders**.
- It is not in the phone app.

## Questions people ask

**Do I have to share the link again?** No. The same link now opens the order form.

**Does the code on my website still work?** Yes. It shows the order form now.

**Where are my old answers?** Open the form and press **See all**, or **Answers**.

**How do customers pay?** The way it is set for that order form under **Fronts**: after you accept, when they order, or to you directly.

**The price went up. Where do I change it?** You cannot change it on this form. Make a new order form with the new price under **Fronts**, and stop this one.

**An order has been New since yesterday. Why?** Nobody accepted it. Tick it on **Orders** and press **Accept 1** at the bottom.

**Can I get back people who left without ordering?** Yes, with **Keep people who leave without ordering** on the form's page. See "People who left without ordering" (`shop/left-without-ordering`).

## Related

- Selling in packages (`shop/selling-in-packages`): the better way to start fresh.
- Forms (`building/forms`): making and sharing a form.
- People who left without ordering (`shop/left-without-ordering`): one message to people who did not finish.
- Order forms (`shop/order-forms`): delivery areas, fees and payment.
- Payment on a form (`shop/form-payments`): how an order form takes money.

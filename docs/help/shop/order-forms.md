---
id: shop/order-forms
title: Order forms
area: shop
also_called: [forms, order button, order now button, ask a question form, call back form, request a quote form, book button, delivery areas, delivery fee, delivery price by area, pickup address, turn on orders, stop taking orders]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront]
on: [web, chat]
sources: [web/src/pages/StorefrontForms.tsx, web/src/pages/Storefront.tsx, web/src/pages/StorefrontFronts.tsx, web/src/pages/FrontItems.tsx, web/src/pages/SellForm.tsx, web/src/pages/Dispatch.tsx, web/src/pages/DeskMore.tsx, web/src/lib/orders.ts, web/src/lib/fronts.ts, web/src/lib/orderPlaces.ts, api/storefront_orders.go, api/storefront_fronts.go, api/storefront_quotes.go, api/pickup_from.go, api/moderation.go, api/chat_fronts.go, api/chat_publish.go, api/whatsapp_storefront.go, api/areas.go, api/server.go, api/order_batch.go, engine/storefront/actions.go, engine/storefront/answers.go, engine/storefront/quotes.go, engine/storefront/orders.go, engine/storefront/kinds.go, engine/publicweb/forms.go, engine/publicweb/joint.go, engine/publicweb/publicweb.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-order.json, templates/library/storefront-enquiry.json, templates/library/storefront-callback.json, templates/library/storefront-booking.json, templates/library/storefront-quote.json, templates/library/storefront-hire.json, templates/library/storefront-space.json, templates/library/storefront-tickets.json, templates/library/storefront-classes.json]
verified: 21ea06e43
---

# Order forms

## What it is

A form is a button on your shop page that lets a customer do something: order, ask a question, ask for a call, book a time, or ask for a price. You choose which forms your page shows, what each button says, and how customers get their order.

Example: Ada's Kitchen turns on **Orders** with pickup at 14 Allen Avenue and delivery to Yaba for ₦1,500 and Surulere free. A customer picks Yaba and sees ₦1,500 added to the total before sending the order.

## When to use it

- Your page is up, but customers have nothing to press to order.
- You want to start delivering, or change what delivery to an area costs.
- You want customers to collect, or to stop collecting.
- You want a button for questions or for call-backs.
- You want to stop one kind of request without closing your shop.

## Words you will see

- **Forms**: the part of the **Storefront** page with your forms.
- **Orders**: customers order what you sell. Its button starts as "Order now".
- **Questions**: customers ask you something. Button: "Ask a question".
- **Call-backs**: customers ask you to phone them. Button: "Request a call back".
- **Bookings**: customers book a time for a service. Button: "Book".
- **Quotes**, **Hire**, **Space bookings**, **Tickets** and **Enrolment**: forms of the other pages you can add. Their names here end with "(another form)".
- **Fronts**: your shop page and the other pages beside it.
- **Set up**: prepares a form the first time. It adds the steps Taskiem follows when somebody sends the form.
- **Workflow**: those steps. You do not need to open it.
- **Delivery area**: a part of town you deliver to, such as Yaba, with its own fee.
- **On** and **Off**: whether customers see the form.

## Where to find it

- **Web, your home page's forms:** in the menu, under Selling, choose **Storefront**, then go down to **Forms**.
- **Web, another page's forms:** **Storefront**, then **Fronts**, then the page, then **Forms**.
- **Phone:** not in the app. Open Taskiem in your phone's browser.
- **Chat:** type `turn on orders` in your chat with Taskiem. That is all you can do with forms there.

## Who can use it

An owner and an admin. A role of your own making can too, if it includes managing the shop. To press **Set up**, it must also be able to edit and publish workflows.

A cashier, a shift manager and other staff do not have **Storefront** in the menu. If they open its address they read "You do not have access to this. An owner can give it to you, under Team."

The **Online shop** part must be on for your business. An owner turns it on in **Settings**, under **What your business uses**. Shop pages, text messages, WhatsApp and online payment may not be on yet for every business.

Customers can use your forms without a Taskiem account.

## How to

### Set up a form and show it on your page

**On the web**

1. In the menu, choose **Storefront** and go down to **Forms**. For another page of yours, choose **Fronts**, then the page.
2. Find the form, such as **Questions**. If it has a **Set up** button, press it and wait until it goes away.
3. Tick **Show this form on your page**.
4. For **Orders**, tick **Pickup**, **Delivery** or both. If you tick **Pickup**, type the address under **Where do they collect?**
5. Press **Save**. You see "Saved; your page is updated." If your page is not published yet, you see "Saved. It shows on your page once you publish it."
6. The form now says **On**. Press **Open the form** to see it as a customer does.

**Bookings** needs your list of services first.

**On the phone**

The app has no page for this. Do it in your phone's browser, or use chat for orders.

**In chat**

For your first order form only, type `turn on orders`, then reply `yes`. Customers can then order from your home page, for pickup only and with no delivery. If you have a list of services, bookings are turned on too. If Paystack is connected, customers pay after you accept. If not, they pay you when they collect.

**Do not type `turn on orders` if your order form is set up already.** It puts the form back to pickup only. Your delivery areas and their fees, the button's name, the deposit, paying at the door and the line above the button are all lost.

For another page of yours, name it: `turn on orders for Snacks`. The other words are `hire`, `bookings`, `tickets`, `enrolment`, `quotes`, `questions` and `call-backs`, such as `turn on quotes for Catering`. Then reply `yes`. This sets the form up if it needs it, and keeps the settings it has. If the page itself is off, customers do not see it yet: type `front Catering on` too.

**What happens next:** customers see the button within about half a minute. Each request comes to you.

**To undo it:** untick **Show this form on your page** and press **Save**.

### Stop taking orders, questions or bookings

**On the web**

1. Choose **Storefront** and go down to **Forms**, or open the page under **Fronts**.
2. On the form, untick **Show this form on your page**.
3. Press **Save**. The form says **Off**.

**On the phone**

The app has no switch for one form. Use your phone's browser.

**In chat**

You cannot turn one form off in chat. You can type `close shop`, which stops orders, questions and bookings on all your pages until you type `open shop`. Customers can still open your page and read your message.

**Do not type `turn off orders`.** If you press **Stop it** after that, your button stays on the page and customers can still order, but you are no longer asked to accept each order.

**What happens next:** the button goes, and an old link to the form says "Page not found". Your products stay on the page. Requests already sent are not touched, and nobody is told.

**To undo it:** tick it again and press **Save**. All its settings are kept.

### Add delivery and its areas

**On the web**

1. Choose **Storefront**, go down to **Forms** and find **Orders**.
2. Tick **Delivery**.
3. Press **Add an area**. Type the area, such as `Yaba`, and its fee in naira, such as `1500`. Leave the fee empty for free delivery.
4. Press **Add an area** again for each other area.
5. If you like, type a **Delivery note**, such as "Yaba and Surulere only".
6. Press **Save**.

**On the phone**

The app has no page for this. Use your phone's browser.

**In chat**

You cannot add areas in chat.

**What happens next:** the customer chooses an area from your list and sees its fee before ordering. The fee is added to the total. A customer whose area is not in the list cannot choose delivery to it. If you add no areas, customers type their address and area themselves, no fee is added, and the page says you will confirm the fee.

If one of your places served an area you removed, that area is taken off the place too. If you only change an area's name, the place keeps it under the new name.

**To undo it:** press **Remove** beside the area, or untick **Delivery**, and press **Save**. If you save with **Delivery** unticked, the areas and the note are not kept.

### Change what a button says

**On the web**

1. Choose **Storefront** and go down to **Forms**, or open the page under **Fronts**.
2. Change **Button label**, up to 40 letters.
3. Press **Save**.

**On the phone**

The app has no page for this. Use your phone's browser.

**In chat**

You cannot change it in chat.

**What happens next:** the button and the top of the form show the new words. If you leave it empty, it goes back to the words it started with, such as "Order now".

**To undo it:** change it back and save.

## Every setting

These are on the web, under **Forms**. Nothing is kept until you press **Save** on that form.

### Show this form on your page

- **What it does:** shows the form's button to customers, or hides it.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** customers see the change within about half a minute. Requests already sent stay.
- **Who can change it:** an owner and an admin.
- **Where:** web, on every form. In chat, `turn on orders` is only for your first order form: it wipes the settings of one you set up already. To turn the home page's order form back on, use the web.

### Button label

- **What it does:** the words on the button.
- **Choices:** up to 40 letters, with no website address in it.
- **Starts as:** "Order now", "Ask a question", "Request a call back", "Book", "Request a quote", "Hire now", "Book the space", "Buy tickets" or "Enrol".
- **When you change it:** the button changes at once. The form works the same way.
- **Who can change it:** an owner and an admin.
- **Where:** web, on every form.

### Payment

- **What it does:** says when the customer pays for an order or a booking.
- **Choices:** for an order: **Customer pays after you accept (recommended)**, **Customer pays when ordering**, or **No online payment**. For a booking: **Pay when booking**, **Pay after I confirm**, or **Pay at the appointment**.
- **Starts as:** after you accept, or after you confirm.
- **When you change it:** new orders and bookings follow it. **Customer pays when ordering** and **Pay when booking** need a business checked by Taskiem and a plan that includes them. If you choose to be paid online before you can take the money, the form is saved and Taskiem says "Customers can't pay online yet."
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Bookings**. Hire, spaces, tickets, classes and quotes have no choice here. "Payment on a form" tells the whole of it.

### Paystack, or Payments connection

- **What it does:** the account that takes the money customers pay on this form.
- **Choices:** a Paystack account you connected, or another payment service of yours that takes bank transfers.
- **Starts as:** the Paystack connection called "main".
- **When you change it:** payments asked for from then on go to the new account.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Bookings**, unless you chose no online payment. It is called **Payments connection** when you have more than Paystack to choose from.

### Deposit (per cent)

- **What it does:** the part of the price paid online first. The rest is paid when the order is ready or delivered, or at the appointment.
- **Choices:** a whole number from 1 to 100. Empty, or 100, is the full price.
- **Starts as:** empty.
- **When you change it:** new orders and bookings follow it. An order's deposit under ₦1 is not asked for.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Bookings**, unless you chose no online payment.

### Keep the deposit when a customer cancels a paid booking

- **What it does:** when a customer cancels a booking they paid for, you keep what they paid, even if it was the full price. Their page still tells them "Your payment will be refunded." before they cancel, so tell customers your rule yourself.
- **Choices:** on or off. Off, they are refunded in full.
- **Starts as:** off.
- **When you change it:** it counts for every booking cancelled from then on, also one made before you changed it.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Bookings**, unless they pay at the appointment.

### Pickup

- **What it does:** lets customers collect their order from you.
- **Choices:** on or off. A form that is on needs **Pickup**, **Delivery** or both.
- **Starts as:** off on your home page. Pages made from **Shop** and **Food** start with it on.
- **When you change it:** new orders follow it. You must have an address where customers collect, or the form cannot be saved.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Hire**.

### Delivery

- **What it does:** lets customers have their order brought to them, and shows the delivery settings.
- **Choices:** on or off.
- **Starts as:** off on your home page. Pages made from **Food**, **Hire** and **One product** start with it on.
- **When you change it:** new orders follow it. It does not send a rider. That is set up under **Deliveries**.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Hire**.

### Where do they collect?

- **What it does:** the address customers see before they order for pickup, and in the message that their order is ready.
- **Choices:** an address, up to 300 letters.
- **Starts as:** your place's address, or the address on your shop page.
- **When you change it:** your main place gets the new address too. If there was no address before, customers already waiting to collect are each sent it. Otherwise nobody is told.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders**, when **Pickup** is ticked. With two or more places customers choose one, and you see **See your places** here instead. When an order has no address, you can also give it from the order's card with **Add address**.

### Delivery note

- **What it does:** a line customers see beside **Delivery**.
- **Choices:** up to 120 letters, with no website address in it.
- **Starts as:** empty. Customers then read "To your address".
- **When you change it:** customers see the new line.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Hire**, when **Delivery** is ticked.

### Areas you deliver to

- **What it does:** the list customers choose their area from, each with its delivery fee.
- **Choices:** up to 30 areas. A name has up to 40 letters and no comma, and each name only once. A fee is from ₦0 to ₦100,000.
- **Starts as:** no areas.
- **When you change it:** new orders pay the new fee. Orders already sent keep theirs.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders** and **Hire**, when **Delivery** is ticked. The areas of the home page's **Orders** form are also the ones your places and riders cover.

### Customers may pay at the door

- **What it does:** a customer who chooses delivery may pay when it arrives, by bank transfer to an account number the rider gets for the order, or in cash.
- **Choices:** on or off.
- **Starts as:** off. A **One product** page starts with it on.
- **When you change it:** customers who choose delivery are asked **When do you pay?** and can choose **When it arrives**. For the transfer, your Taskiem wallet must be able to receive money. Until then Taskiem says "Pay on delivery is cash only for now".
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders**, when **Delivery** is ticked. It is not kept while **Payment** is **No online payment**: the tick is gone after you save. With that choice, you take payment yourself for every order anyway.

### Line above the button

- **What it does:** a warning customers read just before they send the order, such as "Do not order if you are not ready to receive it in 2 to 4 days."
- **Choices:** one line of up to 160 letters, with no website address in it. Type `-` for none.
- **Starts as:** empty. A form selling one product shows "Please order only when you are ready to receive it." until you write your own.
- **When you change it:** customers see the new line.
- **Who can change it:** an owner and an admin.
- **Where:** web, on **Orders**.

## Messages it sends

Saving a form sends no message, except the address to customers who were waiting to know where to collect. This is what each form does when a customer sends it:

| Form | What you get | What the customer gets |
| --- | --- | --- |
| **Orders** | The order, to accept or decline. If nobody answers in a day, it is declined | Told that it is confirmed or declined, or sent a link to pay |
| **Questions** | A card to mark once you have answered. You answer the customer yourself | "We have your question", with its reference |
| **Call-backs** | A card to mark once you have called | "Thank you. We will call you back soon" |
| **Bookings** | The booking, to accept or decline, unless bookings confirm by themselves. Afterwards you are asked if they came | Told that it is booked, with a link to move or cancel it, then reminded a day before and two hours before |
| **Quotes** | What they need. You send a price | Told that it arrived, then sent your price to accept |
| **Hire** and **Space bookings** | The request, to accept or decline. If nobody answers in a day, it is declined | Once you accept, a link to pay the deposit |
| **Tickets** | The order, once it is paid | A code for each seat |
| **Enrolment** | The place taken, once it is paid | Told that they are enrolled. Later parts of the fee are asked for on their dates |

You find what comes in under **Orders**, or **Bookings** for a booking. Customers are told by text message, and by email if they gave one, where these are on.

## If something goes wrong

### I can't see Forms, or I can't see Storefront

- You are not an owner or an admin. Ask one to do it, or to change your role.
- You see **Storefront** but not **Forms**: you have not made your shop page yet. **Forms** shows after you save it.
- **Online shop** is off. An owner turns it on in **Settings**, under **What your business uses**.

### A form was not saved

| What it says | What to do |
| --- | --- |
| "Choose pickup, delivery or both." | An order form that is on needs at least one. |
| "Add the address customers collect from." | Type it under **Where do they collect?**, or untick **Pickup**. |
| "an address is at most 300 characters" | Make the address shorter. |
| "The button's label is at most 40 characters." or "A label is up to 40 characters, with no links" | Shorten it, and take out any website address. |
| "The delivery note is at most 120 characters." or "a delivery note is up to 120 characters, with no links" | Shorten it, and take out any website address. |
| "The notice above the button is up to 160 characters on one line, with no links" | Shorten the line, and take out any website address. |
| "An area's name is up to 40 characters, with no commas." | Shorten it. Put two areas in two rows, not one row with a comma. |
| "Yaba is listed twice." | Remove one of them. |
| "The fee for Yaba is an amount from ₦0 to ₦100,000." | Type only the amount, such as 1500. |
| "Up to 30 delivery areas." | Join some areas together. |
| "The deposit is 1 to 100 per cent, or leave it empty for the full price." | Type a whole number, or clear the box. |
| "choose the services table before taking bookings" | Add your services first, under **Bookings**. |
| "taking payment when customers order needs a verified business" | Ask for payment after you accept, or ask Taskiem to check your business, under **Trust**. |
| "no workflow is deployed for this form" | The form is not set up yet. Press **Set up**, then turn it on. |
| "Setting up a form needs someone who can edit and publish workflows." | Ask an owner or an admin to press **Set up**. |
| "publishing needs a verified phone" | Link your WhatsApp or Telegram under your account, then save again. |
| "your plan shows up to" a number of "products and services" | Hide some products, or change your plan. |

### "The workflow waits for a second person to publish it under Approvals"

Your business has a rule that two people must agree to such changes. Ask somebody else who may approve to open **Approvals**. Then come back and turn the form on.

### I typed "turn off orders" in chat, and now orders come in but nobody asks me to accept them

The form is still on, but the steps behind it are stopped. On **Storefront**, the form says "No workflow set up yet.", and **Set up** answers that the form "already runs" another workflow. `turn on orders` and `publish` in chat do not mend it either. On the web:

1. In the menu, under **Build**, open **Workflows**, then **Orders**.
2. Press **Settings** and write anything in **Description**, such as "Shop orders".
3. Press **Publish**. You see that a new version is published, such as "Version 2 is published; new runs use it."

To stop taking orders after that, untick **Show this form on your page** on the form. Do not type `turn off orders` again.

Orders sent in between are on the **Orders** page, marked "No workflow is deployed for this form". Accept or decline each one there. The customer is then told.

### My delivery areas disappeared

Somebody typed `turn on orders` in chat, which puts the form back to pickup only, or saved the form with **Delivery** unticked. Type the areas in again. Orders already sent keep their area and fee.

### "Customers can't pay online yet"

The form is on, but you have no way to take the money. Connect Paystack, or set up your Taskiem wallet to receive money. Or choose **No online payment**, so that customers are not left waiting for a way to pay.

### I changed the delivery on my Food page and nothing happened

While the home page's **Orders** form is on, what customers choose on your **Shop** and **Food** pages goes into one order with the home page's products. That order uses the home page form's pickup, delivery, areas and payment. Change them there.

## What it does not do

- It cannot be done in the Taskiem app on the phone.
- You cannot write your own questions on these forms, on the web, the phone or in chat. Every form asks for a name and phone number, and an email if they like. To ask your own questions, make a form under **Build**. See "Forms".
- You cannot change the product or the packages an extra order form sells after you add it, or remove the form. Turn it off and add a new one.
- You cannot add a second question, call-back or booking form to a page. You can add a page of its own for questions, call-backs or quotes.
- You cannot change the deposit on a hire, a space or a quote, or how long a quote stands.
- It does not check that an address is really in the area the customer chose.
- Turning a form off does not cancel what customers have already sent.

## Questions people ask

**Can I charge different delivery fees for Lekki and Yaba?** Yes. Add each one under **Areas you deliver to**, with its own fee.

**How do I offer free delivery?** Leave the area's fee empty, or type 0.

**A customer lives outside my areas. Can they still order?** Not for delivery. They can collect, if **Pickup** is on, or contact you.

**Can customers pay cash?** Yes. Choose **No online payment** and take it yourself. Or choose one of the online choices and tick **Customers may pay at the door**.

**Can customers order when I am closed for the day?** Yes. The hours you show do not stop orders. To stop them, turn the form off or close the shop.

**Do I need Paystack to take orders?** No. Choose **No online payment**.

**Who accepts the orders?** The owner gets each one to accept or decline. A cashier and a shift manager can do it on the **Orders** page too.

**Can my shift manager turn the order form off?** No. Only an owner or an admin.

**Can I put the order form on my own website?** Yes. Press **Code for your website** on a form that is on. See "Your page on your website".

## Related

- Setting up your shop page (`shop/set-up-your-shop`): making and publishing the page these buttons are on.
- Payment on a form (`shop/form-payments`): when customers pay, deposits, and which account takes the money.
- Places you sell from (`orders/places`): more than one place to collect from, and which place serves which area.
- Booking settings (`shop/booking-settings`): services and booking hours, needed before bookings.
- More pages for your shop (`shop/more-pages`): a page for food, quotes or questions, each with its own form.
- Selling one product in packages (`shop/selling-in-packages`): the extra order forms made with **Add an order form**.
- People who left without ordering (`shop/left-without-ordering`): following up on an order form.
- Your page on your website (`shop/your-page-on-your-website`): the code for a form.
- Quotes, questions and call-backs (`orders/quotes-and-questions`): dealing with what these forms bring.
- Accepting and declining orders (`orders/accepting-and-declining`): answering an order.
- Giving orders to riders (`desk/giving-orders-to-riders`): turning on deliveries with your riders.
- Order forms on the desk (`desk/order-forms`): an extra product, a discount code or a commitment fee on a form.
- Forms (`building/forms`): a form with your own questions.

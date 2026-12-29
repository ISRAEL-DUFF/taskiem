---
id: shop/what-customers-see
title: Ordering from a shop page
area: shop
also_called: [what customers see, how customers order, buy from a shop page, shop link, bag, basket, checkout, order page, track my order, move my booking, cancel my booking, rate a delivery, report a shop, is this shop a scam]
for: [customer, owner, staff]
who_can_see: [anyone]
who_can_change: [anyone]
needs: [storefront]
on: [web, phone]
sources: [engine/publicweb/storefront.go, engine/publicweb/item.go, engine/publicweb/forms.go, engine/publicweb/bag.go, engine/publicweb/booking.go, engine/publicweb/status.go, engine/publicweb/changes.go, engine/publicweb/heldchange.go, engine/publicweb/ordertransfer.go, engine/publicweb/orderrate.go, engine/publicweb/report.go, engine/publicweb/invoicepay.go, engine/publicweb/look.go, engine/publicweb/publicweb.go, engine/publicweb/templates/shared/shop.html, engine/publicweb/templates/shared/base.html, engine/publicweb/templates/clean/storefront.html, engine/publicweb/templates/clean/form.html, engine/publicweb/templates/clean/booking.html, engine/publicweb/templates/clean/status.html, engine/publicweb/templates/clean/report.html, engine/publicweb/templates/clean/unavailable.html, engine/publicweb/templates/clean/notfound.html, engine/publicweb/templates/clean/setup.html, engine/storefront/bookings.go, engine/storefront/orders.go, engine/storefront/slots.go, engine/storefront/store.go, engine/invoicing/accounts.go, engine/db/migrations/00243_dispatch.sql, engine/db/migrations/00285_storefront_claims.sql]
verified: 21ea06e43
---

# Ordering from a shop page

## What it is

A shop page is a business's own page on Taskiem. Anybody with its link can see what the business sells, and can order, book a time or ask a question. This page is a guide for the customer. If you own a shop, it tells you what your customers see.

Example: Kunle opens Ada's Kitchen's link, puts 2 plates of jollof rice in his bag, chooses delivery to Yaba and sends the order. He then sees a page with his order's number. The same page later tells him that the rider is on the way.

## When to use it

- A business sent you its link and you want to buy, book or ask something.
- You ordered and want to know where your order is.
- You need to move or cancel a booking.
- A business sent you a price, or its prices changed after you ordered.
- A shop page looks wrong to you.
- You own a shop and a customer asks you how to order.

## Words you will see

- **Bag**: what you have chosen and not yet ordered. Some shops call it your order, basket or booking.
- **Checkout**: where you say how you want your order and who you are.
- **Pickup**: you collect it. **Delivery**: it is brought to you.
- **Reference**: your order's number, such as AD-7BF8U8. Give it when you contact the business.
- **Order page**: the page that opens after you send, which tells you where your order is. A booking, a question and a request for a price each have one too.
- **Open now** and **Closed now**: what the business's opening hours say.
- **Verified business**: a business that Taskiem has checked.
- **Sold out** and **Unavailable**: you cannot order it now.

## Where to find it

- **Web:** open the link the business gave you, in any browser.
- **Phone:** open the same link in your phone's browser.
- **Your order page:** it opens when you send your order. The business's messages about a booking or a price also have a link to it, and a message about paying often has. Keep the link. It is the only way in without a Taskiem account.
- **Chat:** not in chat. A shop page is not opened in a chat with Taskiem.

If you use the Taskiem app, you can also shop in your chat with a business. See "Ordering in a chat".

## Who can use it

Anybody, with no Taskiem account and no app. You need a Nigerian mobile number to order, book or ask.

Anybody who has the full link to your order page can open it. It shows what was ordered and the total. It does not show your name, phone number, address or your notes.

Shop pages, text messages and online payment may not be on yet for every business. If the business turned its **Online shop** off, or closed its shop for now, you cannot order.

## How to

### Order something as a customer

**On the web**

1. Open the shop's link.
2. Press an item to see its photos, price and choices. If it is sold in sizes or colours, choose yours.
3. Set **Quantity**. If the shop lets you, write a note for the item, such as "No pepper".
4. Press **Add to bag**. The button may say order, basket or booking instead of bag.
5. Add anything else, then open the bag and press **Checkout**.
6. If you are asked **How do you want it?**, choose **Pickup** or **Delivery**. For delivery, choose your area and type your address. For pickup from a business with more than one place, choose the place.
7. If you are asked **When do you pay?**, choose **Now** or **When it arrives**.
8. Type your name and phone number. Your email and a message are optional.
9. Read the total, then press **Send order**. If you pay now, the button says **Pay** and the amount.

**On the phone**

Open the shop's link in your phone's browser. The steps are the same as on a computer.

**What happens next:** your order page opens with your reference. "Order received" means the business has the order and has not answered yet. It has a day to answer. You are told by text message, or by email if you gave one, once it accepts or declines. If you pay after it accepts, the message has a link to pay. No message is sent just because you ordered, so keep the page open or save its link.

Your bag stays in the browser you used for 14 days. It is not on your other devices.

**To undo it:** you cannot cancel an order yourself on the page. Contact the business and give your reference. The one exception is when the business changes the price: then the page asks you, and you can press **Cancel**.

### Book a service as a customer

**On the web**

1. Open the shop's link and press **Book**, or **Book** beside a service.
2. Tick one service, or more for one visit, then press **Choose a time**. If you pressed **Book** beside a service, it is chosen already.
3. Under **Pick a day**, press a day, then press a time. Only free times show.
4. Type your name and phone number.
5. Read how you pay. It says one of: "Pay at the appointment.", "Pay after we confirm." or an amount to pay now.
6. Press **Book**.

**On the phone**

Open the shop's link in your phone's browser. The steps are the same as on a computer.

**What happens next:** the page says "Waiting for" the business "to confirm", or "Your booking is confirmed" if the business confirms at once. You are told by message when it is confirmed. If you pay now, your time is held for you while you pay.

**To undo it:** open your booking's page and press **Cancel booking**, if it is not too close to the time.

### Follow your order or booking

**On the web**

1. Open the page you saw after you sent it, or the link in the business's message.
2. Read the heading. It says where things are, such as "Your order was accepted" or "Your order is on its way".
3. Below it are what you ordered, the delivery fee, the total, and where it is going or where to collect it.
4. If the business gave a phone number or WhatsApp, press **Call** or **WhatsApp** under **Questions?**

**On the phone**

Tap the link in the message. The page opens in your browser. If you use the Taskiem app with the same phone number, your orders are also under **You**, then **Orders**.

**What happens next:** the page is up to date each time you open it. Refresh it to see the newest news. For what each heading means, see "What customers are told".

**To undo it:** there is nothing to undo.

### Pay for your order

Before you pay, check that the business and the amount are right. Taskiem never asks for your card PIN or a one-time code.

**On the web**

1. Open the link in the message that asks you to pay, or your order page. Some links open the business's payment page straight away, and you pay there.
2. Your order page says "Pay for your order" and until when the order is held.
3. To pay by card, press **Pay** and the amount. The business's payment page opens.
4. To pay by transfer, press **Pay by bank transfer** or **Pay by bank transfer instead**. After a few seconds you see an account number, the bank, the name and the time it is valid until.
5. Send exactly that amount from your bank app before that time.

If you paid a part first, the page later says how much "is due now". Press **Pay the balance**, or pay it by transfer.

**On the phone**

Tap the link in the message, and do the same in your phone's browser. Then open your bank app to send the money.

**What happens next:** the page changes when your payment arrives. If you do not pay in time, the order closes and you can order again.

**To undo it:** a transfer cannot be called back from the page. If you paid by mistake, talk to the business.

### Answer a price, or a new total

A business may send you a price you asked for. Or its prices may change after you ordered, and it cannot go on until you say yes.

**On the web**

1. Open the link in the message.
2. For a price you asked for, the page says "Your quote is ready". Press **Accept the quote** or **Decline**.
3. For an order, it says "Prices have changed", what is no longer there, and the new total. Press **Confirm new total** or **Cancel**. You have a day.

**On the phone**

Tap the link in the message. The same buttons are on the page.

**What happens next:** if you say yes, the order goes on, and you are asked to pay if it is paid online. This can take up to half a minute. Refresh the page if it still shows the old words. If you say no, it is closed and nothing is paid.

**To undo it:** you cannot change your answer. Order again, or contact the business.

### Move your booking to another time

**On the web**

1. Open your booking's page and press **Move to another time**.
2. Pick a new day and time.
3. Press **Move to this time**.

For something you hired or a space you booked, press **Move to other days** and choose the **New first day**. This works only until the business accepts it.

**On the phone**

Open the booking's page in your phone's browser. The steps are the same as on a computer.

**What happens next:** the page shows the new time, and the business is told. It may have to confirm the new time.

**To undo it:** move it back, if the old time is still free.

### Cancel your booking

If you already paid, ask the business first whether you will get your money back. Some businesses keep it when a customer cancels, although the page says "Your payment will be refunded."

**On the web**

1. Open your booking's page and press **Cancel booking**. For a hire, it is **Cancel hire**.
2. Read what it says, then press **Cancel booking** again. To keep it, press **Keep my booking**.

**On the phone**

Open the booking's page in your phone's browser. The steps are the same as on a computer.

**What happens next:** the page says "Your booking was cancelled", your time is free for others, and the business is told. When money is to come back, the page says so. The business sends it.

**To undo it:** a cancelled booking cannot be brought back. Book again.

### Rate a delivery

**On the web**

1. After your order is delivered, open your order page.
2. Under **How was the delivery?**, press a number from 1 to 5. 1 is poor, 5 is very good. It is sent at once.

**On the phone**

Open your order page in your phone's browser and tap a number.

**What happens next:** the page says "Thank you. You rated the delivery" and your number. Only the business sees it. You can rate for 14 days after the delivery.

**To undo it:** a rating cannot be changed.

### Report a page that looks like a scam

**On the web**

1. At the bottom of the shop's page, press **Report this page**.
2. Choose what is wrong: **It looks like a scam**, **It pretends to be someone else**, **It sells something not allowed**, **It is offensive** or **Something else**.
3. If you like, write more, and leave your phone or email so Taskiem may contact you.
4. Press **Send the report**.

**On the phone**

Do the same in your phone's browser. The link is at the bottom of the page.

**What happens next:** the page thanks you. A person at Taskiem reads every report. Do not pay the shop or share any code.

**To undo it:** a report cannot be taken back.

## Every setting

A customer has nothing to set. These are the choices and limits on the page. The business sets most of them.

| What | Limit |
| --- | --- |
| How many of one item | 20 at most, or fewer if fewer are left |
| Different items in one order | 50 |
| A note on an item | 80 letters, where the business allows notes |
| A message with an order | 500 letters |
| A question | 1,000 letters |
| Delivery address | 200 letters. A landmark, 120 letters |
| Moving or cancelling a booking yourself | Up to 2 hours before, unless the business chose another time |
| New account numbers to pay an order | 5 in an hour, 20 in all |
| Your bag | Kept for 14 days in the same browser |

## Messages it sends

- **You order:** no message. Your order page tells you.
- **The business accepts, declines, sends or finishes your order:** a text message, or an email if you gave one. See "What customers are told" for each one.
- **You book:** a message when it is confirmed, then reminders a day before and two hours before.
- **You move or cancel a booking:** the business is told. You see it on your page.
- **You answer a price you asked for:** the business is told if you decline it.

You cannot turn off the messages about your own order.

## If something goes wrong

### I cannot order

| What it says | What to do |
| --- | --- |
| "is closed right now" | The business closed its shop for now. Look again later, or contact it. The page can still say **Open now** while the shop is closed. |
| "is not taking orders online right now. Please contact them directly." | Call or write to the business. |
| "Orders are not open on this page yet." | The business has not turned on ordering. Contact it. |
| "Coming soon" | The page is not ready. |
| **Sold out**, **Sold out today** or **Unavailable** | Choose something else, or ask the business when it is back. |
| "This page is unavailable" | You cannot order from this page. |

### It says something is wrong with what I typed

| What it says | What to do |
| --- | --- |
| "Please enter a Nigerian mobile number, like 0803 123 4567." | Check the number. A foreign number does not work. |
| "Please enter your name (up to 80 characters)." | Type a shorter name, or do not leave it empty. |
| "Please check your email address, or leave it empty." | Correct it or clear it. |
| "Please choose the area you want it delivered to." | Choose from the list. If your area is not there, choose pickup or contact the business. |
| "Please enter the delivery address (up to 200 characters)." | Type the address. |
| "Please choose pickup or delivery." or "Please choose where you will pick it up." | Choose one. |
| "Please choose at least one item." | Set how many you want. |
| "Only 3 of Parfait left. Please choose fewer." | Lower the number. |
| "Please paste a link from your maps app, or leave the map pin empty." | Clear the box, or copy the link again. |
| "Please do not put card numbers, BVNs or NINs in this form" | Take the number out. |
| "Just a moment, then send again." | Wait a few seconds and press again. |
| "This page was open for a long time. Please check your details and send again." | Press the button again. |
| "Too many forms have been sent from this connection." | Wait a few minutes. |
| "That time was just taken. Please choose another." | Pick another time. |
| "There are no free times on that day." | Pick another day. |

### "Too late to change online"

It is too close to the time of your booking, usually less than 2 hours before. Call the business.

### "Online payment is not set up for this order yet"

The business cannot take a transfer there. Ask the business how to pay, and pay it directly.

### "Page not found" or "Please try again later"

- "Page not found": check the address. For an order page, open the whole link from the message, to its last letter.
- "Try again shortly" and "Please try again later": the page cannot be shown just now. Wait a few minutes. Your order is safe if you saw its reference.

### I lost my order page

Look for a message from the business with a link. Not every message has one. If you find none, contact the business and give your name and what you ordered.

## What it does not do

- You cannot change an order after you send it, or cancel it yourself.
- You cannot see your old orders without a Taskiem account or their links.
- It does not show who your rider is or where they are on a map.
- It cannot give your money back. The business does that.
- A question or a request cannot be answered on the page. The business writes or calls.

## Questions people ask

**Do I need the Taskiem app to order?** No. A browser is enough.

**How do I know they got my order?** The page says "Order received" and shows a reference.

**Can I order when the shop says Closed now?** Usually yes. **Closed now** is about the opening hours. The order waits until the business answers. You cannot order if the page says it is closed right now.

**Is delivery in the price?** No. The fee is added at checkout when you choose your area. If there is no list of areas, the business tells you the fee.

**Can I book two services on one day?** Yes. Tick both. They are booked one after the other, in one visit.

**Will Taskiem call me for my card PIN or code?** No. Taskiem never asks for card details, PINs or OTPs.

**I own the shop. How do I see this page as my customer does?** In the menu, choose **Storefront**. Under **Status**, press the link beside **Address**.

## Related

- What customers are told (`orders/what-customers-are-told`): every message and every heading on an order page.
- Quotes, questions and call-backs (`orders/quotes-and-questions`): asking for a price, a question or a call.
- Your orders (`you/your-orders`): all your orders in one place, with a Taskiem account.
- Ordering in a chat (`you/order-in-a-chat`): shopping from your chat with a business.
- Order forms (`shop/order-forms`): for the business, what customers can choose.
- Booking settings (`shop/booking-settings`): for the business, times and how late customers may change.
- Ratings (`shop/ratings`): for the business, reading what customers gave.
- Setting up your shop page (`shop/set-up-your-shop`): for the business, making, closing and opening the page.
- How customers pay an invoice (`invoices/how-customers-pay`): when you were sent an invoice, not an order.

---
id: shop/bookings
title: Bookings
area: shop
also_called: [appointments, who is coming today, accept a booking, move an appointment, reschedule, cancel an appointment, no show, customer did not come, day off, booking page, my booking]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [api/storefront_bookings.go, api/approvals.go, api/order_batch.go, api/whatsapp_bookings.go, api/chat_actions.go, api/chat_order_steps.go, api/chat_named.go, api/link_bookings.go, api/customer_door_tools.go, engine/storefront/bookings.go, engine/storefront/orders.go, engine/storefront/slots.go, engine/publicweb/booking.go, engine/publicweb/changes.go, engine/publicweb/status.go, engine/publicweb/visit.go, engine/alerts/alerts.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-booking.json, web/src/pages/StorefrontBookings.tsx, web/src/pages/StorefrontOrders.tsx, web/src/pages/Approvals.tsx, web/src/pages/ChatBook.tsx, web/src/pages/PersonTools.tsx, web/src/lib/bookings.ts, mobile/lib/chat/bookings_page.dart, mobile/lib/chat/order_pickers.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/approve.dart, mobile/lib/chat/book_sheet.dart, mobile/lib/chat/my_chat_tools.dart]
verified: 498722b4b
---

# Bookings

## What it is

Customers choose a service and a time on your page, and it comes to you as a booking. You accept it or decline it, and you can move or cancel it later. Taskiem tells the customer and reminds them before the day.

A booking keeps its time from the moment the customer books, before you accept it. Nobody else can take that time.

## When to use it

- You want to see who is coming today or this week.
- A new booking came in and you must say yes or no.
- You cannot take a booking at its time any more.
- A customer did not come.
- You will not work on a certain day.
- You are a customer, and you want to book, change or cancel.

## Words you will see

- **New**: the customer booked and you have not answered yet.
- **Accepted**: you said yes.
- **Waiting for payment**: the customer has not paid yet.
- **Paid**: the customer paid.
- **Refund due**: the booking was cancelled or declined after the customer paid, and the money has not gone back yet.
- **No-show**: the customer did not come.
- **Reference**: the booking's own number, such as AD-7QX4KD.
- **Upcoming bookings**: the list of bookings from today on.
- **Week**: on a wide screen on the web, seven days beside each other with the bookings in them.
- **Move**: give the booking another day or time.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Bookings** at the top.
- **Phone:** tap the **Orders** tab, tap the round **+**, then **Booking**. The page is called **Bookings**.
- **Chat:** type `bookings`. Or open the menu, choose **Bookings**, then **Today's bookings**, **Move a booking**, **Cancel a booking** or **Take a day off**.

Customers book from your page, with the button **Book**.

## Who can use it

**To see the list, move, cancel, mark a no-show or take a day off:** an owner and an admin. Anyone else sees "You do not have access to this. An owner can give it to you, under Team." In chat they are told "Your role does not include this. Ask an owner or an admin."

**To accept or decline:** the owner. An owner can hand this to a colleague for some days, on the **Approvals** page under **Delegations**.

**To look at one booking:** a shift manager and a cashier can open it from the **Orders** page. They cannot move or cancel it.

The **Online shop** and **Orders** parts must be on. An owner turns them on in **Settings**, under **What your business uses**, on the web. The booking form must also be set up and switched on, and you need services and booking hours. See Booking settings (`shop/booking-settings`).

Pages open to the public, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### See who is coming

**On the web**

1. In the menu, under Selling, choose **Storefront**, then **Bookings** at the top.
2. On a wide screen, choose **Week** or **List**. **Week** shows seven days beside each other, each booking at its time. The arrows go to the week before or after, and **This week** comes back. A smaller screen shows only the list.
3. In the list, under **Show**, choose **This week** or **Next 30 days**. It starts on **Next 30 days**. Each booking shows its time, the service, its state, part of the customer's name and phone number, and its reference.
4. For the full name and number, press the booking to open it, then **Show customer's details**. Taskiem keeps a record that you looked.

**On the phone**

1. Tap the **Orders** tab, the round **+**, then **Booking**.
2. At the top you see how many are to come, and how many are waiting for you to accept.
3. Tap **This week** or **Next 30 days**.
4. For the customer's full name and number, tap the **Orders** tab, go down to **Older orders** and tap **From customers**. Open the booking and tap **Show** beside **Details hidden**. Then you can tap **Call**.

**In chat**

- `bookings` shows the next 7 days.
- `bookings today` shows today.
- `bookings tomorrow`, `bookings Sat` or `bookings 25 Dec` shows one day.

**What happens next:** the list shows only bookings that are still going ahead. One that is cancelled, declined, finished or marked as a no-show leaves it. Find those in **All customer orders**.

**To undo it:** there is nothing to undo. Looking changes nothing.

### Accept or decline a booking

The customer is told either way, and you cannot take the message back. If you do not answer within 24 hours, the booking is declined for you.

**On the web**

1. In the menu, choose **Approvals**. Look for **Accept or decline the booking**. It shows the booking, the service, when it is and if it is paid.
2. Press **Approve** to accept, or **Reject** to decline.
3. Add a comment if you like. It is for your own records. The customer does not see it.
4. Press **Confirm**.

You can also do it in **Chat**, in your chat with **Taskiem**: find the card **Accept or decline the booking**. The card does not say which booking it is. Press **Approve** or **Decline** to see the details, then press the same word again, or **Not now** to leave it.

**On the phone**

1. Open **Chats**, then your chat with **Taskiem**.
2. Find the card **Accept or decline the booking**.
3. Tap **Approve** or **Decline**. You see which booking it is, the service and the time.
4. Tap **Approve** or **Decline** again. Tap **Not now** to leave it.

**In chat**

Taskiem sends the owner the request in WhatsApp or Telegram, if one of them is connected. Answer it there. You cannot accept a booking by typing its number.

**What happens next:** accepted, the booking becomes **Accepted** and the customer is told "Booked: Braids, Sat 24 Oct, 10:30", with a link to change it. If your form takes payment after you confirm, they also get a link to pay, and must pay within a day. If you cannot take payment online yet, no link goes out, also when the form asks for payment at booking. Tell the customer yourself how to pay. Declined, the customer is told you cannot take it and may choose another time. The time is free again.

**To undo it:** you cannot undo either one. If you accepted by mistake, cancel the booking. If you declined by mistake, ask the customer to book again.

### Move a booking

The customer is told the new time. You can choose a time outside your booking hours, or on a day off, as long as no other booking is on it.

**On the web**

1. In the menu, under Selling, choose **Storefront**, then **Bookings**.
2. Press **Move** beside the booking in the list. In the week, press the booking first.
3. Choose the **New date** and the **New time**.
4. Press **Move**.

**On the phone**

1. On the **Bookings** page, tap the booking.
2. Under **Move to**, tap a day, then a free time.
3. For another time, tap **Type a day and time instead** and fill in **New date** and **New time**.
4. Tap the **Move** button.

**In chat**

1. Type `move`, the reference, `to` and the time, such as `move AD-7QX4KD to Sat 11:00`.
2. Taskiem asks if it is right. Read the date well: a date that has passed is taken as next year's. Answer **Yes**.

**What happens next:** the customer of an accepted booking gets a message with the new time. The reminders follow the new time. If you had not accepted the booking yet, Taskiem asks you again. The customer then hears the new time only when you accept.

**To undo it:** move it back the same way. The customer is told again.

### Cancel a booking

The customer is told and the time is free for others at once. You cannot bring the booking back.

**On the web**

1. In the menu, under Selling, choose **Storefront**, then **Bookings**.
2. Press **Cancel** beside the booking in the list. In the week, press the booking first.
3. Press **Cancel the booking**. **Keep it** leaves it as it was.

You cannot give a reason on the web. If you want to, do it on the phone.

**On the phone**

1. On the **Bookings** page, tap the booking, then **Cancel booking**.
2. Tap **Cancel the booking**.

To give a reason: in your chat with **Taskiem**, open the menu, tap **Bookings**, then **Cancel a booking**, and tap the booking. Choose **We are closed**, **Stylist away** or **They asked**, or write your own, up to 200 letters. Tap **Cancel and tell** and the customer's name.

**In chat**

1. Type `booking`, the reference and `cancel`, such as `booking AD-7QX4KD cancel`.
2. Taskiem asks if it is right. Answer **Yes**.

Always type the reference. Just "cancel a booking" can be taken as something else.

**What happens next:** the customer is told your business cancelled it, and why if you said why. If they had paid, the booking shows **Refund due** and they are told the payment will be refunded. Taskiem does not send the money by itself. Give it back as in Cancelling and refunds (`orders/cancelling-and-refunds`).

**To undo it:** you cannot. The customer has to book again.

### Say if the customer came

**On the web**

When the appointment ends, Taskiem asks the owner "Did they come?" on the **Approvals** page. Press **Approve** if they came, or **Reject** if they did not, then **Confirm**. The same question is a card in your chat with **Taskiem**, with **Approve** and **Decline**.

**On the phone**

The same question comes as a card in the owner's chat with **Taskiem**. Tap **Approve** if they came, or **Decline** if they did not.

**In chat**

1. Once the start time has passed, type `booking`, the reference and `no show`, such as `booking AD-7QX4KD no show`.
2. Answer **Yes**.

**What happens next:** the booking is finished, or marked **No-show**. The customer is sent no message. On their own page a no-show reads "Your booking was missed". If nobody answers in 3 days, Taskiem counts it as finished.

**To undo it:** you cannot change it after.

### Take a day off by typing

No times are offered on that day. Bookings already on it stay until you move or cancel them.

**On the web**

Open **Chat**, then **Taskiem**, and type `off 25 Dec`. Or add the day on the **Bookings** page, under **Days off**.

**On the phone**

Open your chat with **Taskiem** and type `off 25 Dec`. Or add the day on the **Bookings** page, under **Days off**.

**In chat**

1. Type `off` and the day, such as `off 25 Dec`. Type one day at a time.
2. Taskiem says how many bookings are already on that day. Answer **Yes**.

**What happens next:** Taskiem says the day is off, and your page stops offering it within about a minute. Customers are told nothing.

**To undo it:** on the **Bookings** page, take the day out of **Days off** and save. You cannot do that by typing.

### If you are a customer: book a time

**On the web**

1. Open the business's page and press **Book**. You do not need a Taskiem account.
2. Choose a service. You can choose up to 5 for one visit, one after the other. Press **Choose a time**.
3. Choose a day, then a time.
4. Fill in your name and phone number. Email is optional.
5. Read the line above the button. It says when you pay.
6. Press **Book**.

**On the phone**

The page works in your phone's browser. In the Taskiem app, open your chat with the business, tap the tools button beside the message box, then **Book**. Choose a service, a day and a time, tap **Continue**, then **Book**. The business sees your name and phone number.

**In chat**

You cannot book by typing. Use the business's page or the Taskiem app.

**What happens next:** the page shows your reference and says it waits for the business to confirm. Some businesses confirm at once. You are told by text message, and by email if you gave one. If you booked in the app, you are told in the chat. Keep the page's link: you use it to change the booking. You get a reminder the day before and another 2 hours before.

**To undo it:** cancel it from the link.

### If you are a customer: move or cancel your booking

**On the web**

1. Open the link in the message you got.
2. Press **Move to another time**, choose a day and a time, and press **Move to this time**.
3. Or press **Cancel booking**, then **Cancel booking** again.

**On the phone**

Open the same link in your phone's browser.

**In chat**

You cannot do it by typing. Use the link, or write to the business.

**What happens next:** the business is told. If you moved a booking they had accepted, it stays accepted and you get a message with the new time. If you cancel, you see "Your booking was cancelled". If you had paid and the money is coming back, that page also says "Your payment will be refunded." If it does not say so, ask the business.

**To undo it:** you can move it again. You cannot bring back a cancelled booking: press **Book another time**.

You can do this only until some time before the start. It is 2 hours unless the business chose another. After that, contact the business.

### If you are linked with the business: book in your chat with it

This is for a business that is linked with another on Taskiem.

**On the web**

1. Open **Chat**, then your chat with the business.
2. Press the tools button beside the message box, then **Book**.
3. Choose the service, the day and the time, and press the button that names them.
4. Check the phone number they can reach you on, add a note if you like, and press **Book**.

**On the phone**

1. Open your chat with the business and tap the tools button beside the message box, then **Book**.
2. Choose the service, the day and the time, and tap **Continue**.
3. Check the phone number and tap **Book**.

**In chat**

You cannot book by typing.

**What happens next:** the booking is in your chat with them, such as "Booked: Braids, Fri 15 Jan at 10:00 (AD-EVBS4E)." You pay them at the appointment, or as you agree. They still accept or decline it, unless they confirm bookings by themselves.

**To undo it:** write to them in the chat, or use the link in the message you get when it is confirmed.

## Every setting

There is nothing to set up on this page. Services, booking hours, days off and the rules are in Booking settings (`shop/booking-settings`). When customers pay is in Payment on a form (`shop/form-payments`).

## Messages it sends

**To the customer.** They go by text message, and by email too if the customer gave one. Someone who booked in the Taskiem app gets them in the chat. You cannot turn them off one by one.

| When | What it says |
| --- | --- |
| You accept, or it is confirmed at once | "Booked:", the service, the time and a link to change it |
| You decline, or do not answer in 24 hours | You cannot take it, and they may choose another time. If they paid, that it will be refunded |
| Its time comes and you never answered | "Sorry, your booking AD-7QX4KD could not be confirmed in time. You are welcome to book another time." |
| They must pay after you accept | The amount and a link to pay within a day |
| They do not pay in time | "The payment link for AD-7QX4KD has expired, so the booking is cancelled. You are welcome to book again." |
| You or they move an accepted booking | The new time and the link |
| You cancel | That your business cancelled it, and your reason |
| A day before | "Reminder:", the service and the time |
| 2 hours before | "See you soon:", the service and the time |

A reminder is not sent when its time had already passed when the booking was made. A customer who cancels, and one marked as a no-show, get no message.

**To the owner.** A new booking comes as a request to accept. Notifications in Taskiem say when a customer moves or cancels a booking. From 7 in the morning, one lists the day's bookings, if there are any.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "It is still being set up. Try again in a minute." on the **Orders** page | A booking cannot be accepted or declined on the Orders page, even after a minute. Use the card in your chat with Taskiem, or **Approvals**. |
| "Order AD-7QX4KD is waiting for you to accept: there is nothing to accept." | You typed `accept order` for a booking. Use the card, or **Approvals**. |
| "That time is not free" | Another booking is on it. Choose another time. |
| "the new time has passed" | Choose a time still to come. |
| "is not a booking that can be changed" | It is cancelled, declined or finished already. |
| "There is no booking AD-7QX4KD that can be changed." in chat | Check the reference. It may be cancelled or finished. |
| "it is not time yet" when you type no show | Wait until the start time has passed. |
| "it can't be marked as a no-show" | Only an accepted or paid booking can be. |
| "I could not read that time. Try: move AD-7QX4KD to Sat 11:00" | Write the day or the date, then the time, such as `Sat 11:00` or `6 Jan 09:30`. |
| "I could not read that day. Try: off 25 Dec" | Type one day that is still to come. |
| "Reply yes to save the change, or cancel." | Taskiem still waits for your answer to the question before. Answer it first, or your next Yes is taken for that one. |
| **Move** or **Cancel** says "Requires storefront.manage" | Your role cannot change bookings. Ask an owner or an admin. |
| "You have no storefront yet. Create your storefront first, then set up bookings here." | Make your page first. See Set up your shop (`shop/set-up-your-shop`). |

**If you are the customer**

| What you see | What to do |
| --- | --- |
| "That time was just taken. Please choose another." | Someone booked it first. Choose another time. |
| "There are no free times on that day. Please choose another." | Choose another day. |
| "There are no free times in the next 30 days. Please contact Ada's Kitchen directly." | Call or write to the business. |
| "No services can be booked online right now." or "is not taking bookings right now" | The business has stopped bookings for now. Contact them. |
| "Please choose one of the times shown." | Choose a time from the list. |
| "Too late to change online" | It is too close to the start. Contact the business. |
| "Please check and press the button again." | Press the button once more. |
| "This booking cannot be moved online" | The service is not offered any more. Contact the business. |
| "Too many forms have been sent from this connection. Please wait a few minutes and send again." | Wait a few minutes. |
| "This page was open for a long time. Please check your details and send again." | Check your details and press **Book** again. |

## What it does not do

- It does not let you make a booking for a customer. The customer books, on your page or in the app.
- It does not send money back when you cancel.
- It has no calendar for each member of staff. All your services share one calendar.
- It does not let you change the reminder times or the words of the messages.
- The list on the **Bookings** page goes no further than the next 30 days. For a later day, use **Week** on a wide screen and press the arrow. In chat, type `bookings` and the date for a later day.

## Questions people ask

**A customer booked but I see nothing in the list.** Choose **Next 30 days**. It may also be cancelled, or be for a day further ahead.

**Can my cashier accept bookings?** No. The owner is asked. The owner can hand it to a colleague for some days on **Approvals**, under **Delegations**.

**I forgot to answer. What happens?** After 24 hours it is declined and the customer is told. If its time comes first, they are told you could not confirm in time.

**I took a day off. Are the bookings on it cancelled?** No. Move or cancel each one yourself.

**Does the customer know why I declined?** No. They are told only that you cannot take it. Call them if you want to explain.

**Will the customer get a message if I mark a no-show?** No.

**I booked and cannot find the link.** Look in your text messages. If you do not have it, contact the business with your name and the time.

## Related

- Booking settings (`shop/booking-settings`): services, hours, days off and the rules.
- Payment on a form (`shop/form-payments`): taking a deposit or the full price for a booking.
- Cancelling and refunds (`orders/cancelling-and-refunds`): giving money back.
- All customer orders (`orders/all-customer-orders`): finding old, cancelled and missed bookings.
- Events, classes, hire and spaces (`shop/events-classes-hire-and-spaces`): tickets, halls and things to hire.
- Ratings (`shop/ratings`): what customers say after a booking.

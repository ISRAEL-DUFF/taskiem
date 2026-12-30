---
id: shop/events-classes-hire-and-spaces
title: Events, classes, hire and spaces
area: shop
also_called: [sell tickets, event tickets, check in at the gate, ticket code, enrol students, class places, waiting list, rent out chairs, canopy rental, hire out, hall booking, event centre, book a hall, rent a space, short let]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/FrontItems.tsx, web/src/pages/StorefrontForms.tsx, web/src/pages/StorefrontOrders.tsx, web/src/pages/Tables.tsx, web/src/pages/Storefront.tsx, web/src/lib/orders.ts, web/src/App.tsx, mobile/lib/chat/table_tool.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/front_items_page.dart, api/chat_fronts.go, api/storefront_front_items.go, api/storefront.go, api/storefront_orders.go, api/order_batch.go, engine/storefront/kinds/hire.json, engine/storefront/kinds/spaces.json, engine/storefront/kinds/tickets.json, engine/storefront/kinds/classes.json, engine/storefront/fronts.go, engine/storefront/actions.go, engine/storefront/tickets.go, engine/storefront/classes.go, engine/storefront/orders.go, engine/storefront/bookings.go, engine/publicweb/changes.go, engine/publicweb/status.go, engine/db/migrations/01531_storefront_claim_lines.sql, engine/db/migrations/01533_public_change_held.sql, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-hire.json, templates/library/storefront-space.json, templates/library/storefront-tickets.json, templates/library/storefront-classes.json]
verified: 498722b4b
---

# Events, classes, hire and spaces

## What it is

Your shop page can have four kinds of extra page that sell something with a date or a limited number:

- **Tickets**: a concert, a seminar, a party, a match. Each seat gets its own code to show at the door.
- **Classes**: a course or a training, with a number of places and a waiting list.
- **Hire**: chairs, canopies, pots, generators. Hired by the day and brought back.
- **Spaces**: a hall, a room, a studio. Booked for whole days.

Taskiem counts what is left, so the same seat, place, chair or day is not sold twice.

## When to use it

- You have an event and want people to buy tickets before the day.
- You teach a class and want people to enrol and pay.
- You rent out things for parties.
- You rent out a hall or a room.

For appointments by the hour, such as braids, use Bookings (`shop/bookings`) instead.

## Words you will see

- **Front**: an extra page of your shop. On the phone it is under **Other pages**.
- **Item**: one event, class, thing to hire or space on that page.
- **Tables**: the lists your business keeps. The number of tickets and the date of an event are set there.
- **Deposit**: the part the customer pays first. It is half for a hire and half for a space.
- **Instalment**: part of a class fee. A class can be paid in 2 parts.
- **Reference**: the number of the customer's order, such as AD-CX6WED.
- **Refund due**: the customer has paid and must get the money back.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Fronts** at the top. Press **Open** beside the page. The numbers and dates are in the menu under Build, **Tables**.
- **Phone:** the items are under **Other pages**. The numbers and dates are in your chat with **Taskiem**, in the tools, under **Tables**.
- **Chat:** type `fronts` to Taskiem to see your pages.

What people buy, book and hire shows in **Orders** as **Tickets**, **Enrolment**, **Space booking** and **Hire**.

## Who can use it

An owner and an admin set these pages up. Anyone else who opens **Fronts** sees "You do not have access to this. An owner can give it to you, under Team." In chat they are told "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

- **Checking tickets at the door**: an owner or an admin only.
- **Accepting a hire or a space, saying a hire is back, offering a class place**: the owner is asked.
- **Changing numbers and dates in Tables**: also a shift manager and a cashier.
- **Seeing the orders**: also a shift manager and a cashier.

The **Online shop** and **Orders** parts must be on. An owner turns them on in **Settings**, under **What your business uses**, on the web.

Shop pages open to the public, card payments, the Taskiem wallet, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### Set up a page for tickets, classes, hire or a space

Get a way to be paid first: connect Paystack, or set up your Taskiem wallet to receive money. A form for tickets or classes cannot be turned on without one, unless everything on it is free. A form for hire or a space can be, but then customers cannot pay when you accept. See Payment on a form (`shop/form-payments`).

**On the web**

1. Choose **Storefront**, then **Fronts**, and press **Add a front**.
2. Type a **Name**, such as Party hire. Under **What is it for?**, choose **Hire**, **Spaces**, **Tickets** or **Classes**. Press **Add the front**.
3. Under **Items**, press **Add an item**. Type the name and the price: for one day, one ticket or one place. Press **Add the item**.
4. Set how many you have, and the date. See the next section. A new item has only 1.
5. Under **Forms**, press **Set up**. Tick **Show this form on your page** and press **Save**.
6. Turn the page on.

**On the phone**

You can add items: open **Other pages**, tap the page and tap **+**. The app has no button to make the page or to turn its form on. Type those steps in your chat with **Taskiem**.

**In chat**

1. Type `add tickets front Lagos shows`. Use `hire`, `spaces` or `classes` in place of `tickets` for the others. Reply `yes`.
2. Type `add item Afrobeat night 5000 to Lagos shows` and reply `yes`.
3. Type `turn on tickets for Lagos shows` and reply `yes`. For the others, say `hire`, `bookings` or `enrolment` in place of `tickets`.
4. Type `front Lagos shows on` and reply `yes`.

Do not name the page just Events, Classes or Spaces if you add items in chat. Taskiem then thinks you mean the table with that name and asks many questions. Type `cancel` if that happens.

**What happens next:** customers see the page and can order from it. More pages (`shop/more-pages`) tells the rest: changing, hiding and removing items, photos, and removing a page.

**To undo it:** turn the page off. Orders you already have go on.

### Set how many you have, and the date and place

An item is made with 1 ticket, 1 place or 1 piece, and with no date. Set these before you turn the page on.

**On the web**

1. In the menu, under Build, choose **Tables**.
2. Open **Events**, **Classes**, **Hire items** or **Spaces**.
3. Press **Edit** beside the item.
4. Fill in the boxes:
   - Events: **Starts**, **Venue**, **Tickets**.
   - Classes: **Starts**, **Where**, **Sessions**, **Places**, **Instructor**.
   - Hire items: **How many you have**.
   - Spaces: **People it holds**, **What is included**.
5. Type **Starts** exactly like this: `2027-02-14T18:00:00+01:00`. That is 14 February 2027 at 6 in the evening, Nigerian time. Other ways of writing it are refused.
6. Press **Save**.
7. Go to **Storefront**, **Page**, find **Catalogue** and press **Refresh**.

**On the phone**

1. In your chat with **Taskiem**, open the tools and tap **Tables**, then the table.
2. Tap the item, change the boxes and tap **Save**. **Starts** is typed the same way as on the web.
3. To add another, tap **+**, then **Add the row**.

**In chat**

You cannot change an item's number or date by typing. You can add a new item with everything in it: type `add to events`, `add to classes`, `add to hire items` or `add to spaces`. Taskiem asks for each thing in turn. Reply `yes` at the end. It goes on the page that uses that table, so you do not need `add item` too. The table is there after you have made the page.

**What happens next:** after **Refresh**, your page shows the new number and date within about a minute. Without **Refresh**, it can take 15 minutes. For two prices at one event, such as Regular and VIP, add one item for each.

**To undo it:** edit it again. People who already bought are not told when you change a date or a place. Tell them yourself.

### See what is left and who bought

**On the web**

1. In the menu, under Selling, choose **Orders**, then **All customer orders**.
2. At **Every front**, choose the page.

The web has no screen that counts the tickets or places left. Your public page shows it when someone starts to buy, such as "4 left".

**On the phone**

Tap the **Orders** tab to see the orders. To see what is left, type in your chat with **Taskiem**.

**In chat**

- `tickets left` answers "Tickets left: Afrobeat night (Lagos shows): 60 of 100 left, 12 in". The last number is how many are already inside.
- `places left` answers "Baking for beginners (Cooking school): 3 of 10 places left".
- `orders Lagos shows` lists the open orders on one page.

**What happens next:** seats that someone is paying for now are counted as taken. If they do not pay in time, they come back.

**To undo it:** nothing is changed.

### Check in a ticket at the door

Each code lets one person in, once.

**On the web**

1. Open **Chat**, then your chat with **Taskiem**.
2. Type `check in` and the code, such as `check in AD-CX6WED-1`. Small letters are fine.

**On the phone**

Do the same in your chat with **Taskiem**. The app does not scan codes.

**In chat**

Type `check in AD-CX6WED-1`.

**What happens next:** Taskiem answers "In: AD-CX6WED-1, seat 1 of 2, Afrobeat night." Let the person in. If the code was used before, it says "is already in" and when. Do not let a second person in with it.

**To undo it:** you cannot take a check-in back.

### Accept or decline a hire or a space

Tickets and classes need no accepting: paying is enough. A hire or a space comes to the owner first. The customer is told your answer, and you cannot take it back. If nobody answers within 24 hours, it is declined.

**On the web**

1. In the menu, choose **Approvals**.
2. Find **Accept or decline the hire**, or **Accept or decline the booking** for a space. It shows what, how many and which days.
3. Press **Approve** or **Reject**, then **Confirm**.

The **Accept** button on the **Orders** page does not work for these. It says "It is still being set up."

**On the phone**

1. Open your chat with **Taskiem** and find the card.
2. Tap **Approve** or **Decline**. Check the details and tap the same word again.

**In chat**

Taskiem sends the owner the request in WhatsApp or Telegram, if one of them is connected. Answer it there.

**What happens next:** if you accept, the customer gets a link to pay half within a day. When they pay, they are told it is confirmed. For a space, they then get a link to pay the rest. For a hire, the rest is asked when the things come back. If they do not pay in a day, the order expires and the days are free again.

**To undo it:** cancel the order, as in the section on cancelling.

### Say that hired things are back

On the last day of the hire, from 8 in the morning, the customer is reminded and the owner is asked if the things are back.

**On the web**

1. When everything is back, choose **Approvals**.
2. Find the hire with "Approve when everything is back". Press **Approve**, then **Confirm**.

**On the phone**

Tap **Approve** on the card in your chat with **Taskiem**, check it, and tap **Approve** again.

**In chat**

Answer the request in WhatsApp or Telegram, if one of them is connected.

**What happens next:** the customer is thanked and gets a link to pay the rest. If they are late, the message says how many days. Taskiem adds no late fee. If you charge one, ask for it yourself.

**To undo it:** you cannot. Do not approve before you have counted everything. Do not press **Reject** if things are still out: Taskiem does not ask again, and the customer gets no link to pay the rest. Leave the request until everything is back.

### Offer a class place to someone on the waiting list

**First check that a place is free.** If you approve while the class is still full, nothing is sent, the request is gone and you cannot offer that person a place again.

**On the web**

1. Open **Chat**, then your chat with **Taskiem**, and type `places left`.
2. If the class is full, raise **Places** in **Tables**, **Classes**, and press **Refresh** in **Storefront**, **Page**, **Catalogue**. Check `places left` again.
3. Choose **Approvals**. Find the class with "Approve when a place is free to offer it".
4. Press **Approve**, then **Confirm**.

**On the phone**

1. Type `places left` in your chat with **Taskiem**.
2. If a place is free, tap **Approve** on the card in the same chat, check it, and tap **Approve** again.

**In chat**

Type `places left`. Then answer the request in WhatsApp or Telegram, if one of them is connected.

**What happens next:** the customer gets "A place in Baking for beginners is free for you. Pay ₦40,000 here within a day to take it", with a link. When they pay, they are enrolled.

**To undo it:** you cannot take an offer back.

### Cancel a hire, a space or a place

The customer is told. You cannot bring the order back.

**On the web**

1. Choose **Orders**, then **All customer orders**, and open the order.
2. Press **Cancel order** and answer the question.

**On the phone**

Open the order from the **Orders** tab and tap **Cancel order**.

**In chat**

Type `cancel order` and its number, such as `cancel order AD-2EJU8F`. Reply `yes`.

**What happens next:** the chairs, days or places are free again. If the customer paid, the order shows **Refund due**. Taskiem does not send the money by itself. See Cancelling and refunds (`orders/cancelling-and-refunds`).

**To undo it:** you cannot.

### Cancel a ticket or a class place that was paid for

An owner, an admin, a shift manager or a cashier can do this. All the seats of that order are cancelled together. The customer is told, and you cannot bring the order back.

**On the web**

1. Choose **Orders**, then **All customer orders**, and open the order.
2. Press **Cancel order** and answer the question.

**On the phone**

Open the order from the **Orders** tab and tap **Cancel order**.

**In chat**

Type `cancel order` and its number, such as `cancel order AD-CX6WED`. Reply `yes`. An owner or an admin can also type `refund AD-CX6WED`: Taskiem asks to cancel it first.

**What happens next:** the codes stop working at the door, and the seats can be sold again. The order shows **Refund due**. Taskiem does not send the money by itself. See Cancelling and refunds (`orders/cancelling-and-refunds`).

**To undo it:** you cannot. The customer can buy again.

### If you are a customer: buy tickets

**On the web**

1. Open the event on the business's page and press **Get tickets** or **Buy tickets**.
2. Choose how many, up to 10. Fill in your name and phone and press **Continue to pay**.
3. Pay. Your seats are kept for 30 minutes, or 60 minutes if you ask for an account number to transfer to.
4. Your codes show on the page. They are also sent to you.

**On the phone**

Do the same in your phone's browser.

**In chat**

You cannot buy tickets by typing.

**What happens next:** you get one code for each seat. Show it at the door. Each works once, so do not share a picture of it. You are reminded the day before.

**To undo it:** you cannot cancel a ticket by yourself. Ask the business.

### If you are a customer: enrol in a class

**On the web**

1. Open the class and press **Enrol**.
2. Choose how many places, up to 5.
3. At **How to pay**, choose **Pay in full**, or **Pay in 2 instalments, the first now**.
4. Fill in your name and phone, send it and pay.
5. If the class is full, press **Join the waiting list**. You pay nothing until you are offered a place.

**On the phone**

Do the same in your phone's browser.

**In chat**

You cannot enrol by typing.

**What happens next:** you are told you are enrolled. The second instalment is asked 30 days later, with a link. You are reminded the day before the class starts.

**To undo it:** you cannot cancel by yourself. Ask the business.

### If you are a customer: hire things or book a space

**On the web**

1. Open the business's hire page or space page.
2. Choose the first day and the last day. For a hire, choose how many of each thing. The page says how many are free for those days.
3. Fill in your name and phone, and **Pickup** or **Delivery** if you are asked. Press **Send**. You pay nothing yet.
4. When the business accepts, you get a link. Pay half within a day, or you lose it.
5. To change it, open your link. **Move to other days** is there only until the business answers. **Cancel hire** or **Cancel booking** is there until the first day.

**On the phone**

Do the same in your phone's browser.

**In chat**

You cannot do it by typing.

**What happens next:** the price is the price for a day, times the days, times how many. Both the first and the last day count. The rest of the money is paid before the day for a space, and when the things come back for a hire. If you cancel after paying, your page says your payment will be refunded. The business sends it.

**To undo it:** cancel it from your link before it starts.

## Every setting

### Show this form on your page

- **What it does:** lets customers buy, enrol, hire or book from the page.
- **Choices:** ticked or not.
- **Starts as:** off when you add the page on the web. In chat, `turn on` ticks it.
- **When you change it:** customers can or cannot send new orders. Orders you have go on.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Storefront**, **Fronts**, the page, **Forms**. In chat, type `turn on tickets for` and the page's name.

### Button label

- **What it does:** the words on the button customers press.
- **Choices:** up to 40 letters.
- **Starts as:** "Buy tickets", "Enrol", "Hire now" or "Book the space".
- **When you change it:** the new words show on your page.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Storefront**, **Fronts**, the page, **Forms**.

### How customers get what they hire

- **What it does:** says if the customer collects the things or you bring them.
- **Choices:** **Pickup**, **Delivery**, a **Delivery note**, and **Areas you deliver to** with a price for each.
- **Starts as:** pickup and delivery, with no areas.
- **When you change it:** new hires show the new choices.
- **Who can change it:** an owner or an admin.
- **Where:** web, on the **Hire** form only. Set it as for orders. See Order forms (`shop/order-forms`).

### Tickets, Places and How many you have

- **What it does:** the most that can be sold, or hired out for the same days.
- **Choices:** a whole number.
- **Starts as:** 1.
- **When you change it:** your page sells up to the new number after **Refresh**, or within 15 minutes. If it is lower than what is sold, no order is cancelled and no more are sold.
- **Who can change it:** anyone who can change tables: an owner, an admin, a shift manager, a cashier.
- **Where:** web and phone, **Tables**, then **Events**, **Classes** or **Hire items**.

### Starts

- **What it does:** the date and time of an event or the first day of a class. The reminder goes out the day before it.
- **Choices:** a date and time typed like `2027-02-14T18:00:00+01:00`.
- **Starts as:** empty.
- **When you change it:** your page shows the new date. People who bought are not told.
- **Who can change it:** anyone who can change tables.
- **Where:** web and phone, **Tables**, then **Events** or **Classes**.

### On sale, Open and Available

- **What it does:** says if the item can be bought, enrolled in, hired or booked now.
- **Choices:** yes or no.
- **Starts as:** yes.
- **When you change it:** no takes it off sale. It is the same as **Hide** on the page.
- **Who can change it:** in **Tables**, anyone who can change tables. With **Hide**, an owner or an admin.
- **Where:** web and phone, in **Tables** or beside the item on the page.

## Messages it sends

All go to the customer, in their chat with you or by text message or email.

| Message | When |
| --- | --- |
| "Your tickets for {event}, {when}: {codes}. Show a code at the door." | The tickets are paid for |
| "Reminder: {event} is tomorrow" and the codes | The day before the event |
| "You are enrolled in {class}, starting {when}." | The class, or its first instalment, is paid for |
| "The next instalment for {class}, {amount}, is due." and a link | 30 days after the first |
| "Reminder: {class} starts tomorrow" | The day before the class |
| "{class} is full, so you are on its waiting list" | They join the waiting list |
| "A place in {class} is free for you. Pay {total} here within a day" | You offer them a place |
| "Your order {reference} is accepted. Pay {total} here within a day" | You accept a hire or a space |
| "Sorry, we cannot take your order {reference}." | You decline, or do not answer in 24 hours |
| "Your hire {reference} is confirmed" with the day it is due back | The hire's deposit is paid |
| "Your booking {reference} is confirmed" | The space's deposit is paid |
| "{balance} is left to pay for {reference}. Pay it here" | After a space is confirmed, or when hired things are back |
| "Reminder: your booking {reference} of {space} is tomorrow" | The day before |
| "Reminder: {item} for {reference} is due back today" | 8 in the morning of the last day |
| "Thank you: {reference} is back with us." | You say the things are back |

You are told when a customer moves or cancels a hire or a space, such as "Hire AD-2EJU8F cancelled by the customer".

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "column "starts" takes a time as RFC 3339" | The date is typed another way. | Type it like `2027-02-14T18:00:00+01:00`. |
| Your page shows only 1 ticket or 1 chair | The number was never set. | Set it in **Tables**, then press **Refresh** in **Storefront**, **Page**, **Catalogue**. |
| "customers can't pay for these yet: connect Paystack, or set up your Taskiem wallet to receive money", or in chat "Not turned on: customers can't pay for these yet." | You are turning on tickets or a class with no way to be paid. | Connect Paystack, or set up your wallet. Then turn it on again. |
| "Your customer had no way to pay, so it was cancelled" on an order | Paystack was disconnected, or your wallet stopped receiving, after you turned the form on. | Connect it again. Tell the customer to order again. |
| "Your customer could not be sent a way to pay" | You accepted a hire or a space, but the account chosen on the form cannot take money. | Call the customer and take the money another way, or cancel the order. |
| "It is still being set up. Try again in a minute." | You pressed **Accept** on the **Orders** page. | Accept in **Approvals**, or on the card in your chat with Taskiem. |
| "No ticket has the code" | The code is typed wrongly, or it is not yours. | Look at the message or the page the customer got, and type it again. |
| "cannot go in: its order was refunded or cancelled." | The ticket is no longer good: somebody cancelled its order. | Do not let the person in with it. |
| "No event has tickets on sale." or "No class is open for enrolment." | The form is off, or nothing is on sale. | Turn on the form and check **On sale** or **Open**. |

If you are a customer:

| What you see | Why | What to do |
| --- | --- | --- |
| "… is sold out. Take it out, or choose another event." | Every ticket is sold or being paid for. | Try again later: seats nobody pays for come back. |
| "only 2 tickets are left. Choose fewer." | You asked for more than are left. | Choose fewer. |
| "None free for those days" or "only 5 are free for those days. Choose fewer, or other days." | Others have hired them. | Choose fewer or other days. |
| "That space is booked for some of that time. Choose another time." | Someone else has those days. | Choose other days. |
| "A hire is at most 90 days." | The hire is too long. | Send two hires. |
| "Not everything is free on those days, or they are the same. Choose other days." | You tried to move to days that are taken, or to the same days. | Choose other days. |

## What it does not do

These limits are the same for every business. No screen changes them.

| What | How it is |
| --- | --- |
| Tickets in one order | Up to 10 |
| Class places in one order | Up to 5 |
| Class instalments | 2, the second 30 days after the first |
| Waiting list for a full class | On |
| Deposit for a hire or a space | Half of the price |
| Longest hire or space booking | 90 days |
| How far ahead a hire or a space can start | 365 days |
| Hours of a space | 08:00 to 22:00, by the day |

- It does not scan tickets or make a picture to scan. You type the code.
- It does not let a cashier or a gate helper check tickets.
- It does not give a seat number or show a seating plan. "Seat 1 of 2" at the door only counts the tickets of one order.
- It does not take a hire or a space by the hour.
- It does not let you move a customer's hire or space to other days. Cancel it and ask them to book again.
- It does not keep a refundable caution fee. The deposit is part of the price.
- It does not charge for late or broken things.
- It does not tell ticket holders when you change or cancel an event.

## Questions people ask

**Can someone use the same ticket twice?**
No. The second time, Taskiem says the code "is already in" and when it was used.

**A customer bought 3 tickets. Do they get 3 codes?**
Yes, one for each seat, such as AD-CX6WED-1, AD-CX6WED-2 and AD-CX6WED-3.

**Do I have to accept each ticket?**
No. Only hires and spaces wait for your answer. You can still cancel a ticket after it is paid.

**Why does a hire of 20 chairs for 2 days show as 40?**
Your order list counts each chair for each day. The customer's page shows 20.

**Can I ask for a different deposit?**
No. It is half for a hire and a space.

**What if a customer pays the first instalment only?**
They are enrolled and are asked for the rest after 30 days. Taskiem does not take their place away by itself. Speak to them.

**Can people pay cash at the door for an event?**
Not through the ticket form. It is paid when bought.

## Related

- More pages (`shop/more-pages`): to make, turn on and remove these pages, and to change items.
- Payment on a form (`shop/form-payments`): how customers pay.
- Bookings (`shop/bookings`): for appointments.
- Cancelling and refunds (`orders/cancelling-and-refunds`): to give money back.
- All customer orders (`orders/all-customer-orders`): to find an order.

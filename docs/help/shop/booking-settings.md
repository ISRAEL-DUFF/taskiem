---
id: shop/booking-settings
title: Booking settings
area: shop
also_called: [booking hours, appointment hours, days off, public holiday, lunch break, how many customers at once, booking notice, how far ahead, confirm bookings automatically, set up appointments, gap between appointments]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontBookings.tsx, web/src/pages/Tables.tsx, web/src/lib/bookings.ts, web/src/App.tsx, mobile/lib/chat/bookings_page.dart, mobile/lib/chat/service_form.dart, mobile/lib/chat/table_tool.dart, mobile/lib/chat/tools.dart, api/storefront_bookings.go, api/storefront_make.go, api/storefront.go, api/whatsapp_storefront.go, api/whatsapp_bookings.go, engine/storefront/slots.go, engine/storefront/services.go, engine/publicweb/booking.go, engine/publicweb/changes.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-booking.json]
verified: 983da2648
---

# Booking settings

## What it is

This is where you say what customers can book and when: your services, your booking hours, your days off, how early and how late they may book, and if you accept each booking yourself.

Taskiem uses these to work out the free times it shows on your page.

## When to use it

- You want customers to book appointments with you.
- Your hours changed, or you want a lunch break.
- You will close for a public holiday or a trip.
- Customers book too late, too far ahead, or cancel at the last minute.
- You can serve more than one customer at the same time.

## Words you will see

- **Services**: what customers can book, such as Braids.
- **Booking hours**: the hours in which bookings can be made.
- **Period**: one stretch of time in a day, such as 09:00 to 13:00.
- **Days off**: dates with no bookings.
- **How soon**, or **Soonest a booking can start** on the phone: how much warning you need.
- **Change cut-off**, or **Change or cancel** on the phone: how late a customer may still move or cancel by themselves.
- **Buffer**: minutes kept free after each booking, to clean or to rest.
- **Capacity**: how many customers one service can take at the same time.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Bookings** at the top. The settings are below the bookings, under **Services**, **Booking hours** and **Booking rules**.
- **Phone:** tap the **Orders** tab, the round **+**, then **Booking**. Go down to **How you take bookings**.
- **Chat:** two things can be done by typing to Taskiem: `add service Haircut 30 2000` and `off 25 Dec`.

## Who can use it

An owner and an admin. Anyone else sees "You do not have access to this. An owner can give it to you, under Team." In chat they are told "Your role does not include this. Ask an owner or an admin."

The **Online shop** and **Orders** parts must be on. An owner turns them on in **Settings**, under **What your business uses**, on the web. You must have made your shop page first. See Set up your shop page (`shop/set-up-your-shop`).

Shop pages open to the public, WhatsApp and Telegram may not be on yet for every business.

## How to

### Get ready to take bookings

**On the web**

1. In the menu, under Selling, choose **Storefront**, then **Bookings** at the top.
2. Under **Services**, press **Make my services**. Type a service, the minutes it takes and its price, and press **Add**. Do this for each service.
3. Under **Booking hours**, check the hours. If your page has no opening hours, untick **Same as opening hours** and set the days yourself.
4. Under **Booking rules**, choose if you want **Confirm bookings automatically**.
5. Press **Save booking settings**.
6. Choose **Page** at the top and go down to **Forms**. On **Bookings**, press **Set up** if you see it. Tick **Show this form on your page** and press **Save**.

**On the phone**

1. Tap the **Orders** tab, the round **+**, then **Booking**.
2. Under **How you take bookings**, set **Services** and **Booking hours**.
3. The app cannot switch the booking form on. Do step 6 of the web steps in your phone's browser.

**In chat**

1. Type `add service Haircut 30 2000`: the name, the minutes, then the price. Reply `yes`.
2. Type `turn on orders` and reply `yes`. It turns on orders and bookings together. A form you set up before keeps its settings.

**What happens next:** your page shows your services with a **Book** button. Each booking comes to you to accept, unless bookings confirm by themselves.

**To undo it:** under **Forms**, untick **Show this form on your page** on **Bookings** and press **Save**. The button goes. Bookings you already have stay, and those customers can still move or cancel them.

### Set your booking hours

**On the web**

1. On the **Bookings** page, find **Booking hours**.
2. Leave **Same as opening hours** ticked to use the hours on your page. Untick it to set your own.
3. Tick each day you take bookings and set the times.
4. For a break in the day, press **Period** and set a second stretch of time.
5. Press **Save booking settings**.

**On the phone**

1. On the **Bookings** page, tap **Booking hours**.
2. Turn **Same as opening hours** off to set your own.
3. Switch on each day and type the times, such as 09:00.
4. For a break in the day, tap **Add a period**.
5. Tap **Save**.

**In chat**

You cannot set booking hours by typing. `hours mon-fri 9-6` changes the opening hours on your page. Your booking hours follow them only if they are the same as your opening hours.

**What happens next:** your page offers the new times within about a minute. Bookings you already have stay at their time, even outside the new hours. Customers are told nothing.

**To undo it:** change the hours back and save.

### Add or remove a day off

Bookings already on that day are not cancelled. Move or cancel each one yourself.

**On the web**

1. On the **Bookings** page, find **Days off**.
2. Choose the date under **Add a day off** and press **Add day off**. For a week, add each date.
3. To remove one, press the x beside it.
4. Press **Save booking settings**. Nothing changes until you do.

**On the phone**

1. On the **Bookings** page, tap **Days off**.
2. Tap **Add a day off** and choose the date. To remove one, tap **Remove** beside it.
3. Tap **Save**.

**In chat**

1. Type `off` and the day, such as `off 25 Dec`.
2. Taskiem says how many bookings are on that day. Reply `yes`.

You cannot remove a day off by typing.

**What happens next:** within about a minute, your page offers no times on that day. Customers are told nothing.

**To undo it:** remove the day and save.

### Add or remove a service

**On the web**

1. On the **Bookings** page, find **Services**.
2. To add one, type its name, the minutes it takes and its price, and press **Add**. With no price it shows as priced on the day.
3. To remove one, press **Remove** beside it and agree.

These two are saved at once. You cannot change a price or a length here. Do that in the **Services** tool in your chat with Taskiem. See Services (`shop/services`).

**On the phone**

1. On the **Bookings** page, tap **Services**. The first time, this makes your list.
2. Tap **Add a service**. Fill in the name, the minutes and the price, and tap **Add service**.
3. To change one, tap it, change it and tap **Save**. To remove it, tap **Remove this service**, then **Remove service**.

**In chat**

Type `add service Haircut 30 2000` and reply `yes`. You cannot change or remove a service by typing.

**What happens next:** customers see the change on your page. Bookings already made stay.

**To undo it:** remove a service you added. A service you removed cannot be brought back: add it again.

### Serve more than one customer at the same time

Use this when people book a time with you, such as a weekly cooking lesson. For a course with a start date, a fee and a fixed number of places, a **Classes** page is better: see `shop/events-classes-hire-and-spaces`.

Each service takes one customer at a time until you change it. You change it in the table behind your services.

**On the web**

1. In the menu, open **Build**, choose **Tables**, then **Services**.
2. Press **Edit** beside the service.
3. In **Customers at once**, type a number, such as 5, and press **Save**.
4. Go to **Storefront**, then **Bookings**. Under **Services**, press **Refresh**. If you do not, it can take 15 minutes to reach your page. The service now shows "5 at once".

**On the phone**

1. In your chat with **Taskiem**, open the tools and tap **Tables**, then **Services**.
2. Tap the service.
3. In **Customers at once (optional)**, type a number and tap **Save**. It can take 15 minutes to reach your page.

**In chat**

You cannot do this by typing.

**What happens next:** up to that many customers can book the same service at the same start time. While they have it, no other service can be booked over that time, because all your services share one calendar.

**To undo it:** empty **Customers at once** and save. On the web, press **Refresh** too.

### Keep some minutes free after each booking

**On the web**

1. In the menu, open **Build**, choose **Tables**, then **Services**.
2. Press **Add a column**. For **Name** type `free_after`, for **Type** choose **Whole number**, and press **Add**.
3. Press **Edit** beside each service, type the minutes in the new box, such as 15, and press **Save**.
4. Go to **Storefront**, then **Bookings**. Under **Services**, open **Services settings**.
5. In **Buffer column (optional)** choose the new column. Press **Save booking settings**.

**On the phone**

The app cannot change this. Use your phone's browser.

**In chat**

You cannot do this by typing.

**What happens next:** the free times are spaced further apart. A 30 minute service with 30 minutes after it is offered at 09:00, 10:00, 11:00 and so on.

**To undo it:** choose **None** in **Buffer column (optional)** and save.

### Change the booking rules

**On the web**

1. On the **Bookings** page, go down to **Booking rules**.
2. Change **How far ahead (days)**, **How soon**, **Change cut-off** or **Confirm bookings automatically**.
3. Press **Save booking settings**.

**On the phone**

1. On the **Bookings** page, tap **How far ahead**, **Soonest a booking can start** or **Change or cancel**.
2. Change it and tap **Save**.
3. **Confirm by themselves** is a switch. It saves at once.

**In chat**

You cannot change the rules by typing.

**What happens next:** the new rules are used from then on, for bookings already made too: the change cut-off counts for them. Customers are told nothing.

**To undo it:** change them back and save.

## Every setting

All of these are for an owner or an admin to change.

### Same as opening hours

- **What it does:** takes bookings in the opening hours on your page.
- **Choices:** on or off. Off, you set each day yourself.
- **Starts as:** on.
- **When you change it:** the times on your page change. Opening hours that go past midnight are left out.
- **Who can change it:** owner, admin.
- **Where:** web and phone, **Booking hours**.

### Your own booking hours

- **What it does:** says from when until when each day can be booked.
- **Choices:** each day on or off, and up to 3 periods in a day. Each period ends the same day.
- **Starts as:** a day you switch on starts as 09:00 to 17:00.
- **When you change it:** new bookings follow it. Bookings already made stay.
- **Who can change it:** owner, admin.
- **Where:** web and phone, **Booking hours**.

### Days off

- **What it does:** closes a date to bookings.
- **Choices:** any dates, up to 400.
- **Starts as:** none.
- **When you change it:** no times are offered on that date. Days that have passed stay in the list until you press **Remove past days off**. They change nothing.
- **Who can change it:** owner, admin.
- **Where:** web and phone, **Days off**. In chat, `off 25 Dec` adds one.

### How far ahead

- **What it does:** how many days ahead a customer may book.
- **Choices:** 1 to 180 days.
- **Starts as:** 30 days.
- **When you change it:** your page offers more or fewer days.
- **Who can change it:** owner, admin.
- **Where:** web, **How far ahead (days)**. Phone, **How far ahead**.

### How soon

- **What it does:** how long from now the first free time can be, so nobody books for five minutes from now.
- **Choices:** 1 minute to 168 hours, which is a week.
- **Starts as:** 2 hours.
- **When you change it:** times nearer than that are not offered.
- **Who can change it:** owner, admin.
- **Where:** web, **How soon**. Phone, **Soonest a booking can start**.

### Change cut-off

- **What it does:** how long before the start a customer can still move or cancel by themselves.
- **Choices:** 1 minute to 168 hours, which is a week.
- **Starts as:** 2 hours.
- **When you change it:** it counts for bookings already made too. After the cut-off the customer sees "Too late to change online" and must contact you. You can still move or cancel at any time.
- **Who can change it:** owner, admin.
- **Where:** web, **Change cut-off**. Phone, **Change or cancel**.

### Confirm bookings automatically

- **What it does:** accepts each new booking at once, without asking you.
- **Choices:** on or off.
- **Starts as:** off. You are asked about each booking, and it is declined if nobody answers in 24 hours.
- **When you change it:** new bookings follow it. A booking already waiting still needs your answer.
- **Who can change it:** owner, admin.
- **Where:** web, **Confirm bookings automatically**. Phone, **Confirm by themselves**.

### Services table

- **What it does:** says which of your tables holds your services. A table is a list with rows and columns that you keep in Taskiem. Most businesses never need this: **Make my services** makes the table for you.
- **Choices:** any table of yours that has a column of words and a column of numbers, or **No bookings**.
- **Starts as:** none, until you press **Make my services** or add your first service.
- **When you change it:** your page offers the services in the new table. With **No bookings**, customers can book nothing. The old table and what is in it stay.
- **Who can change it:** owner, admin.
- **Where:** web only, under **Services**: **Use a table you already have**, or **Services settings** once you have services. Then press **Save booking settings**.

### Which column holds what

- **What it does:** tells Taskiem where each thing about a service is in your table.
- **Choices:** a column for each of these:
  - **Name**, which you must choose.
  - **Duration**, which you must choose: the minutes, from 5 to 480.
  - **Price**: empty shows as priced on the day.
  - **Description**: a line about the service.
  - **Category**: groups the services on your page.
  - **Photo**: a photo of the service.
  - **Available**: a service marked no is hidden.
  - **Capacity**: how many customers at once. Empty means one.
  - **Buffer**: minutes kept free after each booking.
  - **Sort**: the order on your page. Without it, they are in order of name.
- **Starts as:** name, price, duration and capacity are chosen for you in a list Taskiem made. The others are **None**.
- **When you change it:** your page changes once you save.
- **Who can change it:** owner, admin.
- **Where:** web only, **Services settings**.

## Messages it sends

Changing a setting sends nothing to customers. The messages about a booking itself are in Bookings (`shop/bookings`).

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Your page has no opening hours, so no times can be booked." | Untick **Same as opening hours** and set the days, or give your page opening hours. |
| "Open at least one day for bookings, or use your opening hours." | Tick a day, or tick **Same as opening hours**. |
| "Booking hours on Wednesday must end after they start, the same day." | Make the end later than the start. For hours past midnight, stop at 23:59. |
| "Two booking periods on Monday overlap. Give them times that do not cross" | Change one of them, so that the first ends before the next starts. |
| "Give Monday's start and end times." | Fill in both times, or remove that period. |
| "How far ahead is 1 to 180 days." | Type a number from 1 to 180, or leave it empty for 30. |
| "How soon is at least 1 minute; leave it empty for 2 hours." | Type 1 or more, or leave it empty. |
| "How soon is at most a week (168 hours)." or "The change cut-off is at most a week (168 hours)." | Type a shorter time. |
| "Say how long it takes in minutes, from 5 to 480." | Type the minutes as a number from 5 to 480. |
| "Write it like add service Haircut 30 2000: the name, the minutes it takes, then the price." | Type all three in that order. The minutes must be from 5 to 480. |
| **Save booking settings** is grey | Nothing has changed, or there is a mistake. Read the words above the button. |
| "Saved. Bookings show on your page once you publish it and switch on the booking form." | Your page is not live yet, or the booking form is off. Do both on **Storefront**, **Page**. |
| "choose the services table before taking bookings" when you turn the form on | Add your services first. |
| You see "Unsaved changes" | Press **Save booking settings**. |
| Customers see "There are no free times in the next 30 days." | Check your booking hours, your days off, and that the service fits in one period. A 3 hour service cannot fit in a 2 hour period. |
| A service is there twice | It was added twice. Remove one. |

## What it does not do

- It has no separate calendar for each member of staff, chair or room. A booking for one service closes that time for all the others.
- It does not repeat days off each year. Add each date.
- It does not let you choose the start times one by one. The first time is when a period opens. The next ones follow after the length of the service plus its buffer.
- It does not change the reminders. Customers are reminded a day before and 2 hours before.
- It does not set when customers pay. See Payment on a form (`shop/form-payments`).

## Questions people ask

**How do I take a lunch break off every day?** Set two periods, such as 09:00 to 13:00 and 14:00 to 18:00.

**Can two customers book me at the same time?** Only for the same service, at the same start, if you put more than 1 in **Customers at once**.

**I have three stylists. Can each have a calendar?** No. You can let 3 customers take the same service at the same time, but not different services.

**Why is 10:15 not offered?** Times start when your period opens and go up by the length of the service. A 30 minute service from 09:00 gives 09:00, 09:30, 10:00.

**I changed my hours. What happens to old bookings?** They stay. Move or cancel them yourself.

**Can I stop all bookings for now?** Switch the booking form off under **Storefront**, **Page**, **Forms**.

**Can my cashier change the hours?** No. Only an owner or an admin.

## Related

- Bookings (`shop/bookings`): seeing, accepting, moving and cancelling them.
- Services (`shop/services`): changing the price or length of a service.
- Payment on a form (`shop/form-payments`): asking for a deposit or the full price.
- Order forms (`shop/order-forms`): switching the booking form on, and its button.
- Set up your shop page (`shop/set-up-your-shop`): opening hours and putting your page online.

---
id: shop/services
title: Services
area: shop
also_called: [appointments, haircut, braids, make-up, add service, service price, how long a service takes, duration, sell my time, booking menu]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/ChatToolForms.tsx, web/src/pages/ChatTools.tsx, web/src/pages/StorefrontBookings.tsx, web/src/lib/tools.ts, web/src/lib/bookings.ts, web/src/lib/storefront.ts, mobile/lib/chat/service_form.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/chat/bookings_page.dart, api/whatsapp_storefront.go, api/chat_publish.go, api/chat_actions.go, engine/access/access.go, engine/publicweb/templates/kitchen/storefront.html, engine/lang/messages/en.json]
verified: 498722b4b
---

# Services

## What it is

A service is your time that customers can book: a haircut, a dress fitting, a cooking class. Each one has a name, how many minutes it takes, and a price. Customers choose a service on your shop page and pick a free time.

Services are kept apart from products. A product is a thing you hand over. A service has a time.

## When to use it

- You take appointments and want customers to book them by themselves.
- A price or the time a service takes has changed.
- You have stopped offering a service.

## Words you will see

- **Services**: the list of what customers can book.
- **Takes**: how long the service lasts, in minutes.
- **On your page**: the services customers can see now.
- **Price on the day**: the service has no price yet. You tell the customer the price when they come.

## Where to find it

- **Web:** open **Chat** in the menu, then **Taskiem**. Type `/` and choose **Services**. The full page is **Storefront**, then the **Bookings** tab, under **Services**.
- **Phone:** in your chat with Taskiem, tap the tools button beside the message box, move to the next page of tools, and tap **Services**.
- **Chat:** type `/services` to open the tool. To add one straight away, type `add service Haircut 30 2000`.

## Who can use it

Only an owner or an admin sees the **Services** tool and can change services. Everyone else does not have the tool, and typing `add service` answers "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

The **Online shop** and **Orders** parts must be on. An owner turns them on, on the web, in **Settings**, **What your business uses**. A shop page open to the public, WhatsApp and Telegram may not be on yet for every business.

## How to

### Add a service

Adding a service by typing in chat also publishes any other change you saved to your shop page and had not published. If you have a change you are not ready to show, add the service on the web or the phone.

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Services**.
2. Press **Add service**.
3. Type the **Name**, set **Takes** to the number of minutes, and type the **Price**.
4. Press **Add service**.

If you read "Services are not set up yet", press **Open services**. On the page that opens, press **Make my services**, then add the service there.

**On the phone**

1. In your chat with Taskiem, open the tools and tap **Services**.
2. Tap **Add service**.
3. Type the **Name**. Type the minutes, or tap **30 min**, **1 hour**, **1 hour 30** or **2 hours**. Type the **Price**.
4. Tap **Add service**.

**In chat**

1. Type `add service`, the name, the minutes and the price: `add service Haircut 30 2000`.
2. Taskiem asks "Add this service?" and shows "Haircut, 30 minutes, ₦2,000". Reply `yes`.

The first service you add this way starts your list.

**What happens next:** the service is on your list. Customers can book it once your booking form is on. In chat you read "Added the service Haircut. Customers can book it once bookings are on: reply turn on orders." You can reply `turn on orders`: it turns on orders and bookings together, and a form you set up before keeps its settings. To turn on bookings only, use the web: choose **Storefront**, go down to **Forms**, find **Bookings**, press **Set up** if you see it, tick **Show this form on your page** and press **Save**. Customers are not told.

**To undo it:** remove the service.

### Change a service

**On the web**

1. Open the **Services** tool in your chat with Taskiem and press the service.
2. Change the **Name**, **Takes** or **Price**.
3. Press **Save**.

If you empty the price, the service has none and shows as priced on the day.

**On the phone**

1. In your chat with Taskiem, open the **Services** tool and tap the service.
2. Change the name, the minutes or the price.
3. Tap **Save**. If you empty the price, the service has none and shows as priced on the day.

**In chat**

You cannot change a service by typing. Type `/services` and change it in the tool.

**What happens next:** new bookings use the new time and price. Customers who already booked are not told.

**To undo it:** change it back in the same place.

### Remove a service

**On the web**

1. Open the **Services** tool in your chat with Taskiem and press the service.
2. Press **Remove this service**, then **Remove**.

**On the phone**

1. In your chat with Taskiem, open the **Services** tool and tap the service.
2. Tap **Remove this service**, then **Remove service**.

**In chat**

You cannot remove a service by typing. Type `/services` and remove it in the tool.

**What happens next:** customers can no longer book it. Bookings you already have stay. If you will not do them, cancel each one yourself.

**To undo it:** it cannot be brought back. Add it again.

### Find a service

**On the web**

1. Open the **Services** tool in your chat with Taskiem.
2. Type in **Search services**.

**On the phone**

1. In your chat with Taskiem, open the **Services** tool.
2. Type in the search box.

**In chat**

Type `/services` to open the tool, then search there.

**What happens next:** the list shows only what matches, with the price and minutes of each.

**To undo it:** clear the search box.

### Book a service (for customers)

You do not need a Taskiem account.

**On the web**

1. Open the business's page and find **Services**.
2. Press **Book** beside the one you want.
3. Pick a free time, fill in your name and phone number, and send it.

If there is no **Book** button, the business is not taking bookings on its page now.

**On the phone**

Open the business's link in your phone's browser and do the same.

**In chat**

Write to the business and ask for a time.

**What happens next:** the business gets your booking.

**To undo it:** move or cancel it from your booking's page, or write to the business.

## Every setting

### Takes

- **What it does:** says how long the service lasts. Taskiem uses it to work out which times are free.
- **Choices:** 5 to 480 minutes, which is 8 hours.
- **Starts as:** 30 minutes in the tool.
- **When you change it:** new bookings use the new length. Bookings you already have do not move.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the **Services** tool. In chat, only when you add the service.

### Price

- **What it does:** tells customers what the service costs.
- **Choices:** an amount in naira. In the tool you can leave it empty when you add a service, and it shows as priced on the day.
- **Starts as:** empty.
- **When you change it:** new bookings show the new price.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the **Services** tool. In chat, only when you add the service, and then a price is needed.

## Messages it sends

None to customers. A short line about what you did appears in your own chat with Taskiem.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Services are not set up yet" | You have no list of services. | Press **Open services**, then **Make my services** on the web. Or type `add service Haircut 30 2000`. |
| "Say how long it takes in minutes, from 5 to 480." | The minutes are missing, too few or too many. | Type a number from 5 to 480. |
| "Write the price as a number of naira, such as 1500." | The price has letters in it. | Type numbers only. |
| "… is in your services already" or "… is already in your services" | You have a service with that name. | Change that one, or use another name. |
| "Give the item a name." | The name is empty. | Type a name. |
| "Write it like add service Haircut 30 2000: the name, the minutes it takes, then the price." | Something is missing or in the wrong order. | Type the name first, then minutes, then price. |
| You added a service and customers cannot book it | Your booking form is off, or your page is not live. | Turn bookings on. See Booking settings. |
| "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | Only an owner or an admin can add services. | Ask one of them. |
| "Ada's Kitchen has no page yet. Reply make my page to set one up." | You have no shop page. | Type `make my page`. |
| The **Services** tool says "Could not load" | The **Online shop** part is off. It needs **Orders** on too. | An owner turns it on in **Settings**, **What your business uses**. |

## What it does not do

- It does not set your booking hours, days off, or how many customers you can serve at once. That is in Booking settings.
- It cannot change or remove a service by typing.
- It cannot clear a price once a service has one. Remove the service and add it again without a price.
- It does not hold extras to choose from, such as products can.

## Questions people ask

**What is the difference between a product and a service?** A customer orders a product and books a time for a service.

**Can I add a service that takes two days?** No. The longest is 480 minutes, which is 8 hours.

**Will my customers know that a price changed?** No. Taskiem does not tell them.

**What happens to bookings when I remove a service?** They stay. Cancel each one yourself if you will not do it.

## Related

- Bookings (`shop/bookings`): see, move and cancel what customers booked.
- Booking settings (`shop/booking-settings`): your hours, days off, and turning bookings on.
- Products (`shop/products`): things you sell and hand over.
- Set up your shop (`shop/set-up-your-shop`): make your page and put it online.

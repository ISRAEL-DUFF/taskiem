---
id: orders/places
title: Places you sell from
area: orders
also_called: [branches, shops, outlets, locations, kitchens, pickup points, pickup address, collection address, staff by place, main place, which branch gets the order]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/OrderPlaces.tsx, web/src/lib/orderPlaces.ts, web/src/pages/OrderSettings.tsx, web/src/lib/orderSettings.ts, web/src/pages/PickupAddress.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatPageOrderCard.tsx, web/src/pages/StorefrontForms.tsx, web/src/pages/Storefront.tsx, web/src/lib/storefront.ts, web/src/pages/PersonTools.tsx, web/src/pages/OrderQueue.tsx, web/src/App.tsx, mobile/lib/chat/order_places.dart, mobile/lib/chat/orders_settings.dart, mobile/lib/chat/pickup_address.dart, mobile/lib/chat/discover_settings.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/page_order_card.dart, mobile/lib/chat/basket.dart, mobile/lib/chat/checkout_look.dart, mobile/lib/chat/my_chat_tools.dart, mobile/lib/chat/order_sheet.dart, web/src/pages/StorefrontOrders.tsx, api/order_places.go, api/order_auto_accept.go, api/pickup_from.go, api/order_drafts_places.go, api/order_queue.go, api/order_card.go, api/order_days.go, api/customer_door_tools.go, engine/orderqueue/orderqueue.go, engine/publicweb/pickups.go, engine/publicweb/forms.go, engine/storefront/model.go, engine/storefront/actions.go, engine/access/access.go, engine/lang/messages/en.json, engine/db/migrations/01509_order_stages.sql, engine/db/migrations/01521_places_fixes.sql, engine/db/migrations/01840_pickup_from.sql]
verified: 498722b4b
---

# Places you sell from

## What it is

A place is a shop, a kitchen or a pickup point where you make orders and hand them over. Every business starts with one, its main place. If you have a branch, you add it as another place.

With two or more places, each new order goes to the right one, customers choose where to collect, and staff can see only the orders of the places they work at.

## When to use it

- You have opened a second shop, and its orders should not mix with the first.
- Customers should choose whether to collect at Ikeja or at Lekki.
- The Lekki kitchen should get every delivery to Lekki and Ajah.
- Your cashier at one branch should not see the other branch's orders.
- A branch has closed for good.
- Customers keep asking where to collect their order.

## Words you will see

- **Place**: a shop, kitchen or pickup point of yours.
- **Main** on the web, **Main place** on the phone: your first place. Orders that no other place takes go there. It cannot be closed.
- **Pickup here**: customers can collect their orders at this place.
- **Delivery only**: customers cannot collect at this place.
- **Pickup**: the customer comes to collect the order.
- **Delivery area**: a part of town you deliver to, such as Yaba, with its delivery fee.
- **Staff by place**: the list of who sees which place's orders.
- **How it runs**: the part of a place's page with its own switches.
- **Where customers collect**: the box where you give your pickup address.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**, then **Settings**. **Places** is the first part of the page.
- **Phone:** tap the **Orders** tab, then the gear, then **Places**.
- **Chat:** you cannot manage places in chat. You can give your pickup address there, when your chat with Taskiem shows **Where do customers collect?** or an order shows **Add address**.

## Who can use it

An owner and an admin can add, change and close places, choose who works where, and give the pickup address. So can anyone given a role of your own making that includes managing the shop.

A shift manager and a cashier cannot. If they open the page on the web, they read "Only an owner or a manager can change your places." They can be limited to some places, and then they see only those places' orders, on the Orders page and in chat.

Customers do not need an account to choose where to collect on your shop page. They need one to order in the Taskiem app.

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**. Your shop page, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### Add a place

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Places**, press **Add a place**.
3. Type its **Name**, such as Lekki shop, up to 60 letters. Two places cannot have the same name.
4. Type its **Address**. Customers who collect there see it.
5. Leave **Customers can pick up here** on if customers can collect there. Turn it off for a kitchen that only sends out deliveries.
6. Under **Delivery areas it serves**, press each area this place delivers to.
7. To give it hours of its own, press **Set its own hours** and fill them in. If you do not, it uses your shop's hours.
8. Press **Add the place**. You are back on Orders settings, with the new place in the list.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**.
2. Tap **Add a place**.
3. Type its **Name**, up to 60 letters, and its **Address**.
4. Leave **Customers can pick up here** on, or turn it off.
5. Under **Delivery areas it serves**, tap each area this place delivers to.
6. To give it hours of its own, tap **Your shop's hours**, set them, and tap **Save**.
7. Tap **Add this place**. You see the name and "added", such as "Lekki shop added".

**In chat**

You cannot add a place in chat. Use the web or the phone.

**What happens next:** new orders can go to the new place at once. Orders already in stay where they are. If customers can collect at two or more places, they now have to choose one when they order. On the Orders page you can choose to see one place or all places.

**To undo it:** close the place.

### Change a place

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Places**, press the place.
3. Change its name, address, pickup, delivery areas or hours.
4. Press **Save**. You see "Saved". The two switches under **How it runs** are saved at once and do not need **Save**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**.
2. Tap the place.
3. Change what you want.
4. Tap **Save**. You see "Saved". The two switches under **How it runs** are saved at once.

**In chat**

You cannot change a place in chat, except to give a missing pickup address.

**What happens next:** new orders follow the change. Orders already at a place stay there. Customers are not told about a new address or new hours.

**To undo it:** change it back and save again.

### Set a place's opening hours

These hours are for customers to read when they choose where to collect in the Taskiem app. They do not stop orders. A customer can still order for a place that is closed at that time.

**On the web**

1. In the menu, choose **Orders**, then **Settings**, then press the place.
2. Under **Opening hours**, press **Set its own hours**.
3. Tick each day the place is open, and set when it opens and closes.
4. For a day with a break, press **Opening** on that day to add a second time. A day can have up to three.
5. To copy Monday to another weekday, press **Same as Monday** on that day.
6. Press **Save**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**, then the place.
2. Under **Opening hours**, tap **Your shop's hours**, or the hours it has now.
3. Turn on each day the place is open, and type its times, such as 09:00 to 18:00. Turn on at least one day.
4. For a day with a break, tap **Add an opening**.
5. Tap **Save** to close the hours.
6. Tap **Save** on the place's page. The hours are not kept until you do.

**In chat**

You cannot set hours in chat. Use the web or the phone.

**What happens next:** customers who collect there see the place's own hours in the Taskiem app, instead of your shop's.

**To undo it:** on the web press **Use the shop's hours**, or on the phone tap **Use your shop's hours**. Then press or tap **Save**.

### Put your places in order

The order matters when two places serve the same delivery area. The one higher in the list gets the orders. Your main place always stays first, so it cannot be moved, and nothing can go above it.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Places**, press **Put in order**. You see it only when you have two or more places.
3. Press **Up** or **Down** beside a place. Each move is saved at once.
4. Press **Done**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**.
2. Tap **Reorder**.
3. Tap the up or down arrow beside a place.
4. Tap **Done**. You see "Places put in order". To leave them as they were, tap **Cancel**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** new deliveries to a shared area go to the first place that serves it. Orders already in stay where they are.

**To undo it:** move the places back.

### Choose who sees which place's orders

You need two or more places. Owners, admins and others who manage the shop always see every place, so they cannot be limited.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Places**, choose **Staff by place**.
3. Press **Change places** beside the person.
4. Tick the places they work at. For every place, tick **All places**.
5. Press **Save**. You see their name and places, such as "Tunde: Lekki shop".

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**.
2. Tap **Staff by place**.
3. Tap the person.
4. Tap the places they work at, or **All places**.
5. Tap **Save**. You see their name and places.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** from now on the Orders page, its counts and the person's alerts show those places only. If they open another place's order, they read "that place's orders are not yours to work". This does not limit everything in the chat with Taskiem, so do not rely on it to keep a branch's orders private.

**To undo it:** choose **All places** for them.

### Close a place

Closing cannot be undone. Its open orders move to your main place. Customers with an accepted order to collect there are sent your main place's address, so make sure it is right first. The box reminds you of this.

**On the web**

1. In the menu, choose **Orders**, then **Settings**, then press the place.
2. At the bottom, press **Close this place**. A box asks, for example, "Close Lekki shop?"
3. Press **Close the place**. To stop, press **Cancel**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**, then the place.
2. Tap **Close this place**. The phone asks, for example, "Close Lekki shop?"
3. Tap **Close it**. You see the name and "closed". To stop, tap **Keep it open**.

**In chat**

You cannot close a place in chat. Use the web or the phone.

**What happens next:** the place goes from your list, and customers can no longer choose it. Its open orders are now at your main place. Each customer with an accepted order to collect there is told where to collect it now, if your main place has an address. Staff who worked only there now see your main place's orders.

**To undo it:** a closed place cannot be opened again. You can add a new place with the same name and address, but the orders stay at your main place, and customers who were told to go there are not told again.

### Give the address where customers collect

This is for a business with one place that has given no address. If customers are already waiting to collect, saving it sends each of them a message. You cannot take that message back, so check the address first.

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Places**, press your place, type its **Address** and press **Save**. This does not send a message to anyone.

You can also type it in your order form: **Storefront**, then **Fronts**, then your page, then **Where do they collect?** under **How customers get their order**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Places**.
2. Tap your place, type its **Address** and tap **Save**. This does not send a message to anyone.

**In chat**

1. Open your chat with Taskiem, on the web or the phone. If customers can collect but cannot see an address, there is a card, **Where do customers collect?**
2. Press **Add the address**. If you closed that card, press **Add address** on an order whose customer does not know where to collect.
3. Type the address, up to 300 letters.
4. Press **Save**. If customers are waiting to collect, the button says how many will be told, such as **Save and tell 6 customers**.

**What happens next:** customers see the address before they order. From the chat you see, for example, "Address saved. 6 customers told where to collect". Each of them gets a message such as "Collect your order AD-2YPQNP from Ada's Kitchen, 14 Allen Avenue, Ikeja."

**To undo it:** change the address on the place's page. Customers who were already told are not told again, so call them if the first address was wrong.

### Choose where to collect your order, as a customer

You choose only when the business has two or more places where you can collect. With one, you are shown where it is.

**On the web**

1. On the business's shop page, add what you want and go to **Checkout**.
2. Choose **Pickup**.
3. Under **Pick up from**, open **Choose where** and pick a shop.
4. Fill in your details and press **Send order**.

**On the phone**

1. In the Taskiem app, open your chat with the business and choose what you want.
2. When you check your order, choose **Pickup**.
3. Under **Pick up from**, tap a shop. You see its address and hours.
4. Tap **Place order**.

**In chat**

1. When the business sends you an order to confirm, it asks "Which shop will you pick up from?" and lists its shops with numbers.
2. Tap the shop's button if there is one, or reply with its number or its name. Your answer also says yes to the order.

**What happens next:** your order goes to that shop.

**To undo it:** you cannot change the shop yourself after you order. Ask the business. They can move your order to another of their places.

## Every setting

### Name

- **What it does:** says what the place is called, for your staff and for customers who collect there.
- **Choices:** 1 to 60 letters.
- **Starts as:** empty for a new place. Your first place is called Main. Customers never see "Main": they see your business's name instead.
- **When you change it:** it changes everywhere at once.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page.

### Address

- **What it does:** tells customers where to collect.
- **Choices:** up to 200 letters on the place's page, or 300 from your chat with Taskiem. You can leave it empty.
- **Starts as:** empty. While your main place has none, customers see the address on your shop page, if it has one.
- **When you change it:** customers see the new one at once. Those who ordered before are not sent a message.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page. A missing one can also be given in chat, and on the web in your order form.

### Customers can pick up here

- **What it does:** offers this place to customers who want to collect.
- **Choices:** on or off.
- **Starts as:** on for a place you add. If no place has it on, customers collect at your main place.
- **When you change it:** new customers can or cannot choose this place. Orders already in do not change. Whether your shop offers pickup at all is set in your order form, not here.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page.

### Delivery areas it serves

- **What it does:** sends deliveries to those areas to this place.
- **Choices:** any of your shop's delivery areas, up to 60. You make the areas and their fees in your order form on the web: **Storefront**, then **Fronts**, then your page, then **Areas you deliver to**.
- **Starts as:** none.
- **When you change it:** new deliveries follow it. If two places serve one area, the first in your list gets the order, and your main place is always first. If no place serves the area, your main place gets it.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page.

### Opening hours

- **What it does:** shows customers in the Taskiem app when this place is open. It does not stop orders.
- **Choices:** your shop's hours, or hours of its own, with up to three openings a day. On the web you can also write a note of up to 120 letters, such as "Closed on public holidays".
- **Starts as:** your shop's hours.
- **When you change it:** customers see the new hours at once. The hours on your shop page do not change.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page.

### Accept orders by itself

- **What it does:** accepts orders at this place, from customers and from businesses you are connected to, without anyone pressing Accept. A business's order still waits when it goes over the limit you gave them, suggests another price, has an item with no price, or asks for more than you have left.
- **Choices:** on or off, for each place.
- **Starts as:** off.
- **When you change it:** it is saved at once. Turning it on also accepts the orders already waiting at this place, and their customers are told. That cannot be undone.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page under **How it runs**. On the web it is also on Orders settings, under **Auto-accept**.

### Show customers the usual wait

- **What it does:** shows customers who ordered in the Taskiem app how long this place's orders usually take, such as "Usually ready in about 40 minutes".
- **Choices:** on or off, for each place.
- **Starts as:** off.
- **When you change it:** it is saved at once. Nothing shows until at least 5 of this place's orders became ready in the last 30 days.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** web and phone, on the place's page under **How it runs**. On the web it is also on Orders settings, under **Customers**.

### Staff by place

- **What it does:** limits a member of staff to some places. On the Orders page they see only those places' orders and counts, and they get only those places' alerts.
- **Choices:** all places, or any of your places.
- **Starts as:** all places, for everyone.
- **When you change it:** it counts at once, on the Orders page, in its counts and in alerts. This does not limit everything in the chat with Taskiem, so do not rely on it to keep a branch's orders private.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop. Those people cannot be limited themselves.
- **Where:** web and phone, once you have two places.

## Messages it sends

- **When you give a missing pickup address from your chat with Taskiem**, each customer with an accepted order to collect, who had been given no address, is told where to go. The button says how many before you press it. Someone who ordered in the Taskiem app is told in their chat with you. Someone who ordered on your page is told by email if they gave one, and by text message if not.
- **When an order to collect is ready**, the message says the place's name and address.
- **When you turn on "Accept orders by itself"**, customers whose orders were waiting at that place are told they are accepted.

- **When you close a place**, each customer with an accepted order to collect there is told your main place's address, in the same way.

Nobody is told when you add or change a place, or when you change who works where. There is no setting to turn off the messages above.

## If something goes wrong

### I can't see Places

- There is no **Settings** on the Orders page, or no gear on the phone: your role does not include managing the shop. Ask an owner or an admin.
- "Only an owner or a manager can change your places.": the same. Here "a manager" means an admin, or a role that manages the shop. A shift manager is not one.
- "Orders is not turned on for your business.": an owner turns it on in Settings, under **What your business uses**.

### Taskiem will not save the place

| What it says | What to do |
| --- | --- |
| "Give the place a name." | Type a name. |
| "A place's name is 1 to 60 characters." | Make the name shorter. |
| "An address is at most 300 characters." | Make the address shorter. |
| An area "is not one of your shop's delivery areas" | That area was taken off your order form. On the web, press the area to take it off the place, then save. |
| "You already have a place called" and the name | Another of your places has that name. Choose one that your staff and customers can tell apart, such as its street. |
| "At most 50 places." | You have 50 places. Close one first. |
| "Give Monday's opening and closing times.", or another day | Fill in both times for that day, or untick it. |
| "Monday opens and closes at the same time.", or another day | Change one of the two times. |
| "Open at least one day." (phone) | Turn on a day, or use your shop's hours. |
| "Opening hours are times like 08:00 to 18:30" (phone) | Type each time with four numbers, such as 08:00. |

### I cannot press Up on a place

It is just below your main place, and the main place always stays first. Only the other places can change their order.

### I can't close a place

Your main place cannot be closed, so its page has no button for it. Change its name and address instead. If another place should be the first one, give the main place the name and address of that shop.

### Place not found

Someone closed the place. Go back to Orders settings to see the places you have.

### My shop has no delivery areas yet

Make them first in your order form on the web: **Storefront**, then **Fronts**, then your page, then **Areas you deliver to**. The link on the place's page opens **Storefront**.

### An order went to the wrong place

Check which places serve the customer's area, and their order in the list. You can move the order to another place from the order's own page.

### A member of staff says orders are missing

Look at **Staff by place**. They may be limited to some places.

### Customers are not asked where to collect

They are asked only when two or more places have **Customers can pick up here** on, and your order form offers **Pickup**.

### As a customer, I cannot send my order

- "Please choose where you will pick it up.": open **Choose where** under **Pick up from** and pick a shop.
- "Choose where you'll pick it up.", in the Taskiem app: tap a shop under **Pick up from**.

## What it does not do

- It cannot make another place the main place.
- It cannot open a closed place again.
- It cannot stop orders outside a place's opening hours.
- It does not give each place its own prices, delivery fees, order steps or day end.
- It does not tell customers when a place's address changes.
- In a chat, a customer is shown at most 10 places in the list. If you have more, they can still type the name of the one they want. Buttons show only when there are three places or fewer.
- Staff by place does not limit everything in the chat with Taskiem. Do not rely on it to keep a branch's orders private.

## Questions people ask

**How do I add my second branch?** In Orders settings, under **Places**, choose **Add a place**.

**Which shop gets an order?** The shop the customer chose to collect from, or the first place in your list that serves their delivery area. Anything else goes to your main place.

**Can two branches deliver to the same area?** Yes, but the first one in your list gets all of those orders.

**Can my Lekki cashier see only Lekki orders?** Yes, on the Orders page and in alerts. Use **Staff by place**. This does not limit everything in the chat with Taskiem, so do not rely on it to keep a branch's orders private.

**Can I limit an admin to one place?** No. Owners, admins and others who manage the shop always see every place.

**What happens to open orders when I close a branch?** They move to your main place. Customers with an accepted order to collect there are sent your main place's address.

**Can I bring back a branch I closed?** No. Add it again as a new place.

**Why do customers see my business name and not "Main"?** A place still called Main is shown to customers by your business's name.

**If a branch is closed on Sunday, can people still order for it on Sunday?** Yes. A place's hours are for customers to read. They do not stop orders.

**How many places can I have?** 50.

## Related

- Orders settings (`orders/orders-settings`): the steps, the day's end, and auto-accept for a business with one place.
- The Orders page (`orders/orders-page`): seeing one place's orders or all of them.
- Moving an order on (`orders/moving-an-order-on`): sending an order to another place.
- What customers are told (`orders/what-customers-are-told`): the message when an order is ready to collect.
- Accepting and declining orders (`orders/accepting-and-declining`): answering the orders that wait at a place.

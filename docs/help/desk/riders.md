---
id: desk/riders
title: Riders
area: desk
also_called: [dispatch riders, delivery man, delivery men, bike man, okada man, despatch, add a rider, add my driver, rider link, rider not getting deliveries, rider on leave, remove a rider, delivery fee for rider, who is free to deliver]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [storefront]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontRiders.tsx, web/src/lib/riders.ts, web/src/pages/Storefront.tsx, web/src/pages/OrderQueue.tsx, web/src/App.tsx, mobile/lib/chat/riders_page.dart, mobile/lib/chat/order_pickers.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/alerts.dart, api/riders.go, api/whatsapp_riders.go, api/chat_actions.go, api/chat_briefing.go, api/server.go, engine/riders/riders.go, engine/dispatch/dispatch.go, engine/lang/messages/en.json, engine/access/access.go]
verified: bdc756d52
---

# Riders

## What it is

Riders are the people who carry your orders to your customers. You keep each one in Taskiem with their name, phone number, the areas they cover and what you pay them for a delivery.

A rider does not need a Taskiem account. They get a link by SMS. When they tap it, your deliveries come to them on WhatsApp or Telegram, and they answer there.

The Riders page shows who is free, who is busy and who is off.

## When to use it

- Somebody new will deliver for you.
- You want to know who is free now.
- A rider says they get nothing from you.
- A rider is travelling, or has stopped working for you.
- You want to change what you pay a rider for each delivery.

## Words you will see

- **Free**: can take a delivery now.
- **Link not tapped**: the rider has not opened the link in the SMS, so they cannot accept a delivery yet.
- **Busy**: is out with a delivery, or said they are busy. It can be a delivery for another business. You are never told which business.
- **Busy till 15:00**: the rider said when they will be free.
- **Off**: the rider said they are not working.
- **On leave**: you set this. You keep the rider, but offer them nothing.
- **Retired**: no longer your rider.
- **By SMS until they tap the link**: the rider has not opened the link yet, so they cannot accept a delivery.
- **On WhatsApp** or **On Telegram**: the rider opened the link and can answer.
- **Not answering offers today**: the rider left three offers unanswered in one day. They are passed over until they answer something.
- **Rated 4.5 of 5**: what customers gave their deliveries.

## Where to find it

- **Web:** in the menu, choose **Storefront**, then the **Riders** tab. If you have no **Storefront** in your menu, choose **Orders**, then **All customer orders**, then **Riders**.
- **Phone:** in your chat with Taskiem, tap **Deliveries** in the morning summary, then **Riders**. Or, while you give an order to a rider, tap **Add a rider**. The Riders page opens.
- **Chat:** type `riders`, or `help riders` for every button about riders.

The phone app has no button for Riders in its tabs.

## Who can use it

- **Owners and admins** see everything here and can add, change and retire riders.
- **Shift managers and cashiers** can see the riders, their areas and who is free. They see only the last four digits of a phone number, and not the fee or the link. The buttons to add, change and retire are not on their page. In chat, `riders` and `add rider` answer "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." They can type `rider Musa` to ask about one rider.
- **Sales people** and other roles do not see riders.

Riders belong to the **Online shop** part. An owner turns it on in **Settings**, **What your business uses**. They do not need the **E-commerce** part.

Text messages, WhatsApp and Telegram may not be on yet for every business.

## How to

### See who is free

**On the web**

1. Open **Storefront**, then **Riders**.
2. Look at the word beside each name: **Free**, **Link not tapped**, **Busy**, **Off** or **On leave**.

**On the phone**

1. Open **Riders**. The top shows how many are free and how many are out, then each rider's face with how they stand.

**In chat**

1. Type `riders` for all of them, `free riders` for those who can go now, or `rider Musa` for one.

**What happens next:** nothing changes, and no rider is told that you looked. `rider Musa` also says which of your orders Musa has now.

**To undo it:** there is nothing to undo.

### Add a rider

The rider gets a text message as soon as you add them, so check the number first. It cannot be changed later.

**On the web**

1. Open **Riders** and press **Add a rider**.
2. Type the **Name** and the **Mobile number**. If you have saved them in Taskiem, press **Saved** to fill these in.
3. Tick the **Areas they cover**. Leave them all empty if the rider goes everywhere.
4. Type the **Fee per delivery (₦)**, or leave it empty.
5. Press **Add the rider**.

**On the phone**

1. Open **Riders** and tap **+** at the top.
2. Fill in **Name**, **Mobile number**, **Areas they cover** and **Fee per delivery**.
3. Tap **Add the rider**.

**In chat**

1. Type `add rider`, the name, the number, then the areas if you want: `add rider Musa 0803 123 4567 Ikeja`.

Chat does not ask you to confirm, and does not take the fee. Set the fee on the web or the phone.

**What happens next:** the rider gets this text: "You were added as a rider for Ada's Kitchen. Tap to get their deliveries on WhatsApp:" and the link. They tap it and send the message that is ready there. After that they show as **On WhatsApp** and can take deliveries.

If the rider's number belongs to a business on Taskiem, that business is also asked to link with yours. Once linked, your deliveries reach them inside Taskiem.

**To undo it:** retire the rider. The text message cannot be called back.

### Send the link again

Do this when the page still says **By SMS until they tap the link**.

**On the web**

1. Find the rider and press **Send the link again**. On a wide screen, press their name first. The rider gets another text message.

**On the phone**

1. Tap the rider, then **Send the link again**.

**In chat**

Chat cannot send it again. Share the link yourself, as the next task shows.

**What happens next:** you see "Link sent to Musa". You can send it again after 10 minutes. The button is gone once the rider has opened the link.

**To undo it:** a text message cannot be called back.

### Share the link for riders yourself

Use this when the SMS did not come. The link is the same for all your riders.

**On the web**

1. Open **Riders**. Under **The link for riders**, press **Copy**, or **Share on WhatsApp** and choose the rider.

**On the phone**

1. Open **Riders** and tap **Share** beside **The link for riders**. Choose **Copy the link** or **Share on WhatsApp**.

**In chat**

Chat does not show the link. Use the web or the phone.

**What happens next:** the rider opens the link on their own phone and sends the message that is ready. The link does not make anybody your rider. Add them first, with the number they use on WhatsApp.

**To undo it:** you do not need to. Someone who is not your rider gets no deliveries from it.

### Change a rider

**On the web**

1. Find the rider and press **Change**. On a wide screen, press their name first.
2. Change the name, the areas, the fee or **On leave**.
3. Press **Save**.

**On the phone**

1. Tap the rider, then **Change**.
2. Make the change and tap **Save**.

**In chat**

Chat cannot change a rider. Use the web or the phone.

**What happens next:** the rider is not told. A new fee counts for deliveries you offer from now on. A delivery already offered keeps its fee.

**To undo it:** change it back.

To use another phone number, retire the rider and add the new number.

### Give a rider leave

**On the web**

1. Find the rider and press **Change**. On a wide screen, press their name first.
2. Tick **On leave: keep them, but offer them nothing**, then press **Save**.

**On the phone**

1. Tap the rider, then **Change**.
2. Turn on **On leave**, then tap **Save**.

**In chat**

Chat cannot do this. The rider can send `off` from their own chat instead.

**What happens next:** the page says **On leave**. The rider is offered nothing and is not told. A delivery they already have stays with them.

**To undo it:** open **Change** again and turn **On leave** off.

### Retire a rider

Do this when somebody no longer delivers for you. Taskiem does not check whether they still hold your order or your cash. Look at that first.

**On the web**

1. Find the rider and press **Retire**. On a wide screen, press their name first.
2. Taskiem asks "Retire Musa? They are offered no more deliveries, and keep the ones they made." Agree.

**On the phone**

1. Tap the rider, then **Retire**. Tap **Retire** again, or **Keep them** to stop.

**In chat**

Chat cannot retire a rider.

If the rider still has your stock, Taskiem refuses. Take the stock back or count it on **Agents** first, then retire them.

**What happens next:** the rider leaves your list and is not told. Their past deliveries, and what you owe each other, are kept.

**To undo it:** add them again with the same number. They come back with the details you type now, and no text is sent if they already opened the link.

### See retired riders

**On the web**

1. On **Riders**, press **Show retired riders**. Press **Show current riders** to go back.

**On the phone**

1. On **Riders**, tap **Retired** at the top.

**In chat**

Chat lists only the riders you have now.

**What happens next:** you see who was retired. Nothing changes.

**To undo it:** there is nothing to undo.

## Every setting

### Name

- **What it does:** the name you, your staff and your customers see for the rider.
- **Choices:** 1 to 60 letters, without the signs < > { }.
- **Starts as:** empty.
- **When you change it:** messages to customers use the new name from then on.
- **Who can change it:** owners and admins.
- **Where:** web and phone, in **Add a rider** or **Change**. In chat, only when you add the rider.

### Mobile number

- **What it does:** where the rider gets the link, and the number your customer is given to call.
- **Choices:** a Nigerian mobile number, like 0803 123 4567. Use the one the rider has WhatsApp on.
- **Starts as:** empty.
- **When you change it:** it cannot be changed. Retire the rider and add the new number.
- **Who can change it:** owners and admins, only when they add the rider.
- **Where:** web, phone and chat, when you add the rider.

### Areas they cover

- **What it does:** decides which orders are offered to the rider when Taskiem chooses who is next. You can still give them an order to another area yourself.
- **Choices:** any of the delivery areas on your order form. If your shop has no areas, type them with commas between.
- **Starts as:** empty, which means every area.
- **When you change it:** it counts from the next offer.
- **Who can change it:** owners and admins.
- **Where:** web and phone, in **Add a rider** or **Change**. In chat, after the number when you add the rider. The phone also lists your areas and what customers pay under **Areas and fees**.

### Fee per delivery

- **What it does:** what you pay the rider for each delivery. It is not what the customer pays you for delivery.
- **Choices:** ₦0 to ₦100,000.
- **Starts as:** empty, which is ₦0. Leave it so if you pay the rider another way.
- **When you change it:** deliveries offered from now on use it.
- **Who can change it:** owners and admins.
- **Where:** web and phone, in **Add a rider** or **Change**.

### On leave

- **What it does:** keeps the rider but offers them nothing.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it works at once.
- **Who can change it:** owners and admins.
- **Where:** web and phone, in **Change**.

## Messages it sends

- **To the rider, when you add them or send the link again:** a text message with the link. A rider who already opened a link from you gets none.
- **To the rider, when they open the link:** "You're set up as a rider for Ada's Kitchen. Their deliveries will come here. Send OFF when you're not working and ON when you are."
- **To owners:** "Musa's deliveries are rated 2.5 of 5", when the last ratings fall below your mark. It comes in the bell on the web, and on WhatsApp or Telegram if the owner has that on. It comes at most once a week for a rider, and only after 3 ratings.
- **Nothing** tells a rider that you changed, gave leave to or retired them. **Nothing** goes to customers.

## If something goes wrong

- The rider says no SMS came: check the number, then share the link on WhatsApp yourself.
- The rider opened the link but still shows **By SMS until they tap the link**: they must also press send on the message in WhatsApp, from the number you added.
- The rider shows **Busy** but has nothing of yours: they may have another business's delivery, or they said they are busy.
- The rider says **Link not tapped**: press **Send the link again**, or share the link yourself. By turn, they are offered nothing until they open it.
- The rider is **Free** but gets no offers: see if they cover the area, and if the page says they are not answering offers today.

| What you see | Why | What to do |
| --- | --- | --- |
| "Enter the rider's mobile number, like 0803 123 4567." or "is not a mobile number Taskiem can reach" | The number is wrong or not a mobile number. | Type it again. |
| "Musa (+2348031234567) already rides for you" | You added this number before. | Find the rider in the list and press **Change**. |
| "Lekki is not one of your delivery areas (Yaba, Ikeja)" | The area is not on your order form. | Use one of the areas named, or add the area to your order form first. |
| "you no longer deliver to Ajah: choose the areas Musa covers now" | None of the rider's areas is on your order form any more. | Tick the areas the rider covers now, then save. |
| "The fee per delivery is an amount from ₦0 to ₦100,000." | The fee is too high, or not a number. | Type a lower amount. |
| "wait a few minutes before sending it again" | The link went less than 10 minutes ago. | Wait, or share the link yourself. |
| "a rider's phone number cannot change; retire them and add the new number" | A number stays with its rider. | Retire them and add the new number. |
| "they still have your stock with them or on its way: 12 in all. Take it back, or count it, under Desk, Agents, then retire them" | You tried to retire a rider who has your goods. | Do what it says, then retire them. |
| There is no **Add a rider** or **Change** | Your role cannot change riders. | Ask an owner or an admin. |
| "Riders need text messages, which are not set up on this Taskiem yet." | Text messages are not on yet. | Riders cannot be used until they are. |

## What it does not do

- It does not find riders for you. You add people you know.
- It does not show where a rider is on a map.
- It does not let a rider answer a delivery by SMS.
- It does not give a rider a way into your business. They see only the deliveries offered to them.
- It cannot add several riders at once from a list.

## Questions people ask

**Does my rider need the Taskiem app?** No. They need WhatsApp or Telegram.

**Can one rider work for two businesses?** Yes. Each business adds them. If they are busy or off, it counts for all of them.

**How do I remove a rider?** Press **Retire**. Taskiem keeps what they delivered.

**Can a rider be offered an order outside their areas?** Not by Taskiem's own turn. You can choose them for it yourself.

**Will the customer see the rider's number?** Yes, when the order is on its way.

**Do I have to pay riders through Taskiem?** No. Leave the fee empty and pay them your own way.

## Related

- Giving orders to riders (`desk/giving-orders-to-riders`): offer an order to a rider and follow it.
- For riders (`desk/for-riders`): what your rider does. You can send it to them.
- Paying riders (`desk/paying-riders`): their fees and bank accounts.
- Cash with riders (`desk/cash-with-riders`): the money they collected for you.
- People you message (`chat/people-you-message`): who opened your link, and stopping an old link.
- Order forms (`shop/order-forms`): your delivery areas and what customers pay.
- What your business uses (`settings/what-your-business-uses`): turning on the Online shop.

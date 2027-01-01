---
id: desk/for-riders
title: For riders
area: desk
also_called: [rider help, dispatch rider, delivery man, bike man, okada, I am a rider, how do I accept a delivery, picked up, arrived, delivered, could not deliver, customer not home, cash received, my deliveries, go off, I am busy, free or busy, availability, rider app, deliveries tab, wrong one]
for: [staff, owner]
who_can_see: [rider, owner, admin, shift_manager, cashier]
who_can_change: [rider, owner, admin, shift_manager, cashier]
needs: [storefront]
on: [web, phone, chat]
sources: [api/dispatch.go, api/voice_riders.go, api/availability.go, api/link_deliveries.go, api/auth.go, api/riders.go, engine/dispatch/dispatch.go, engine/dispatch/door.go, engine/dispatch/linked.go, engine/dispatch/proof.go, engine/dispatch/said.go, engine/lang/messages/en.json, web/src/pages/RiderDeliveries.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/ChatAvailability.tsx, web/src/lib/tools.ts, mobile/lib/chat/deliveries_tab.dart, mobile/lib/chat/availability_sheet.dart, mobile/lib/chat/order_decide.dart, mobile/lib/main.dart]
verified: bdc756d52
---

# For riders

## What it is

This page is for you if you carry orders for a business that uses Taskiem.

The business offers you a delivery in your chat. You say yes or no. Then you tell Taskiem when you pick it up, reach the door and deliver it. You do not need an account or an app. WhatsApp or Telegram is enough.

Example: Musa rides for Ada's Kitchen. He gets a message: "A delivery for you: TK-A1B2C3", with the area, the money to collect and his fee. He taps **Accept**.

Some riders have their own business on Taskiem. They can also use the web or the phone app.

## When to use it

- A business added you as its rider.
- You got a delivery and want to know what to tap.
- The customer is not there, or cannot pay.
- You are not working now and want no offers.

## Words you will see

- **Offer**: a business asks you to take a delivery. It ends at the time in the message.
- **Drop**: where the delivery goes.
- **Your fee**: what the business pays you for it.
- **The customer pays at the door**: the order is not paid yet. You must see it paid, or take the cash, before you hand it over.
- **Free**, **Busy**, **Off**: if businesses can offer you work now.
- **Held**: on the web and the phone app, a delivery you accepted and have not finished.

## Where to find it

- **Chat:** open the WhatsApp or Telegram chat where the deliveries come. Type `my deliveries` to see what you have now.
- **Web, if you have a business on Taskiem:** in the menu, choose **Orders**, then **All linked orders**. When you have deliveries, the page is called **Deliveries**.
- **Phone app, if you have a business on Taskiem:** tap the **Deliveries** tab. You see it only when **I deliver for other businesses** is on in your business's Explore card. If it is off, you see **Orders** there.

## Who can use it

- **Any rider a business added**, once they tap the link in the SMS. Before that you get only an SMS for a delivery, and you cannot answer by SMS.
- **A rider with a business on Taskiem** also sees deliveries on the web and the phone app when the business that added you is linked with yours. Your owner, admins, shift managers and cashiers can see and do them. Only your owner and admins can use **Availability**.

WhatsApp, Telegram, text messages and voice notes may not be on yet for every business.

## How to

### Start getting deliveries

**In chat**

1. Open the SMS that says "You were added as a rider for Ada's Kitchen", with the name of your business.
2. Tap the link. WhatsApp opens with a message ready.
3. Send that message. Do not change it.

**On the web**

You start from the SMS link, not from the web. If your business is linked with theirs, their deliveries also show under **Orders**, **All linked orders**.

**On the phone**

You start from the SMS link. To get the **Deliveries** tab too, open **Your business in Explore** from the three dots in **Chats**, turn on **I deliver for other businesses**, and tap **Save**.

**What happens next:** you get "You're set up as a rider for Ada's Kitchen. Their deliveries will come here. Send OFF when you're not working and ON when you are."

**To undo it:** ask the business to remove you as its rider. To stop offers for some time, send `OFF`.

### Accept or refuse a delivery

You have a few minutes, 5 unless the business changed it. The time is in the message.

**In chat**

1. Read the offer: the area, the items, what the customer pays and your fee.
2. Tap **Accept** or **Can't**. You can also type `accept` or `can't`.

**On the web**

1. Open **Deliveries** and press the one under **Offered**.
2. Press **Accept**. To refuse, press **Can't deliver**, then **Can't take it**.

**On the phone**

1. Tap **Deliveries**, then the delivery.
2. Tap **Accept**, check it, and tap **Accept delivery**. To refuse, tap **Can't take it**.

**What happens next:** when you accept, you see the customer's name, number and address. The customer is told nothing yet. When you refuse, it can go to another rider.

**To undo it:** in chat, type `can't` before you pick it up. If you have more than one, Taskiem asks which. You can also type `can't TK-A1B2C3`. The web and phone app have no button for this after you accept, so call the business. After you pick it up you cannot give it back this way.

### Say you picked it up

The customer gets a message when you do this, so tap it only when you have the goods.

**In chat**

1. Tap **Picked up**, or type `picked up`.

**On the web**

1. Open the delivery and press **Picked up**.

**On the phone**

1. Open the delivery and tap **Picked up**.

**What happens next:** the customer is told that the order is on its way, with your name and number.

**To undo it:** you cannot. Call the business.

### Deliver an order that is already paid

**In chat**

1. At the door, tap **Arrived**, or type `arrived`.
2. Hand over the goods and tap **Delivered**, or type `delivered`.
3. If Taskiem asks for a photo, take one of the goods at the door and send it in the chat.

**On the web**

1. Press **At the door**.
2. Hand over the goods and press **Delivered**. If the business wants a photo, press **Take the photo**.

**On the phone**

1. Tap **At the door**.
2. Hand over the goods and tap **Delivered**. If the business wants a photo, take it.

**What happens next:** the customer is told you are at the door, then that the order is delivered. They may be asked to rate the delivery.

**To undo it:** you cannot. If you tapped the wrong one, call the business at once.

### Collect money at the door

Do not hand over the goods before the order is paid or you have the cash.

**In chat**

1. Tap **Arrived**. If the business takes transfers with Taskiem, you get an account number to give the customer. The customer gets it by SMS too.
2. If they pay by transfer, wait for "Paid. Hand TK-A1B2C3 over and tap Delivered." Then hand it over and tap **Delivered**.
3. If they pay cash, count all of it. Tap **Cash received** and hand over the goods. That finishes the delivery, so you do not tap **Delivered**.
4. If the time on the account number has passed, tap **New number**.

**On the web**

1. Press **At the door**. The customer gets the account number by SMS. The page does not show it to you.
2. When the order is paid, press **Delivered**.
3. If they pay cash, count all of it. Press **Cash received**, and say yes. That finishes the delivery.

**On the phone**

1. Tap **At the door**. The customer gets the account number by SMS.
2. When the order is paid, tap **Delivered**.
3. If they pay cash, count all of it. Tap **Cash received**, and say yes. That finishes the delivery.

**What happens next:** the business sees that the order is paid. Cash you took is counted as cash you owe the business until you give it to them.

**To undo it:** you cannot. If you tapped **Cash received** and got no cash, call the business at once.

### Say the customer is not home

**In chat**

1. Call the customer first. Their number is in the message you got when you accepted.
2. Send a voice note that says "customer not home". There is no button for this in chat.
3. If you cannot deliver it, tap **Could not deliver**.

**On the web**

1. At the door, press **Customer not home**, then **Tell them**.

**On the phone**

1. At the door, tap **Customer not home**, and confirm.

**What happens next:** the customer gets a message that you are at the door and could not reach them, with your number. The business is told too. The delivery stays with you at the door.

**To undo it:** the message cannot be taken back. If the customer comes, go on as usual.

### Say you could not deliver

**In chat**

1. Tap **Could not deliver**, or type `could not deliver`.
2. Tap why: **Not reachable**, **Not at the address**, **No money**, **Refused the goods**, **Wants another day** or **Wrong address**. Tap it, do not type it.
3. Take the goods back to the business.

**On the web**

1. Open the delivery and press **Could not deliver**.
2. Press why, such as **The customer had no money**.
3. Take the goods back to the business.

**On the phone**

1. Open the delivery and tap **Could not deliver**.
2. Tap why, such as **The customer had no money**.
3. Take the goods back to the business.

**What happens next:** you get "TK-A1B2C3 is marked not delivered. Take it back to Ada's Kitchen; they will tell you if it goes out again." The business is told why.

**To undo it:** you cannot. The business can offer it to you again.

### See your deliveries

**In chat**

1. Type `my deliveries`. You see each one you have now, from every business you ride for, and what to send next. If you have none, you read "You have no delivery now. New ones come to you here."

**On the web**

1. Open **Deliveries**. Press **Held**, **Offered** or **Done today** to see only those.

**On the phone**

1. Tap **Deliveries**, then **Held**, **Offered** or **Done today**.

**What happens next:** nothing changes. If you have none in chat, you may get another answer, or no answer at all.

**To undo it:** there is nothing to undo.

### Say you are free, busy or off

This counts for every business you ride for.

**In chat**

| Type | What it does |
|---|---|
| `off` | No business offers you deliveries until you send `on` |
| `on` or `free` | You can be offered deliveries |
| `busy` | Busy for the rest of today |
| `busy till 3pm` | Busy until that time today |

**On the web**

1. Open **Chat**, then your chat with **Taskiem**, and press the tools button beside the message box.
2. Press **Availability**.
3. Press **Free**, **Busy** or **Off**. For a time, fill in **Busy till** first, then press **Busy**.

If **Availability** is not there, turn on **I deliver for other businesses** in **Your business in Explore**.

**On the phone**

1. Tap **Deliveries**, then the three dots, **Your availability**.
2. Tap **Free**, **Busy** or **Off**. For **Busy**, you can choose **1 hour**, **2 hours**, **Till 5pm**, **Rest of today** or **Another time**.

**What happens next:** the businesses see it when they choose a rider. A delivery you already have stays with you. While you have one, you show as busy.

**To undo it:** send `on`, or choose **Free**.

### Say your step by voice

**In chat**

1. Send a voice note with what happened: "I don pick am", "I'm at the door", "delivered", "customer not home", or "delivered, collected eighteen thousand cash".
2. If you have more than one delivery, say the order number or the area. If Taskiem asks which one, tap the answer.

**On the web**

1. Open **Deliveries**, press the microphone and say it.
2. If a question shows, press an answer, or **Type it**.

**On the phone**

1. Hold the microphone and say it.
2. If a question shows, tap an answer.

**What happens next:** it is done at once, as if you tapped it, and the customer or the business is told. If the cash you say is less than what is due, Taskiem asks you. If you say it was short, the business is told and nothing is recorded.

**To undo it:** nothing is undone by itself. In chat, reply `WRONG` within 30 minutes and the business is told, so they can correct it. On the web or phone app, use **Wrong one?** under **Said** on the delivery.

## Every setting

### Your availability

- **What it does:** says if businesses can offer you deliveries.
- **Choices:** **Free**, **Busy** until a time today, **Off**.
- **Starts as:** **Free**.
- **When you change it:** it counts at once, for every business you ride for. **Busy** ends by itself at its time. **Off** stays until you change it.
- **Who can change it:** you. If you have a business on Taskiem, its owner and admins.
- **Where:** type `on`, `off` or `busy till 3pm` in chat. Web: the Taskiem chat, tools, **Availability**. Phone app: **Deliveries**, **Your availability**.

The fee, the areas you cover and the time to answer are set by the business.

## Messages it sends

| Who gets it | When | What it says | Where |
|---|---|---|---|
| You | A business adds you | "You were added as a rider for Ada's Kitchen. Tap to get their deliveries on WhatsApp:" and a link | SMS |
| You | A delivery is offered | The area, items, what the customer pays, your fee, "Answer by 14:20" | WhatsApp or Telegram |
| You | A delivery is offered and you have not tapped your link | "A delivery for you: TK-A1B2C3", and the link to tap | SMS |
| You | You did not answer in time | "The offer of TK-A1B2C3 has passed." | Your chat |
| You | The business takes it back | "Ada's Kitchen took TK-A1B2C3 back: you don't need to deliver it." | Your chat |
| You | The customer's transfer comes in | "Paid. Hand TK-A1B2C3 over and tap Delivered." | Your chat |
| You | The business pays your fees to your bank | "Your delivery fees are paid: ₦2,000 went to your bank account." If you held their cash: "₦500 you still held for the business was taken off first." | Your chat |
| You | The business records some of the goods with you as lost | "2 × Jollof rice was recorded as lost from the stock with you. The record says you hold 10 now. If that is wrong, tell the business today." | Your chat |
| The customer | You picked it up | It is on its way, with your name and number | SMS, or the chat they ordered in |
| The customer | You are at the door | You are at the door. If they still owe, the account number | The same |
| The customer | You delivered it | It is delivered. They may be asked to rate it | The same |

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "You have no delivery that fits that now." | You typed a step that does not match what you have. | Type `my deliveries` to see the next step. |
| "Not now: the offer for TK-A1B2C3 has passed" | You answered too late. | Call the business. They can offer it to you again. |
| "Not now: TK-A1B2C3 is not paid yet: take the payment first" | You tapped **Delivered** before the money came. | Wait for the transfer, or take the cash and tap **Cash received**. |
| "Not now: TK-A1B2C3 is paid already; hand it over and tap Delivered" | You tapped **Cash received**, but it is paid. | Do not take cash. Hand it over and tap **Delivered**. |
| "Not now: TK-A1B2C3 is with you already: take it back to the business, or call them" | You typed `can't` after you picked it up. | Take it back, or call the business. |
| "Not now: TK-A1B2C3 is not yours to pick up" | The business took it back, or it is with another rider. | Call the business. |
| "Which one? Tap it, or reply with its order, like: picked up TK-A1B2C3" | You have more than one order at that step. | Tap the right order, or type the word and its number. |
| "That button no longer works." | The button is old. | Use the newest message. |
| "Sorry, that photo could not be kept. Try again in a moment." | The photo did not save. | Send it again. |
| "I didn't catch a step in that." | Your voice note was not clear. | Say it again in few words, or tap a button. |
| "That voice note could not be read: this month's voice is used up. Please type your step." | The business has no voice time left this month. | Tap the button, or type it. |
| You get only SMS | You have not tapped your link. | Tap the link in the SMS. If you lost it, ask the business to send it again. |
| No deliveries come | You may be off, or you left three offers unanswered today. | Send `on`. |

## What it does not do

- It does not let you answer by SMS. You need WhatsApp or Telegram.
- It does not show you directions on a map of its own.
- It does not give the customer's number to you before you accept.
- It does not let you change your fee.

## Questions people ask

**Do I need to download an app?**
No. WhatsApp or Telegram is enough.

**When will I get my fee?**
The business decides. You may get a message with the amount, but not for every way of paying. Ask the business if you do not know when.

**Can I ride for two businesses?**
Yes. All their deliveries come to you, and each message says which business it is from. Being off or busy counts for all of them.

**Can I have two deliveries at once?**
Yes. A business can still offer you one while you are out. Tap the buttons on the right message.

**I tapped Delivered by mistake. What now?**
Call the business. You cannot take it back.

**The customer gave me less cash. What do I do?**
Do not tap **Cash received**. Call the business before you hand over the goods.

**Somebody asks for a code or my PIN. Should I give it?**
No. Never give a PIN, a password or a code to anybody, Taskiem included. You need none of them to take a delivery.

## Related

- Riders (`desk/riders`): how a business adds you and sends your link again.
- Giving orders to riders (`desk/giving-orders-to-riders`): what the business sees and does.
- Paying riders (`desk/paying-riders`): how a business pays your fees.
- Cash with riders (`desk/cash-with-riders`): how cash you collected is counted.
- Your business's profile (`settings/business-profile`): turn on **I deliver for other businesses**.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): the same page for other orders.

---
id: desk/giving-orders-to-riders
title: Giving orders to riders
area: desk
also_called: [dispatch an order, send out an order, assign a rider, offer to a rider, choose a rider, deliveries, today's deliveries, turn on deliveries, track a delivery, take an order back, rider not answering, rider is late, no rider took the order, proof of delivery, delivery photo]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/Dispatch.tsx, web/src/lib/dispatch.ts, web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatPageOrderCard.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/TradeOrders.tsx, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/order_pickers.dart, mobile/lib/chat/page_order_card.dart, mobile/lib/chat/taskiem.dart, api/dispatch.go, api/dispatch_turn_on.go, api/whatsapp_riders.go, api/chat_order_steps.go, api/chat_actions.go, api/server.go, engine/dispatch/dispatch.go, engine/dispatch/door.go, engine/dispatch/said.go, engine/dispatch/proof.go, engine/alerts/alerts.go, engine/lang/messages/en.json, engine/access/access.go]
verified: bdc756d52
---

# Giving orders to riders

## What it is

When an order is ready to go out, you offer it to one of your riders. The rider says yes or no in their chat. Then they tell Taskiem when they pick it up, reach the door and deliver it, and you see each step.

You can offer each order yourself, or let Taskiem offer it to your free riders one after another.

Example: Ada accepts an order for Yaba. Taskiem offers it to Musa, who is free and covers Yaba. He does not answer in 5 minutes, so it goes to Kunle.

## When to use it

- A customer's order must be delivered.
- You want to know which rider has an order and how far it got.
- A rider is late, or cannot go again.
- You want orders to go to riders without you.

## Words you will see

- **Offered**: a rider was asked and has a few minutes to answer.
- **Accepted**: the rider said yes.
- **On the way**: the rider picked it up.
- **At the door**: the rider reached the customer.
- **Delivered**: done. The order is finished.
- **Said they can't** or **No answer**: that rider will not take it.
- **Offer taken back** or **Taken back**: you took it from the rider, or the rider gave it back before picking it up.
- **Could not deliver**: the rider went out but did not deliver. They still have the goods.
- **Free rider**: here, a rider who opened their link, is not off, and covers the area.

## Where to find it

- **Web, one order:** in the menu, choose **Orders**, press the order, and go to **Delivery**.
- **Web, all deliveries:** choose **Storefront**, then **Deliveries**. If you have no **Storefront**, choose **Orders**, **All customer orders**, then **Deliveries**.
- **Phone, one order:** tap the **Orders** tab, then the order.
- **Phone, all deliveries:** in your chat with Taskiem, tap **Deliveries** in the morning summary.
- **Chat:** type `deliveries`, or `help riders` for the buttons.

## Who can use it

- **Owners, admins, shift managers and cashiers** can offer an order, take it back and see deliveries.
- **Only owners and admins** can turn on deliveries and change how orders are offered. A cashier or shift manager does not see **How orders are offered**.
- Shift managers and cashiers see only the last four digits of a rider's number, and not the rider's fee.
- **Sales people** cannot do this. They only call buyers.
- If staff work at one place only, they see the orders of that place.

This needs the **Online shop** and **Orders** parts. Text messages, WhatsApp and Telegram may not be on yet for every business.

## How to

### Let Taskiem offer orders by itself

After this, every order for delivery that you confirm is offered to your riders in turn. Orders for pickup are not touched. If your order form is on the order desk, this is on already.

**On the web**

1. Open **Storefront**, then **Deliveries**.
2. Under **Offer orders to your riders by themselves**, press **Turn on deliveries**.

**On the phone**

1. Open **Deliveries**.
2. Under **Offering orders**, turn on **Riders take orders by themselves**.

**In chat**

1. Type `turn on deliveries`, then **Yes**.

**What happens next:** you see "Deliveries are on". From now on, a confirmed order goes to the first free rider. If you built your own workflow for the order form, Taskiem asks first, because yours stops being used.

**To undo it:** there is no switch to turn it off. To decide each order yourself, choose **Ask me in chat who takes it** under **How orders are offered**.

### Offer an order to the next free rider

The rider is told at once.

**On the web**

1. Open the order. Under **Delivery**, press **Offer to a free rider**.

On the order's card in your chat with Taskiem, press **Give to a rider** instead.

**On the phone**

1. Open the order and tap **Offer to a free rider**. Or tap **Give to a rider** on its card in chat, choose **Next free rider**, and tap **Give to the next free rider**.

**In chat**

1. Type `order TK-A1B2C3 to any rider`, with your order's number.

**What happens next:** you see "Offered to Musa. They have a few minutes to accept." Taskiem asks riders who cover the area and are not off, one at a time. Free riders come first, starting with the one who was offered an order longest ago. Busy riders come after them. If the rider does not answer or says no, the next one is asked. When nobody is left, the owner is told.

If riders keep some of your stock with them, only a rider who holds enough of what was ordered is asked.

When you press **Offer to a free rider**, riders who have not had this order are asked first. If there is none, one who had it before is asked again.

**To undo it:** press **Take it back**.

### Choose the rider yourself

**On the web**

1. Open the order. Under **Delivery**, press **Choose the rider**.
2. Press **Offer** beside the rider.

**On the phone**

1. Open the order and tap **Choose the rider**, then **Offer** beside the name. Or tap **Give to a rider** on the order's card, tap the rider, then **Give to Musa**.

**In chat**

1. Type `order TK-A1B2C3 to Musa`. The start of the name is enough.

**What happens next:** the rider is asked. You can choose a rider who is busy, or who does not cover the area. Under a rider who has not opened the link, you read "Has not tapped the link yet, so they cannot accept an order. Send them the link again under Riders." Choose another rider, or have them open it first. If the rider you chose does not answer, the order is not passed on. The owner is told, so that you choose again.

**To undo it:** press **Take it back**.

### See who has an order and how far it got

**On the web**

1. Open the order and look at **Delivery**. It shows the rider, their number, the status and the time of each step.
2. Press **See the photo from the door** or **Where the rider was**, if the rider sent them.
3. Press **Earlier offers** to see who was asked before.

**On the phone**

1. Open the order. The rider, the last step and **Call** are there. Tap **Show earlier offers** for the others.

**In chat**

1. Type `rider Musa` to see what Musa has now, or `deliveries` for all of today's.

**What happens next:** nothing changes. If the customer rated the delivery, their rating shows too.

**To undo it:** there is nothing to undo.

### See all deliveries

**On the web**

1. Open **Storefront**, then **Deliveries**. Today's deliveries are there.
2. Press **Under way now** for those not finished, or choose another **Day**.

**On the phone**

1. Open **Deliveries**. Tap **Today**, **Under way now** or **Another day**.

**In chat**

1. Type `deliveries`. Chat shows only today, with late ones first.

**What happens next:** press a delivery to open its order.

**To undo it:** there is nothing to undo.

### Take an order back

Call the rider first if they already have the goods. Taskiem tells them, but it cannot bring the goods back to you.

**On the web**

1. Open the order and press **Take it back**.
2. Agree when Taskiem asks "Take TK-A1B2C3 back from Musa? They are told, and you can offer it again."

**On the phone**

1. Open the order and tap **Take it back**, then **Take it back** again. **Leave it with them** stops it.

**In chat**

1. Type `release TK-A1B2C3`. Chat does not ask first.

**What happens next:** the rider is told "Ada's Kitchen took TK-A1B2C3 back: you don't need to deliver it." The order waits for a rider again. The customer is not told, even if they were told that it was on its way.

**To undo it:** offer the order to the same rider again.

You cannot take back an order that is already delivered.

### Send out an order again after it could not be delivered

If the order is on the order desk, its sales person is told. For other orders nobody is told, so look at **Deliveries** for **Could not deliver**. The rider says why: not reachable, not at the address, no money, refused the goods, wants another day, or wrong address.

**On the web**

1. Get the goods back from the rider, and call the customer.
2. Open the order and press **Choose the rider** or **Offer to a free rider**.

**On the phone**

1. Open the order and do the same.

**In chat**

1. Type `order TK-A1B2C3 to Musa`.

**What happens next:** the rider is asked as before. When the new rider picks it up, the customer is told again that it is on its way, and who brings it. An order on the order desk has its own steps: see Failed deliveries (`desk/failed-deliveries`).

**To undo it:** take the order back.

### Change how orders are offered

**On the web**

1. Open **Storefront**, then **Deliveries**, and press **How orders are offered**.
2. Make your changes and press **Save**.

**On the phone**

1. Open **Deliveries** and tap the tools sign at the top.
2. Make your changes and save.

**In chat**

Chat cannot change these. Use the web or the phone.

**What happens next:** you see "Saved". The next offer follows the new choices. An order already offered keeps its time.

**To undo it:** open it again and put the old values back.

## Every setting

All of these are under **How orders are offered**, on the web and the phone. Only owners and admins can change them.

### When an order is ready for a rider

- **What it does:** says who picks the rider when orders go out by themselves.
- **Choices:** **Offer it to free riders in turn, those covering the area first**, or **Ask me in chat who takes it**.
- **Starts as:** offered to free riders in turn.
- **When you change it:** the next order follows it. If you are asked, nothing is offered until you answer.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Minutes a rider has to accept

- **What it does:** how long a rider may think before the offer passes.
- **Choices:** 1 to 60 minutes.
- **Starts as:** 5.
- **When you change it:** new offers use it.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Minutes to pick up

- **What it does:** after this time the owner is told that the rider has not picked the order up.
- **Choices:** 5 to 240 minutes.
- **Starts as:** 20.
- **When you change it:** it counts at once, also for orders a rider has now.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Minutes to get to the customer

- **What it does:** after this time from pickup, the owner is told that the rider has not arrived.
- **Choices:** 10 to 600 minutes.
- **Starts as:** 90.
- **When you change it:** it counts at once.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Ask riders for a photo at the door

- **What it does:** asks the rider for a photo after they deliver. You see it on the order.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** the next delivery follows it. In chat the delivery is finished even if no photo comes.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Cash a rider may owe

- **What it does:** when a rider holds more of your cash than this, it shows under **Money leaks**. It does not stop them from getting orders.
- **Choices:** ₦0 or more.
- **Starts as:** ₦20,000.
- **When you change it:** the next check uses it.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

### Tell me when a rider's rating falls below

- **What it does:** tells the owner when a rider's last ratings are, on average, under this mark.
- **Choices:** 1 to 5.
- **Starts as:** 3.
- **When you change it:** the next check uses it. A rider needs at least 3 ratings.
- **Who can change it:** owners and admins.
- **Where:** **Deliveries**, **How orders are offered**.

## Messages it sends

**To the rider**, in their chat: the offer, the customer's details once they accept, and what to do next. A rider who has not opened the link gets the offer by SMS. For Riders (`desk/for-riders`) shows each message.

**To the customer**, by email or SMS, or in the chat they ordered in:

| When | What they read |
| --- | --- |
| The rider picks it up | "Your order TK-A1B2C3 is on its way with Musa (0803 123 4567)." |
| The rider is at the door and the order is not paid | "Your rider is at the door with TK-A1B2C3. Pay ₦11,000 by transfer to" and an account number, bank, name and time |
| The rider is at the door and the order is paid | "Your rider is at the door with TK-A1B2C3." |
| Their transfer comes in | "Paid, thank you: TK-A1B2C3." |
| It is delivered | "TK-A1B2C3 is delivered. How was your delivery? Rate it here:" and a link |
| The rider says nobody is home | "Your rider Musa is at your door with TK-A1B2C3 and could not reach you: call them on 0803 123 4567." |

The first message goes each time a rider picks the order up, so also when it goes out again.

Nothing tells the customer that you offered the order or took it back. That it could not be delivered, they are told only for an order on the order desk, when its new day is chosen or it is closed.

**To owners**, in the bell on the web, and on WhatsApp or Telegram if they have that on:

- "No rider took TK-A1B2C3 to Yaba", with how each rider stands.
- "No rider to Yaba has enough stock for TK-A1B2C3", when riders there hold some of the goods but not all. Send them stock. When it arrives, open the order and press **Offer to a free rider**: it does not go by itself.
- "Who takes TK-A1B2C3 to Yaba?", if you chose to be asked.
- "Musa did not take TK-A1B2C3", when you chose him yourself.
- "Musa can't deliver TK-A1B2C3 after all", when he accepted and then gave it back.
- "Musa has not picked up TK-A1B2C3 in 20 minutes" and "Musa has not arrived with TK-A1B2C3 in 90 minutes".
- The rider cannot reach the customer, collected less cash than was due, or says that a step they told Taskiem was wrong. Taskiem changes nothing for the last two: call the rider, then put the order right yourself.

Answer the first two with `order TK-A1B2C3 to Musa`. A cashier or shift manager who offers orders does not get these notices.

## If something goes wrong

- "No free rider covers this area now. You were told in chat.": press **Choose the rider**. Look on the Riders page for who opened the link and who covers the area.
- The rider delivered it but did not say so: see **Mark delivered for the rider** in Moving an order on (`orders/moving-an-order-on`).
- An order was accepted but no rider was asked: deliveries may not be on, or it is not paid yet.

| What you see | Why | What to do |
| --- | --- | --- |
| "Not ready for a rider: it is not paid yet." | The customer must pay before it goes out. | Wait for the payment, or record it on the order. |
| "Not ready for a rider: it is for pickup." | The customer collects it. | Nothing. |
| "Not ready for a rider: it is new", or another status | It is not accepted yet, or it is finished. | Accept the order first. |
| "Musa has it already." | A rider holds the order. | Take it back first. |
| "You have no rider called bola. Send riders to see them." | No rider's name starts so. | Type the name as it is on the Riders page. |
| "Which one: Musa Bello, Musa Ali?" | Two names start the same way. | Type more of the name. |
| "No rider has TK-A1B2C3." | There is nothing to take back. | Nothing. |
| "TK-A1B2C3 is delivered" when you take it back | It is finished. | Call the rider if it is not true. |
| "Musa is retired" | They are no longer your rider. | Choose another. |
| "Your order form doesn't offer delivery yet." or "turn on delivery on your order form first" | Your form has only pickup. | Tick **Delivery** on the order form and add your areas. |
| "Riders have 1 to 60 minutes to accept an offer.", "Picking up takes 5 to 240 minutes.", "Getting to the customer takes 10 to 600 minutes.", "The rating mark is 1 to 5." | The number is outside what is allowed. | Type one inside it. |
| "Enter the cash a rider may owe, like 20000." | The box is empty or not a number. | Type an amount in naira. |

## What it does not do

- It does not show the rider moving on a map.
- It does not plan a route or put several orders into one trip.
- It cannot send one order with two riders.
- By itself, it does not offer an order again to a rider who had it before. It does so when you press **Offer to a free rider** or choose him.
- It cannot change a rider's fee for one order only. The fee is set on the rider.

## Questions people ask

**Can a rider carry two orders at once?** Yes. You can choose him yourself. Orders offered in turn reach a busy rider only after the free ones.

**Does the rider see the customer's number before saying yes?** No. Only the area, the items, what the customer will pay and the fee. The rest comes after they accept.

**What if I want to deliver it myself?** Press **I'll deliver it myself** on the order. See Moving an order on.

**Why was Kunle never offered anything?** He has not opened the link, does not cover the area, is off, or left three offers unanswered today. If you have other free riders, they are asked before a busy one.

**Can I cancel an order that is with a rider?** Take it back first, then cancel it.

## Related

- Riders (`desk/riders`): add riders, their areas and fees, and see who is free.
- For riders (`desk/for-riders`): what the rider sees and does.
- Paying riders (`desk/paying-riders`): confirm a delivery and pay the fee.
- Cash with riders (`desk/cash-with-riders`): cash taken at the door.
- Failed deliveries (`desk/failed-deliveries`): orders on the desk that could not be delivered.
- Moving an order on (`orders/moving-an-order-on`): ready, delivering it yourself, and marking it delivered.
- What customers are told (`orders/what-customers-are-told`): every message about an order.
- Order forms (`shop/order-forms`): offering delivery and your areas.

---
id: desk/failed-deliveries
title: When a delivery fails
area: desk
also_called: [failed delivery, could not deliver, not delivered, rider brought it back, returned goods, buyer refused, buyer not at home, buyer no money, try again, redeliver, send it again, close order, deliver tomorrow, going out again, second attempt]
for: [owner, staff]
who_can_see: [owner, admin, desk manager, sales person]
who_can_change: [owner, admin, desk manager, sales person]
needs: [ecommerce, an order confirmed on the desk, a rider]
on: [web, phone, chat]
sources: [web/src/pages/Desk.tsx, web/src/lib/desk.ts, mobile/lib/app/sales_desk.dart, api/desk.go, api/desk_work.go, api/dispatch.go, engine/desk/desk.go, engine/desk/hours.go, engine/dispatch/dispatch.go, engine/storefront/orders.go, engine/access/access.go]
verified: 5be429cbd
---

# When a delivery fails

## What it is

Sometimes a rider goes out and brings the goods back. The buyer was away, had no money, or refused. When the order came through the order desk, it goes back to the sales person who has it. They choose what to do: send it out again now, send it out on another day, or close it.

After two failed deliveries, only a manager can send it out again.

This page is for orders on the order desk. For other orders, send a rider again from the order itself, on **Orders**.

## When to use it

- You get a message that an order could not be delivered.
- A buyer asks you to bring it on another day.
- The buyer no longer wants it, and the order must end.
- You are the owner, and an order has failed twice.

## Words you will see

- **Could not deliver** (web) or **Not delivered** (phone): the list of these orders.
- **Going out again**: the order waits for its new day.
- **Try again**: offer it now to the rider who had it last.
- **Try on a day**: offer it to that rider on a morning you choose.
- **Close it**: end the order.
- **Manager**: on this page, an owner, an admin or a desk manager.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**, then press **Could not deliver**. A sales person sees the Desk as soon as they sign in.
- **Phone:** a sales person's app opens on **Desk**. Tap **Not delivered**. Owners and managers have no Desk page on the phone.
- **Chat:** the message comes to the sales person in WhatsApp, Telegram or Slack, with the buttons, if they linked it.

## Who can use it

- **A sales person**: for the orders given to them. After the second failure they can only close it.
- **An owner, an admin or a desk manager**: for every order on the desk, on the web, however many times it failed.
- **A rider** says that the delivery failed, and why. They cannot send it out again.
- **Everybody else** has no Desk in the menu, or an empty one.

E-commerce must be on. WhatsApp, Telegram, Slack, text messages and phone notifications may not be on yet for every business.

## How to

Call the buyer first. They are not told that the delivery failed, only the new day when you choose one.

### Send it out again now

**On the web**

1. Choose **Desk**, then **Could not deliver**.
2. Press the order, or **Open and decide** on it on a smaller screen. You see why it failed, such as "The buyer had no money".
3. Press **Try again**.

**On the phone**

1. Tap **Not delivered**, then the order.
2. Tap **Try again**.

**In chat**

Tap **Try again** on the message "Could not deliver AD-EL2AXK".

**What happens next:** you read "Offered to a rider again." It is offered to the rider who had it last, or to another one if that rider no longer rides for you. When a rider takes it and sets out, the buyer is told again that it is on its way, and who brings it.

To send another rider instead, open the order on **Orders**, press **Choose the rider** and pick one. You need a role that works on **Orders** for this.

**To undo it:** the desk has no button to call it back. Somebody who works on **Orders** can open the order there.

### Send it out on another day

**On the web**

1. Choose **Desk**, then **Could not deliver**, and open the order.
2. Press **Try on a day**.
3. Under **Which day should it go out?**, choose from tomorrow up to 10 days.
4. Press **Send it out that day**.

**On the phone**

1. Tap **Not delivered**, then the order, then **Try on a day**.
2. Tap the day. It is kept at once.

**In chat**

Tap **Try tomorrow**. For another day, use the web or the phone.

**What happens next:** you read "Kept. It goes out again that morning, and the customer is told the day." The order says **Going out again**. At 8am that day it is offered by itself to the same rider, or to another one if he no longer rides for you. The buyer reads "We could not deliver your order AD-EL2AXK. We will bring it again on Sat 2 Jan."

**To undo it:** open the order again before the day comes. Press **Try again** to send it now, or **Close it**.

### Close it

This cancels the order. It cannot be brought back. The buyer is told that you could not deliver it, so it is closed.

**On the web**

1. Choose **Desk**, then **Could not deliver**, and open the order.
2. Press **Close it**, then say yes.

**On the phone**

1. Tap **Not delivered**, then the order.
2. Tap **Close it**, then **Close it** again.

**In chat**

Tap **Close it** on the message. It is done at once.

**What happens next:** you read "Closed. The order is cancelled." If you count stock, the goods go back on your count, so check that the rider brought them. If the buyer had paid, in full or in part, the order says **Refund due** on **Orders**. The buyer is told how much will be refunded. You must send the money back yourself.

**To undo it:** you cannot. The buyer must order again.

### Decide on an order that failed twice

For a manager. If you do nothing for a day after the second failure, the order closes by itself.

**On the web**

1. Choose **Desk**, then **Could not deliver**. The order shows how many times it failed, such as "(2 times)".
2. Open the order.
3. Press **Try again**, **Try on a day** or **Close it**.

You can also choose another rider yourself on **Orders**. The desk then knows that the order is out again, and does not close it.

**On the phone**

A manager cannot do this in the app. Open Taskiem in the phone's browser. A sales person sees only **Close it**.

**In chat**

A manager gets no buttons. A sales person has only **Close it**.

**What happens next:** the same as after a first failure. If it fails again, you decide again, and have another day.

**To undo it:** an order sent out again can still be closed if it comes back. A closed order cannot be opened.

## Every setting

There is nothing to set up. Two failures, one day to decide and 8am are the same for every business.

## Messages it sends

| Message | To whom | When |
| --- | --- | --- |
| "Could not deliver AD-EL2AXK", with what was ordered and why it failed | The sales person who has the order: in the bell, and on the chat they linked | Each time a delivery fails |
| "Order AD-EL2AXK could not be delivered" "It has failed 2 times: the address was wrong. It closes in a day unless you send it out again." | Managers, in the bell and in the chat each one linked | From the second failure, or on the first if nobody has the order |
| "Order AD-EL2AXK still waits after a failed delivery" | Managers and the sales person who has it, in the bell and in the chat they linked | Once, when nobody decided for a day after the first failure |
| "We could not deliver your order AD-EL2AXK. We will bring it again on Sat 2 Jan." | The buyer | You chose a day |
| "Order AD-EL2AXK was closed" "Its delivery failed 2 times and nobody sent it out again. The buyer is told." | Managers, and the sales person who had it, in the bell and in the chat they linked | It closed by itself |
| "AD-EL2AXK could not go out today" | The sales person who has it | It was kept for today, but could not be offered to a rider |

A person who is only a sales person has no bell, so without a linked chat they get no message. They must look at **Could not deliver** or **Not delivered** on their Desk.

The buyer gets nothing at the moment a delivery fails. When the order closes they read "We could not deliver your order AD-EL2AXK, so it is closed. You are welcome to order again."

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "It has failed 2 times. A manager decides whether it goes out again; with no word for a day it is closed." | Ask a manager today, if the buyer still wants it. |
| "it has failed 2 times; a manager decides whether it goes out again" | The same. |
| "no delivery of this order has failed" | It was sent out again or closed already. Look at the order again. |
| "the day is from tomorrow, and within 10 days" | Choose a nearer day. |
| "AD-EL2AXK could not be offered to a rider now. Open the desk to try again." | Open your Desk and press **Try again**. It then says why. |
| "No rider could be offered AD-EL2AXK. Try again, or close it." | Open the order on your Desk. Press **Try again** to see why. |
| "That did not work for AD-EL2AXK. Open the desk to decide it." | Decide on the web or in the app. |
| "deliveries are not set up here" | Ask an owner. |

**It said "Offered to a rider again." but nobody took it.** The last rider was asked, or another one if he no longer rides for you. If they do not take it, owners read "Musa did not take AD-EL2AXK". Open the order on **Orders**, press **Choose the rider** and pick another.

**The rider said Cash received, then the buyer refused.** It is too late to mark it not delivered. See the page on cash with riders.

**The order closed by itself.** Two deliveries failed and nobody decided within a day. The buyer, the sales person and the managers are told.

**I am the owner and nobody told me about the first failure.** You are told from the second one. The first goes to the sales person who has the order, and to you only when nobody has it. If nobody decides for a day, you are told too. The order goes on waiting in **Could not deliver** until somebody decides.

**I can't see the order.** A sales person sees only their own. A manager sees all of them on the web.

## What it does not do

- It does not tell the buyer that the delivery failed, until you choose a day or close it.
- It does not charge the buyer for a failed trip.
- It does not change the address. Tell the rider the right one yourself.
- It does not send money back to the buyer.
- It does not close an order after only one failure.

## Questions people ask

**How many times can we try?** A sales person can send it out again once. After two failures, a manager can send it out as many times as they like.

**Does the same rider get it?** Yes, only that rider is asked. If they do not take it, the owner is told, and offers it to another rider from the order's page.

**The buyer says "bring it on Saturday". What do I press?** **Try on a day**, then Saturday.

**What are the reasons a rider can give?** Not reachable, not at the address, no money, refused the goods, wants another day, or wrong address.

**If I close it, will the buyer's next orders be blocked?** No. If a buyer wastes your time often, a manager can block the number.

## Related

- Answering an order after you call (`desk/answering-orders`): what happens before the rider goes.
- The order desk (`desk/order-desk`): who has which order.
- Blocked numbers (`desk/blocked-numbers`): holding orders from a buyer who wastes trips.
- Giving orders to riders (`desk/giving-orders-to-riders`): choosing a rider yourself.
- For riders (`desk/for-riders`): how a rider says they could not deliver.
- Cash with riders (`desk/cash-with-riders`): money and goods a rider holds.
- Cancelling and refunds (`orders/cancelling-and-refunds`): paying a buyer back.

---
id: desk/answering-orders
title: Answering an order after you call
area: desk
also_called: [confirm an order, confirmed, not reached, not picking, buyer did not pick, switched off, call back, not now, call later, buyer wants it next week, cancel an order on the desk, why was it cancelled, give an order to another person, move an order, take an order back, reassign order, wrong number, fake order]
for: [owner, staff]
who_can_see: [owner, admin, desk manager, sales person]
who_can_change: [owner, admin, desk manager, sales person]
needs: [ecommerce, an order form on the desk, an order given to you, or a role that manages the desk]
on: [web, phone, chat]
sources: [web/src/pages/Desk.tsx, web/src/lib/desk.ts, mobile/lib/app/sales_desk.dart, api/desk.go, api/desk_work.go, api/order_batch.go, engine/desk/desk.go, engine/desk/hours.go, engine/access/access.go, engine/storefront/orders.go, engine/lang/messages/en.json, templates/library/ecommerce-order.json]
verified: bdc756d52
---

# Answering an order after you call

## What it is

After you call a buyer, you tell the order desk what happened. There are four answers:

- **Confirmed**: the buyer wants it. The order goes on to delivery.
- **Not reached**: nobody picked. The order comes back to you later.
- **Not now**: they want it on another day. It comes back that morning.
- **Cancelled**: they do not want it. The order ends.

A manager can also give an order to another sales person.

## When to use it

- You have just called a buyer.
- The buyer's phone is off, or they do not pick.
- The buyer says "call me on Friday, after salary".
- A sales person is sick, and somebody else must take their orders.

## Words you will see

- **To call**: orders waiting for a call.
- **To call back** (web) or **Call back** (phone): orders put aside until a time.
- **Back** and a time: when the order comes back to you.
- **Not reached once**: how many times the buyer was not reached.
- **Give it to**: moves the order to another sales person.
- **Manager**: on this page, an owner, an admin or a desk manager.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**, then press an order. On a smaller screen, press **Open and call** on it, or **Open** if it is not one to call now. A sales person sees the Desk as soon as they sign in.
- **Phone:** a sales person's app opens on **Desk**. Tap an order. Owners and managers have no Desk page on the phone.
- **Chat:** on the card of the order, in WhatsApp, Telegram or Slack, if you linked it.

## Who can use it

- **A sales person** answers the orders given to them, and no others.
- **An owner, an admin or a desk manager** answers any order on the desk, and gives orders to others. They do it on the web.
- **Everybody else** has no Desk in the menu, or an empty one. On **Orders**, **Accept** does not work for an order that is on the desk. It says who has the order on the desk, and to answer it there.

E-commerce must be on. WhatsApp, Telegram, Slack, text messages, email and online payment may not be on yet for every business.

## How to

### Say the buyer confirmed

Open the order before you call. It shows what the buyer wrote, and says **Paid** or **Pays on delivery**. Ask for cash only when it says **Pays on delivery**.

Be sure first. The desk cannot take **Confirmed** back, and the buyer gets a message at once.

**On the web**

1. Open the order on **Desk**.
2. Press **Confirmed**.

**On the phone**

1. Tap the order.
2. Tap **Confirmed**.

**In chat**

Tap **Confirmed** on the order's card.

**What happens next:** you read "Confirmed. The customer is told." The order is accepted, as if you accepted it on **Orders**, and the goods come off your stock count. The buyer reads "Your order AD-CMLF96 is confirmed. We will deliver it soon." or, if they will collect it, "We will text you when it is ready to collect."

- If they pay on delivery, the order is offered to your riders.
- If your form asks for payment after you accept, the buyer gets a payment link that works for a day. If no way to pay is set up, they get nothing, and you read "Confirmed. The buyer was not told to pay: you have no way to take the payment yet. Tell them yourself how to pay." Call the buyer, and tell an owner. The order goes to a rider when they have paid. If they do not pay, it is cancelled and they are told.

**To undo it:** not on the desk. Somebody who works on **Orders** can cancel the order there.

### Say you could not reach the buyer

**On the web**

1. Open the order on **Desk**.
2. Press **Not reached**.

**On the phone**

1. Tap the order.
2. Tap **Not reached**.

**In chat**

Tap **Not reached** on the order's card.

**What happens next:** the order leaves **To call** and comes back by itself:

| You pressed it | It comes back |
| --- | --- |
| The first time | After 1 hour |
| The second time | After 3 hours |
| The third time | The next morning at 8am |
| The fourth time | It does not come back. The order ends, and the buyer is told it is cancelled |

A call that would come before 8am or after 8pm waits until 8am.

After the first time only, the buyer gets a message such as "Ada's Kitchen tried to call you about your order AD-CMLF96 and could not reach you. We will call again."

Press it once for each call. The fourth press asks you first, because it ends the order. On the web, it says "This is call 4, the last one. AD-CMLF96 is cancelled and the customer is told you cannot take it. Go on?" On the phone, it asks "Cancel AD-CMLF96?": tap **Not reached, cancel it**, or **Go back**. In chat, tap **Cancel it**, or **Call another day** to choose a day.

**To undo it:** open the order in **To call back** (**Call back** on the phone). You can still press **Confirmed** or another answer before the time comes. The count does not go down.

### Keep it for the day the buyer wants

**On the web**

1. Open the order on **Desk** and press **Not now**.
2. Under **Which day does the buyer want it?**, choose a day, from tomorrow up to 10 days.
3. Press **Keep it for that day**.

**On the phone**

1. Tap the order, then **Not now**.
2. Under **Which day does the buyer want it?**, tap the day. It is kept at once.

**In chat**

Tap **More**, then **Not now**. Then tap **Tomorrow**, **In 3 days** or **In a week**. For another day, use the web or the phone.

**What happens next:** you read "Kept. It comes back to you that morning." It is back in **To call** at 8am that day, and it is still yours. The buyer gets no message. Goods are not kept aside for them.

**To undo it:** open it in **To call back** (**Call back** on the phone) and give another answer.

### Cancel it and say why

This ends the order and tells the buyer. It cannot be brought back. The buyer would have to order again.

**On the web**

1. Open the order on **Desk** and press **Cancelled**.
2. Under **Why was it cancelled?**, choose the reason.
3. Press **Cancel the order**.

**On the phone**

1. Tap the order, then **Cancelled**.
2. Tap the reason. The order is cancelled at once.

**In chat**

Tap **More**, then **Cancelled**, then the reason. **Another reason** shows the rest.

**What happens next:** you read "Cancelled. The customer is told." The buyer reads "Your order AD-CMLF96 is cancelled. You are welcome to order again." They are not told the reason you chose. If they had already paid, the message says how much will be refunded, and an owner is asked to refund it. Taskiem does not send the money back by itself.

**To undo it:** you cannot.

### Give an order to another sales person

Only for an order nobody has answered yet.

**On the web**

1. As a manager, choose **Desk** and open the order.
2. Under **Give it to**, choose the person. Beside each name is how many orders they have to call, and "clocked out" if they are not at work.
3. Press **Give**.

**On the phone**

You cannot do this on the phone.

**In chat**

You cannot do this in chat.

**What happens next:** you read "Given". The new person gets the order's card if they linked a chat. The person who had it is not told. It only leaves their list. The buyer is not told.

Above the orders, a line says who is clocked out, because they are given no new orders. You can still give them one yourself.

**To undo it:** give it back in the same way. **Nobody, take it back** keeps the order with the managers: it is given to nobody until you give it out or answer it yourself.

## Every setting

There is nothing to set up. The times and the reasons are the same for every business.

### Why was it cancelled?

- **What it does:** keeps the reason on the order, for your team to see.
- **Choices:** **Changed their mind**, **The price**, **Ordered by mistake**, **Wrong number**, **Bought it elsewhere already** (**Bought elsewhere** in chat) or **Not a real order**.
- **Starts as:** nothing chosen. You must choose one.
- **When you change it:** you cannot change it afterwards.
- **Who can change it:** the person who answers.
- **Where:** on the order, when you press **Cancelled**.

## Messages it sends

| Message | To whom | When |
| --- | --- | --- |
| "Your order AD-CMLF96 is confirmed. We will deliver it soon." | The buyer | After **Confirmed**, when there is nothing to pay first |
| "Your order AD-CMLF96 is accepted. Pay ₦11,000 here within a day", with a link | The buyer | After **Confirmed**, when your form asks for payment after you accept |
| "Ada's Kitchen tried to call you about your order AD-CMLF96 and could not reach you. We will call again.", with a link to the order | The buyer | After the first **Not reached** only |
| "Your order AD-CMLF96 is the same as your order AD-TYH47G, so we kept AD-TYH47G and closed this one. Nothing is wrong with AD-TYH47G." | The buyer | They sent the same order twice, and you confirmed the other one |
| "Your order AD-CMLF96 is cancelled. You are welcome to order again." | The buyer | After **Cancelled**, after the fourth **Not reached**, or when nobody answered for three days |
| "Call again: AD-CMLF96" | The sales person, on the chat they linked | When an order put aside comes back |

The buyer's messages go by SMS or email, or in the chat they ordered from.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "the order was answered already" or "That order was answered already." | Somebody answered it first, or it ended by itself. Look for it under **All** on the web. |
| "That order is not with you any more." | It was given to another person. You need do nothing. |
| "That did not work for AD-CMLF96. Open the desk to answer it." | Open your Desk on the web or the phone, and answer there. |
| "the day is from tomorrow, and within 10 days" | Choose a nearer day. |
| "the order came on … and waits on the desk 14 days at most; the last day to call is …" | Choose that day or an earlier one. |
| "say the day the buyer wants it" | Choose a day. |
| "say why it was cancelled: …" | Choose a reason. |
| "that person does not work the desk" | Choose somebody from the list. They may have left or changed role. |
| "Not reached once too often: the order has lapsed, and the customer is told." | It was the fourth time. If the buyer calls you later, they must order again. |

**I pressed Confirmed by mistake.** Ask somebody who works on **Orders** to cancel the order there, before the rider goes. The buyer has already been told it is confirmed.

**The buyer says no message came.** The message may have failed on the way. Open the order on **Orders** to see its messages, or call them.

**I can't see the answers on the order.** It was answered already, or it is **Held** until a manager lets it through.

**An order came back at 3 in the morning.** It was put aside an hour or three hours before. You can call in the morning. It waits.

**I see "The shop's number: 1045" on an order.** It came from another tool or a file, and that is its number there. The buyer may know only that number, so say it when you call.

**I can't see Give it to.** Only managers have it, on the web, and only while nobody has answered.

## What it does not do

- It does not call or text the buyer for you, apart from the messages on this page.
- It does not change what they ordered, the price or the address. If the buyer wants something different, cancel it and ask them to order again.
- It has no box for a note about the call.
- It does not let you choose an hour to call back, only a day.

## Questions people ask

**How many times should I try?** Taskiem brings the order back three times. The fourth **Not reached** ends it.

**The buyer called me back. What do I do?** Open the order in **To call back** (**Call back** on the phone) and press **Confirmed**. You need not wait for the time.

**What if I do nothing?** An order nobody answers ends after three days, and the buyer is told it is cancelled. The managers are told too.

**The buyer ordered the same thing twice. Which do I confirm?** Confirm the one they want. The other closes by itself, and the buyer is told it was the same order. If they want both, a manager opens one of them on the web and presses **They are two orders** first.

**Can a buyer wait three weeks?** No. The longest is 10 days from today, and never more than 11 days after they ordered.

**Can I see orders I already answered?** On the web, yes: **Confirmed**, **Cancelled** or **All**. The phone does not show them.

## Related

- The order desk (`desk/order-desk`): turning it on, and how orders are shared out.
- When a delivery fails (`desk/failed-deliveries`): when a rider brings a confirmed order back.
- Blocked numbers (`desk/blocked-numbers`): orders held or marked because of the buyer's number.
- Cancelling and refunds (`orders/cancelling-and-refunds`): cancelling an order you confirmed, and paying money back.
- What customers are told (`orders/what-customers-are-told`): every message a buyer gets.
- Giving orders to riders (`desk/giving-orders-to-riders`): what happens after **Confirmed**.

---
id: linked/orders-from-linked-businesses
title: Orders from linked businesses
area: linked
also_called: [B2B orders, wholesale orders, trade orders, order from a business, P- order, linked orders, accept their order, change their order, not all came, agree their count, cancel and refund a business, draft an order for a business, phone order from a business, your items]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders, links]
on: [web, phone, chat]
sources: [web/src/pages/TradeOrders.tsx, web/src/pages/OrderPay.tsx, web/src/pages/OrderQueue.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/Conversation.tsx, web/src/lib/tradeorders.ts, web/src/lib/orderpay.ts, mobile/lib/chat/trade_orders_page.dart, mobile/lib/chat/order_view.dart, mobile/lib/chat/order_pay.dart, mobile/lib/chat/order_decide.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/alerts.dart, api/link_orders.go, api/link_accept.go, api/link_pay_now.go, api/link_pay_later.go, api/areas.go, engine/links/orders.go, engine/links/paynow.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Orders from linked businesses

## What it is

When a business that is linked with yours orders from you on Taskiem, the order arrives here. It is the same order they see on their side. What you do to it reaches them at once.

You accept it, change it or decline it. Then you say when it is ready, on its way and delivered. The invoice is made and sent by itself.

## When to use it

- A linked business sent you an order.
- You cannot supply all of what they asked for, or your price is different.
- They say not all of the goods came, or they ask to cancel.
- A linked business phoned you with an order, and you want to write it down for them.

## Words you will see

- **P-** and letters, such as P-7KM2QX: the number of an order from a linked business.
- **New**: it waits for your answer.
- **Change asked**: you sent a change, and it waits for theirs.
- **Waiting for them**: you wrote the order for them, and they have not confirmed it.
- **Waiting for payment**: you accepted it. They must pay before you prepare it.
- **Paid**: they paid, and you can prepare it.
- **to pay later**: you let them pay after they get the goods.
- **They counted**: how many they say came.
- **Your items**: which thing in your own stock each line of their order is.

## Where to find it

- **Web:** in the menu, choose **Orders**. Press **Linked businesses** over the list for theirs alone. **All linked orders** opens the page **Orders from linked businesses** with every one.
- **Phone:** tap the **Orders** tab. For every one, go down to **Older orders** and tap **From linked businesses**.
- **Chat:** each new order is a card in your chat with that business. On WhatsApp, Telegram or Slack it comes as a message with **Accept** and **Decline**.

WhatsApp, Telegram and phone notifications may not be on yet for every business.

## Who can use it

| What | Who |
| --- | --- |
| See the orders, accept at your listed prices, decline, mark ready, mark delivered | An owner, an admin, a shift manager and a cashier |
| Change an order, cancel or keep it, agree their count, choose your items, write an order for them, mark a refund sent, accept prices the other business wrote | An owner and an admin |

A shift manager or a cashier who opens one of these orders can accept it, decline it, mark it ready and mark it delivered. Changing how many or the price is for an owner or an admin. Other staff do not see these orders.

The **Orders** part and the **Linked businesses** part must both be on. An owner turns them on in **Settings**, under **What your business uses**.

## How to

### Accept an order

Accepting cannot be taken back. You can only cancel the order.

**On the web**

1. In the menu, choose **Orders** and find it under **To accept**.
2. Press the order. It opens on its own page, or beside the others on a wide screen. Look at **Your items** if you count stock.
3. Press **Accept**. It does not ask again.

In a list of orders, you can also tick the order and press **Accept 1**.

**On the phone**

1. Tap **Orders**, then **To accept**, then the order.
2. Tap **Accept**, then **Accept order**.

Or swipe the order to the right in the list.

**In chat**

Press **Accept** on the order's card in your chat with the business, or under the message on WhatsApp, Telegram or Slack. Taskiem answers "Accepted P-7KM2QX. They are told." You cannot accept by typing.

**What happens next:** they are told. If you count stock, the goods come off it. If they pay now, Taskiem sends them the invoice and they have one day to pay. Prepare the order when it says **Paid**. If they do not pay in a day, the order cancels itself, nobody owes anything, and the goods go back to your stock. If you let them pay later, you can prepare it at once.

**To undo it:** cancel the order.

### Change how many, or the price

**On the web**

1. Open the order and press **Change**.
2. For each item, write **How many** and **Price each (₦)**. Put 0 for what you cannot supply.
3. Write **A word for them (optional)**, such as "Only 30 left".
4. Press **Send the change**.

**On the phone**

Open the order, tap **Change**, fill in the same boxes, and tap **Send the change**.

**In chat**

You cannot change the items from chat. If they offered you a lower price, you can answer with your own. See Agreeing a price (`linked/agreeing-a-price`).

**What happens next:** they are told and can accept the change or cancel the order. If they accept, the order is accepted. You do not press Accept again.

**To undo it:** while it says **Change asked**, send another change, or decline the order.

### Decline an order

This cannot be undone.

**On the web**

1. Open the order and press **Decline**.
2. Write **Why (they are told)** if you want, then press **Decline the order**.

**On the phone**

Open the order, tap **Decline**, write why if you want, and tap **Decline the order**. **Keep it** goes back.

**In chat**

Press **Decline** on the card, or under the message. You cannot give a reason there.

**What happens next:** they are told, with your reason. Nobody owes anything.

**To undo it:** it cannot be undone. They must order again, or you write an order for them.

### Say it is ready, or on its way

**On the web**

Open the order and press **It is ready** or **Sent on its way**. You may skip either one. In a list of orders, you can also tick the order in **Preparing** and press **Mark ready**.

**On the phone**

Open the order and tap **It is ready** or **Sent on its way**. From the list, swipe the order to the right.

**In chat**

You cannot do this from chat.

**What happens next:** they are told. If they wait for delivery, **Its delivery and riders** on the order opens the page where you give it to a rider.

**To undo it:** the other business has been told already. Write to them if it was a mistake.

### Say it was delivered, and how many

**On the web**

1. Open the order and press **Delivered**.
2. Write how many of each you delivered. It starts with all of them.
3. Press **Record the delivery**.

**Delivered** in the list on the **Orders** page counts everything as delivered and does not ask how many. If some are missing, open the order instead.

**On the phone**

Open the order, tap **Delivered**, write how many of each, and tap **Record the delivery**.

**In chat**

You cannot do this from chat.

**What happens next:** they are asked to say **All came** or **Not all came**. If they say nothing for a day, your count is taken. If they pay later, the invoice is made then, for what came, unless you chose to make it when you accept. If you delivered fewer than they paid for, that money goes back to them.

**To undo it:** you cannot change your count. If they counted fewer, you can agree to theirs.

### Agree their count when not all of it came

**On the web**

1. Open the order. It says, for example, "Rivers Foods Ltd says not all of it came."
2. Compare **Delivered** with **They counted**.
3. If they are right, press **Agree their count**. It does not ask again.

**On the phone**

Open the order and tap **Agree their count**.

**In chat**

You cannot agree from chat. Write to them there if you do not agree.

**What happens next:** they are told. The invoice is for what they counted. If it was made already, the missing goods come off it. If they had paid for them, that money goes back.

**To undo it:** it cannot be undone.

### Cancel an order you accepted, or keep it

A business may ask you to cancel. The order says, for example, "Rivers Foods Ltd asks to cancel it."

**On the web**

1. Open the order.
2. Press **Keep the order** to say no.
3. Press **Cancel the order** to cancel. If they have paid, the button is **Cancel and refund**.
4. Write why if you want to. They are told. Then press **Cancel it**, or **Cancel and refund it**. **Keep it** goes back.

**On the phone**

Open the order and tap **Keep the order**, or **Cancel the order** or **Cancel and refund**. Write why if you want to: they are told. Then tap the same again. **Keep it** goes back.

**In chat**

If they paid, the card in your chat with them has **Cancel and refund** and **Keep the order**. If they have not paid, open the order.

**What happens next:** they are told what you chose, and why if you wrote it. After a cancel the goods go back to your stock. If they paid, the money goes back from your Taskiem wallet to theirs by itself, when both of you have a wallet and yours has enough.

**To undo it:** a cancelled order cannot be brought back. After **Keep the order**, you can still cancel.

### Send the money back yourself, and mark it sent

You need this only when the order says "Send ₦37,500 back to Rivers Foods Ltd, then mark it sent."

**On the web**

1. Send the money from your bank. Ask them for the account.
2. Open the order. Under **Payment**, press **Mark it sent**.
3. Answer "Have you sent ₦37,500 back to Rivers Foods Ltd?"

If it says to add money instead, press **Add money** and put it in your wallet. The refund then goes by itself.

**On the phone**

Send the money, open the order, and tap **Mark it sent**. Then tap **Yes, it is sent**.

**In chat**

The card in your chat with them has **Mark it sent** too.

**What happens next:** they are told you sent it. Taskiem does not check your bank. Your money records show it as money out.

**To undo it:** it cannot be undone. Mark it only after the money has gone.

### Say which of your items each line is

This is only for a **New** order, and only if you count stock.

**On the web**

1. Open the order and find **Your items**.
2. For each line, choose your own item, or press **Yes, that is it** when Taskiem already found one with the same name.

**On the phone**

Open the order. Under a line, tap **Choose yours** and pick your item, or tap **Yes, that is it**.

**In chat**

You cannot do this from chat.

**What happens next:** your price for that item is used. Accepting takes it off your stock. Taskiem remembers it for that business's next orders.

**To undo it:** choose another item before you accept.

### Write an order for them

Use this when they order by phone.

**On the web**

1. In **Orders**, press **All linked orders**, then **Draft an order for them**.
2. Choose the business under **Which business**.
3. For each item, choose **Your item**, or choose **Another, named here** and write **What it is** and **Price each (₦)**. Write **How many**.
4. Press **Add an item** for more, up to 50.
5. Read the line that says how they pay. Press **Send for them to confirm**.

**On the phone**

1. Tap **Orders**, then under **Older orders** tap **From linked businesses**, then **Draft an order for them**.
2. Fill in the same boxes and tap **Send for them to confirm**.

**In chat**

You cannot do this from chat.

**What happens next:** they are told, and confirm it or cancel it. When they confirm, it counts as accepted. They pay as they confirm, or later if you let them.

**To undo it:** before they confirm, open it and press **Cancel the order**.

## Every setting

There are no settings on these pages. These other settings change how the orders work:

- Accept every order by itself: Orders settings (`orders/orders-settings`).
- Let a business pay later, how much it may owe, and when the invoice is made: Credit and settings (`linked/credit-and-settings`).
- Prices and lowest prices: Price lists (`stock/price-lists`).

## Messages it sends

**To you.** Everyone who may see these orders gets them, in the bell and on the WhatsApp, Telegram or Slack they connected.

| When | What it says |
| --- | --- |
| They send an order | "Rivers Foods Ltd sent order P-7KM2QX", what they want and the total |
| It was accepted by itself | "sent order P-7KM2QX, accepted" |
| They wrote other prices, and you accept orders by themselves | It was sent back to them at your prices |
| They accept your change, or confirm an order you wrote | That it is accepted, or that they pay next |
| They paid | "You can prepare it now." |
| They did not pay in a day | That it was cancelled |
| They cancel, or ask to | That they cancelled it, or ask to cancel it |
| All came, or not all came | Which one, and what they counted |
| An item had no price | "No invoice for order" and its number. Make the invoice by hand |
| A refund needs you | To add money, or to send it yourself. Only owners and admins get this |

**To them.** They are told when you accept, change, decline, cancel, keep, agree their count, mark it ready, on its way or delivered, and about money going back.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| I can't see these orders | Your role does not include orders, or the **Orders** part is off. Ask an owner. |
| The order has no buttons | It does not wait for you now, or it needs an owner or an admin: the words at the top say which. |
| An item "has no price; change the order to give it yours" | Press **Change** and write your price. |
| "the buyer priced some lines; someone who sets prices accepts it" | Ask an owner or an admin to accept it. |
| "your role cannot do this with an order; ask an owner or an admin" | Ask an owner or an admin. |
| "Their offer has lapsed, so it cannot be accepted." | Press **Change** and send your price, or decline it. |
| "has not paid for" the order "yet; prepare it once they do" | Wait until it says **Paid**. |
| "You have not let them pay later." | They asked to pay later. If you accept, they get the goods first. Or decline it. |
| "is over" their "limit, so it waits for you" | They would owe more than you allow. You can still accept it. |
| "It waits for you: you have only 1 bag left", or another reason | Orders are accepted by themselves, but this one needs you. Accept, change or decline it. |
| "is more than the" number "ordered; change the order first" | You cannot deliver more than they ordered. |
| "nothing delivered is a cancel, not a delivery" | Cancel the order instead. |
| "a change that supplies nothing is a decline" | Decline it instead. |
| "give" an item "a price" when you write an order | That item has no price in your stock. Type one in **Price each**. |
| "does not buy from you on Taskiem" | You are not linked as their supplier. |
| "has not marked you as its supplier on Taskiem yet; they do it under Suppliers, On Taskiem" | Ask them to do that first. |
| "an order is at most ₦100,000,000" | Make two orders. |
| "That order has moved on; open it in Taskiem to see where it is." in chat | Someone answered it already, or it was cancelled. |
| "Only someone who manages orders for" your business "can answer that." in chat | Ask an owner, an admin, a shift manager or a cashier. |
| "No invoice for order" and its number | An item had no price. Make the invoice yourself. |

## What it does not do

- You cannot add a new item to their order. You can only change how many and the price.
- You cannot cancel an order after it is delivered.
- It does not send them a text message. They are told in Taskiem and in the chat apps they connected.
- Only one refund happens by itself: from your wallet to theirs. Any other way, you send the money.

## Questions people ask

**Do I make the invoice?** No. It is made by itself and shows as a bill on their side.

**When is the invoice made?** When you accept, if they pay now. If they pay later, once the delivery is received, unless you chose otherwise for that business.

**Can I start before they pay?** Not when it says **Waiting for payment**. Taskiem will not let you mark it ready.

**The total did not change after I agreed their count. Why?** The order keeps what was ordered. The invoice shows the smaller amount.

**What does "I'm on it" do?** It shows your team that you are handling the order.

## Related

- Accepting and declining (`orders/accepting-and-declining`): the list, and answering many orders at once.
- Moving an order on (`orders/moving-an-order-on`): ready, riders and delivery.
- Agreeing a price (`linked/agreeing-a-price`): when they offer you less.
- Credit and settings (`linked/credit-and-settings`): let a business pay later.
- Statements (`linked/statements`): what they owe you.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): the same order from the buyer's side.

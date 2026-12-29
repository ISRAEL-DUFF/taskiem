---
id: stock/orders-to-a-linked-supplier
title: Orders to a linked supplier
area: stock
also_called: [order from a business on Taskiem, buy from a linked business, their prices, supplier's price list, their shop, make an offer, bargain, haggle, counter price, negotiate, ask for a quote, all came, not all came, goods short, some did not come, delivery address for suppliers, where suppliers deliver, pay a supplier for an order, pay now, pay later, cancel an order to a supplier, P- number]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [links]
on: [web, phone, chat]
sources: [web/src/pages/ChatBuyer.tsx, web/src/pages/ChatDeal.tsx, web/src/pages/BusinessShop.tsx, web/src/pages/Conversation.tsx, web/src/pages/OrderPay.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/PriceLists.tsx, web/src/pages/StockPurchases.tsx, web/src/pages/StorefrontSuppliers.tsx, web/src/lib/tradeorders.ts, web/src/lib/orderpay.ts, mobile/lib/chat/order_sheet.dart, mobile/lib/chat/business_shop.dart, mobile/lib/chat/checkout_look.dart, mobile/lib/chat/purchase_view.dart, mobile/lib/chat/purchases_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/order_pay.dart, mobile/lib/chat/deal.dart, mobile/lib/chat/cards.dart, mobile/lib/chat/conversation.dart, api/link_orders.go, api/link_checkout.go, api/link_pay_now.go, api/price_lists.go, api/price_lists_chat.go, api/trade_deals.go, api/deliver_words.go, api/chat_shop_find.go, api/mentions.go, api/areas.go, engine/links/orders.go, engine/links/deals.go, engine/links/checkout.go, engine/links/paynow.go, engine/stock/pay_how.go, engine/access/access.go, engine/lang/messages/en.json]
verified: d0eac6019
---

# Orders to a linked supplier

## What it is

Some of your suppliers have their own business on Taskiem and are linked with yours. You can see their prices, order from them, and follow the order until the goods come. Your order goes straight into their business. They accept it, change it or decline it there, and you see the answer.

Each order has a number that starts with **P-**, such as P-7QX4KD.

For a supplier who is not on Taskiem, see Orders to suppliers (`stock/orders-to-suppliers`).

## When to use it

- You want to see what a linked supplier charges you today.
- You want to order from them, or offer them a lower price.
- They changed your order, or named another price.
- They wrote an order for you and you must confirm it.
- The goods came, or some did not.
- You want to say where they should deliver.

## Words you will see

- **Their shop**: what the supplier sells you, in your chat with them.
- **Your prices**: the supplier shares a price list with you. **Their storefront prices** means they do not, so you pay the prices on their shop page.
- **min 5** or **at least 5**: the fewest you can order.
- **from 10 bags ₦40,000**: the lower price each when you buy that many.
- **Your bag**: what you have picked and not yet sent.
- **Offer**: your own price for the whole order.
- **Counter**: another price, sent back in answer.
- **Pay now**: you pay after they accept. **Pay later**: you pay after some days. It shows only if this supplier lets you.
- **To confirm**: the supplier wrote this order for you. It is not an order until you confirm it.
- **Draft**: written but not sent.
- **Part received**: fewer came than you ordered.

## Where to find it

To order:

- **Web:** open **Chat**, choose the supplier's name, then press the shop button at the top, **Their shop**.
- **Phone:** open your chats, tap the supplier's name, then tap the shop button at the top, **Their shop**.
- **Chat:** in your chat with Taskiem, type `prices from Bayo Rice Mills` or `order 10 basmati rice from Bayo Rice Mills`.

To open an order you sent:

- **Web:** in the chat with the supplier, press **View order** on the order's card. Or go to **Storefront**, **Stock**, find **Orders to suppliers** and press **Open**.
- **Phone:** in the chat with the supplier, tap **View order** on the card. Or tap the **Orders** tab and look under **Buying from suppliers**.
- **Chat:** open the order from its card. You cannot open an order by typing.

## Who can use it

- **An owner or an admin** can do everything here: send an order, accept a price, confirm, cancel, and say where it is delivered.
- **A shift manager, a cashier or a builder** can say **All came** or **Not all came**, and can send a counter price. They cannot send, accept, confirm or cancel an order. In **Their shop** they see "You can look around", and in chat they are told that suppliers and orders "are kept by its owners and admins".
- **An owner, an admin, a shift manager or an operator** can pay for an order.
- **Everyone else** can only look.

The supplier must be linked with you, and the **Linked businesses** part must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**. With the **Stock** part off, you can still order in the chat and open the order from its card, but there is no **Suppliers** or Stock page. To pay now, the **Money and invoices** part must be on too. The Taskiem wallet may not be on yet for every business.

## How to

### See a linked supplier's prices

**On the web**

1. Open **Chat** and choose the supplier.
2. Press **Their shop** at the top.
3. Press an item to see its price, the fewest you can order, and any lower price for more.

You can also open **Storefront**, then **Suppliers**, and press **Prices** beside the supplier. Use that page to read prices. To order, use **Their shop**.

**On the phone**

1. Open the chat with the supplier.
2. Tap **Their shop** at the top.
3. Tap an item to see its price and the fewest you can order.

**In chat**

1. Type `prices from Bayo Rice Mills`.
2. Taskiem lists each item, its price and the fewest you can order.

**What happens next:** nothing is sent. You are only looking.

**To undo it:** there is nothing to undo.

### Order from a linked supplier

This sends the order to the supplier. Check the numbers first.

**On the web**

1. Open **Chat**, choose the supplier, and press **Their shop**.
2. Press **+** on an item to put it in your bag, or press the item to choose how many. For something sold in sizes and colours, type how many of each.
3. Press the bag at the top, then **Review order**.
4. If the supplier offers both, choose **Pickup** or **Delivery**. For delivery, type the **Address** and the **Phone at the door**, and choose the **Delivery area**. The page calls the phone optional, but the order is refused without it. The area's fee is added to the total.
5. Under **How should we treat each?**, choose **Just record it**, **Add to stock** or **Keep track of it**. Taskiem remembers this for next time.
6. If you see **How will you pay?**, choose **Pay now** or **Pay later**.
7. Press **Place order**.

**On the phone**

1. Open the chat with the supplier and tap **Their shop**.
2. Tap **+** on an item, or tap the item to choose how many.
3. Tap the bag, then **Review order**.
4. If they offer both, choose **Pickup** or **Delivery**. For delivery, add the address, the phone at the door and the area.
5. Say how to treat each item.
6. If you see **How will you pay?**, choose one.
7. Tap **Place order**.

**In chat**

1. Type one item, how many, and who from: `order 10 basmati rice from Bayo Rice Mills`.
2. If Taskiem asks how to treat it or how you will pay, press a button.
3. Read the order, then press **Send order**.

Order one item at a time in chat, and write its name without a comma. For several items, or for sizes and colours, use **Their shop**.

**What happens next:** the supplier is told and the order shows in their business. In your chat with them it says **Placed**. You are told when they accept, change or decline. If you chose **Pay now**, you pay only after they accept.

If your business has an amount above which a second person sends orders, a bigger order stays a **Draft**. Another owner or admin sends it from **Orders to suppliers** on the Stock page.

**To undo it:** cancel the order. Until the supplier accepts it, cancelling works at once. If you press **Cancel** in chat before sending, the order is not sent, but it stays as a **Draft** in **Orders to suppliers**.

### Order the same as last time

**On the web**

1. Open the chat with the supplier and press **Their shop**.
2. Press the list button at the top, **List view**.
3. Press **Same as last time**. Last time's items go in, at today's prices.
4. Change any number, press **Review order**, then **Place order**.

**On the phone**

1. Open the chat with the supplier and tap **Their shop**.
2. Tap the list button at the top.
3. Beside **Same as last time**, tap **Add**.
4. Tap **Review order**, then **Place order**.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** it is a new order, sent like any other. Items the supplier no longer sells are left out.

**To undo it:** cancel the new order.

### Offer a lower price

You name one price for the whole order. This sends the order to the supplier, with your price on it. You must be connected with them.

**On the web**

1. Open the chat with the supplier. Press the tools button beside the message box, then **Make an offer**.
2. Choose how many of each item and press **Review order**.
3. Type **Your price for the whole order**, like 740,000 or 740k. It must be under their price.
4. Fill in the rest and press **Send offer**.

**On the phone**

1. Open the chat with the supplier. Tap **+**, then **Make an offer**.
2. Choose how many of each item and tap **Review order**.
3. Type **Your price for all of it**, or tap **5% off**, **10% off** or **15% off**.
4. Tap **Send offer**.

**In chat**

You cannot make the first offer by typing. Use the web or the phone.

**What happens next:** the supplier can accept it, decline it or send another price. An offer lapses after 48 hours without an answer.

**To undo it:** cancel the order before they accept.

### Ask for a quote

This sends a message, not an order.

**On the web**

1. Open the chat with the supplier and press **Their shop**.
2. Put what you want in the bag and press **Review order**.
3. Press **Ask for a quote**.

**On the phone**

1. Open the chat with the supplier and tap **Their shop**.
2. Put what you want in the bag and tap **Review order**.
3. Tap **Ask for a quote**.

**In chat**

You cannot do this by typing to Taskiem. You can write to the supplier yourself in your chat with them.

**What happens next:** they get a message, "Could you quote me for:", with your list. Nothing is ordered.

**To undo it:** there is no order to cancel. Write to them if you change your mind.

### Answer a counter price

When the supplier sends back another price for your offer, the card in your chat with them shows it.

**On the web**

1. Open the chat with the supplier and find the card.
2. To agree, press **Accept** with the amount on it.
3. To name another price, press **Counter**, type **Your counter**, add a word if you like, and press **Send counter**. It must be under theirs.
4. To stop, press **Cancel**.

**On the phone**

1. Open the chat with the supplier and find the card.
2. Tap **Accept** with the amount, **Counter** or **Cancel**.

**In chat**

1. Type `counter 750k`. If more than one order is waiting, add its number: `counter P-7QX4KD 750k`.
2. Only a counter can be typed. To accept, use the card.

**What happens next:** the supplier is told. If you accept, the order is agreed at that price.

**To undo it:** a counter you sent cannot be taken back, but you can cancel the order before they accept it.

### Accept a change they made

A supplier can answer that they have fewer, or that the price is different.

**On the web**

1. Open the order. Under "can supply it like this" you see the new numbers and the **New total**.
2. Press **Accept the change**. If you do not want it, press **Cancel the order**.

**On the phone**

1. Open the order and read **They can supply it like this**.
2. Tap **Accept the change** or **Cancel the order**.

**In chat**

You cannot type this. Press **Accept the change** on the order's card in your chat with the supplier.

**What happens next:** the order takes the new numbers and counts as accepted. The supplier is told. If you are to pay now, you can pay at once.

**To undo it:** you cannot go back to the old numbers. You can ask the supplier to cancel.

### Confirm an order they wrote for you

A supplier can write an order for you. It is not an order until you confirm it.

**On the web**

1. Open the order. The page says the supplier drafted it for you.
2. Under **Confirm it**, say how to treat each item.
3. Choose how you will pay, if asked.
4. Press **Confirm the order**, or **Confirm and pay** with the amount.

On the card in your chat with the supplier, **Confirm** does the same in fewer steps.

**On the phone**

1. Open the order and say how to treat each item.
2. Tap **Confirm the order**, or **Confirm and pay** with the amount.

**In chat**

You cannot type this. Open the order from its card.

**What happens next:** the supplier is told. If you do not want it, press **Cancel the order** instead.

**To undo it:** press **Cancel the order**. If you are to pay now and have not paid, it is cancelled at once. If it is **Pay later**, or you have paid, you can only ask the supplier.

### Pay for an order

This moves money. Do it only when the supplier has accepted. You have one day. The order shows the time it must be paid by.

**On the web**

1. Open the order and press **Pay** with the amount.
2. Choose **Pay from wallet**, **Pay by transfer** or **Pay on their checkout**. You see only the ways this supplier can take.
3. For the wallet, check the amount and finish with your passkey or PIN.
4. For a transfer, send exactly the amount shown to the account number shown.

**On the phone**

1. Open the order and tap **Pay** with the amount.
2. Choose how to pay and follow the steps.

**In chat**

You cannot pay by typing. The buttons are on the order's card in your chat with the supplier.

**What happens next:** the order says you paid and the supplier is preparing it. If nobody pays within the day, the order cancels itself and nobody owes anything.

If you chose **Pay later**, there is nothing to pay yet. The supplier's bill comes to **Bills**, and you pay it there. Do not also press **Record a payment** on the Stock page for that order. It writes the money as spent a second time, and the bill stays open.

**To undo it:** you cannot take a payment back yourself. Ask the supplier to cancel. If they agree, the money comes back.

### Say all of it came

Count the goods first. You can answer only once.

**On the web**

1. Open the order. The buttons show after the supplier says it was delivered.
2. Press **All came**.

**On the phone**

1. Open the order and tap **All came**.

**In chat**

You cannot type this. Press **All came** on the order's card in your chat with the supplier.

**What happens next:** items you add to stock go up by what the supplier says they delivered. The supplier is told. If you do not answer within a day of the delivery, the supplier's count is taken by itself.

**To undo it:** you cannot. Correct the count on the Stock page, and talk to the supplier.

### Say not all of it came

You can do this only once, so count first.

**On the web**

1. Open the order and press **Not all came**.
2. Type how many came of each.
3. Press **Record what came**.

**On the phone**

1. Open the order and tap **Not all came**.
2. Set how many came of each.
3. Tap **Record what came**.

**In chat**

You cannot do this by typing. Open the order from its card.

**What happens next:** your stock goes up by your count, and the supplier is told it. They can agree to your count. If you had paid and they agree, the money for what did not come goes back to you: into your Taskiem wallet, or the supplier sends it by hand. You can still press **Not all came** after the day has passed, but then your stock changes only when they agree.

**To undo it:** you cannot change your answer. Talk to the supplier in your chat with them.

### Cancel an order you sent

**On the web**

1. Open the order and press **Cancel the order**.
2. Say yes when it asks.

**On the phone**

1. Open the order and tap **Cancel the order**.
2. Say yes when it asks.

**In chat**

You cannot do this by typing. Open the order from its card.

**What happens next:** the supplier is told.

- Before they accept, it is cancelled at once.
- Accepted but not yet paid, when you are to pay now: it is cancelled at once.
- Accepted with **Pay later**, or already paid: you are only asking. They cancel it, or they keep it.
- Delivered: it cannot be cancelled. Say **All came** or **Not all came**.

If you had paid and they cancel, the money comes back.

**To undo it:** you cannot. Send a new order.

### Choose where one order is delivered

You can change this only before the supplier has the order. Once sent, an order reaches them within moments, so do it while it is a **Draft** or waiting for you to confirm.

**On the web**

1. Open the order. Beside **Delivered to**, press **Change**.
2. Type the **Address** and the **Number the rider calls at the door**, or press **Saved** to pick a place.
3. Press **Save**.
4. If you see **Save this place for next time?**, press **Save** to keep it.

**On the phone**

1. Open the order. Under **Where it is delivered**, tap **Deliver to a saved place**.
2. Pick the place. You cannot type a new address here. Save it as a place first.

**In chat**

1. Type `deliver P-7QX4KD to @warehouse`. The name after @ is one of your saved places, and it must have a phone number.

**What happens next:** only this order changes. Nothing is sent now. The supplier sees the address with the order.

**To undo it:** change it again before the supplier has it. After that, tell them in your chat with them.

### Order something to a saved place by typing

**On the web**

Open **Chat**, then **Taskiem**, and type it as below. There is no button for it.

**On the phone**

Open your chat with Taskiem and type it as below.

**In chat**

1. Type `deliver 10 brown rice to @warehouse`.
2. If more than one linked supplier sells it, reply with the number of the one you want.
3. Answer how to treat it and how to pay, if asked.
4. Press **Send order**.

**What happens next:** it is an order like any other, delivered to that place.

**To undo it:** cancel the order.

## Every setting

These two are on the web in **Storefront**, **Suppliers**, under **Where linked suppliers deliver**. On the phone, open the **Orders** tab, tap **+**, then **Stock in**, tap **Supplies**, then the **Suppliers** button at the top, and under **Settings** tap **Set** or **Change** beside **Where linked suppliers deliver**.

### Address

- **What it does:** the place your linked suppliers bring your orders to.
- **Choices:** any address, up to 300 letters. Or empty.
- **Starts as:** empty, which means you pick orders up.
- **When you change it:** it is used for orders you send after that, and for drafts that have no place of their own. Orders a supplier already has do not change. If the address is new, you are offered to save it as a place.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone.

### Number the rider calls at the door

- **What it does:** the phone number the supplier's rider calls when they reach you.
- **Choices:** a Nigerian mobile number. You must give one if there is an address.
- **Starts as:** empty.
- **When you change it:** orders you send after that carry the new number.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone.

## Messages it sends

**To the supplier**, in their business on Taskiem, when you send an order, make an offer, counter, accept a change, confirm, cancel, pay, or say what came.

**To your owners and admins**, under the bell and in chat:

- the supplier accepted, declined or changed the order, or sent another price. If you are to pay now, it says how much and by when.
- it is ready, or it is on its way.
- it was delivered: "Tap All came, or Not all came, within a day; after that their count is taken." Shift managers, cashiers and builders get this one too.
- the supplier cancelled it, kept it, or agreed to your count.
- it was not paid in time, so it was cancelled.
- your money is coming back, or is back.

When a supplier's count is taken by itself after a day, you are not told.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "is not a mobile number Taskiem can reach (like 0803 123 4567)" | The phone at the door is empty or wrong. Type a full Nigerian mobile number. |
| "Add your delivery address." or "Choose a delivery area." | You chose **Delivery**. Fill in what is missing. |
| "order at least 5 of Ofada rice" | The supplier sells no fewer than that. Order more. |
| "comes in sizes and colours: choose them in your chat with them on Taskiem" | Open **Their shop** and say how many of each size. |
| "Nothing on Bayo Rice Mills's storefront yet" or "has nothing in their shop yet" | They share no prices with you. Ask them for a price list in the chat. |
| "they are not taking orders right now" | They have stopped taking orders for now. Write to them. |
| "is drafted: it is above your limit, so someone else sends it" | Another owner or admin must send it, from **Orders to suppliers** on the Stock page. |
| "First, keep your stock on Taskiem" | You chose **Add to stock**, but your business does not keep stock yet. Press **Start keeping my stock**, or choose **Just record it**. |
| "does not let you pay later; pay for this order now" | Choose **Pay now**. |
| "Waiting: this order takes you past the … credit" | You owe this supplier too much to order more on **Pay later**. Pay some bills, or ask them to accept it. |
| "This offer lapsed: nothing to answer" | 48 hours passed. Send a new order or offer. |
| "has reached the supplier already: tell them in your conversation with them" | It is too late to change the address in the order. Write to them. |
| "you said what came of P-7QX4KD already" | You, or someone in your business, has answered. The answer cannot be changed. |
| "Idempotency-Key is 1 to 255 letters, digits, dashes and underscores" | **Draft the order** on the supplier's **Prices** page did not go through. Nothing was ordered. Order from **Their shop** in the chat with them. |
| "✓ Sent to Bayo Rice Mills." (chat, after you typed an order) | Your words went to them as a message, not as an order. Order from **Their shop**, or type one item at a time without a comma. |
| "More than one supplier matches bags of rice" (chat) | Several of their items fit. Send it again with more of the item's name. |
| "Suppliers and orders at Ada's Kitchen are kept by its owners and admins." (chat) | Your role cannot order. Ask an owner or an admin. |

**There is no Send button on a draft.** Send it from the Stock page: find **Orders to suppliers** and press **Approve and send**.

**All came still shows after I answered.** This happens when the supplier delivered fewer than you ordered. Your answer was kept. You do not need to press it again.

## What it does not do

- It does not reach suppliers who are not linked with you.
- You cannot add an item to an order you have sent, or change how many. Cancel it and send a new one, or ask the supplier to change it.
- You cannot counter from the order's own page. Use the card in the chat, or type it.
- Taskiem does not deliver the goods. The supplier does, or you pick them up.
- Taskiem does not decide who is right when you and the supplier count differently.

## Questions people ask

**Can my cashier order from a supplier?** No. A cashier can say what came. An owner or an admin sends the order.

**When do I pay?** With **Pay now**, after they accept, and within a day. With **Pay later**, when their bill comes.

**Why can't I see Pay later?** The supplier has not given your business time to pay. Ask them.

**If I offer a price and they accept, can I still say no?** You can cancel at once if it is not paid. After you pay, you can only ask.

**I paid and they did not bring it. Where is my money?** The money went to the supplier when you paid. Ask them to cancel the order. If they agree, it comes back.

**Will my stock go up by itself?** Yes, for items you treat as **Add to stock**, after you say what came, or a day after the delivery if you say nothing.

**Will the supplier know I am looking at their prices?** Looking sends them no message.

## Related

- Suppliers (`stock/suppliers`): your list of suppliers, and saying which business on Taskiem a supplier is.
- Orders to suppliers (`stock/orders-to-suppliers`): order what is low, send drafts, and the limit for a second person.
- What happens to things you buy (`stock/treat-what-you-buy`): what Just record it, Add to stock and Keep track of it mean.
- Linking with a business (`linked/linking-with-a-business`): become linked first.
- Ordering without connecting (`linked/buying-without-connecting`): buy from a business you are not connected with.
- Agreeing a price (`linked/agreeing-a-price`): offers and counters, from both sides.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): what the supplier sees and does.
- Price lists (`stock/price-lists`): the prices you share with those who buy from you.

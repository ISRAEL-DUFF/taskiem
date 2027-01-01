---
id: linked/agreeing-a-price
title: Agreeing a price
area: linked
also_called: [bargain, haggle, price am, negotiate, counter offer, counter price, last price, they offered less, offer from a business, discount for a business, keep this price, special price for a time, offer lapsed, owner's OK on a price, under my lowest price]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders, links]
on: [web, phone, chat]
sources: [web/src/pages/ChatDeal.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/TradeOrders.tsx, web/src/lib/deals.ts, mobile/lib/chat/deal.dart, mobile/lib/chat/alerts.dart, api/trade_deals.go, api/link_orders.go, engine/links/deals.go, engine/links/orders.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Agreeing a price

## What it is

A linked business can offer you less than your price for a whole order. You can accept, decline, or send back your own price. It goes back and forth, as in the market, until one side accepts or stops.

Each price is a card in your chat with that business. The card shows how the price moved.

## When to use it

- A linked business offered a price on an order.
- You want to answer with a price of your own.
- Your supplier answered your offer.
- You agreed a price and want them to keep it for some days.

## Words you will see

- **Offer**: the buyer's price for the whole order.
- **Counter**: a price sent back in answer.
- **was**: what the order comes to at the seller's price for them.
- **Lapses in 47 hours**: how long the price can still be answered on the card.
- **Lowest price**: the least the seller's staff may agree to without an owner or an admin.

## Where to find it

- **Web:** in the menu, choose **Chat**, then the business. The buttons are under the newest price.
- **Phone:** tap **Chats**, then the business.
- **Chat:** on WhatsApp, Telegram or Slack, the price comes as a message. You can also type to Taskiem.

WhatsApp and Telegram may not be on yet for every business.

## Who can use it

| What | Who |
| --- | --- |
| Seller: accept, counter or decline an offer | An owner, an admin, a shift manager and a cashier. Below your lowest price, only an owner or an admin can agree |
| Seller: keep the price for some days | An owner and an admin |
| Buyer: counter the seller's price | An owner, an admin, a shift manager, a cashier and a builder |
| Buyer: accept the seller's price, or cancel | An owner and an admin |

Other staff who can open the chat see the card without the buttons they may not use.

The seller needs the **Orders** and **Linked businesses** parts on. An owner turns them on in **Settings**, under **What your business uses**.

## How to

### Accept the price they offered

Accepting accepts the whole order. It cannot be taken back. You can only cancel the order.

**On the web**

1. Open the chat with the business and find the card.
2. An owner or an admin can first choose **Keep this price for them**.
3. Press **Accept** with the amount on it. It does not ask again.

**On the phone**

Open the chat, find the card, and tap **Accept** with the amount on it.

**In chat**

Press **Accept** under the message about the offer. You cannot accept by typing.

**What happens next:** you see "Agreed ₦62,000 on P-7QX4KD", and they are told. The order goes on as any accepted order, at this price. If you are a shift manager or a cashier and the price is under your lowest price, nothing is accepted yet. The owners and admins are asked, and the buyer is not told.

**To undo it:** an owner or an admin can cancel the order.

### Send back your own price

**On the web**

1. On the card, press **Counter**.
2. Under **Your price for the whole order**, type an amount, such as 66,000 or 66k. It must be more than their offer.
3. Add **A word with it (optional)**, such as "Best I can do".
4. Press **Send counter**.

**On the phone**

On the card, tap **Counter**, type your price, and tap **Send counter**.

**In chat**

Type `counter 66k` to Taskiem. If more than one price waits for you, add the order's number: `counter P-7QX4KD 66k`. You can also type `my price 66k`.

**What happens next:** you see "Counter sent: ₦66,000". They are told and can accept it, counter it, or cancel. The amount is shared over the items in the order. They have 48 hours.

**To undo it:** you cannot take a counter back. You can decline the order from its page while it waits for them.

### Decline their offer

This ends the order. If you only want a better price, send a counter instead.

**On the web**

Press **Decline** on the card. It asks "Decline P-7QX4KD?" Press **Decline** again.

**On the phone**

Tap **Decline** on the card, then **Decline** again.

**In chat**

Press **Decline** under the message.

**What happens next:** they are told. Nobody owes anything. There is no box for a reason on the card. To give one, decline on the order's page.

**To undo it:** it cannot be undone. They must send a new order.

### Keep the price for them for some days

Only an owner or an admin of the seller can do this, and only while accepting their offer.

**On the web**

1. On the card, open **Keep this price for them**.
2. Choose **7 days**, **14 days** or **30 days**.
3. Press **Accept** with the amount on it.

**On the phone**

Tap **Keep this price for them**, choose the days, then tap **Accept** with the amount.

**In chat**

You cannot do this from chat. **Accept** there is for this order only.

**What happens next:** you see "Agreed ₦62,000, kept for them 14 days". Until then, each item in that order costs them the agreed price when they order from you.

**To undo it:** change that business's own prices. See Price lists (`stock/price-lists`).

### Give the owner's OK on a price under your lowest

This is for an owner or an admin, when staff accepted a low offer.

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Find the card, such as "Tunde would agree ₦50,000 with Rivers Foods Ltd".
3. Press **Agree ₦50,000**.

If you do not agree, open the chat with the business and press **Counter** or **Decline** there. **Later** only puts the card away for a while.

**On the phone**

Tap the **Chats** tab, open **Taskiem** at the top, and tap **Agree** with the amount on the card. An owner or an admin can do this.

**In chat**

You are told in a message. Open the Taskiem app to answer it.

**What happens next:** the order is accepted at that price and the buyer is told.

**To undo it:** cancel the order.

### Answer your supplier's price (for the buyer)

This is when you made the offer and your supplier sent back a price.

**On the web**

1. Open the chat with the supplier and find the card.
2. Press **Accept** with the amount to agree. If you chose to pay now, you pay next.
3. Or press **Counter**, type **Your counter**, and press **Send counter**. It must be less than their price.
4. Or press **Cancel**, then **Cancel the order**.

**On the phone**

Find the card in the chat with the supplier. Tap **Accept** with the amount, **Counter** or **Cancel**.

**In chat**

Type `counter 62k`, or press **Accept** under the message. You cannot cancel there.

**What happens next:** the supplier is told. If you accept, the order is accepted. The supplier does not press Accept again.

**To undo it:** you can ask to cancel, or cancel if it is not paid. See Orders to a linked supplier (`stock/orders-to-a-linked-supplier`).

## Every setting

### Keep this price for them

- **What it does:** gives this business the agreed price again on its next orders, for some days.
- **Choices:** **This order only**, **7 days**, **14 days**, **30 days**.
- **Starts as:** **This order only**.
- **When you change it:** it counts from the moment you accept.
- **Who can change it:** an owner and an admin of the seller.
- **Where:** the card with their offer, web and phone.

The lowest price for an item, and the largest discount on a whole order, are set in Price lists (`stock/price-lists`).

## Messages it sends

| Who gets it | When | What it says |
| --- | --- | --- |
| The seller's people who may see orders | An offer or a counter comes | "Rivers Foods Ltd offers a price on P-7QX4KD", the items and the amount, and how to answer |
| The buyer | The seller counters | "Ada's Kitchen answers your offer on P-7QX4KD", the amount, and what it was |
| The buyer | The seller accepts or declines | That the order is accepted or declined |
| The seller's owners and admins | Staff accept under the lowest price | "Tunde would agree ₦50,000 with Rivers Foods Ltd", and why it needs them |

They come in the bell, and on the WhatsApp, Telegram or Slack a person connected.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| I can't see the buttons | Your role may not answer, it is the other side's turn, or the price has lapsed. |
| "This offer lapsed: nothing to answer" | 48 hours passed. Seller: an owner or an admin opens the order and presses **Change** to send your price. Buyer: send a new offer. |
| "The price" the seller "sent back has lapsed." | 48 hours passed, so you cannot accept it. Ask them to send it again, or cancel the order. |
| "their offer on P-7QX4KD has lapsed; send them your price instead" | Press **Change** on the order and send your price. |
| "A price in naira, like 770,000 or 770k." | Type the amount in numbers. |
| "A counter is more than their ₦50,000." | You are the seller. Send more than they offered, or accept. |
| "A counter is under their ₦66,000." | You are the buyer. Send less than their price, or accept. |
| "Under your lowest price: P-7QX4KD waits for the owner's OK" | Wait for an owner or an admin, or send a higher price. |
| An item "is under its lowest price" ... "the owner can go lower" | Your counter is too low. Send a higher one, or ask an owner or an admin. |
| "keeping a price for a buyer is for those who set prices, on accepting" | Ask an owner or an admin to accept it. |
| "No order is waiting for your price. Open the order in Taskiem to make an offer." | There is nothing for you to counter. It may be their turn. |
| "More than one order is waiting" | Add the order's number: `counter P-7QX4KD 66k`. |
| "That price is under the lowest your business takes, so the owner decides on P-7QX4KD. They are told." | You pressed Accept in chat on a low offer. Wait for an owner or an admin. |

## What it does not do

- You cannot offer a different price for each item on the card. One amount covers the whole order. The seller can set each price with **Change** on the order's page.
- The first offer cannot be made by typing in chat. Use **Make an offer**.
- Taskiem does not suggest a price or accept one for you.
- The card shows only the last few prices, not all of them.

## Questions people ask

**How many times can we go back and forth?** There is no set number.

**Does the buyer see my lowest price?** No.

**What happens if nobody answers?** The offer lapses after 48 hours. The order still says **New** or **Change asked** until someone declines or cancels it.

**Does each new price give more time?** Yes. Each one starts a new 48 hours.

**They offered a price. Is the stock held for them?** No. It comes off your stock when the order is accepted.

## Related

- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): make the first offer.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): what to do after you agree.
- Price lists (`stock/price-lists`): your prices, lowest prices and discount limit.
- Chatting with a business (`linked/chatting-with-a-business`): the conversation the cards are in.

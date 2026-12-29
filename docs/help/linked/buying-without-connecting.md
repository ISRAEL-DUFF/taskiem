---
id: linked/buying-without-connecting
title: Buying without connecting
area: linked
also_called: [order without linking, buy from a shop we are not linked with, order from a business I found, first order from them, not connected, stranger ordered from us, unknown business sent an order, connect after an order, block a business that buys from us, block a buyer]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [links, orders]
on: [web, phone, chat]
sources: [web/src/pages/Explore.tsx, web/src/pages/ChatBuyer.tsx, web/src/pages/Meet.tsx, web/src/pages/Conversation.tsx, web/src/pages/ContactInfo.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/Links.tsx, web/src/lib/meet.ts, mobile/lib/chat/explore.dart, mobile/lib/chat/market.dart, mobile/lib/chat/order_sheet.dart, mobile/lib/chat/meet.dart, mobile/lib/chat/trade_orders_page.dart, api/link_shop.go, api/explore.go, api/chat_order_shop.go, api/supplier_lines.go, api/whatsapp_stock.go, engine/links/shop.go, engine/lang/messages/en.json]
verified: 21ea06e43
---

# Buying without connecting

## What it is

A business can order from another business's shop before the two are linked. The order is at the shop's prices, and is paid once the seller accepts it.

The first order opens a chat between them. It says **Not connected**. Either side can ask to connect later, or go on without.

Special prices, offers and paying later need a connection.

## When to use it

- You found a business in **Find a business** and want to buy at once.
- A business you do not know sent you an order.
- You do not want orders from that business any more.

## Words you will see

- **Not connected**: you trade, but you are not linked.
- **Shop prices**: the prices on their public page.
- **First order from them**: a card in the seller's chat that says who the buyer is.
- **Connect**: ask to be linked. The other side must say yes.
- **Block**: stop them from ordering from you and writing to you.

## Where to find it

- **Web:** to buy, choose **Chat** in the menu, then **Find a business**. To see an order sent to you, choose **Chat**, then the business, or **Orders**.
- **Phone:** to buy, tap **Chats**, then **+** at the top. To see an order sent to you, open the chat, or the **Orders** tab.
- **Chat:** type `order` with what you want and the shop's name.

## Who can use it

- **To order, connect or block:** an owner or an admin.
- **To answer an order sent to you:** an owner, an admin, a shift manager or a cashier.

Other staff see **Find a business** without the **Order** button, and the cards in the chat without **Connect** and **Block**.

Both businesses need the **Linked businesses** part. The seller also needs the **Orders** part, a published shop page that is taking orders, and at least one item there with a price and no sizes or other choices. Public shop pages may not be on yet for every business.

## How to

### Order from a business you are not connected with (customer)

The seller sees your business's name and the order.

**On the web**

1. In the menu, choose **Chat**, then **Find a business**.
2. Search for the business and press **Order** on its card.
3. Put what you want in the bag, open the bag, and press **Review order**.
4. Choose pickup or delivery, and say how to treat each item, such as **Just record it** or **Add to stock**.
5. Press **Place order**.

**On the phone**

1. Tap **Chats**, then **+** at the top, and search for the business.
2. Tap it, then tap **Order**.
3. Choose what you want, tap **Review order**, then **Place order**.

**In chat**

1. Type, for example, `order 2 plates of Moi moi from Ada's Kitchen`. Use the business's name as it writes it.
2. If more than one business has that name, choose which.
3. Answer how to treat the item.
4. Check the order and press **Send order**. **Cancel** leaves it.

In chat this works only if your business keeps stock in Taskiem.

**What happens next:** the business becomes one of your suppliers, and a chat with it opens. When it accepts, you have one day to pay, by wallet or transfer. If you do not pay, the order cancels itself and nobody owes anything.

**To undo it:** open the order and cancel it. After you pay, you can only ask them to cancel.

### See who sent you a first order

**On the web**

1. In the menu, choose **Chat**, then the business.
2. Read the card **First order from them**. It shows what kind of business it is and its area, when it has given them, and since when it is on Taskiem.
3. Answer the order with **Accept** or **Decline**, or open it.

The order's own page shows the same facts.

**On the phone**

Tap **Chats**, then the business. The card is at the start of the chat.

**In chat**

On WhatsApp, Telegram or Slack you get the order with **Accept** and **Decline**. The card is not there. WhatsApp and Telegram may not be on yet for every business.

**What happens next:** the order goes on like one from a linked business. They must pay before you prepare it.

**To undo it:** looking changes nothing.

### Connect after an order

**On the web**

1. Open the chat with the business.
2. Press **Connect** on the card, then **Ask to connect**.
3. If they asked you, press **Accept** or **Not now** instead.

**On the phone**

Open the chat, tap **Connect**, then **Ask to connect**. If they asked you, tap **Accept** or **Not now**.

**In chat**

If they asked you, type `links` to see and answer the request.

**What happens next:** they are asked first, and orders carry on. When they accept, the seller can give special prices, take offers and let the buyer pay later.

**To undo it:** press **Withdraw** while you wait for their answer.

### Block a business that buys from you

Blocking ends the orders that are open between you. On the web and the phone, Taskiem says which ones before you agree.

**On the web**

1. Open the chat with the business and press **Block** on the card **First order from them**. It is also on the order's page.
2. Read what will happen to each order, and how much money goes back.
3. Press **Block**.

**On the phone**

Open the chat and tap **Block** on the card. Read what it says, then tap **Block**.

**In chat**

If they asked to connect, type `links` and press **Block** under their request. It blocks at once. It does not ask again or say which orders end, so the web or the phone is safer. If they have not asked, use the web or the phone.

**What happens next:** orders you had not accepted are declined. Orders you accepted but had not sent are cancelled, and what was paid goes back: by itself if it was paid from wallet to wallet, or you send it and press **Mark it sent** on the order. Your own orders to them that were not paid or accepted are called off. Orders already on their way carry on. They are not told that you blocked them, but they are told their orders were declined or cancelled. In the chat they see "They are not taking orders right now. The conversation stays."

**To undo it:** open **Linked businesses** (in **Chat** or the **Chats** tab, under the three dots at the top) and choose **Unblock**. They can then order and write again. The orders that ended do not come back.

## Every setting

There is no switch only for this. These orders come to any business that can be found and has a published shop page. To stop new businesses finding you, turn off **Let other businesses find us** (see Finding businesses, `linked/finding-businesses`).

## Messages it sends

- **To the seller:** "Kola's Bakery sent order P-7KM2QX", what they want, the total, and "They pay once you accept."
- **To the buyer:** that the order is accepted and when to pay by, or that it is declined or cancelled.
- **When someone asks to connect:** the other business's owners and admins are told.
- **When you block:** nothing says you blocked them.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| I can't see **Order** on a business | You are not an owner or an admin, or that business takes no orders without linking. Press **Connect** instead. |
| I can't see **Connect** or **Block** | Only an owner or an admin has them. |
| "They are not taking orders right now" | Try again later, or buy from another business. |
| "keeps no stock in Taskiem yet" when you order in chat | Order on the web or the phone, or start keeping stock. |
| "You are not connected. An owner or admin can connect." | Ask an owner or an admin. |
| I can't see **Make an offer** | Offers need a connection. Press **Connect** first. |

## What it does not do

- You cannot pay later, make an offer or get special prices before you connect.
- It does not check the other business for you. Look at its page and its chat before you pay.
- You cannot write to a business before your first order, unless you are linked.
- It does not book services. For that, link first.

## Questions people ask

**Must I connect to keep buying?** No. You can go on at shop prices.

**Does the business know I looked at its shop?** No. It sees nothing until you order.

**Will they know I blocked them?** Taskiem does not tell them. They only see that you are not taking orders.

**Is Not now the same as Block?** No. After **Not now** they can still order from you.

**When do they pay?** After you accept, within one day.

## Related

- Finding businesses (`linked/finding-businesses`): search for a business.
- Linking with a business (`linked/linking-with-a-business`): requests, and unblocking.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): accept, change and deliver.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): follow, pay for and cancel what you ordered.
